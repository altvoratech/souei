export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

export const mind = {
  mode: 'directories' as 'directories' | 'connections',
  /** Open folders, apart from the ones open in the tree. */
  open: new Set(['.']),
  /** File in the center of the connections. */
  focus: '',
  /** Files that were in the center before, for the back button. */
  back: [] as string[],
  view: { x: 0, y: 0, k: 1 },
  /** What is drawn, used to fit everything on screen. */
  placed: [] as Rect[],
  /** True while dragging, so that releasing the button does not count as a click. */
  dragging: false,
};
