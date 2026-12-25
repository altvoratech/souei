import type { Folder, TreeNode } from '../project.ts';
import { roleTag } from '../roles.ts';
import type { Rect } from './state.ts';
import { clamp, fit } from './svg.ts';

const ROW_GAP = 10;
const COLUMN_GAP = 54;

const KNOWN_COLORS: Record<string, string> = {
  app: '#16a34a',
  frontend: '#2563eb',
  tests: '#0d9488',
  scripts: '#64748b',
  alembic: '#059669',
  supabase: '#059669',
  db: '#059669',
  config: '#d97706',
  documentation: '#64748b',
  docs: '#64748b',
};
const PALETTE = ['#0284c7', '#7c3aed', '#0d9488', '#db2777', '#d97706', '#4f46e5'];

export interface PlacedNode extends Rect {
  node: TreeNode;
  label: string;
  depth: number;
  side: 'left' | 'center' | 'right';
  color: string;
  isOpen: boolean;
}

export interface Edge {
  x1: number;
  y1: number;
  x2: number;
  y2: number;
  color: string;
  depth: number;
}

interface Measured {
  node: TreeNode;
  depth: number;
  w: number;
  h: number;
  label: string;
  isOpen: boolean;
  kids: Measured[];
  /** Height of the children, and of the whole branch. */
  childrenHeight: number;
  height: number;
}

function size(node: TreeNode, depth: number): { w: number; h: number; label: string } {
  const label = fit(node.name, 26);
  if (depth === 0) return { w: clamp(label.length * 8 + 54, 150, 280), h: 40, label };
  if (node.type === 'dir') {
    return { w: clamp(label.length * 7.2 + String(node.stats.files).length * 6.5 + 64, 127, 297), h: 30, label };
  }
  return { w: clamp(label.length * 6.9 + roleTag(node.file.role).length * 6.5 + 46, 120, 340), h: 26, label };
}

/** Places a project around its root, with the heavier branches spread over both sides. */
export function layout(root: Folder, isOpen: (folder: Folder) => boolean): { nodes: PlacedNode[]; edges: Edge[] } {
  function measure(node: TreeNode, depth: number): Measured {
    const { w, h, label } = size(node, depth);
    const open = node.type === 'dir' && isOpen(node);
    const kids = open ? node.children.map((child) => measure(child, depth + 1)) : [];
    const childrenHeight = kids.reduce((sum, k) => sum + k.height, 0);
    return { node, depth, w, h, label, isOpen: open, kids, childrenHeight, height: Math.max(h + ROW_GAP, childrenHeight) };
  }

  function weight(node: TreeNode): number {
    if (node.type === 'file') return 1;
    if (isOpen(node)) return node.children.reduce((sum, child) => sum + weight(child), 0) || 1;
    return 1 + Math.min(3, Math.log2(1 + node.stats.files) * 0.4);
  }

  const branches = root.children.map((node, order) => ({
    node,
    order,
    weight: weight(node),
    color: KNOWN_COLORS[node.name] ?? PALETTE[order % PALETTE.length],
  }));
  const left: typeof branches = [];
  const right: typeof branches = [];
  let leftLoad = 0;
  let rightLoad = 0;
  for (const b of branches.toSorted((a, b) => b.weight - a.weight)) {
    if (rightLoad <= leftLoad) {
      right.push(b);
      rightLoad += b.weight;
    } else {
      left.push(b);
      leftLoad += b.weight;
    }
  }

  const center = size(root, 0);
  const nodes: PlacedNode[] = [
    {
      node: root,
      x: -center.w / 2,
      y: -center.h / 2,
      ...center,
      depth: 0,
      side: 'center',
      color: 'var(--accent)',
      isOpen: true,
    },
  ];
  const edges: Edge[] = [];

  function placeSide(items: typeof branches, side: 'left' | 'right'): void {
    const direction = side === 'right' ? 1 : -1;

    function place(m: Measured, edgeX: number, centerY: number, color: string): void {
      const x = direction > 0 ? edgeX : edgeX - m.w;
      nodes.push({ node: m.node, x, y: centerY - m.h / 2, w: m.w, h: m.h, label: m.label, depth: m.depth, side, color, isOpen: m.isOpen });
      const port = direction > 0 ? x + m.w : x;
      placeKids(m.kids, port, centerY, centerY - m.childrenHeight / 2, () => color);
    }

    function placeKids(kids: Measured[], port: number, fromY: number, top: number, color: (index: number) => string): void {
      const x2 = port + direction * COLUMN_GAP;
      let y = top;
      kids.forEach((kid, i) => {
        const y2 = y + kid.height / 2;
        edges.push({ x1: port, y1: fromY, x2, y2, color: color(i), depth: kid.depth });
        place(kid, x2, y2, color(i));
        y += kid.height;
      });
    }

    items.sort((a, b) => a.order - b.order);
    const measured = items.map((b) => measure(b.node, 1));
    const total = measured.reduce((sum, m) => sum + m.height, 0);
    placeKids(measured, (direction * center.w) / 2, 0, -total / 2, (i) => items[i].color);
  }

  placeSide(right, 'right');
  placeSide(left, 'left');
  return { nodes, edges };
}
