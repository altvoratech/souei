import { createContext, createElement, Fragment, useContext, useLayoutEffect, type CSSProperties, type ReactNode } from 'react';
import { components, type SoueiNode } from './souei.ts';

/** Key of the component to mark with data-focus, if any. */
export const Focus = createContext('');

const VOID = new Set('area base br col embed hr img input link meta param source track wbr'.split(' '));
/** React rejects spaces between the children of these. */
const NO_SPACES = new Set('table thead tbody tfoot tr colgroup select datalist'.split(' '));
/** React has its own idea of these, so they go straight to the element. */
const RAW = /^(on[a-z]+|selected|checked|value)$/;

/** Attributes that React spells in another way. */
const NAMES: Record<string, string> = {
  for: 'htmlFor',
  tabindex: 'tabIndex',
  colspan: 'colSpan',
  rowspan: 'rowSpan',
  readonly: 'readOnly',
  maxlength: 'maxLength',
  autocomplete: 'autoComplete',
  crossorigin: 'crossOrigin',
  srcset: 'srcSet',
};

function camel(name: string): string {
  return name.replace(/-([a-z])/g, (_, c: string) => c.toUpperCase());
}

function styleOf(text: string): CSSProperties {
  const out: Record<string, string> = {};
  for (const declaration of text.split(/;(?![^(]*\))/)) {
    const at = declaration.indexOf(':');
    if (at < 0) continue;
    const name = declaration.slice(0, at).trim();
    out[name.startsWith('--') ? name : camel(name)] = declaration.slice(at + 1).trim();
  }
  return out;
}

function propsOf(node: SoueiNode): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  const raw: [string, string][] = [];
  for (const [name, value] of Object.entries(node.Props ?? {})) {
    if (RAW.test(name)) raw.push([name, value]);
    else if (name === 'style') out.style = styleOf(value);
    else if (/^(data|aria)-/.test(name)) out[name] = value;
    else out[NAMES[name] ?? camel(name)] = value === 'true' ? true : value;
  }
  if (raw.length) {
    out.ref = (element: Element | null) => {
      for (const [name, value] of raw) element?.setAttribute(name, value);
    };
  }
  return out;
}

/** The map keeps the space around text. Between two elements, only the positions tell. */
function apart(a: SoueiNode, b: SoueiNode): boolean {
  return a.Kind !== 'text' && b.Kind !== 'text' && (a.At[2] !== b.At[0] || a.At[3] !== b.At[1]);
}

function Nodes({ list = [], parent = '', focus }: { list?: SoueiNode[]; parent?: string; focus?: boolean }): ReactNode {
  return list.map((node, i) => (
    <Fragment key={i}>
      {i > 0 && !NO_SPACES.has(parent) && apart(list[i - 1], node) && ' '}
      <Render node={node} focus={focus} />
    </Fragment>
  ));
}

function Body({ node }: { node: SoueiNode }) {
  const { className = '', style = '' } = node.Props ?? {};
  useLayoutEffect(() => {
    document.body.className = className;
    document.body.style.cssText = style;
  }, [className, style]);
  return <Nodes list={node.Children} />;
}

function Render({ node, focus }: { node: SoueiNode; focus?: boolean }): ReactNode {
  if (node.Kind === 'text') return node.Expression;
  if (node.Target) return <Component id={node.Target} />;
  if (node.Tag === 'body') return <Body node={node} />;
  const props = propsOf(node);
  if (focus) props['data-focus'] = '';
  if (VOID.has(node.Tag)) return createElement(node.Tag, props);
  return createElement(node.Tag, props, <Nodes list={node.Children} parent={node.Tag} />);
}

export function Component({ id }: { id: string }): ReactNode {
  return <Nodes list={components[id].Children} focus={useContext(Focus) === id} />;
}
