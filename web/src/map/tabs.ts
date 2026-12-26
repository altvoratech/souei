import { list } from '../interface/sidebar.ts';
import { inspectAgain } from '../interface/inspector.ts';
import { openFirst } from '../interface/app.ts';
import { keyFromHash, show } from '../interface/navigation.ts';
import { available, graph, state as interfaceState } from '../interface/page.ts';
import { byId } from '../shared/dom.ts';
import { renderHistory } from './history/view.ts';
import { renderMindMap, syncToolbar } from './mindmap/index.ts';
import { renderPackages } from './packages.ts';
import { state, type TabId } from './state.ts';
import { renderTrace } from './trace.ts';
import { renderTree } from './tree.ts';

const TABS: Record<TabId, (fit: boolean) => void> = {
  packages: renderPackages,
  tree: renderTree,
  mindmap: renderMindMap,
  interface: renderInterface,
  trace: renderTrace,
  history: renderHistory,
  guide: () => {},
};
const PLACEHOLDER = {
  interface: 'Search components, tags, text, classes or files…',
  other: byId<HTMLInputElement>('search').placeholder,
};

/** The interface keeps its own view, so only the list follows the search. */
function renderInterface(): void {
  const key = keyFromHash();
  if (isInterfaceKey(key) && key !== interfaceState.key) show(key);
  else if (interfaceState.key) list();
  else openFirst();
}

function isInterfaceKey(key: string): boolean {
  return Object.hasOwn(graph.Routes, key) || Object.hasOwn(graph.Components, key);
}

const tabIds = Object.keys(TABS) as TabId[];

/** Draws the current tab again. With fit, the mind map returns to a view of everything. */
export function renderTab(fit: boolean): void {
  TABS[state.tab](fit);
}

export function openTab(tab: TabId, fit: boolean): void {
  state.tab = tab;
  for (const id of tabIds) {
    const active = id === tab;
    if (id !== 'tree' && id !== 'history') document.body.classList.toggle(`tab-${id}`, active);
    byId(`${id}-pane`).classList.toggle('hidden', !active);
    const button = byId(`tab-btn-${id}`);
    button.classList.toggle('active', active);
    button.setAttribute('aria-selected', String(active));
  }
  byId('tree-controls').classList.toggle('hidden', tab !== 'tree');
  byId<HTMLInputElement>('search').placeholder = tab === 'interface' ? PLACEHOLDER.interface : PLACEHOLDER.other;
  // The hash of the interface is the route or component on screen.
  if (tab !== 'interface' && location.hash !== `#${tab}`) {
    try {
      history.replaceState(null, '', `#${tab}`);
    } catch {
      // Some browsers refuse it on file://.
    }
  }
  syncHeaderHeight();
  syncToolbar();
  renderTab(fit);
  if (tab === 'interface') inspectAgain();
}

export function syncHeaderHeight(): void {
  document.documentElement.style.setProperty('--header-h', `${byId('app-header').offsetHeight}px`);
}

export function setupTabs(): void {
  for (const id of tabIds) byId(`tab-btn-${id}`).onclick = () => openTab(id, id === 'mindmap');
}

export function tabFromHash(): TabId | undefined {
  const tab = tabIds.find((id) => location.hash === `#${id}`) ?? (isInterfaceKey(keyFromHash()) ? 'interface' : undefined);
  return tab === 'interface' && !available ? undefined : tab;
}
