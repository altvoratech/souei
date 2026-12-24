import { byId, escapeHtml } from '../../shared/dom.ts';
import { inspectFile } from '../file.ts';
import { activeFilter, clearFilters, isFiltering, matches, query } from '../filters.ts';
import { project } from '../project.ts';
import { state } from '../state.ts';
import type { FileStructure, SourceFile, Stamp } from '../types.ts';
import { areaOf, areasHtml, hasArea } from './areas.ts';
import { changesHtml, signed } from './changes.ts';
import { compareVersions, count, filterDiff, type Diff } from './diff.ts';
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

function banner(content: string, cls = ''): string {
  return `<div class="hist-banner${cls}">${content}</div>`;
}

function journalHtml(entries: Stamp[]): string {
  const rows = entries.toReversed().map((entry) => {
    const { id, imported, commit, returnTo, contentHash, timestamp } = entry;
    const note = entry.note || entry.subject;
    return (
      `<div class="hist-record"><strong>#${id} ${imported ? 'Git' : 'Scan'}</strong> · ${escapeHtml(new Date(timestamp).toLocaleString('pt-BR'))}` +
      (commit ? ` · Git ${escapeHtml(commit.slice(0, 10))}` : '') +
      (returnTo ? ` · <span class="hist-return">↩ Retorno ao conteúdo de #${returnTo}</span>` : '') +
      `<div class="hist-item-meta">${contentHash ? `SHA-256: ${escapeHtml(contentHash)}` : 'Registro anterior ao hash de conteúdo'}` +
      `${note ? ` · ${escapeHtml(note)}` : ''}</div></div>`
    );
  });
  const returns = entries.filter((entry) => entry.returnTo).length;
  return `<details class="hist-journal"><summary>Registro de passagens (${entries.length}) · Retornos: ${returns}</summary><div class="hist-journal-list">${rows.join('')}</div></details>`;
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
  created: 'novo snapshot gravado agora',
  reanalyzed: 'mapa reanalisado · mesmo conteúdo',
  noted: 'nota atualizada no último snapshot',
};

function toolbarHtml(status: string): string {
  const single = versions.length < 2 ? ' disabled' : '';
  return (
    '<div class="hist-toolbar">' +
    `<div class="hist-pair"><span>Base (A):</span><select class="mm-select" id="hist-select-a">${options(chosen.a)}</select></div>` +
    `<div class="hist-pair"><span>Alvo (B):</span><select class="mm-select" id="hist-select-b">${options(chosen.b)}</select></div>` +
    `<button type="button" id="hist-prev-curr"${single}>Anterior × Atual</button>` +
    (head >= 0
      ? '<button type="button" id="hist-head" title="Comparar o último commit com os arquivos locais no momento do scan">HEAD × Atual</button>'
      : '') +
    `<button type="button" id="hist-first-curr"${single}>${commits.length ? '1º commit importado' : '1º scan'} × Atual</button>` +
    (commits.length >= 2 ? '<button type="button" id="hist-git">Últimos 2 commits</button>' : '') +
    `<span class="muted">Scans: ${scans.length} · Commits Git: ${commits.length} · ${STATUS[status] ?? 'sem mudanças nesta execução'}</span></div>`
  );
}

function timelineHtml(): string {
  const meta = (text: string) => `<div class="hist-item-meta">${text}</div>`;
  const items = versions.map((s, i) => {
    const isA = i === chosen.a;
    const isB = i === chosen.b;
    const detail = i < commits.length ? s.subject : s.commit && `Base Git: ${s.commit.slice(0, 10)}`;
    return (
      `<div class="hist-item${isA ? ' is-a' : ''}${isB ? ' is-b' : ''}">` +
      `<div class="hist-item-top"><span>${escapeHtml(versionLabel(i))}</span><span>${s.totals.files} arq</span></div>` +
      meta(`${escapeHtml(shortDate(s.timestamp))} · ${s.totals.lines.toLocaleString('pt-BR')} ln`) +
      meta(`Estrutura: ${escapeHtml(s.hash.slice(0, 8))}`) +
      (s.contentHash
        ? `<div class="hist-item-meta" title="${escapeHtml(s.contentHash)}">Conteúdo: ${escapeHtml(s.contentHash.slice(0, 12))}</div>`
        : '') +
      (s.returnTo ? `<div class="hist-return">↩ Retorno ao conteúdo de #${s.returnTo}</div>` : '') +
      (detail ? meta(escapeHtml(detail)) : '') +
      (s.note ? meta(`📝 ${escapeHtml(s.note)}`) : '') +
      '<div class="hist-item-btns">' +
      `<button type="button" data-set-a="${i}">${isA ? '✓ Base (A)' : 'Definir A'}</button>` +
      `<button type="button" data-set-b="${i}">${isB ? '✓ Alvo (B)' : 'Definir B'}</button></div></div>`
    );
  });
  return `<div class="hist-timeline" aria-label="Versões disponíveis, da mais recente à mais antiga">${items.reverse().join('')}</div>`;
}

