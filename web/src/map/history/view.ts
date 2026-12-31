import { byId, escapeHtml, plural } from '../../shared/dom.ts';
import { inspectFile, showInterface } from '../file.ts';
import { activeFilter, clearFilters, isFiltering, matches, query } from '../filters.ts';
import { project } from '../project.ts';
import { state } from '../state.ts';
import type { FileStructure, SourceFile, Stamp } from '../types.ts';
import { areaOf, areasHtml, hasArea } from './areas.ts';
import { changesHtml, signed } from './changes.ts';
import { compareVersions, count, filterDiff, type Diff } from './diff.ts';
import { interfaceHtml } from './interface.ts';
import { base, commits, current, head, scans, shortDate, versionLabel, versions } from './versions.ts';

/** Versions being compared, and the area that filters the list. */
const chosen = { a: base, b: current, area: '' };
let compared: { a: number; b: number; diff: Diff } | undefined;

function compare(): Diff {
  const { a, b } = chosen;
  if (compared?.a !== a || compared.b !== b) {
    compared = { a, b, diff: compareVersions(versions[a].files, versions[b].files) };
    chosen.area = '';
  }
  return compared.diff;
}

/** Applies the filter and the search to a file of a saved version. */
function matchesSaved(path: string, file: FileStructure, version: number): boolean {
  const live = project.files[path];
  if (version === current && live) return matches(live);
  if (!isFiltering()) return true;
  const { role, route = '', exports = [], importsInternal = [], signals = [] } = file;
  // The saved form has no unresolved imports or build links.
  const known: SourceFile = {
    path,
    role,
    exports,
    importsInternal,
    signals,
    lines: file.lines,
    bytes: 0,
    importsExternal: [],
    importsUnresolved: [],
    importedBy: [],
    buildEdges: [],
    orphan: false,
  };
  if (!activeFilter().match(known)) return false;
  return [path, role, route, ...exports, ...importsInternal, ...signals].join(' ').toLowerCase().includes(query());
}

