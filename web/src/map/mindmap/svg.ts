type Attributes = Record<string, string | number | undefined>;

export function svg<K extends keyof SVGElementTagNameMap>(tag: K, attributes: Attributes = {}, text?: string): SVGElementTagNameMap[K] {
  const x = document.createElementNS('http://www.w3.org/2000/svg', tag);
  for (const [k, v] of Object.entries(attributes)) {
    if (v !== undefined) x.setAttribute(k, String(v));
  }
  if (text !== undefined) x.textContent = text;
  return x;
}

export function text(
  content: string,
  x: number,
  y: number,
  fill: string,
  size: number,
  { weight, anchor, opacity, font = 'mono' }: { weight?: number; anchor?: 'middle' | 'end'; opacity?: number; font?: 'mono' | 'sans' } = {},
): SVGTextElement {
  const attributes = {
    x,
    y,
    'text-anchor': anchor,
    fill,
    opacity,
    'font-family': `var(--${font})`,
    'font-size': size,
    'font-weight': weight,
  };
  return svg('text', attributes, content);
}

export function box(width: number, height: number, radius: number, fill: string, stroke: string, strokeWidth: number): SVGRectElement {
  return svg('rect', { class: 'mm-box', width, height, rx: radius, ry: radius, fill, stroke, 'stroke-width': strokeWidth });
}

/** Keeps a label within a number of characters, counting the ellipsis. */
export function fit(label: string, max: number): string {
  return label.length > max ? `${label.slice(0, max - 1)}…` : label;
}

export function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}
