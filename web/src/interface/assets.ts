import { el } from '../shared/dom.ts';
import { table } from './inspector.ts';
import { graph, pane } from './page.ts';

function status(value: string): [text: string, color: string] {
  if (value === 'external') return ['externo', ''];
  if (value === 'dynamic') return ['dinâmico', 'b-amber'];
  if (value.startsWith('missing:')) return ['ausente', 'b-red'];
  return ['encontrado', 'b-green'];
}

export function assets(): void {
  const rows = Object.entries(graph.Assets).map(([k, v]): [string, Node] => {
    const [text, color] = status(v);
    return [k, el('span', '', el('span', `badge ${color}`, text), ` ${v.split(' sha256:')[0]}`)];
  });
  pane.canvas.append(rows.length ? table(rows) : el('p', 'empty', 'Nenhum recurso encontrado.'));
}