/** The interface follows the search and the area. The other filters are about files. */
function keepElement(key: string): boolean {
  if (state.filter !== 'all' || !key.toLowerCase().includes(query())) return false;
  const file = /^(?!\/).+?\.\w+(?=[# ])/.exec(key)?.[0];
  return !chosen.area || (file !== undefined && areaOf(file) === chosen.area);
}

function banner(content: string, cls = ''): string {
  return `<div class="hist-banner${cls}">${content}</div>`;
}

function journalHtml(entries: Stamp[]): string {
  const rows = entries.toReversed().map((entry) => {
    const { id, imported, commit, returnTo, contentHash, timestamp } = entry;
    const note = entry.note || entry.subject;
    return (
      `<div class="hist-record"><strong>#${id} ${imported ? 'Git' : 'Scan'}</strong> · ${escapeHtml(new Date(timestamp).toLocaleString())}` +
      (commit ? ` · Git ${escapeHtml(commit.slice(0, 10))}` : '') +
      (returnTo ? ` · <span class="hist-return">↩ Return to the content of #${returnTo}</span>` : '') +
      `<div class="hist-item-meta">${contentHash ? `SHA-256: ${escapeHtml(contentHash)}` : 'Recorded before content hashes'}` +
      `${note ? ` · ${escapeHtml(note)}` : ''}</div></div>`
    );
  });
  const returns = entries.filter((entry) => entry.returnTo).length;
  return `<details class="hist-journal"><summary>Scan log (${entries.length}) · Returns: ${returns}</summary><div class="hist-journal-list">${rows.join('')}</div></details>`;
}

function options(selected: number): string {
  return versions
    .map((s, i) => {
      const note = s.subject || s.note;
      const text = `${versionLabel(i)} · ${shortDate(s.timestamp)}${note ? ` · ${note}` : ''}`;
      return `<option value="${i}"${i === selected ? ' selected' : ''}>${escapeHtml(text)}</option>`;
    })
    .join('');
}

const STATUS: Record<string, string> = {
  created: 'new snapshot recorded now',
  reanalyzed: 'map analyzed again · same content',
  noted: 'note updated in the last snapshot',
};

function toolbarHtml(status: string): string {
  const single = versions.length < 2 ? ' disabled' : '';
  return (
    '<div class="hist-toolbar">' +
    `<div class="hist-pair"><span>Base (A):</span><select class="mm-select" id="hist-select-a">${options(chosen.a)}</select></div>` +
    `<div class="hist-pair"><span>Target (B):</span><select class="mm-select" id="hist-select-b">${options(chosen.b)}</select></div>` +
    `<button type="button" id="hist-prev-curr"${single}>Previous × Current</button>` +
    (head >= 0
      ? '<button type="button" id="hist-head" title="Compare the last commit with the local files at the time of the scan">HEAD × Current</button>'
      : '') +
    `<button type="button" id="hist-first-curr"${single}>${commits.length ? 'First imported commit' : 'Oldest scan'} × Current</button>` +
    (commits.length >= 2 ? '<button type="button" id="hist-git">Last 2 commits</button>' : '') +
    `<span class="muted">Scans: ${scans.length} · Git commits: ${commits.length} · ${STATUS[status] ?? 'no changes in this run'}</span></div>`
  );
}

function timelineHtml(): string {
  const meta = (text: string) => `<div class="hist-item-meta">${text}</div>`;
  const items = versions.map((s, i) => {
    const isA = i === chosen.a;
    const isB = i === chosen.b;
    const detail = i < commits.length ? s.subject : s.commit && `Git base: ${s.commit.slice(0, 10)}`;
    return (
      `<div class="hist-item${isA ? ' is-a' : ''}${isB ? ' is-b' : ''}">` +
      `<div class="hist-item-top"><span>${escapeHtml(versionLabel(i))}</span><span>${plural(s.totals.files, 'file', 'files')}</span></div>` +
      meta(`${escapeHtml(shortDate(s.timestamp))} · ${s.totals.lines.toLocaleString()} ln`) +
      meta(`Structure: ${escapeHtml(s.hash.slice(0, 8))}`) +
      (s.contentHash
        ? `<div class="hist-item-meta" title="${escapeHtml(s.contentHash)}">Content: ${escapeHtml(s.contentHash.slice(0, 12))}</div>`
        : '') +
      (s.returnTo ? `<div class="hist-return">↩ Return to the content of #${s.returnTo}</div>` : '') +
      (detail ? meta(escapeHtml(detail)) : '') +
      (s.note ? meta(`📝 ${escapeHtml(s.note)}`) : '') +
      '<div class="hist-item-btns">' +
      `<button type="button" data-set-a="${i}">${isA ? '✓ Base (A)' : 'Set A'}</button>` +
      `<button type="button" data-set-b="${i}">${isB ? '✓ Target (B)' : 'Set B'}</button></div></div>`
    );
  });
  return `<div class="hist-timeline" aria-label="Available versions, newest to oldest">${items.reverse().join('')}</div>`;
}

function summaryHtml(diff: Diff): string {
  const a = versions[chosen.a].totals;
  const b = versions[chosen.b].totals;
  const card = (label: string, value: string, note: string) =>
    `<div class="hist-kpi"><div class="hist-kpi-label">${label}</div><div class="hist-kpi-val">${value}</div><div class="hist-kpi-sub">${note}</div></div>`;
  return (
    '<div class="hist-kpis">' +
    card('Files (A → B)', `${a.files} → ${b.files}`, `delta ${signed(b.files - a.files, ' files')}`) +
    card('Lines (A → B)', b.lines.toLocaleString(), `delta ${signed(b.lines - a.lines, ' ln')}`) +
    card('Created / Removed', `+${diff.added.length} / −${diff.removed.length}`, 'in the filtered diff') +
    card('Role / Modified', `${diff.roleChanged.length} ⇄ · ${diff.modified.length} ~`, 'between A and B, filtered') +
    '</div>'
  );
}

/** Explains what the comparison can and cannot tell, around the list of changes. */
function notes(shown: number, total: number): { before: string; after: string } {
  const a = versions[chosen.a];
  const b = versions[chosen.b];
  const same = chosen.a === chosen.b;
  const hasContent = Boolean(a.contentHash && b.contentHash);
  let before = '';
  let after = '';
  if (shown < total) {
    before += banner(`Showing ${shown} of ${total} changes between A and B. <button data-clear-history>Show all</button>`);
  } else if (!same && !total) {
    after += banner(hasContent ? 'Same content and structure in A and B.' : 'No structural changes between A and B.');
  }
  if (b.returnTo) {
    before += banner(`↩ ${escapeHtml(versionLabel(chosen.b))} returned to the content of record #${b.returnTo}.`, ' hist-return');
  }
  if (!same && !hasContent) {
    before += banner('Old version without a content hash. This comparison only covers the structure.');
  }
  if (versions.length === 1) {
    before += banner('<strong>First map recorded.</strong> Scan again after changing files to compare versions.');
  } else if (same) {
    before += banner('A and B point to the same state. Choose two different points on the timeline.');
  }
  if (!total && project.meta.commit && head < 0 && chosen.b === current) {
    after += banner(
      'To list the local changes since the last commit, run <code>souei scan --commits 1 .</code> and open the map again.',
    );
  }
  return { before, after };
}

function inspectSaved(path: string, file: FileStructure, version: number): void {
  const { directive, exports = [], importsInternal = [] } = file;
  byId('info').innerHTML =
    `<div class="detail-title">${escapeHtml(path)}</div><div class="pill-list">` +
    `<span class="badge b-gated">${escapeHtml(versionLabel(version))}</span>` +
    `<span class="badge b-server">${escapeHtml(file.role)}</span>` +
    (directive ? `<span class="badge b-client">${escapeHtml(directive)}</span>` : '') +
    `<span class="badge b-server">${plural(file.lines, 'line', 'lines')} in the snapshot</span></div>` +
    '<div class="section"><h3>Exports in the snapshot</h3>' +
    (exports.length
      ? `<div class="pill-list">${exports.map((x) => `<span class="badge b-accent">${escapeHtml(x)}</span>`).join('')}</div>`
      : '<p class="empty">No exports recorded</p>') +
    `</div><div class="section"><h3>Internal imports in the snapshot</h3>${importsInternal.map((p) => `<p>${escapeHtml(p)}</p>`).join('')}</div>`;
}

function choose(a: number, b: number): void {
  chosen.a = a;
  chosen.b = b;
  renderHistory();
}

function bind(pane: HTMLElement): void {
  const onClick = (selector: string, action: (data: DOMStringMap) => void) => {
    for (const x of pane.querySelectorAll<HTMLElement>(selector)) x.onclick = () => action(x.dataset);
  };
  const onChange = (id: string, action: (version: number) => void) => {
    const select = byId<HTMLSelectElement>(id);
    select.onchange = () => action(Number(select.value));
  };
  onChange('hist-select-a', (i) => choose(i, chosen.b));
  onChange('hist-select-b', (i) => choose(chosen.a, i));
  onClick('[data-set-a]', ({ setA }) => choose(Number(setA), chosen.b));
  onClick('[data-set-b]', ({ setB }) => choose(chosen.a, Number(setB)));
  onClick('#hist-prev-curr', () => choose(base, current));
  onClick('#hist-first-curr', () => choose(0, current));
  onClick('#hist-head', () => choose(head, current));
  onClick('#hist-git', () => choose(commits.length - 2, commits.length - 1));
  onClick('[data-area]', ({ area = '' }) => {
    chosen.area = chosen.area === area ? '' : area;
    renderHistory();
    pane.querySelector<HTMLElement>('.changes-list [aria-pressed=true]')?.focus({ preventScroll: true });
  });
  onClick('[data-clear-history]', () => {
    chosen.area = '';
    clearFilters();
    renderHistory();
  });
  onClick('[data-hist-path]', ({ histPath = '' }) => {
    const live = project.files[histPath];
    if (live && chosen.b === current) {
      state.selected = histPath;
      inspectFile(live);
    } else {
      inspectSaved(histPath, versions[chosen.b].files[histPath], chosen.b);
    }
  });
  onClick('[data-interface]', ({ interface: key = '' }) => showInterface(key));
  onClick('[data-hist-removed]', ({ histRemoved = '' }) => {
    inspectSaved(histRemoved, versions[chosen.a].files[histRemoved], chosen.a);
  });
}

export function renderHistory(): void {
  const pane = byId('history-pane');
  const { history } = project;
  if (!history || !versions.length) {
    pane.innerHTML = banner(
      history ? 'No snapshots recorded yet.' : 'History disabled in this run (<code>--no-history</code>).',
    );
    return;
  }

  const all = compare();
  const visible = filterDiff(all, ({ path, file }, side) => matchesSaved(path, file, side === 'after' ? chosen.b : chosen.a));
  if (!hasArea(visible, chosen.area)) chosen.area = '';
  const diff = chosen.area ? filterDiff(visible, ({ path }) => areaOf(path) === chosen.area) : visible;
  const { before, after } = notes(count(diff), count(all));

  const timelineScroll = pane.querySelector('.hist-timeline')?.scrollLeft ?? 0;
  const areasScroll = pane.querySelector('.changes-list')?.scrollTop ?? 0;
  pane.innerHTML =
    toolbarHtml(history.status) +
    journalHtml(history.journal ?? []) +
    timelineHtml() +
    summaryHtml(diff) +
    areasHtml(visible, chosen.area) +
    `<div class="hist-diff">${before}${changesHtml(diff)}${interfaceHtml(versions[chosen.a], versions[chosen.b], chosen.b === current, keepElement)}${after}</div>`;
  pane.querySelector('.hist-timeline')?.scrollTo({ left: timelineScroll });
  pane.querySelector('.changes-list')?.scrollTo({ top: areasScroll });
  bind(pane);
}
