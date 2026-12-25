import { byId, escapeHtml, plural } from '../shared/dom.ts';
import { inspectFile } from './file.ts';
import { isFiltering, visibleTree } from './filters.ts';
import { inspectFolder } from './folder.ts';
import type { TreeNode } from './project.ts';
import { roleBadge } from './roles.ts';
import { state } from './state.ts';

function renderNode(node: TreeNode, openAll: boolean): HTMLLIElement {
  const li = document.createElement('li');
  const row = document.createElement('div');
  row.className = `node-row${state.selected === node.path ? ' selected' : ''}`;
  li.append(row);

  if (node.type === 'file') {
    const { file } = node;
    const partial = file.signals.includes('partial parse') ? '<span class="badge b-gated">partial parse</span>' : '';
    row.innerHTML = `<span class="caret">·</span><span class="name">${escapeHtml(node.name)}</span>${roleBadge(file.role)}${partial}<span class="muted">${file.lines} ln · ↑${file.importedBy.length}</span>`;
    row.onclick = () => {
      state.selected = node.path;
      inspectFile(file);
      renderTree();
    };
    return li;
  }

  const isOpen = openAll || state.open.has(node.path);
  row.innerHTML = `<span class="caret">${isOpen ? '▾' : '▸'}</span><span class="name dir-name">📁 ${escapeHtml(node.name)}</span><span class="muted">${plural(node.stats.files, 'file', 'files')} · ${node.stats.lines.toLocaleString()} ln</span>`;
  row.onclick = () => {
    if (!state.open.delete(node.path)) state.open.add(node.path);
    state.selected = node.path;
    inspectFolder(node);
    renderTree();
  };
  if (isOpen && node.children.length) {
    const ul = document.createElement('ul');
    ul.className = `tree${node.path === '.' ? ' root' : ''}`;
    ul.append(...node.children.map((child) => renderNode(child, openAll)));
    li.append(ul);
  }
  return li;
}

export function renderTree(): void {
  const list = byId('tree-root');
  const visible = visibleTree();
  if (visible) list.replaceChildren(renderNode(visible, isFiltering()));
  else list.innerHTML = '<li class="empty">No files match this filter or search.</li>';
}
