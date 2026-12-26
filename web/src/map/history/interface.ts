import { escapeHtml } from '../../shared/dom.ts';
import type { InterfaceElement, Snapshot } from '../types.ts';

type Elements = Record<string, InterfaceElement>;

export interface InterfaceChange {
  key: string;
  before?: InterfaceElement;
  after?: InterfaceElement;
}

function same(a: InterfaceElement, b: InterfaceElement): boolean {
  const list = (e: InterfaceElement) => JSON.stringify([e.kind, e.nodes ?? 0, e.hash ?? '', e.uses ?? [], Object.entries(e.tokens ?? {}).sort()]);
  return list(a) === list(b);
}

export function compareInterfaces(before: Elements, after: Elements): InterfaceChange[] {
  return [...new Set([...Object.keys(before), ...Object.keys(after)])]
    .sort()
    .map((key) => ({ key, before: before[key], after: after[key] }))
    .filter(({ before: a, after: b }) => !a || !b || !same(a, b));
}

function details({ before = { kind: '' }, after = { kind: '' } }: InterfaceChange): string {
  const out: string[] = [];
  const add = (cls: string, text: string) => out.push(`<span class="badge ${cls}">${escapeHtml(text)}</span>`);
  const nodes = (after.nodes ?? 0) - (before.nodes ?? 0);
  if (nodes) add(nodes > 0 ? 'diff-add' : 'diff-del', `${nodes > 0 ? '+' : ''}${nodes} nodes`);
  const name = (key: string) => key.slice(key.lastIndexOf('#') + 1);
  for (const key of after.uses ?? []) if (!before.uses?.includes(key)) add('diff-add', `+${name(key)}`);
  for (const key of before.uses ?? []) if (!after.uses?.includes(key)) add('diff-del', `-${name(key)}`);
  const [a, b] = [before.tokens ?? {}, after.tokens ?? {}];
  for (const key of new Set([...Object.keys(a), ...Object.keys(b)])) {
    if (a[key] === b[key]) continue;
    if (a[key] === undefined) add('diff-add', `+${key}: ${b[key]}`);
    else if (b[key] === undefined) add('diff-del', `-${key}`);
    else add('diff-mod', `${key}: ${a[key]} → ${b[key]}`);
  }
  if (!out.length) add('diff-mod', 'structure changed');
  return out.join('');
}

const KINDS = [
  ['route', 'Routes'],
  ['component', 'Components'],
  ['tokens', 'CSS tokens'],
] as const;

function row(change: InterfaceChange, current: boolean): string {
  const { key, before, after } = change;
  const [cls, mark] = !before ? ['diff-add', '+ new'] : !after ? ['diff-del', '− removed'] : ['diff-mod', '~ changed'];
  const opens = current && after && after.kind !== 'tokens';
  return (
    `<div class="diff-row"${opens ? ` data-interface="${escapeHtml(key)}"` : ''}><div class="diff-row-head">` +
    `<span class="badge ${cls}">${mark}</span><span>${escapeHtml(key)}</span></div>` +
    `${before && after ? `<div class="diff-row-details">${details(change)}</div>` : ''}</div>`
  );
}

/** Lists what changed in the interface. Rows of the current version open it. */
export function interfaceHtml(a: Snapshot, b: Snapshot, current: boolean, keep: (key: string) => boolean): string {
  if (!a.interface || !b.interface) {
    // Only versions saved up to 0.1.1 lack it. Both empty means a project without interface.
    if (!Object.keys(a.interface ?? b.interface ?? {}).length) return '';
    return '<div class="hist-banner">The interface is recorded since version 0.2.0. One of these versions does not have it.</div>';
  }
  const changes = compareInterfaces(a.interface, b.interface).filter(({ key }) => keep(key));
  return KINDS.map(([kind, title]) => {
    const rows = changes.filter((c) => (c.after ?? c.before)?.kind === kind);
    if (!rows.length) return '';
    return `<div class="diff-group"><h3>${title} (${rows.length})</h3>${rows.map((c) => row(c, current)).join('')}</div>`;
  }).join('');
}
