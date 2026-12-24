import { byId } from '../../shared/dom.ts';
import { inspectFile } from '../file.ts';
import { matches } from '../filters.ts';
import { project } from '../project.ts';
import { roleColor, roleName, roleTag } from '../roles.ts';
import { state } from '../state.ts';
import type { SourceFile } from '../types.ts';
import { onClick } from './directories.ts';
import { defaultFocus, fillFocusOptions, focusConnections } from './focus.ts';
import { renderMindMap } from './index.ts';
import { mind, type Rect } from './state.ts';
import { box, clamp, fit, svg, text } from './svg.ts';

const COLUMN_GAP = 115;
const CENTER_HEIGHT = 74;
const ITEM_HEIGHT = 34;
const PACKAGE_HEIGHT = 28;
const ROW = ITEM_HEIGHT + 10;
const MAX_PACKAGES = 12;

function columnWidth(labels: number[]): number {
  return labels.length ? Math.min(310, Math.max(185, ...labels)) : 0;
}

function fileWidth(f: SourceFile): number {
  return fit(f.path, 34).length * 6.8 + 64;
}

function column(rows: number): number {
  return -(rows * ROW - (ROW - ITEM_HEIGHT)) / 2;
}

function curve(x1: number, y1: number, x2: number, y2: number, style: Record<string, string | number>): SVGPathElement {
  const dx = (x2 - x1) * 0.52;
  return svg('path', { d: `M ${x1} ${y1} C ${x1 + dx} ${y1}, ${x2 - dx} ${y2}, ${x2} ${y2}`, class: 'mm-edge', ...style });
}

function fileEdge(color: string, marker: string, f: SourceFile): Record<string, string | number> {
  return { stroke: color, 'stroke-width': 1.7, 'stroke-opacity': matches(f) ? 0.85 : 0.25, 'marker-end': `url(#${marker})` };
}

function drawCenter(file: SourceFile, { x, y, w, h }: Rect, callers: number, internals: number): SVGGElement {
  const g = svg('g', { class: 'mm-node', transform: `translate(${x},${y})` });
  g.append(
    svg('title', {}, file.path),
    box(w, h, 10, 'var(--surface)', 'var(--accent)', 2.4),
    svg('rect', { width: 6, height: h, rx: 3, fill: 'var(--accent)' }),
    text(fit(file.path, 38), 16, 25, 'var(--ink)', 12.5, { weight: 700 }),
    text(fit(roleName(file.role), 42), 16, 44, roleColor(file.role), 10.5, { weight: 600 }),
    text(`${file.lines} ln · ${file.exports.length} exports · ↑${callers} ↓${internals}`, 16, 61, 'var(--ink-soft)', 10),
  );
  onClick(g, () => {
    state.selected = file.path;
    inspectFile(file);
  });
  return g;
}

function drawNeighbor(f: SourceFile, { x, y, w, h }: Rect): SVGGElement {
  const color = roleColor(f.role);
  const g = svg('g', { class: 'mm-node', opacity: matches(f) ? 1 : 0.35, transform: `translate(${x},${y})` });
  g.append(
    svg('title', {}, `${f.path} — clique para centralizar`),
    box(w, h, 7, 'var(--surface)', 'var(--border)', 1.4),
    svg('circle', { cx: 11, cy: h / 2, r: 4, fill: color }),
    text(fit(f.path, 33), 21, h / 2 + 4, 'var(--ink)', 11, { weight: 600 }),
    text(roleTag(f.role), w - 8, h / 2 + 3.5, color, 9.5, { weight: 600, anchor: 'end' }),
  );
  onClick(g, () => {
    focusConnections(f.path);
    inspectFile(f);
    renderMindMap(true);
  });
  return g;
}

