import type { Graph, Page, SavedNode, UINode } from './types.ts';

function hydrateNode(saved: SavedNode, file: string): UINode {
  const n = saved as UINode;
  n.File ||= file;
  n.ID ||= `${n.File}:${n.At[0]}:${n.At[1]}`;
  n.Tag ||= '';
  n.Kind ||= '';
  n.Props ||= {};
  n.Style ||= {};
  n.Expression ||= '';
  n.Children ||= [];
  for (const c of n.Children) hydrateNode(c, n.File);
  return n;
}

/** Restores the fields that the saved form omits, in place. */
export function hydrate(saved: Page<SavedNode>): Page {
  for (const p of [saved, saved.Other]) {
    if (p) for (const n of Object.values(p.Graph.Components)) hydrateNode(n, '');
  }
  return saved as Page;
}

export function visit(n: UINode, fn: (n: UINode) => void): void {
  fn(n);
  for (const c of n.Children) visit(c, fn);
}

function push<K, V>(map: Map<K, V[]>, key: K, value: V): void {
  const list = map.get(key);
  if (list) list.push(value);
  else map.set(key, [value]);
}

/** Who uses what, found once when the page opens. */
export interface Index {
  components: string[];
  routes: string[];
  uses: Map<string, Set<string>>;
  usedBy: Map<string, string[]>;
  /** Component that contains a node, by node ID. */
  owner: Map<string, string>;
  routesOf: Map<string, string[]>;
}

export function indexGraph(g: Graph): Index {
  const index: Index = {
    components: Object.keys(g.Components),
    routes: Object.keys(g.Routes),
    uses: new Map(),
    usedBy: new Map(),
    owner: new Map(),
    routesOf: new Map(),
  };
  for (const [key, component] of Object.entries(g.Components)) {
    const targets = new Set<string>();
    visit(component, (n) => {
      index.owner.set(n.ID, key);
      if (n.Target && g.Components[n.Target]) targets.add(n.Target);
    });
    index.uses.set(key, targets);
    for (const t of targets) push(index.usedBy, t, key);
  }
  for (const route of index.routes) {
    const seen = new Set<string>();
    const queue = [...(g.Routes[route] ?? [])];
    for (let key = queue.pop(); key !== undefined; key = queue.pop()) {
      const uses = index.uses.get(key);
      if (seen.has(key) || !uses) continue;
      seen.add(key);
      push(index.routesOf, key, route);
      queue.push(...uses);
    }
  }
  return index;
}

export function isTest(key: string): boolean {
  return /\.(stories|test|spec)\.|(^|\/)\.storybook\//.test(key);
}
