import assert from 'node:assert/strict';
import { test } from 'node:test';
import { compareVersions, contentChange, count, filterDiff } from '../src/map/history/diff.ts';
import { findPath } from '../src/map/paths.ts';
import type { FileStructure } from '../src/map/types.ts';

const file = (extra: Partial<FileStructure> = {}): FileStructure => ({ role: 'module', lines: 1, digest: 'a', ...extra });

test('each file falls in a single group', () => {
  const diff = compareVersions(
    { same: file(), gone: file(), role: file(), edited: file(), imports: file({ importsInternal: ['x'] }) },
    { same: file(), new: file(), role: file({ role: 'test', lines: 9 }), edited: file({ digest: 'b' }), imports: file({ importsInternal: ['y'] }) },
  );
  assert.deepEqual(diff.added.map((x) => x.path), ['new']);
  assert.deepEqual(diff.removed.map((x) => x.path), ['gone']);
  assert.deepEqual(diff.roleChanged.map((x) => x.path), ['role']);
  assert.deepEqual(diff.modified.map((x) => x.path), ['edited', 'imports']);
  assert.deepEqual(diff.modified[1].imports, { added: ['y'], removed: ['x'] });
});

test('versions without a content hash only compare the structure', () => {
  const old = file({ digest: undefined });
  assert.equal(count(compareVersions({ a: old }, { a: file({ digest: 'b' }) })), 0);
});

test('a change of line endings is not a change of content', () => {
  const crlf = file({ digest: 'crlf', lfDigest: 'a' });
  const [entry] = compareVersions({ a: file() }, { a: crlf }).modified;
  assert.equal(contentChange(entry), 'eol');
  const [edited] = compareVersions({ a: file() }, { a: file({ digest: 'crlf', lfDigest: 'b' }) }).modified;
  assert.equal(contentChange(edited), 'content');
});

test('removed files are filtered by the version that has them', () => {
  const diff = compareVersions({ gone: file() }, { new: file() });
  assert.deepEqual(filterDiff(diff, (_, side) => side === 'before'), { ...diff, added: [] });
});

test('the path between files is a shortest one, and cycles end', () => {
  const imports: Record<string, string[]> = { a: ['b', 'c'], b: ['a', 'd'], c: ['e'], d: ['e'], e: ['a'] };
  const find = (from: string, to: string) => findPath(from, to, (p) => imports[p] ?? []);
  assert.deepEqual(find('a', 'e'), ['a', 'c', 'e']);
  assert.deepEqual(find('a', 'a'), ['a']);
  assert.equal(find('a', 'nada'), null);
});
