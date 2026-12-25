import { byId, plural } from '../../shared/dom.ts';
import { inspectFile, showConnections } from '../file.ts';
import { isFiltering } from '../filters.ts';
import { inspectFolder } from '../folder.ts';
import { project, type Folder } from '../project.ts';
import { roleColor, roleTag } from '../roles.ts';
import { state } from '../state.ts';
import type { SourceFile } from '../types.ts';
import { renderMindMap } from './index.ts';
import { layout, type Edge, type PlacedNode } from './layout.ts';
import { mind } from './state.ts';
import { box, svg, text } from './svg.ts';

function drawEdge(e: Edge): SVGPathElement {
  const dx = (e.x2 - e.x1) * 0.52;
  const [x1, y1, x2, y2, c1, c2] = [e.x1, e.y1, e.x2, e.y2, e.x1 + dx, e.x2 - dx].map((n) => n.toFixed(1));
  return svg('path', {
    d: `M ${x1} ${y1} C ${c1} ${y1}, ${c2} ${y2}, ${x2} ${y2}`,
    class: 'mm-edge',
    stroke: e.color,
    'stroke-width': e.depth === 1 ? 2.4 : e.depth === 2 ? 1.7 : 1.25,
    'stroke-opacity': e.depth === 1 ? 0.85 : 0.6,
  });
}

function drawArc(from: PlacedNode, to: PlacedNode, color: string): SVGPathElement {
  const fx = from.x + from.w / 2;
  const fy = from.y + from.h / 2;
  const tx = to.x + to.w / 2;
  const ty = to.y + to.h / 2;
  const top = Math.min(fy, ty) - Math.min(110, Math.abs(fx - tx) * 0.22 + 24);
  const [x1, y1, cx, cy, x2, y2] = [fx, fy, (fx + tx) / 2, top, tx, ty].map((n) => n.toFixed(1));
  return svg('path', {
    d: `M ${x1} ${y1} Q ${cx} ${cy}, ${x2} ${y2}`,
    class: 'mm-dep-edge',
    stroke: color,
    'stroke-width': 1.8,
    'stroke-opacity': 0.85,
  });
}

/** Arcs from the selected file to the visible files it uses, and from the ones that use it. */
function drawDependencies(file: SourceFile, nodes: PlacedNode[]): SVGGElement | null {
  const byPath = new Map(nodes.map((n) => [n.node.path, n]));
  const selected = byPath.get(file.path);
  if (!selected) return null;
  const group = svg('g', { class: 'mm-dep-edges' });
  for (const path of file.importsInternal) {
    const used = byPath.get(path);
    if (used) group.append(drawArc(selected, used, 'var(--blue)'));
  }
  for (const path of file.importedBy) {
    const user = byPath.get(path);
    if (user) group.append(drawArc(user, selected, 'var(--amber)'));
  }
  return group;
}

function selectFolder(folder: Folder): void {
  state.selected = folder.path;
  inspectFolder(folder);
  renderMindMap(false);
}

function toggle(folder: Folder): void {
  if (!mind.open.delete(folder.path)) mind.open.add(folder.path);
}

/** Runs an action on click, unless the click ends a drag. */
export function onClick(element: SVGElement, action: () => void): void {
  element.addEventListener('click', (e) => {
    if (mind.dragging) return;
    e.stopPropagation();
    action();
  });
}

function onDoubleClick(element: SVGElement, action: () => void): void {
  element.addEventListener('dblclick', (e) => {
    e.stopPropagation();
    action();
  });
}

function drawRoot(g: SVGGElement, { w, h, label }: PlacedNode, folder: Folder, selected: boolean): void {
  const { files, lines } = folder.stats;
  g.append(
    box(w, h, 10, 'var(--ink)', selected ? 'var(--accent)' : 'var(--ink)', 2),
    text(label, w / 2, 17, 'var(--surface)', 13, { weight: 700, anchor: 'middle', font: 'sans' }),
    text(`${plural(files, 'file', 'files')} · ${(lines / 1000).toFixed(1)}k ln`, w / 2, 31, 'var(--surface)', 10, { anchor: 'middle', opacity: 0.78 }),
  );
  onClick(g, () => selectFolder(folder));
}

