import { visit } from './graph.ts';
import type { Graph, UINode } from './types.ts';

type Slots = Map<string, View[]>;

/** A node seen from one place: what is passed to a component fills its slots. */
export interface View {
  n: UINode;
  /** What fills each slot of the component around it, or null when it is seen on its own. */
  slots: Slots | null;
  /** Components already open above this one, which stops recursion. */
  stack: string[];
  /** Position in the visible tree, such as "0.2.1". */
  path: string;
  /** Only renders when the condition of an early return is false. */
  otherwise: boolean;
}

/** The list that a v-for or a .map() goes through, if any. */
export function loopOf(n: UINode): string | undefined {
  if (n.Kind !== 'expression') return undefined;
  if (n.Tag === 'v-for') return /\s(?:in|of)\s+([\s\S]+)$/.exec(n.Expression)?.[1];
  return /^\{?\s*([^\s(){}]+(?:\([^(){}]*\))?)\s*\.map\s*\(/.exec(n.Expression)?.[1];
}

/** The slot that a node renders: {children} in JSX, <slot> in Vue. */
function slotOf(n: UINode): string | undefined {
  if (n.Kind !== 'expression') return undefined;
  if (n.Tag === 'slot') return n.Props.name || 'default';
  return !n.Children.length && /^\{?\s*(props\.)?children\s*\}?$/.test(n.Expression) ? 'default' : undefined;
}

/** The slot of the component around it that a node goes to, as FillsSlot does in Go. */
function fills(n: UINode): string {
  if (n.Kind === 'expression' && n.Tag === 'template') return n.Props.slot || 'default';
  if (n.Tag !== 'v-if' && n.Tag !== 'v-for') return 'default';
  const names = new Set(n.Children.map(fills));
  return names.size === 1 ? [...names][0] : 'default';
}

function isComment(n: UINode): boolean {
  return n.Kind === 'expression' && /^\{\s*(\/\*[\s\S]*\*\/|\/\/.*)\s*\}$/.test(n.Expression);
}

function view(n: UINode, slots: Slots | null, stack: string[]): View {
  return { n, slots, stack, path: '', otherwise: false };
}

function views(nodes: UINode[], slots: Slots | null, stack: string[]): View[] {
  let returned = false;
  return nodes
    .filter((c) => !isComment(c))
    .map((c) => {
      const v = view(c, slots, stack);
      v.otherwise = returned || c.Props.branch === 'alternative';
      returned ||= !!c.Props.return;
      return v;
    });
}

/** Expands components in place. Kinds in `hidden` give way to what they contain. */
export class Composer {
  readonly hidden = new Set<string>();
  readonly #graph: Graph;
  readonly #slots = new Map<string, Set<string>>();

  constructor(graph: Graph) {
    this.#graph = graph;
  }

  #slotsOf(key: string): Set<string> {
    let found = this.#slots.get(key);
    if (!found) {
      const names = new Set<string>();
      visit(this.#graph.Components[key], (n) => {
        const name = slotOf(n);
        if (name) names.add(name);
      });
      this.#slots.set(key, (found = names));
    }
    return found;
  }

  #inside({ n, slots, stack }: View): View[] {
    // A bare condition inside another one is already part of its text.
    const children = n.Children.filter(
      (c) => !(n.Kind === 'condition' && c.Kind === 'condition' && !c.Children.length && !c.Props.return),
    );
    const own = views(children, slots, stack);
    const target = n.Target && !stack.includes(n.Target) ? this.#graph.Components[n.Target] : undefined;
    if (!n.Target || !target) return own;
    const known = this.#slotsOf(n.Target);
    const filled: Slots = Map.groupBy(own, (v) => fills(v.n));
    // What no slot shows is still part of the code, so it stays before the component.
    const lost = own.filter((v) => !known.has(fills(v.n)));
    return [...lost, ...views(target.Children, filled, [...stack, n.Target])];
  }

  #simplify(v: View): View[] {
    const n = v.n;
    const slot = slotOf(n);
    if (slot && v.slots) return (v.slots.get(slot) ?? this.#inside(v)).flatMap((s) => this.#simplify(s));
    if (this.hidden.has(n.Kind) || (n.Kind === 'expression' && n.Children.length && !slot && !loopOf(n))) {
      return this.#inside(v).flatMap((s) => this.#simplify(s));
    }
    return [{ ...v }];
  }

  kids(v: View): View[] {
    const list = this.#inside(v).flatMap((s) => this.#simplify(s));
    list.forEach((k, i) => {
      k.path = `${v.path}.${i}`;
    });
    return list;
  }

  /** What a route or component shows at the top. */
  roots(key: string): View[] {
    const { Components, Routes } = this.#graph;
    const chain = (Routes[key] ?? [key]).filter((k) => Components[k]);
    let list: View[] = [];
    if (!Routes[key]) {
      list = [view(Components[key], null, [key])];
    } else if (!key.startsWith('/') || chain.some((k) => Components[k].Kind !== 'component')) {
      const own = chain.filter((k) => k === key || Components[k].Tag === key);
      list = (own.length ? own : chain).map((k) => view(Components[k], null, [k]));
    } else {
      // Layouts wrap the next segment.
      for (const k of chain.toReversed()) {
        list = this.#slotsOf(k).has('default')
          ? [view(Components[k], new Map([['default', list]]), [k])]
          : [view(Components[k], null, [k]), ...list];
      }
    }
    const roots = list.flatMap((s) => this.#simplify(s));
    roots.forEach((v, i) => {
      v.path = String(i);
    });
    return roots;
  }
}
