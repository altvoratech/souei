import { byId, payload } from '../shared/dom.ts';
import { hydrate, indexGraph } from './graph.ts';
import type { Page, SavedNode } from './types.ts';
import { Composer, type View } from './views.ts';

const EMPTY: Page<SavedNode> = {
  Graph: { Components: {}, Routes: {}, CSS: null, Assets: {} },
  Issues: null,
  Images: {},
  Code: {},
  Shots: {},
  Other: null,
  Diff: null,
  Mode: '',
};

/** On its own, the page has only this data. In the main one, it comes inside the map. */
const saved = document.getElementById('payload')
  ? payload<Page<SavedNode>>('payload')
  : payload<{ interface?: Page<SavedNode> }>('souei-data').interface;

/** Tells whether the project has an interface. */
export const available = saved !== undefined;
export const page = hydrate(saved ?? EMPTY);
export const graph = page.Graph;
export const index = indexGraph(graph);
export const composer = new Composer(graph);

export const pane = {
  tree: byId('tree'),
  canvas: byId('canvas'),
  info: byId('info'),
  tabs: byId('tabs'),
  search: byId<HTMLInputElement>('search'),
};

export type Scope = 'all' | 'routed' | 'unrouted' | 'tests';

export const state = {
  /** Route or component on screen. */
  key: '',
  tab: 'structure',
  scope: 'all' as Scope,
  /** Paths of the open branches. */
  open: new Set<string>(),
  /** Path of the selected view. */
  selected: '',
};

const FIRST_ROWS = 160;

/** Opens level by level, so a large screen starts readable. Returns false when the limit cut it. */
export function openUpTo(limit = FIRST_ROWS): boolean {
  state.open.clear();
  const queue: View[] = composer.roots(state.key);
  let count = queue.length;
  for (const v of queue) {
    const list = composer.kids(v);
    if (!list.length) continue;
    if (count + list.length > limit) return false;
    state.open.add(v.path);
    count += list.length;
    queue.push(...list);
  }
  return true;
}
