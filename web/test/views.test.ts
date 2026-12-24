import assert from 'node:assert/strict';
import { test } from 'node:test';
import { hydrate } from '../src/interface/graph.ts';
import type { Page, SavedNode } from '../src/interface/types.ts';
import { Composer, type View } from '../src/interface/views.ts';

let line = 0;
function node(Kind: string, name = '', Children: SavedNode[] = [], extra: Partial<SavedNode> = {}): SavedNode {
  const field = Kind === 'text' || Kind === 'expression' || Kind === 'condition' ? 'Expression' : 'Tag';
  return { At: [++line, 1], Kind, [field]: name, Children, ...extra };
}

function composer(Components: Record<string, SavedNode>, Routes: Record<string, string[]> = {}): Composer {
  for (const [key, n] of Object.entries(Components)) n.File = key.split('#')[0];
  const page: Page<SavedNode> = {
    Graph: { Components, Routes, CSS: null, Assets: {} },
    Issues: null,
    Images: {},
    Code: {},
    Shots: {},
    Other: null,
    Diff: null,
    Mode: '',
  };
  return new Composer(hydrate(page).Graph);
}

/** Writes a tree as nested names, such as "main(h1,p)". */
function outline(c: Composer, views: View[]): string {
  return views
    .map((v) => {
      const kids = outline(c, c.kids(v));
      const name = (v.otherwise ? '!' : '') + (v.n.Expression || v.n.Tag);
      return kids ? `${name}(${kids})` : name;
    })
    .join(',');
}

const card = node('component', 'Card', [node('element', 'section', [node('expression', '{children}')])]);
const use = (Children: SavedNode[] = []) => node('instance', 'Card', Children, { Target: 'card.tsx#Card' });

test('JSX passed to a component fills its {children}', () => {
  const page = node('component', 'Page', [node('element', 'main', [use([node('text', 'oi')]), use()])]);
  const c = composer({ 'page.tsx#Page': page, 'card.tsx#Card': structuredClone(card) });
  assert.equal(outline(c, c.roots('page.tsx#Page')), 'Page(main(Card(section(oi)),Card(section)))');
});

test('layouts wrap the page of a route', () => {
  const layout = node('component', 'Layout', [node('element', 'body', [node('element', 'nav'), node('expression', 'children')])]);
  const page = node('component', 'Page', [node('element', 'main')]);
  const c = composer({ 'layout.tsx#Layout': layout, 'page.tsx#Page': page }, { '/': ['layout.tsx#Layout', 'page.tsx#Page'] });
  assert.equal(outline(c, c.roots('/')), 'Layout(body(nav,Page(main)))');
});

test('a component inside itself stops at the second time', () => {
  const loop = node('component', 'Loop', [node('element', 'div', [node('instance', 'Loop', [], { Target: 'a.tsx#Loop' })])]);
  const c = composer({ 'a.tsx#Loop': loop });
  assert.equal(outline(c, c.roots('a.tsx#Loop')), 'Loop(div(Loop))');
});

test('what follows an early return is the alternative', () => {
  const page = node('component', 'Page', [
    node('condition', '!ok', [node('element', 'p')], { Props: { return: 'jsx' } }),
    node('expression', '{/* nota */}'),
    node('element', 'main'),
  ]);
  const c = composer({ 'a.tsx#Page': page });
  assert.equal(outline(c, c.roots('a.tsx#Page')), 'Page(!ok(p),!main)');
});

test('hidden conditions give way to their content, and loops stay', () => {
  const page = node('component', 'Page', [
    node('condition', 'open', [node('element', 'b')]),
    node('expression', '{items.map(i => <li/>)}', [node('element', 'li')]),
    node('expression', '{wrap(<i/>)}', [node('element', 'i')]),
  ]);
  const c = composer({ 'a.tsx#Page': page });
  c.hidden.add('condition');
  assert.equal(outline(c, c.roots('a.tsx#Page')), 'Page(b,{items.map(i => <li/>)}(li),i)');
});
