// The samples come from Go: see TestWebSamples in internal/cli/web_test.go. The type
// checker compares them with the declared types; the tests cover what types cannot say.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { hydrate as hydratePage, indexGraph, visit } from '../src/interface/graph.ts';
import { isExternal, label } from '../src/interface/labels.ts';
import type { Page, SavedNode } from '../src/interface/types.ts';
import { hydrate as hydrateMap } from '../src/map/hydrate.ts';
import type { SavedMap } from '../src/map/types.ts';
import interfaceSample from './samples/interface.json' with { type: 'json' };
import mapSample from './samples/map.json' with { type: 'json' };

const savedPage: Page<SavedNode> = interfaceSample;
const savedMap: SavedMap = mapSample;

test('older versions are rebuilt from the newer ones', () => {
  const { files, history } = hydrateMap(structuredClone(savedMap));
  const [first, second] = history?.commits ?? [];
  assert.ok('old.ts' in first.files && !('README.md' in first.files));
  assert.ok('README.md' in second.files && !('old.ts' in second.files));
  assert.deepEqual(first.files['app/page.tsx'], second.files['app/page.tsx']);
  assert.deepEqual(Object.keys(second.files).sort(), Object.keys(files).sort());
});

test('files get back the path and the empty lists', () => {
  const { files } = hydrateMap(structuredClone(savedMap));
  assert.equal(files['README.md'].path, 'README.md');
  assert.deepEqual(files['README.md'].importedBy, []);
  assert.deepEqual(files['scripts/build.ts'].buildEdges.map((e) => e.kind).sort(), ['entry', 'read']);
});

test('a JSON button belongs to its spec, not to an unresolved package', () => {
  const { Graph: graph } = hydratePage(structuredClone(savedPage));
  const key = 'app/toolbar.json#Spec';
  const button = graph.Components[key].Children[0];
  assert.equal(isExternal(button), false);
  assert.equal(label(button)[0], '<Button> Show tools');
  assert.equal(button.Props.$shown, 'true');
  assert.deepEqual(indexGraph(graph).routesOf.get(key), ['/']);
});

test('an HTML page keeps script data with its section, separate from the React route', () => {
  const { Graph: graph } = hydratePage(structuredClone(savedPage));
  const steps = 'guide.html#Steps';
  assert.deepEqual(indexGraph(graph).routesOf.get(steps), ['/guide.html']);
  assert.deepEqual(graph.Components[steps].Data?.steps, ['Coffee & tea']);
  assert.match(graph.Components['guide.html#Page'].Resources![0].Text!, /getElementById\("step"\)/);
});

test('every interface node knows its file, and issues point to nodes', () => {
  const page = hydratePage(structuredClone(savedPage));
  const { owner, routesOf } = indexGraph(page.Graph);
  for (const [key, component] of Object.entries(page.Graph.Components)) {
    visit(component, (n) => assert.equal(n.File, key.split('#')[0]));
  }
  const dynamic = page.Issues?.find((d) => d.Level === 'UNRESOLVED');
  assert.equal(owner.get(dynamic?.At ?? ''), 'app/page.tsx#Page');
  assert.deepEqual(routesOf.get('packages/ui/src/button.tsx#Button'), ['/']);
});
