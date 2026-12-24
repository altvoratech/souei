import { byId } from '../../shared/dom.ts';
import { mind } from './state.ts';
import { clamp } from './svg.ts';

const canvas = byId<SVGSVGElement>('mindmap-svg');
const viewport = byId<SVGGElement>('mm-viewport');

export function applyView(): void {
  const { x, y, k } = mind.view;
  viewport.setAttribute('transform', `translate(${x.toFixed(1)},${y.toFixed(1)}) scale(${k.toFixed(4)})`);
  byId('mm-zoom-reset').textContent = `${Math.round(k * 100)}%`;
}

export function resetView(): void {
  const { width, height } = canvas.getBoundingClientRect();
  mind.view = { x: width / 2, y: height / 2, k: 1 };
  applyView();
}

let waiting = false;

/** Shows everything that is drawn. */
export function fitView(): void {
  const { placed } = mind;
  if (!placed.length) return;
  const { width, height } = canvas.getBoundingClientRect();
  if (width < 40 || height < 40) {
    // The tab has just opened and has no size yet.
    if (waiting) return;
    waiting = true;
    requestAnimationFrame(() => {
      waiting = false;
      fitView();
    });
    return;
  }
  let [left, top, right, bottom] = [Infinity, Infinity, -Infinity, -Infinity];
  for (const { x, y, w, h } of placed) {
    left = Math.min(left, x);
    top = Math.min(top, y);
    right = Math.max(right, x + w);
    bottom = Math.max(bottom, y + h);
  }
  // The toolbars cover the top and the bottom.
  const [side, above, below] = [56, 70, 64];
  const freeWidth = Math.max(120, width - side * 2);
  const freeHeight = Math.max(120, height - above - below);
  const k = clamp(Math.min(freeWidth / Math.max(1, right - left), freeHeight / Math.max(1, bottom - top)), 0.22, 1.15);
  mind.view = {
    x: width / 2 - ((left + right) / 2) * k,
    y: above + freeHeight / 2 - ((top + bottom) / 2) * k,
    k,
  };
  applyView();
}

/** Zooms around a point of the window, or around the center. */
export function zoom(factor: number, clientX?: number, clientY?: number): void {
  const rect = canvas.getBoundingClientRect();
  const x = clientX === undefined ? rect.width / 2 : clientX - rect.left;
  const y = clientY === undefined ? rect.height / 2 : clientY - rect.top;
  const { view } = mind;
  const k = clamp(view.k * factor, 0.18, 2.6);
  const ratio = k / view.k;
  mind.view = { x: x - (x - view.x) * ratio, y: y - (y - view.y) * ratio, k };
  applyView();
}

export function setupPanZoom(): void {
  let start: { x: number; y: number; view: { x: number; y: number } } | null = null;
  canvas.addEventListener('pointerdown', (e) => {
    if (e.button !== 0) return;
    mind.dragging = false;
    start = { x: e.clientX, y: e.clientY, view: { ...mind.view } };
  });
  addEventListener('pointermove', (e) => {
    if (!start) return;
    const dx = e.clientX - start.x;
    const dy = e.clientY - start.y;
    if (!mind.dragging && Math.hypot(dx, dy) > 5) {
      mind.dragging = true;
      canvas.classList.add('dragging');
    }
    if (mind.dragging) {
      mind.view.x = start.view.x + dx;
      mind.view.y = start.view.y + dy;
      applyView();
    }
  });
  addEventListener('pointerup', () => {
    if (!start) return;
    start = null;
    canvas.classList.remove('dragging');
    // The click event comes right after this one.
    setTimeout(() => {
      mind.dragging = false;
    }, 0);
  });
  canvas.addEventListener(
    'wheel',
    (e) => {
      e.preventDefault();
      zoom(e.deltaY < 0 ? 1.12 : 0.89, e.clientX, e.clientY);
    },
    { passive: false },
  );
}