function drawPackage(name: string, { x, y, w, h }: Rect): SVGGElement {
  const g = svg('g', { transform: `translate(${x},${y})` });
  g.append(
    svg('title', {}, `Pacote externo: ${name}`),
    svg('rect', { width: w, height: h, rx: 14, ry: 14, fill: 'var(--panel)', stroke: 'var(--border)', 'stroke-dasharray': '3 3' }),
    text(`pkg: ${fit(name, 30)}`, 12, h / 2 + 3.5, 'var(--ink-soft)', 10.5),
  );
  return g;
}

/** Draws a file between the ones that use it and what it imports. */
export function drawConnections(viewport: SVGGElement): void {
  if (!project.files[mind.focus]) mind.focus = defaultFocus();
  fillFocusOptions();
  mind.placed = [];
  const file = project.files[mind.focus];
  if (!file) return;

  const callers = file.importedBy.map((p) => project.files[p]).filter(Boolean);
  const internals = file.importsInternal.map((p) => project.files[p]).filter(Boolean);
  const packages = file.importsExternal.slice(0, MAX_PACKAGES);

  const w = clamp(file.path.length * 7.2 + 44, 210, 340);
  const center: Rect = { x: -w / 2, y: -CENTER_HEIGHT / 2, w, h: CENTER_HEIGHT };
  const edges = svg('g', { class: 'mm-edges' });
  const nodes = svg('g', { class: 'mm-nodes' });
  const neighbors: SVGGElement[] = [];
  mind.placed.push(center);

  if (callers.length) {
    const width = columnWidth(callers.map(fileWidth));
    const x = center.x - COLUMN_GAP - width;
    let y = column(callers.length);
    nodes.append(
      text(`USADO POR (${callers.length})`, center.x - COLUMN_GAP - width / 2, y - 14, 'var(--amber)', 11, { weight: 700, anchor: 'middle' }),
    );
    for (const f of callers) {
      const rect = { x, y, w: width, h: ITEM_HEIGHT };
      edges.append(curve(x + width, y + ITEM_HEIGHT / 2, center.x - 4, 0, fileEdge('var(--amber)', 'arrow-in', f)));
      neighbors.push(drawNeighbor(f, rect));
      mind.placed.push(rect);
      y += ROW;
    }
  }

  if (internals.length || packages.length) {
    const width = columnWidth([...internals.map(fileWidth), ...packages.map((p) => fit(p, 30).length * 6.8 + 46)]);
    const x = w / 2 + COLUMN_GAP;
    // An empty row separates files from packages.
    const separator = internals.length && packages.length ? 1 : 0;
    let y = column(internals.length + packages.length + separator);
    nodes.append(
      text(`IMPORTA (${internals.length} int · ${file.importsExternal.length} ext)`, x + width / 2, y - 14, 'var(--blue)', 11, {
        weight: 700,
        anchor: 'middle',
      }),
    );
    for (const f of internals) {
      const rect = { x, y, w: width, h: ITEM_HEIGHT };
      edges.append(curve(w / 2, 0, x - 4, y + ITEM_HEIGHT / 2, fileEdge('var(--blue)', 'arrow-out', f)));
      neighbors.push(drawNeighbor(f, rect));
      mind.placed.push(rect);
      y += ROW;
    }
    y += separator * ROW;
    for (const name of packages) {
      const rect = { x, y, w: width, h: PACKAGE_HEIGHT };
      const style = { stroke: 'var(--ink-faint)', 'stroke-width': 1.2, 'stroke-dasharray': '4 3', 'stroke-opacity': 0.55 };
      edges.append(curve(w / 2, 0, x, y + ITEM_HEIGHT / 2, style));
      neighbors.push(drawPackage(name, rect));
      mind.placed.push(rect);
      y += ROW;
    }
  }

  nodes.append(drawCenter(file, center, callers.length, internals.length), ...neighbors);
  viewport.append(edges, nodes);
  byId('mm-hint').textContent = `${file.path} · Clique em qualquer vizinho para navegar no grafo de dependências`;
}
