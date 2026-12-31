import { button, byId, el } from '../shared/dom.ts';
import { isTest, visit } from './graph.ts';
import { clip, label } from './labels.ts';
import { go, goNode } from './navigation.ts';
import { graph, index, pane, state, type Scope } from './page.ts';
import type { UINode } from './types.ts';

const MAX_COMPONENTS = 300;

/** Searchable text of each node, by component. */
const texts = new Map<string, [UINode, string][]>();
for (const key of index.components) {
  const nodes: [UINode, string][] = [];
  visit(graph.Components[key], (n) => {
    if (n.Kind === 'component') {
      if (n.Data) nodes.push([n, JSON.stringify(n.Data).toLowerCase()]);
      return;
    }
    if (n.Kind === 'expression' && n.Children.length) return;
    const props = Object.entries(n.Props).map((p) => p.join('='));
    nodes.push([n, [label(n)[0], ...props].join(' ').toLowerCase()]);
  });
  texts.set(key, nodes);
}

function inScope(key: string): boolean {
  switch (state.scope) {
    case 'all':
      return true;
    case 'tests':
      return isTest(key);
    case 'routed':
      return index.routesOf.has(key);
    case 'unrouted':
      return !index.routesOf.has(key) && !isTest(key);
  }
}

function item(key: string, text: string, small = ''): HTMLElement {
  const b = button(text, () => go(key), key === state.key ? 'item active' : 'item');
  b.dataset.key = key;
  if (small) b.append(el('small', '', small));
  return b;
}

/** Fills the list of routes and components that match the search and the scope. */
export function list(): void {
  const terms = pane.search.value.toLowerCase().split(/\s+/).filter(Boolean);
  const out: HTMLElement[] = [];

  if (state.scope === 'all' || state.scope === 'routed') {
    const routes = index.routes.filter((r) => terms.every((t) => r.toLowerCase().includes(t)));
    if (routes.length) out.push(el('h3', '', `Routes (${routes.length})`), ...routes.map((r) => item(r, r)));
  }

  const found: { key: string; hits: UINode[]; missing: number }[] = [];
  for (const key of index.components) {
    if (!inScope(key)) continue;
    const name = key.toLowerCase();
    const rest = terms.filter((t) => !name.includes(t));
    const wanted = rest.length ? rest : terms;
    const hits = (terms.length ? (texts.get(key) ?? []) : []).filter(([, text]) => wanted.some((t) => text.includes(t)));
    if (rest.every((t) => hits.some(([, text]) => text.includes(t)))) {
      found.push({ key, hits: hits.map(([n]) => n), missing: rest.length });
    }
  }
  // Matches in the name come first.
  if (terms.length) found.sort((a, b) => a.missing - b.missing);
  if (found.length) out.push(el('h3', '', `Components (${found.length})`));
  for (const { key, hits } of found.slice(0, MAX_COMPONENTS)) {
    const i = key.lastIndexOf('#');
    out.push(item(key, key.slice(i + 1), i < 0 ? '' : key.slice(0, i)));
    for (const n of hits.slice(0, 3)) {
      out.push(button(`L${n.At[0]} ${clip(label(n)[0], 70)}`, () => goNode(n.ID), 'item hit'));
    }
  }
  if (found.length > MAX_COMPONENTS) out.push(el('p', 'muted', `Showing ${MAX_COMPONENTS}. Refine the search.`));
  if (!out.length) out.push(el('p', 'empty', 'Nothing found. Try another term or the All filter.'));
  pane.tree.replaceChildren(...out);
}

const SCOPES: [Scope, string][] = [
  ['all', 'All'],
  ['routed', 'In routes'],
  ['unrouted', 'No route'],
  ['tests', 'Stories and tests'],
];

export function scopes(): void {
  const chips = SCOPES.map(([id, text]) => {
    const b = button(
      text,
      () => {
        state.scope = id;
        scopes();
        list();
      },
      id === state.scope ? 'active' : '',
    );
    b.setAttribute('aria-pressed', String(id === state.scope));
    return b;
  });
  byId('scope').replaceChildren(...chips);
}
