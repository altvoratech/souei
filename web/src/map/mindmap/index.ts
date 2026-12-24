import { byId } from '../../shared/dom.ts';
import { inspectFile } from '../file.ts';
import { visibleTree } from '../filters.ts';
import { openAll, project, root } from '../project.ts';
import { state } from '../state.ts';
import { drawConnections } from './connections.ts';
import { drawDirectories } from './directories.ts';
import { defaultFocus, fillFocusOptions, focusConnections, syncBackButton } from './focus.ts';
import { mind } from './state.ts';
import { text } from './svg.ts';
import { applyView, fitView, resetView, setupPanZoom, zoom } from './viewport.ts';

export function renderMindMap(fit: boolean): void {
  const viewport = byId<SVGGElement>('mm-viewport');
  viewport.replaceChildren();
  if (mind.mode === 'connections') {
    drawConnections(viewport);
  } else {
    const tree = visibleTree();
    if (tree) {
      drawDirectories(viewport, tree);
    } else {
      viewport.append(
        text('Nenhum arquivo encontrado para esse filtro/busca.', 0, 0, 'var(--ink-faint)', 13, { anchor: 'middle', font: 'sans' }),
      );
      mind.placed = [{ x: -120, y: -20, w: 240, h: 40 }];
    }
  }
  if (fit) fitView();
  else applyView();
}

export function syncToolbar(): void {
  const connections = mind.mode === 'connections';
  byId('mm-mode-dirs').classList.toggle('active', !connections);
  byId('mm-mode-conn').classList.toggle('active', connections);
  byId('mm-dir-actions').classList.toggle('hidden', connections);
  byId('mm-conn-actions').classList.toggle('hidden', !connections);
  syncBackButton();
}

export function setMode(mode: typeof mind.mode): void {
  mind.mode = mode;
  syncToolbar();
  renderMindMap(true);
}

function inspectFocus(): void {
  const file = project.files[mind.focus];
  if (file) inspectFile(file);
}

/** Leaves only the root and the given folders open. */
function openOnly(paths: string[]): void {
  mind.open.clear();
  for (const path of ['.', ...paths]) mind.open.add(path);
  renderMindMap(true);
}

export function setupMindMap(): void {
  setupPanZoom();
  byId('mm-mode-dirs').onclick = () => setMode('directories');
  byId('mm-mode-conn').onclick = () => {
    if (!mind.focus || project.files[state.selected]) focusConnections(defaultFocus(), false);
    setMode('connections');
    inspectFocus();
  };
  byId<HTMLSelectElement>('mm-hub-select').onchange = (e) => {
    focusConnections((e.target as HTMLSelectElement).value);
    inspectFocus();
    renderMindMap(true);
  };
  byId('mm-conn-back').onclick = () => {
    const previous = mind.back.pop();
    if (!previous) return;
    mind.focus = previous;
    state.selected = previous;
    fillFocusOptions();
    syncBackButton();
    inspectFocus();
    renderMindMap(true);
  };
  byId('mm-depth2').onclick = () => openOnly(root.children.filter((n) => n.type === 'dir').map((n) => n.path));
  byId('mm-expand-all').onclick = () => {
    openAll(mind.open);
    renderMindMap(true);
  };
  byId('mm-collapse-root').onclick = () => openOnly([]);
  byId('mm-zoom-in').onclick = () => zoom(1.2);
  byId('mm-zoom-out').onclick = () => zoom(0.83);
  byId('mm-zoom-reset').onclick = resetView;
  byId('mm-fit').onclick = fitView;
}
