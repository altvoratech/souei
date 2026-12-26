import type { FileStructure, ProjectMap, SavedFile, SavedMap, SavedSnapshot, Snapshot } from './types.ts';

/** Applies to a version what makes it into the one before. */
function rebuild<T>(next: Record<string, T> = {}, absent: string[] = [], entries: Record<string, T> = {}): Record<string, T> {
  const out = { ...next };
  for (const key of absent) delete out[key];
  return Object.assign(out, entries);
}

/** Rebuilds a version from the one saved after it. */
function restore(saved: SavedSnapshot, next: Snapshot | undefined, live: Record<string, SavedFile>): Snapshot {
  const { delta, absent, current, files = {}, interface: elements, ...stamp } = saved;
  let entries = files as Record<string, FileStructure>;
  if (current) {
    entries = Object.fromEntries(
      Object.entries(files).map(([path, digests]) => {
        const { role, lines, exports, importsInternal, signals } = live[path];
        return [path, { role, exports, importsInternal, signals, ...digests, lines }];
      }),
    );
  }
  const version: Snapshot = { ...stamp, files: delta ? rebuild(next?.files, absent, entries) : entries };
  if (elements) version.interface = rebuild(delta ? next?.interface : {}, elements.absent, elements.elements);
  return version;
}

/** Restores the fields and versions that the saved form shortens. */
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
    const { history } = saved;
    // Each list goes from the oldest to the newest; commits continue in the scans.
    const chain = (list: SavedSnapshot[], next?: Snapshot): Snapshot[] => {
      const out: Snapshot[] = [];
      for (const s of list.toReversed()) {
        next = restore(s, next, saved.files);
        out.unshift(next);
      }
      return out;
    };
    const snapshots = chain(history.snapshots ?? []);
    const commits = chain(history.commits ?? [], snapshots.at(-1));
    return { ...saved, history: { ...history, snapshots, commits } } as ProjectMap;
  }
  return saved as ProjectMap;
}
