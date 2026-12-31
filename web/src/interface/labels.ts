import { el } from '../shared/dom.ts';
import type { UINode } from './types.ts';
import { loopOf } from './views.ts';

/** The text that stands for a node, and the class that colors it. */
export function label(n: UINode): [text: string, cls: string] {
  const text = n.Expression.replace(/\s+/g, ' ').trim();
  switch (n.Kind) {
    case 'text':
      return [`“${text}”`, 'text'];
    case 'condition':
      return [`if ${text}`, 'condition'];
    case 'expression': {
      const loop = loopOf(n);
      return [loop ? `for each item of ${loop}` : text, 'expression'];
    }
    case 'component':
      return [n.Tag, 'component'];
    default:
      return [`<${n.Tag}>`, n.Kind === 'instance' ? 'component' : 'element'];
  }
}

export function clip(text: string, max: number): string {
  return text.length > max ? `${text.slice(0, max)}…` : text;
}

/** A component that comes from a package or from an import the map did not resolve. */
export function isExternal(n: UINode): boolean {
  return n.Kind === 'element' && n.Tag !== 'Fragment' && (/^[A-Z]/.test(n.Tag) || (n.Tag.includes('-') && n.File.endsWith('.vue')));
}

export function badges(n: UINode, stack: string[], otherwise: boolean): HTMLElement[] {
  const out: HTMLElement[] = [];
  const add = (text: string, color = '') => out.push(el('span', color ? `badge ${color}` : 'badge', text));
  if (otherwise) add('else', 'b-amber');
  else if (n.Props.branch) add('then', 'b-amber');
  if (n.Props.return) add(n.Props.return === 'null' ? 'renders nothing' : 'returns here', 'b-amber');
  if (n.Kind === 'instance') {
    if (n.Target && stack.includes(n.Target)) add('recursive', 'b-red');
    else add('component', 'b-blue');
  }
  if (isExternal(n)) add('external');
  if (n.InferredRegion) add(n.InferredRegion, 'b-purple');
  if (n.Composition) add(n.Composition, 'b-purple');
  return out;
}
