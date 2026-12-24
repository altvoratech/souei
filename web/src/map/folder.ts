import { byId, escapeHtml } from '../shared/dom.ts';
import { jumpToFile } from './file.ts';
import { clearFilters } from './filters.ts';
import { findFolder, openAncestors, project, type Folder } from './project.ts';
import { state } from './state.ts';
import { openTab } from './tabs.ts';
import type { Workspace } from './types.ts';

function section(title: string, items: string[]): string {
  return `<div class="section"><h3>${title} (${items.length})</h3><ul class="link-list">${items.join('')}</ul></div>`;
}

function packageLink(dir: string, kinds: string[]): string {
  return `<li><button class="file-jump" data-package="${escapeHtml(dir)}">${escapeHtml(dir)}</button> <span class="muted">${escapeHtml(kinds.join(', '))}</span></li>`;
}

function packageDetails(dir: string, w: Workspace): string {
  return (
    '<button class="file-jump" id="open-package">Ver arquivos na árvore →</button>' +
    section('Usado por', w.usedBy.map((user) => packageLink(user, project.workspaces[user].dependencies[dir]))) +
    section('Depende de', Object.entries(w.dependencies).map(([d, kinds]) => packageLink(d, kinds))) +
    section(
      'Referências de caminho',
      w.references.map((p) => `<li><button class="file-jump" data-ref="${escapeHtml(p)}">${escapeHtml(p)}</button></li>`),
    ) +
    '<p class="empty">runtime, dev, optional e peer vêm do manifesto. import, test e script indicam vínculos encontrados nos arquivos. build indica um caminho de compilação.</p>'
  );
}

function openTree(): void {
  clearFilters();
  openTab('tree', false);
}

/** Shows a folder in the side panel, with its links when it is a package. */
export function inspectFolder({ path, stats }: Folder): void {
  const aside = byId('inspector');
  const roles = Object.entries(stats.roles)
    .sort((a, b) => b[1] - a[1])
    .map(([role, count]) => `<span class="badge b-server">${escapeHtml(role)}: ${count}</span>`);
  const workspace = project.workspaces[path];
  aside.innerHTML =
    `<div class="detail-title">📁 ${escapeHtml(path)}</div>` +
    `<div class="meta-line">${stats.files} arquivos · ${stats.lines.toLocaleString('pt-BR')} linhas · ${(stats.bytes / 1024).toFixed(1)} KB</div>` +
    `<div class="section"><h3>Composição por papel</h3><div class="pill-list">${roles.join('') || '<span class="empty">Vazio</span>'}</div></div>` +
    (workspace ? packageDetails(path, workspace) : '');
  if (!workspace) return;

  byId('open-package').onclick = () => {
    state.selected = path;
    openAncestors(state.open, `${path}/package.json`);
    openTree();
    document.querySelector('.node-row.selected')?.scrollIntoView({ block: 'center' });
  };
  for (const b of aside.querySelectorAll<HTMLElement>('[data-package]')) {
    b.onclick = () => inspectPackage(b.dataset.package ?? '');
  }
  for (const b of aside.querySelectorAll<HTMLElement>('[data-ref]')) {
    b.onclick = () => {
      openTree();
      jumpToFile(b.dataset.ref ?? '');
    };
  }
}

export function inspectPackage(dir: string): void {
  const found = findFolder(dir);
  if (found) inspectFolder(found);
}
