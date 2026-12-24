import type { FileStructure } from '../types.ts';

export interface ListChange {
  added: string[];
  removed: string[];
}

export interface FileEntry {
  path: string;
  file: FileStructure;
}

export interface ChangedFile extends FileEntry {
  before: FileStructure;
  lines: number;
  exports: ListChange;
  imports: ListChange;
  signals: ListChange;
}

export interface Diff {
  added: FileEntry[];
  modified: ChangedFile[];
  roleChanged: ChangedFile[];
  removed: FileEntry[];
}

export type ChangeKind = keyof Diff;

function compareLists(before: string[] = [], after: string[] = []): ListChange {
  const a = new Set(before);
  const b = new Set(after);
  return { added: [...b].filter((x) => !a.has(x)), removed: [...a].filter((x) => !b.has(x)) };
}

function changed(...lists: ListChange[]): boolean {
  return lists.some((l) => l.added.length > 0 || l.removed.length > 0);
}

/** Compares the files of two saved versions. */
export function compareVersions(before: Record<string, FileStructure>, after: Record<string, FileStructure>): Diff {
  const diff: Diff = { added: [], modified: [], roleChanged: [], removed: [] };
  const paths = [...new Set([...Object.keys(before), ...Object.keys(after)])].sort();
  for (const path of paths) {
    const a = before[path];
    const b = after[path];
    if (!a) {
      diff.added.push({ path, file: b });
      continue;
    }
    if (!b) {
      diff.removed.push({ path, file: a });
      continue;
    }
    const entry: ChangedFile = {
      path,
      file: b,
      before: a,
      lines: b.lines - a.lines,
      exports: compareLists(a.exports, b.exports),
      imports: compareLists(a.importsInternal, b.importsInternal),
      signals: compareLists(a.signals, b.signals),
    };
    if (a.role !== b.role || (a.directive ?? '') !== (b.directive ?? '') || (a.route ?? '') !== (b.route ?? '')) {
      diff.roleChanged.push(entry);
    } else if (
      entry.lines ||
      changed(entry.exports, entry.imports, entry.signals) ||
      // Versions saved by old releases have no content hash.
      (a.digest && b.digest && a.digest !== b.digest)
    ) {
      diff.modified.push(entry);
    }
  }
  return diff;
}

export function count(diff: Diff): number {
  return diff.added.length + diff.modified.length + diff.roleChanged.length + diff.removed.length;
}

/** Keeps the entries that pass a test. Removed files belong to the version before. */
export function filterDiff(diff: Diff, keep: (entry: FileEntry, side: 'before' | 'after') => boolean): Diff {
  const after = (entry: FileEntry) => keep(entry, 'after');
  return {
    added: diff.added.filter(after),
    modified: diff.modified.filter(after),
    roleChanged: diff.roleChanged.filter(after),
    removed: diff.removed.filter((entry) => keep(entry, 'before')),
  };
}

/** Tells whether the content changed, and whether only in its line endings. */
export function contentChange({ before, file }: ChangedFile): 'none' | 'eol' | 'content' {
  if (!before.digest || !file.digest || before.digest === file.digest) return 'none';
  return (before.lfDigest ?? before.digest) === (file.lfDigest ?? file.digest) ? 'eol' : 'content';
}
