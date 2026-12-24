import { byId, escapeHtml } from '../../shared/dom.ts';
import { project } from '../project.ts';
import { state } from '../state.ts';
import type { SourceFile } from '../types.ts';
import { mind } from './state.ts';

const MAX_OPTIONS = 45;
const MAX_BACK = 30;

function degree(f: SourceFile, usersWeight = 1): number {
  return f.importedBy.length * usersWeight + f.importsInternal.length;
}

/** The selected file, or the one with most links. */
export function defaultFocus(): string {
  if (project.files[state.selected]) return state.selected;
  const [first] = Object.values(project.files).sort((a, b) => degree(b) - degree(a));
  return first?.path ?? '';
}

/** Lists the most used files, plus the one in the center. */
export function fillFocusOptions(): void {
  const select = byId<HTMLSelectElement>('mm-hub-select');
  const files = Object.values(project.files)
    .filter((f) => degree(f) > 0)
    .sort((a, b) => degree(b, 2) - degree(a, 2))
    .slice(0, MAX_OPTIONS);
  const current = project.files[mind.focus];
  if (current && !files.includes(current)) files.unshift(current);
  select.innerHTML = files
    .map((f) => `<option value="${escapeHtml(f.path)}">${escapeHtml(f.path)} (${f.importedBy.length}↑ / ${f.importsInternal.length}↓)</option>`)
    .join('');
  if (mind.focus) select.value = mind.focus;
}

/** Puts a file in the center, with or without a way back to the previous one. */
export function focusConnections(path: string, remember = true): void {
  if (!project.files[path]) return;
  if (remember && mind.focus && mind.focus !== path) {
    mind.back.push(mind.focus);
    if (mind.back.length > MAX_BACK) mind.back.shift();
  }
  mind.focus = path;
  state.selected = path;
  fillFocusOptions();
  syncBackButton();
}

export function syncBackButton(): void {
  byId<HTMLButtonElement>('mm-conn-back').disabled = !mind.back.length;
}
