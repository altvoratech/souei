import { visit } from './graph.ts';
import type { Graph, UINode } from './types.ts';

/** A node seen from one place: the JSX passed to a component fills its {children}. */
export interface View {
  n: UINode;
  slot: View[] | null;
  /** Components already open above this one, which stops recursion. */
  stack: string[];
  /** Position in the visible tree, such as "0.2.1". */
  path: string;
  /** Only renders when the condition of an early return is false. */
  otherwise: boolean;
}

/** The list that an expression goes through with .map(), if any. */
export function loopOf(n: UINode): string | undefined {
  if (n.Kind !== 'expression') return undefined;
  return /^\{?\s*([^\s(){}]+(?:\([^(){}]*\))?)\s*\.map\s*\(/.exec(n.Expression)?.[1];
}

function isSlot(n: UINode): boolean {
  return n.Kind === 'expression' && !n.Children.length && /^\{?\s*(props\.)?children\s*\}?$/.test(n.Expression);
}

function isComment(n: UINode): boolean {
  return n.Kind === 'expression' && /^\{\s*(\/\*[\s\S]*\*\/|\/\/.*)\s*\}$/.test(n.Expression);
}

function view(n: UINode, slot: View[] | null, stack: string[]): View {
  return { n, slot, stack, path: '', otherwise: false };
}

function views(nodes: UINode[], slot: View[] | null, stack: string[]): View[] {
  let returned = false;
  return nodes
    .filter((c) => !isComment(c))
    .map((c) => {
      const v = view(c, slot, stack);
      v.otherwise = returned || c.Props.branch === 'alternative';
      returned ||= !!c.Props.return;
      return v;
    });
}

/** Expands components in place. Kinds in `hidden` give way to what they contain. */
export class Composer {
  readonly hidden = new Set<string>();
  readonly #graph: Graph;
  readonly #slots = new Map<string, boolean>();

  constructor(graph: Graph) {
    this.#graph = graph;
  }

  #hasSlot(key: string): boolean {
    let found = this.#slots.get(key);
    if (found === undefined) {
      found = false;
      visit(this.#graph.Components[key], (n) => {
        found ||= isSlot(n);
      });
      this.#slots.set(key, found);
    }
    return found;
  }

  #inside({ n, slot, stack }: View): View[] {
    // A bare condition inside another one is already part of its text.
    const children = n.Children.filter(
      (c) => !(n.Kind === 'condition' && c.Kind === 'condition' && !c.Children.length && !c.Props.return),
    );
    const own = views(children, slot, stack);
    const target = n.Target && !stack.includes(n.Target) ? this.#graph.Components[n.Target] : undefined;
    if (!n.Target || !target) return own;
    const inside = views(target.Children, own, [...stack, n.Target]);
    return this.#hasSlot(n.Target) ? inside : [...own, ...inside];
  }

  #simplify(v: View): View[] {
    const n = v.n;
    if (isSlot(n) && v.slot) return v.slot.flatMap((s) => this.#simplify(s));
    if (this.hidden.has(n.Kind) || (n.Kind === 'expression' && n.Children.length && !loopOf(n))) {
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
        list = this.#hasSlot(k) ? [view(Components[k], list, [k])] : [view(Components[k], null, [k]), ...list];
      }
    }
    const roots = list.flatMap((s) => this.#simplify(s));
    roots.forEach((v, i) => {
      v.path = String(i);
    });
    return roots;
  }
}
