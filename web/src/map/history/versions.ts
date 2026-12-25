import { project } from '../project.ts';
import type { Snapshot } from '../types.ts';

export const commits: Snapshot[] = project.history?.commits ?? [];
export const scans: Snapshot[] = project.history?.snapshots ?? [];
/** Imported commits and then scans, each from the oldest to the newest. */
export const versions: Snapshot[] = [...commits, ...scans];

export const current = Math.max(0, versions.length - 1);
/** Position of the imported commit that the project is on, or -1. */
export const head = commits.findIndex((s) => s.commit === project.meta.commit);

// A clean first scan can have the same structure as HEAD.
const previous = versions.findLastIndex((s) => {
  const now = versions[current];
  return s.hash !== now.hash || (s.contentHash && now.contentHash && s.contentHash !== now.contentHash);
});
/** The last version that differs from the current one. */
export const base = previous >= 0 ? previous : Math.max(0, current - 1);

export function versionLabel(i: number): string {
  if (i < commits.length) return `Git · ${versions[i].commit?.slice(0, 8)}`;
  return `Scan #${versions[i].id}${i === current ? ' · current' : ''}`;
}

export function shortDate(timestamp: string): string {
  return new Date(timestamp).toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' });
}
