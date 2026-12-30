import { button, el } from '../shared/dom.ts';
import { badges, isExternal, label } from './labels.ts';
import { links as around } from './links.ts';
import { go } from './navigation.ts';
import { graph, index, page, pane } from './page.ts';
import type { UINode } from './types.ts';

export function table(rows: [string, string | Node][]): HTMLTableElement {
  return el('table', '', ...rows.map(([k, v]) => el('tr', '', el('td', '', k), el('td', '', v))));
}

const NOT_PROPS = new Set(['className', 'branch', 'return']);

let last: UINode | undefined;

/** Shows the last node again, after the panel had something else. */
export function inspectAgain(): void {
  if (last) inspect(last);
}

/** Shows what is known about a node in the side panel. */
export function inspect(n: UINode): void {
  last = n;
  const { info } = pane;
  const links = (keys: Iterable<string>) => [...keys].map((k) => button(k, () => go(k), 'link'));
  const section = (title: string, ...content: Node[]) => info.append(el('div', 'section', el('h3', '', title), ...content));

  const [line, , endLine] = n.At;
  const place = `${n.File}:${line}${endLine > line ? `–${endLine}` : ''}`;
  const { openFile } = around;
  info.replaceChildren(
    el('h2', '', label(n)[0]),
    openFile ? button(place, () => openFile(n.File), 'link') : el('div', 'muted', place),
    el('div', 'pills', ...badges(n, [], n.Props.branch === 'alternative')),
  );

  const own = index.owner.get(n.ID);
  if (n.Target) section('Definition', ...links([n.Target]));
  else if (own && n.Kind !== 'component') section('Inside', ...links([own]));
  if (isExternal(n)) {
    info.append(el('p', 'empty', 'Comes from a package or from an import that the map did not resolve. Its content is unknown.'));
  }

  const key = n.Target || (n.Kind === 'component' ? own : '');
  if (key && graph.Components[key]) {
    const routes = index.routesOf.get(key);
    const usedBy = index.usedBy.get(key);
    const uses = index.uses.get(key);
    if (routes) section('Routes', ...links(routes));
    if (usedBy) section('Used by', ...links(usedBy));
    if (uses?.size) section('Uses', ...links(uses));
    for (const [name, value] of Object.entries(graph.Components[key].Data ?? {})) {
      section(`Data · ${name}`, el('pre', '', JSON.stringify(value, null, 2)));
    }
  }

  const props = Object.entries(n.Props).filter(([k]) => !NOT_PROPS.has(k));
  if (props.length) section('Props', table(props));
  const classes = n.Props.className;
  if (classes) {
    const content = classes.startsWith('{')
      ? el('pre', '', classes)
      : el('div', 'pills', ...classes.split(/\s+/).map((c) => el('span', 'badge', c)));
    section('Classes', content);
  }
  const styles = Object.entries(n.Style).filter(([k]) => k !== 'unresolved');
  if (styles.length) section('Recognized styles', table(styles));
  const layers = n.Children.filter((c) => c.Style.position === 'absolute' && c.Style.inset === '0');
  if (layers.length) section('Layers', ...layers.map((c) => el('div', 'muted', `${label(c)[0]} L${c.At[0]}`)));
  if (n.Expression && n.Kind !== 'text') section('Expression', el('pre', '', n.Expression));
  const code = page.Code[n.ID];
  if (code) section('Code', el('pre', '', code));
}
