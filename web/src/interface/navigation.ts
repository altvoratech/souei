import { button, el } from '../shared/dom.ts';
import { assets } from './assets.ts';
import { blocks } from './blocks.ts';
import { visit } from './graph.ts';
import { inspect } from './inspector.ts';
import { diagnostics, problems } from './issues.ts';
import { composer, graph, index, openUpTo, page, pane, state } from './page.ts';
import { mark, select } from './selection.ts';
import { list } from './sidebar.ts';
import { structure } from './structure.ts';
import { styles } from './styles.ts';
import type { View } from './views.ts';

interface Tab {
  id: string;
  text: string;
  draw: () => void;
  /** Shows the current route or component, so it needs one. */
  screen?: boolean;
}

function shot(name: string, png: string): void {
  const img = el('img', 'shot');
  img.src = `data:image/png;base64,${png}`;
  img.alt = `Captura ${name}`;
  pane.canvas.append(img);
}

function tabs(): Tab[] {
  return [
    { id: 'structure', text: 'Estrutura', draw: structure, screen: true },
    { id: 'blocks', text: 'Blocos', draw: blocks, screen: true },
    { id: 'tokens', text: 'Estilos', draw: styles },
    { id: 'assets', text: 'Recursos', draw: assets },
    { id: 'issues', text: `Diagnósticos${problems.length ? ` (${problems.length})` : ''}`, draw: diagnostics },
    ...Object.entries(page.Shots).map(([name, { PNG }]) => ({ id: `shot:${name}`, text: name, draw: () => shot(name, PNG) })),
  ];
}

export function draw(): void {
  const all = tabs();
  pane.canvas.replaceChildren();
  pane.tabs.replaceChildren(
    ...all.map(({ id, text }) => {
      const b = button(text, () => openTab(id), id === state.tab ? 'active' : '');
      b.dataset.tab = id;
      return b;
    }),
  );
  const tab = all.find(({ id }) => id === state.tab);
  if (state.key || !tab?.screen) tab?.draw();
  else pane.canvas.append(el('p', 'empty', 'Nenhum componente JSX encontrado neste projeto.'));
  mark();
}

export function openTab(id: string): void {
  state.tab = id;
  draw();
}

/** Opens a route or component. Returns false when it does not exist. */
export function show(key: string): boolean {
  if (!graph.Routes[key] && !graph.Components[key]) return false;
  state.key = key;
  state.selected = '';
  if (state.tab !== 'blocks') state.tab = 'structure';
  openUpTo();
  draw();
  pane.canvas.scrollTop = 0;
  list();
  const first = composer.roots(key)[0];
  if (first) select(first);
  return true;
}

export function go(key: string): void {
  const hash = `#${encodeURIComponent(key)}`;
  if (show(key) && location.hash !== hash) location.hash = hash;
}

export function keyFromHash(): string {
  try {
    return decodeURIComponent(location.hash.slice(1));
  } catch {
    return '';
  }
}

const MAX_SEARCH = 20000;

/** Opens the component that owns a node and the branches leading to it. */
export function goNode(id: string): void {
  const owner = index.owner.get(id);
  if (!owner) return;
  composer.hidden.clear();
  state.tab = 'structure';
  go(owner);
  const queue: View[][] = composer.roots(owner).map((v) => [v]);
  for (let i = 0; i < queue.length && i < MAX_SEARCH; i++) {
    const trail = queue[i];
    const v = trail[trail.length - 1];
    if (v.n.ID === id) {
      for (const p of trail.slice(0, -1)) state.open.add(p.path);
      draw();
      select(v);
      mark()?.scrollIntoView({ block: 'center' });
      return;
    }
    for (const k of composer.kids(v)) queue.push([...trail, k]);
  }
  // Out of the visible tree, such as a comment: the inspector still describes it.
  visit(graph.Components[owner], (n) => {
    if (n.ID === id) inspect(n);
  });
}
