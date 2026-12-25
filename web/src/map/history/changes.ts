import { escapeHtml } from '../../shared/dom.ts';
import { contentChange, type ChangedFile, type Diff, type FileEntry } from './diff.ts';

export function signed(n: number, unit: string): string {
  return `${n > 0 ? '+' : ''}${n}${unit}`;
}

function badge(cls: string, text: string): string {
  return `<span class="badge ${cls}">${escapeHtml(text)}</span>`;
}

function changeBadges(entry: ChangedFile): string {
  const { lines, exports, imports, signals } = entry;
  const content = contentChange(entry);
  return [
    ...(content === 'eol' ? [badge('b-service', 'content: only LF/CRLF')] : []),
    ...(content === 'content' ? [badge('diff-mod', 'content changed')] : []),
    ...(lines ? [badge(lines > 0 ? 'diff-add' : 'diff-del', signed(lines, ' ln'))] : []),
    ...exports.added.map((x) => badge('diff-add', `+exp ${x}`)),
    ...exports.removed.map((x) => badge('diff-del', `-exp ${x}`)),
    ...imports.added.map((x) => badge('diff-add', `+imp ${x}`)),
    ...imports.removed.map((x) => badge('diff-del', `-imp ${x}`)),
    ...signals.added.map((x) => badge('b-signal', `+${x}`)),
    ...signals.removed.map((x) => badge('diff-del', `-${x}`)),
  ].join('');
}

function roleBadges({ before, file }: ChangedFile): string {
  const change = (a = '', b = '', none = '') => `${a || none} → ${b || none}`;
  const out: string[] = [];
  if (before.role !== file.role) out.push(badge('diff-role', change(before.role, file.role)));
  if ((before.directive ?? '') !== (file.directive ?? '')) {
    out.push(badge('b-client', `directive: ${change(before.directive, file.directive, 'server')}`));
  }
  if ((before.route ?? '') !== (file.route ?? '')) {
    out.push(badge('b-route', `route: ${change(before.route, file.route, '-')}`));
  }
  return out.join('');
}

function group<T extends FileEntry>(title: string, entries: T[], row: (entry: T) => string): string {
  if (!entries.length) return '';
  return `<div class="diff-group"><h3>${title} (${entries.length})</h3>${entries.map(row).join('')}</div>`;
}

function row(path: string, mark: string, info = '', details = '', attribute = 'data-hist-path'): string {
  const name = escapeHtml(path);
  return (
    `<div class="diff-row" ${attribute}="${name}"><div class="diff-row-head">${mark}<span>${name}</span>${info}</div>` +
    `${details && `<div class="diff-row-details">${details}</div>`}</div>`
  );
}

function fileInfo(role: string, lines: string | number): string {
  return `${badge('b-server', role)}<span class="muted">${lines} ln</span>`;
}

export function changesHtml(diff: Diff): string {
  return (
    group('+ Added files', diff.added, ({ path, file }) =>
      row(path, badge('diff-add', '+ new'), fileInfo(file.role, file.lines)),
    ) +
    group('− Removed files', diff.removed, ({ path, file }) =>
      row(path, badge('diff-del', '− removed'), fileInfo(file.role, file.lines), '', 'data-hist-removed'),
    ) +
    group('⇄ Role / boundary / route changes', diff.roleChanged, (entry) =>
      row(entry.path, badge('diff-role', '⇄ role'), '', roleBadges(entry) + changeBadges(entry)),
    ) +
    group('~ Changed files', diff.modified, (entry) =>
      row(
        entry.path,
        badge('diff-mod', '~ changed'),
        fileInfo(entry.file.role, `${entry.before.lines} → ${entry.file.lines}`),
        changeBadges(entry),
      ),
    )
  );
}
