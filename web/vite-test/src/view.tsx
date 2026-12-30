// Draws one component: view.html?c=LabStructure. Add &static to leave the scripts out.
import { flushSync } from 'react-dom';
import { createRoot } from 'react-dom/client';
import { Component, Focus } from './Render.tsx';
import { components, css, type Resource } from './souei.ts';

/** Adds a script or stylesheet as the page did, and waits if it comes from the network. */
function load({ Kind, Props = {}, Text = '' }: Resource): Promise<unknown> {
  const { promise, resolve } = Promise.withResolvers<unknown>();
  const element = document.createElement(Kind === 'script' ? 'script' : 'link');
  for (const [name, value] of Object.entries(Props)) element.setAttribute(name, value);
  element.textContent = Text;
  element.onload = element.onerror = resolve;
  document.head.append(element);
  // Only what has an address tells when it is done.
  if (!Props.src && !Props.href) resolve(undefined);
  return promise;
}

const query = new URLSearchParams(location.search);
const wanted = query.get('c') ?? 'Page';
const key = Object.keys(components).find((k) => k === wanted || k.endsWith(`#${wanted}`));
if (!key) throw new Error(`Component not found: ${wanted}`);

// The scripts look for elements all over the page, so it is drawn whole. The rest is hidden.
const file = key.slice(0, key.lastIndexOf('#'));
const page = components[`${file}#Page`] ? `${file}#Page` : key;
const { Props = {}, Resources: resources = [] } = components[page];
document.documentElement.className = Props.className ?? '';
document.title = Props.title ?? '';

const live = !query.has('static');
const late = ({ Head, Props = {} }: Resource) => !Head || 'defer' in Props || Props.type === 'module';
for (const r of resources) if (r.Kind === 'stylesheet' || (live && !late(r))) await load(r);
let style = css(file);
if (key !== page) style += 'body *:not(:has([data-focus]), [data-focus], [data-focus] *){display:none!important}';
document.head.append(Object.assign(document.createElement('style'), { textContent: style }));

const root = createRoot(document.getElementById('root')!);
flushSync(() => root.render(<Focus value={key}><Component id={page} /></Focus>));

if (live) {
  for (const r of resources) if (r.Kind === 'script' && late(r)) await load(r);
  // The page waits for these, but they came before React drew anything.
  document.dispatchEvent(new Event('DOMContentLoaded'));
  window.dispatchEvent(new Event('load'));
}
document.documentElement.dataset.ready = '';
