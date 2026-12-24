import { button, el } from '../shared/dom.ts';
import { badges, clip, label } from './labels.ts';
import { draw } from './navigation.ts';
import { composer, openUpTo, pane, state } from './page.ts';
import { mark, select } from './selection.ts';
import type { UINode } from './types.ts';
import type { View } from './views.ts';

const MAX_ROWS = 3000;

function hint(n: UINode): string {
  if (n.Kind !== 'element' && n.Kind !== 'instance') return '';
  return n.Props.className || n.Props.href || n.Props.src || '';
}

function focusRow(from: HTMLElement, step: number): void {
  const rows = [...pane.canvas.querySelectorAll<HTMLElement>('.node-row')];
  rows[rows.indexOf(from) + step]?.focus();
}

function row(v: View): HTMLLIElement {
  const n = v.n;
  const [text, cls] = label(n);
  const list = composer.kids(v);
  const isOpen = state.open.has(v.path);
  const caret = el('span', 'caret', list.length ? (isOpen ? '▾' : '▸') : '');
  const line = el(
    'div',
    'node-row',
    caret,
    el('span', `name ${cls}`, clip(text, 160)),
    ...badges(n, v.stack, v.otherwise),
    el('span', 'classes', hint(n)),
    el('span', 'line', `L${n.At[0]}`),
  );
  line.dataset.path = v.path;
  line.dataset.id = n.ID;
  line.tabIndex = 0;
  line.setAttribute('role', 'treeitem');
  if (list.length) line.setAttribute('aria-expanded', String(isOpen));

  const item = el('li', '', line);
  const toggle = (open: boolean) => {
    if (!list.length || open === state.open.has(v.path)) return;
    if (open) state.open.add(v.path);
    else state.open.delete(v.path);
    const next = row(v);
    item.replaceWith(next);
    mark();
    next.querySelector<HTMLElement>('.node-row')?.focus({ preventScroll: true });
  };
  const activate = () => {
    select(v);
    toggle(true);
  };
  caret.onclick = (e) => {
    e.stopPropagation();
    toggle(!state.open.has(v.path));
  };
  line.onclick = activate;
  line.onkeydown = (e) => {
    if (e.key === 'Enter' || e.key === ' ') activate();
    else if (e.key === 'ArrowRight') toggle(true);
    else if (e.key === 'ArrowLeft') toggle(false);
    else if (e.key === 'ArrowDown') focusRow(line, 1);
    else if (e.key === 'ArrowUp') focusRow(line, -1);
    else return;
    e.preventDefault();
  };
  if (list.length && isOpen) {
    const group = el('ul', 'tree', ...list.map(row));
    group.setAttribute('role', 'group');
    item.append(group);
  }
  return item;
}

/** Buttons that hide texts, conditions or expressions. */
export function kindChips(): HTMLElement {
  const { hidden } = composer;
  const kinds = [
    ['text', 'Textos'],
    ['condition', 'Condições'],
    ['expression', 'Expressões'],
  ] as const;
  const chips = kinds.map(([kind, text]) => {
    const shown = !hidden.has(kind);
    const chip = button(
      text,
      () => {
        if (shown) hidden.add(kind);
        else hidden.delete(kind);
        state.selected = '';
        openUpTo();
        draw();
      },
      shown ? 'active' : '',
    );
    chip.setAttribute('aria-pressed', String(shown));
    return chip;
  });
  return el('div', 'chips', ...chips);
}

export function structure(): void {
  const expand = button('Expandir tudo', () => {
    const complete = openUpTo(MAX_ROWS);
    draw();
    const note = pane.canvas.querySelector('.tools .muted');
    if (!complete && note) note.textContent = `Limite de ${MAX_ROWS} linhas. Abra o restante na árvore.`;
  });
  const collapse = button('Recolher tudo', () => {
    state.open.clear();
    draw();
  });
  const tree = el('ul', 'tree root', ...composer.roots(state.key).map(row));
  tree.setAttribute('role', 'tree');
  pane.canvas.append(
    el('h2', '', state.key),
    el('div', 'tools', expand, collapse, kindChips(), el('span', 'muted')),
    tree,
  );
}
