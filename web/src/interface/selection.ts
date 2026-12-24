import { inspect } from './inspector.ts';
import { pane, state } from './page.ts';
import type { View } from './views.ts';

/** Highlights the selected view and returns its element. */
export function mark(): Element | null {
  for (const x of pane.canvas.querySelectorAll('.chosen')) x.classList.remove('chosen');
  const chosen = pane.canvas.querySelector(`[data-path="${state.selected}"]`);
  chosen?.classList.add('chosen');
  return chosen;
}

export function select(v: View): void {
  state.selected = v.path;
  mark();
  inspect(v.n);
}
