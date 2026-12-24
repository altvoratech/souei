import { byId, escapeHtml } from '../shared/dom.ts';
import { clearFilters } from './filters.ts';
import { focusConnections } from './mindmap/focus.ts';
import { renderMindMap, setMode } from './mindmap/index.ts';
import { mind } from './mindmap/state.ts';
import { openAncestors, project } from './project.ts';
import { roleBadge } from './roles.ts';
import { state } from './state.ts';
import { openTab, renderTab } from './tabs.ts';
import { edgeLabel, useInTrace } from './trace.ts';
import type { SourceFile } from './types.ts';

function section(title: string, content: string): string {
  return `<div class="section"><h3>${title}</h3>${content}</div>`;
}

function pills(items: string[], cls: string, empty = ''): string {
  if (!items.length) return `<p class="empty">${empty}</p>`;
  return `<div class="pill-list">${items.map((x) => `<span class="badge ${cls}">${escapeHtml(x)}</span>`).join('')}</div>`;
}

function links(paths: string[], empty: string, edge: (path: string) => string): string {
  if (!paths.length) return `<p class="empty">${empty}</p>`;
  const items = paths.map((p) => {
    const label = edge(p);
    return `<li><button type="button" class="file-jump" data-jump="${escapeHtml(p)}">
            ${label ? `<span class="edge-label">${escapeHtml(label)}</span>` : ''}→ ${escapeHtml(p)}</button></li>`;
  });
  return `<ul class="link-list">${items.join('')}</ul>`;
}

/** Shows a file in the side panel. */
export function inspectFile(file: SourceFile): void {
  const { path, importedBy, importsInternal, importsUnresolved, importsExternal } = file;
  const aside = byId('inspector');
  aside.scrollTop = 0;
  aside.innerHTML =
    `<div class="detail-title">${escapeHtml(path)}</div>` +
    `<div class="pill-list">${roleBadge(file.role)}<span class="badge b-server">${file.lines} linhas</span><span class="badge b-server">${(file.bytes / 1024).toFixed(1)} KB</span></div>` +
    '<div class="inspector-actions">' +
    '<button type="button" data-trace="from">Usar como origem</button>' +
    '<button type="button" data-trace="to">Usar como destino</button>' +
    '<button type="button" id="btn-inspect-conn">Focar em Conexões (Mapa Mental)</button>' +
    (state.tab === 'tree' ? '' : '<button type="button" id="btn-inspect-tree">Revelar na Árvore</button>') +
    '</div>' +
    (file.workspace ? section('Pacote', escapeHtml(project.workspaces[file.workspace].name)) : '') +
    section('Sinais detectados', pills(file.signals, 'b-signal', 'Nenhum sinal especial')) +
    section('Exports', pills(file.exports, 'b-accent', 'Nenhum export identificado')) +
    section(
      `Usado por (${importedBy.length})`,
      links(importedBy, 'Nenhum consumidor interno detectado', (p) => edgeLabel(p, path)),
    ) +
    section(
      `Dependências internas (${importsInternal.length})`,
      links(importsInternal, 'Nenhuma dependência interna', (p) => edgeLabel(path, p)),
    ) +
    (importsUnresolved.length
      ? section(`Imports internos não resolvidos (${importsUnresolved.length})`, pills(importsUnresolved, 'b-gated'))
      : '') +
    section(`Pacotes externos (${importsExternal.length})`, pills(importsExternal, 'b-server', 'Nenhum pacote externo'));

  for (const b of aside.querySelectorAll<HTMLElement>('[data-trace]')) {
    b.onclick = () => useInTrace(path, b.dataset.trace === 'from' ? 'from' : 'to');
  }
  for (const b of aside.querySelectorAll<HTMLElement>('[data-jump]')) {
    b.onclick = () => jumpToFile(b.dataset.jump ?? '');
  }
  byId('btn-inspect-conn').onclick = () => showConnections(path);
  const reveal = aside.querySelector<HTMLElement>('#btn-inspect-tree');
  if (reveal) {
    reveal.onclick = () => {
      openTab('tree', false);
      jumpToFile(path);
    };
  }
}

function select(path: string): SourceFile | undefined {
  const file = project.files[path];
  if (!file) return undefined;
  openAncestors(state.open, path);
  openAncestors(mind.open, path);
  state.selected = path;
  return file;
}

/** Opens a file in the current tab. */
export function jumpToFile(path: string): void {
  const file = select(path);
  if (!file) return;
  if (state.tab === 'mindmap' && mind.mode === 'connections') {
    focusConnections(path);
    renderMindMap(true);
  } else {
    if (state.tab === 'tree') clearFilters();
    renderTab(false);
  }
  inspectFile(file);
}

/** Opens the mind map on what a file uses and who uses it. */
export function showConnections(path: string): void {
  const file = select(path);
  if (!file) return;
  focusConnections(path);
  openTab('mindmap', false);
  setMode('connections');
  inspectFile(file);
}
