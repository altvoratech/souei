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
  trace: renderTrace,
  history: renderHistory,
  guide: () => {},
};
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
  if (location.hash !== `#${tab}`) {
    try {
      history.replaceState(null, '', `#${tab}`);
    } catch {
      // Some browsers refuse it on file://.
    }
  }
  syncHeaderHeight();
  syncToolbar();
  renderTab(fit);
}

export function syncHeaderHeight(): void {
  document.documentElement.style.setProperty('--header-h', `${byId('app-header').offsetHeight}px`);
}

export function setupTabs(): void {
  for (const id of tabIds) byId(`tab-btn-${id}`).onclick = () => openTab(id, id === 'mindmap');
}

export function tabFromHash(): TabId | undefined {
  return tabIds.find((id) => location.hash === `#${id}`);
}
