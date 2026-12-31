import { byId, escapeHtml } from '../shared/dom.ts';
import { project, root, searchText, type Folder, type TreeNode } from './project.ts';
import { roleIds, roleName } from './roles.ts';
import { state } from './state.ts';
import { renderTab } from './tabs.ts';
import type { SourceFile } from './types.ts';

interface Filter {
  id: string;
  label: string;
  match: (file: SourceFile) => boolean;
}

const FILTERS: Filter[] = [
  { id: 'all', label: 'All', match: () => true },
  ...roleIds
    .filter((id) => root.stats.roles[id])
    .map((id) => ({ id, label: roleName(id), match: (f: SourceFile) => f.role === id })),
  { id: 'orphans', label: 'No internal dependents', match: (f) => f.orphan },
  { id: 'unknown', label: 'Unresolved', match: (f) => f.importsUnresolved.length > 0 },
  { id: 'build', label: 'Read / build', match: (f) => f.buildEdges.some((e) => e.kind !== 'component') },
  { id: 'partial', label: 'Partial parse', match: (f) => f.signals.includes('partial parse') },
];

export function query(): string {
  return state.search.trim().toLowerCase();
}

/** Tells whether a search or filter hides part of the project. */
export function isFiltering(): boolean {
  return query() !== '' || state.filter !== 'all';
}

export function activeFilter(): Filter {
  return FILTERS.find((f) => f.id === state.filter) ?? FILTERS[0];
}

/** Tells whether a file passes the active filter and search. */
export function matches(file: SourceFile): boolean {
  const q = query();
  return activeFilter().match(file) && (!q || searchText(file).includes(q));
}

function prune(node: TreeNode): TreeNode | null {
  if (node.type === 'file') return matches(node.file) ? node : null;
  const children = node.children.map(prune).filter((n) => n !== null);
  return children.length ? { ...node, children } : null;
}

/** The project without what the filter and the search hide, or null when nothing is left. */
export function visibleTree(): Folder | null {
  return prune(root) as Folder | null;
}

export function renderChips(): void {
  const wrap = byId('filter-chips');
  const files = Object.values(project.files);
  wrap.innerHTML = FILTERS.map(({ id, label, match }) => {
    const count = files.filter(match).length;
    const active = state.filter === id ? 'active' : '';
    return `<button type="button" class="chip ${active}" data-filter="${id}">${escapeHtml(label)} (${count})</button>`;
  }).join('');
  for (const chip of wrap.querySelectorAll('button')) {
    chip.onclick = () => {
      state.filter = chip.dataset.filter ?? 'all';
      renderChips();
      renderTab(true);
    };
  }
}

export function clearFilters(): void {
  state.filter = 'all';
  state.search = byId<HTMLInputElement>('search').value = '';
  renderChips();
}
