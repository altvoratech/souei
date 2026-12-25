import { el } from '../shared/dom.ts';
import { clip, label } from './labels.ts';
import { composer, page, pane, state } from './page.ts';
import { select } from './selection.ts';
import { kindChips } from './structure.ts';
import type { Attributes } from './types.ts';
import type { View } from './views.ts';

const MAX_BLOCKS = 1500;

function layout(style: Attributes): string {
  if (style.display === 'flex') {
    return `display:flex;flex-wrap:wrap;flex-direction:${style['flex-direction'] === 'column' ? 'column' : 'row'}`;
  }
  if (style.display === 'grid' && /^[1-6]$/.test(style.columns ?? '')) {
    return `display:grid;grid-template-columns:repeat(${style.columns},minmax(0,1fr))`;
  }
  return '';
}

/** Draws the screen as nested boxes. */
export function blocks(): void {
  let left = MAX_BLOCKS;
  function box(v: View): HTMLElement | null {
    if (--left < 0) return null;
    const n = v.n;
    const [text, cls] = label(n);
    const block = el('div', `box ${cls}`);
    block.dataset.path = v.path;
    block.dataset.id = n.ID;
    block.onclick = (e) => {
      e.stopPropagation();
      select(v);
    };
    if (n.Kind === 'text') {
      block.append(n.Expression);
      return block;
    }
    block.append(el('b', '', clip(text, 90)));
    const image = n.Props.src && page.Images[`${n.File} → ${n.Props.src}`];
    if (image) {
      const img = el('img');
      img.src = image;
      img.alt = n.Props.alt || '';
      block.append(img);
    }
    const body = el('div', '', ...composer.kids(v).map(box));
    const css = layout(n.Style);
    if (css) body.style.cssText = css;
    if (body.childNodes.length) block.append(body);
    return block;
  }
  const list = composer.roots(state.key).map(box);
  const cut = left < 0 ? ` Showing the first ${MAX_BLOCKS} blocks.` : '';
  pane.canvas.append(
    el('h2', '', state.key),
    el('div', 'tools', kindChips(), el('span', 'muted', `Sketch of the structure, without the real CSS.${cut}`)),
    ...list.filter((b) => b !== null),
  );
}
