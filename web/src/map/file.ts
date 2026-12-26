import { go } from '../interface/navigation.ts';
import { index } from '../interface/page.ts';
import { byId, escapeHtml, plural } from '../shared/dom.ts';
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

/** Components that a file declares, with the routes that show them. */
function interfaceSection(path: string): string {
  const keys = index.components.filter((key) => key.startsWith(`${path}#`));
  if (!keys.length) return '';
  const items = keys.map((key) => {
    const routes = index.routesOf.get(key) ?? [];
    return `<li><button type="button" class="file-jump" data-component="${escapeHtml(key)}">
            ${routes.length ? `<span class="edge-label">${escapeHtml(routes.join(' · '))}</span>` : ''}→ ${escapeHtml(key.slice(path.length + 1))}</button></li>`;
  });
  return section(`Interface (${keys.length})`, `<ul class="link-list">${items.join('')}</ul>`);
}

/** Opens a route or component in the interface tab. */
export function showInterface(key: string): void {
  clearFilters();
  go(key);
  if (state.tab !== 'interface') openTab('interface', false);
}

/** Shows a file in the side panel. */
export function inspectFile(file: SourceFile): void {
  const { path, importedBy, importsInternal, importsUnresolved, importsExternal } = file;
  const aside = byId('info');
  aside.scrollTop = 0;
  aside.innerHTML =
    `<div class="detail-title">${escapeHtml(path)}</div>` +
    `<div class="pill-list">${roleBadge(file.role)}<span class="badge b-server">${plural(file.lines, 'line', 'lines')}</span><span class="badge b-server">${(file.bytes / 1024).toFixed(1)} KB</span></div>` +
    '<div class="inspector-actions">' +
    '<button type="button" data-trace="from">Use as source</button>' +
    '<button type="button" data-trace="to">Use as destination</button>' +
    '<button type="button" id="btn-inspect-conn">Show connections (mind map)</button>' +
    (state.tab === 'tree' ? '' : '<button type="button" id="btn-inspect-tree">Show in the tree</button>') +
    '</div>' +
    (file.workspace ? section('Package', escapeHtml(project.workspaces[file.workspace].name)) : '') +
    interfaceSection(path) +
    section('Detected signals', pills(file.signals, 'b-signal', 'No special signals')) +
    section('Exports', pills(file.exports, 'b-accent', 'No exports identified')) +
    section(
      `Used by (${importedBy.length})`,
      links(importedBy, 'No internal consumers detected', (p) => edgeLabel(p, path)),
    ) +
    section(
      `Internal dependencies (${importsInternal.length})`,
      links(importsInternal, 'No internal dependencies', (p) => edgeLabel(path, p)),
    ) +
    (importsUnresolved.length
      ? section(`Unresolved internal imports (${importsUnresolved.length})`, pills(importsUnresolved, 'b-gated'))
      : '') +
    section(`External packages (${importsExternal.length})`, pills(importsExternal, 'b-server', 'No external packages'));

  for (const b of aside.querySelectorAll<HTMLElement>('[data-trace]')) {
    b.onclick = () => useInTrace(path, b.dataset.trace === 'from' ? 'from' : 'to');
  }
  for (const b of aside.querySelectorAll<HTMLElement>('[data-jump]')) {
    b.onclick = () => jumpToFile(b.dataset.jump ?? '');
  }
  for (const b of aside.querySelectorAll<HTMLElement>('[data-component]')) {
    b.onclick = () => showInterface(b.dataset.component ?? '');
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
