import type { FileStructure, ProjectMap, SavedMap, SavedSnapshot } from './types.ts';

/** Rebuilds a version from the one saved after it. */
function restore(snapshot: SavedSnapshot, next: Record<string, FileStructure> = {}): void {
  if (snapshot.delta) {
    const files = { ...next };
    for (const path of snapshot.absent ?? []) delete files[path];
    snapshot.files = Object.assign(files, snapshot.files);
    delete snapshot.delta;
    delete snapshot.absent;
  }
  snapshot.files ??= {};
}

/** Restores the fields and versions that the saved form shortens, in place. */
export function hydrate(saved: SavedMap): ProjectMap {
  for (const [path, f] of Object.entries(saved.files)) {
    f.path ||= path;
    f.exports ||= [];
    f.importsInternal ||= [];
    f.importsExternal ||= [];
    f.importsUnresolved ||= [];
    f.importedBy ||= [];
    f.buildEdges ||= [];
    f.signals ||= [];
    f.orphan ||= false;
  }
  if (saved.history) {
    const { snapshots, commits = [] } = saved.history;
    // Each list goes from the oldest to the newest; commits continue in the scans.
    const newest = snapshots?.at(-1);
    let next: SavedSnapshot | undefined;
    for (const s of snapshots?.toReversed() ?? []) {
      restore(s, next?.files);
      next = s;
    }
    next = newest;
    for (const c of commits.toReversed()) {
      restore(c, next?.files);
      next = c;
    }
  }
  return saved as ProjectMap;
}