function summaryHtml(diff: Diff): string {
  const a = versions[chosen.a].totals;
  const b = versions[chosen.b].totals;
  const card = (label: string, value: string, note: string) =>
    `<div class="hist-kpi"><div class="hist-kpi-label">${label}</div><div class="hist-kpi-val">${value}</div><div class="hist-kpi-sub">${note}</div></div>`;
  return (
    '<div class="hist-kpis">' +
    card('Arquivos (A → B)', `${a.files} → ${b.files}`, `delta ${signed(b.files - a.files, ' arq')}`) +
    card('Linhas (A → B)', b.lines.toLocaleString('pt-BR'), `delta ${signed(b.lines - a.lines, ' ln')}`) +
    card('Criados / Removidos', `+${diff.added.length} / −${diff.removed.length}`, 'no diff filtrado') +
    card('Papel / Modificados', `${diff.roleChanged.length} ⇄ · ${diff.modified.length} ~`, 'entre A e B, com filtros') +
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
    before += banner(`Exibindo ${shown} de ${total} mudanças entre A e B. <button data-clear-history>Mostrar todas</button>`);
  } else if (!same && !total) {
    after += banner(hasContent ? 'Mesmo conteúdo e estrutura entre A e B.' : 'Nenhuma mudança estrutural entre A e B.');
  }
  if (b.returnTo) {
    before += banner(`↩ ${escapeHtml(versionLabel(chosen.b))} voltou ao conteúdo do registro #${b.returnTo}.`, ' hist-return');
  }
  if (!same && !hasContent) {
    before += banner('Versão antiga sem hash de conteúdo. Esta comparação considera apenas a estrutura.');
  }
  if (versions.length === 1) {
    before += banner('<strong>Primeiro mapa gravado.</strong> Faça outro scan após alterar arquivos para comparar as versões.');
  } else if (same) {
    before += banner('A e B apontam para o mesmo estado. Escolha dois pontos diferentes na linha do tempo.');
  }
  if (!total && project.meta.commit && head < 0 && chosen.b === current) {
    after += banner(
      'Para listar as mudanças locais desde o último commit, rode <code>souei scan --commits 1 .</code> e reabra o mapa.',
    );
  }
  return { before, after };
}

function inspectSaved(path: string, file: FileStructure, version: number): void {
  const { directive, exports = [], importsInternal = [] } = file;
  byId('inspector').innerHTML =
    `<div class="detail-title">${escapeHtml(path)}</div><div class="pill-list">` +
    `<span class="badge b-gated">${escapeHtml(versionLabel(version))}</span>` +
    `<span class="badge b-server">${escapeHtml(file.role)}</span>` +
    (directive ? `<span class="badge b-client">${escapeHtml(directive)}</span>` : '') +
    `<span class="badge b-server">${file.lines} linhas no snapshot</span></div>` +
    '<div class="section"><h3>Exports no snapshot</h3>' +
    (exports.length
      ? `<div class="pill-list">${exports.map((x) => `<span class="badge b-accent">${escapeHtml(x)}</span>`).join('')}</div>`
      : '<p class="empty">Nenhum export registrado</p>') +
    `</div><div class="section"><h3>Imports internos no snapshot</h3>${importsInternal.map((p) => `<p>${escapeHtml(p)}</p>`).join('')}</div>`;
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
  onClick('[data-hist-removed]', ({ histRemoved = '' }) => {
    inspectSaved(histRemoved, versions[chosen.a].files[histRemoved], chosen.a);
  });
}

export function renderHistory(): void {
  const pane = byId('history-pane');
  const { history } = project;
  if (!history || !versions.length) {
    pane.innerHTML = banner(
      history ? 'Nenhum snapshot registrado ainda.' : 'Histórico desativado nesta execução (<code>--no-history</code>).',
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
    `<div class="hist-diff">${before}${changesHtml(diff)}${after}</div>`;
  pane.querySelector('.hist-timeline')?.scrollTo({ left: timelineScroll });
  pane.querySelector('.changes-list')?.scrollTo({ top: areasScroll });
  bind(pane);
}
