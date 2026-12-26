export type TabId = 'packages' | 'tree' | 'mindmap' | 'interface' | 'trace' | 'history' | 'guide';

/** What the tabs share. */
export const state = {
  tab: 'tree' as TabId,
  filter: 'all',
  search: '',
  /** Path of the selected file or folder. */
  selected: '',
  /** Open folders in the tree. The usual roots of a monorepo start open. */
  open: new Set(['.', 'packages', 'services']),
};
