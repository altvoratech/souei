import { button, el } from '../shared/dom.ts';
import { badges, isExternal, label } from './labels.ts';
import { go } from './navigation.ts';
import { graph, index, page, pane } from './page.ts';
import type { UINode } from './types.ts';

export function table(rows: [string, string | Node][]): HTMLTableElement {
  return el('table', '', ...rows.map(([k, v]) => el('tr', '', el('td', '', k), el('td', '', v))));
}

const NOT_PROPS = new Set(['className', 'branch', 'return']);

/** Shows what is known about a node in the side panel. */
export function inspect(n: UINode): void {
  const { info } = pane;
  const links = (keys: Iterable<string>) => [...keys].map((k) => button(k, () => go(k), 'link'));
  const section = (title: string, ...content: Node[]) => info.append(el('div', 'section', el('h3', '', title), ...content));

  const [line, , endLine] = n.At;
  info.replaceChildren(
    el('h2', '', label(n)[0]),
    el('div', 'muted', `${n.File}:${line}${endLine > line ? `–${endLine}` : ''}`),
    el('div', 'pills', ...badges(n, [], n.Props.branch === 'alternative')),
  );

  const own = index.owner.get(n.ID);
  if (n.Target) section('Definição', ...links([n.Target]));
  else if (own && n.Kind !== 'component') section('Dentro de', ...links([own]));
  if (isExternal(n)) {
    info.append(el('p', 'empty', 'Vem de um pacote ou de um import que o mapa não resolveu. O conteúdo não é conhecido.'));
  }

  const key = n.Target || (n.Kind === 'component' ? own : '');
  if (key && graph.Components[key]) {
    const routes = index.routesOf.get(key);
    const usedBy = index.usedBy.get(key);
    const uses = index.uses.get(key);
    if (routes) section('Rotas', ...links(routes));
    if (usedBy) section('Usado por', ...links(usedBy));
    if (uses?.size) section('Usa', ...links(uses));
  }

  const props = Object.entries(n.Props).filter(([k]) => !NOT_PROPS.has(k));
  if (props.length) section('Propriedades', table(props));
  const classes = n.Props.className;
  if (classes) {
    const content = classes.startsWith('{')
      ? el('pre', '', classes)
      : el('div', 'pills', ...classes.split(/\s+/).map((c) => el('span', 'badge', c)));
    section('Classes', content);
  }
  const styles = Object.entries(n.Style).filter(([k]) => k !== 'unresolved');
  if (styles.length) section('Estilos reconhecidos', table(styles));
  const layers = n.Children.filter((c) => c.Style.position === 'absolute' && c.Style.inset === '0');
  if (layers.length) section('Camadas', ...layers.map((c) => el('div', 'muted', `${label(c)[0]} L${c.At[0]}`)));
  if (n.Expression && n.Kind !== 'text') section('Expressão', el('pre', '', n.Expression));
  const code = page.Code[n.ID];
  if (code) section('Código', el('pre', '', code));
}