function drawToggle({ w, h, side, color, isOpen }: PlacedNode, folder: Folder): SVGGElement {
  const count = folder.children.length;
  const g = svg('g', { class: 'mm-toggle', transform: `translate(${side === 'right' ? w + 1 : -1},${h / 2})` });
  g.append(
    svg('circle', { r: 9, fill: isOpen ? 'var(--surface)' : color, stroke: color, 'stroke-width': 1.5 }),
    text(isOpen ? '−' : count > 9 ? '+' : `+${count}`, 0, 3.5, isOpen ? color : '#ffffff', 9.5, { weight: 700, anchor: 'middle' }),
  );
  onClick(g, () => {
    toggle(folder);
    selectFolder(folder);
  });
  return g;
}

function drawFolder(g: SVGGElement, placed: PlacedNode, folder: Folder, selected: boolean): void {
  const { w, h, label, color } = placed;
  g.append(
    box(w, h, 7, selected ? 'var(--accent-bg)' : 'var(--surface)', selected ? 'var(--accent)' : color, selected ? 2 : 1.6),
    svg('rect', { width: 4, height: h, rx: 2, fill: color }),
    text(label, 11, h / 2 + 4, 'var(--ink)', 11.5, { weight: 700 }),
    text(plural(folder.stats.files, 'file', 'files'), w - 10, h / 2 + 3.5, 'var(--ink-faint)', 10, { anchor: 'end' }),
  );
  onClick(g, () => selectFolder(folder));
  onDoubleClick(g, () => {
    toggle(folder);
    renderMindMap(false);
  });
  // A filter opens every folder with results.
  if (!isFiltering() && folder.children.length) g.append(drawToggle(placed, folder));
}

function drawFile(g: SVGGElement, { w, h, label }: PlacedNode, file: SourceFile, selected: boolean): void {
  const color = roleColor(file.role);
  g.append(
    box(w, h, 6, selected ? 'var(--accent-bg)' : 'var(--surface)', selected ? 'var(--accent)' : 'var(--border)', selected ? 2 : 1.2),
    svg('circle', { cx: 10, cy: h / 2, r: 3.8, fill: color }),
    text(label, 19, h / 2 + 3.5, 'var(--ink)', 11, { weight: selected ? 700 : 500 }),
    text(roleTag(file.role), w - 8, h / 2 + 3.5, color, 9.5, { weight: 600, anchor: 'end' }),
  );
  onClick(g, () => {
    state.selected = file.path;
    inspectFile(file);
    renderMindMap(false);
  });
  onDoubleClick(g, () => showConnections(file.path));
}

export function drawDirectories(viewport: SVGGElement, tree: Folder): void {
  const everything = isFiltering();
  const { nodes, edges } = layout(tree, (folder) => everything || mind.open.has(folder.path));

  const edgeGroup = svg('g', { class: 'mm-edges' });
  edgeGroup.append(...edges.map(drawEdge));
  viewport.append(edgeGroup);
  const file = project.files[state.selected];
  const dependencies = file && drawDependencies(file, nodes);
  if (dependencies) viewport.append(dependencies);

  const nodeGroup = svg('g', { class: 'mm-nodes' });
  for (const placed of nodes) {
    const { node, x, y } = placed;
    const selected = state.selected === node.path;
    const g = svg('g', { class: 'mm-node', transform: `translate(${x.toFixed(1)},${y.toFixed(1)})` });
    g.append(svg('title', {}, node.path));
    if (node.type === 'file') drawFile(g, placed, node.file, selected);
    else if (placed.depth === 0) drawRoot(g, placed, node, selected);
    else drawFolder(g, placed, node, selected);
    nodeGroup.append(g);
  }
  viewport.append(nodeGroup);
  mind.placed = nodes;
  byId('mm-hint').textContent =
    `${plural(nodes.length, 'visible node', 'visible nodes')} · Click to inspect · Double-click a folder to open it or a file to see its connections`;
}
