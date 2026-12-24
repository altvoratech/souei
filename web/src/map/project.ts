import { payload } from '../shared/dom.ts';
import { hydrate } from './hydrate.ts';
import { roleName } from './roles.ts';
import type { SavedMap, SourceFile } from './types.ts';

export const project = hydrate(payload<SavedMap>('project-map-data'));

export interface FileNode {
  type: 'file';
  name: string;
  path: string;
  file: SourceFile;
}

export interface Folder {
  type: 'dir';
  name: string;
  path: string;
  children: TreeNode[];
  stats: { files: number; lines: number; bytes: number; roles: Record<string, number> };
}

export type TreeNode = FileNode | Folder;

const folders = new Map<string, Folder>();

function parentOf(path: string): string {
  const slash = path.lastIndexOf('/');
  return slash < 0 ? '.' : path.slice(0, slash);
}

function folder(path: string): Folder {
  let found = folders.get(path);
  if (!found) {
    found = {
      type: 'dir',
      name: path === '.' ? project.meta.project : path.slice(path.lastIndexOf('/') + 1),
      path,
      children: [],
      stats: { files: 0, lines: 0, bytes: 0, roles: {} },
    };
    folders.set(path, found);
    if (path !== '.') folder(parentOf(path)).children.push(found);
  }
  return found;
}

/** The whole project as folders, with "." at the top. */
export const root = folder('.');
for (const file of Object.values(project.files)) {
  const { path } = file;
  folder(parentOf(path)).children.push({ type: 'file', name: path.slice(path.lastIndexOf('/') + 1), path, file });
  for (let dir = path; dir !== '.'; ) {
    dir = parentOf(dir);
    const { stats } = folder(dir);
    stats.files++;
    stats.lines += file.lines;
    stats.bytes += file.bytes;
    stats.roles[file.role] = (stats.roles[file.role] ?? 0) + 1;
  }
}
for (const f of folders.values()) {
  f.children.sort((a, b) => a.type.localeCompare(b.type) || a.name.localeCompare(b.name));
}

export function findFolder(path: string): Folder | undefined {
  return folders.get(path);
}

/** Adds the folders that lead to a path. */
export function openAncestors(open: Set<string>, path: string): void {
  open.add('.');
  for (let dir = parentOf(path); dir !== '.'; dir = parentOf(dir)) open.add(dir);
}

export function openAll(open: Set<string>, node: TreeNode = root): void {
  if (node.type === 'file') return;
  open.add(node.path);
  for (const child of node.children) openAll(open, child);
}

/** Everything about a file that the search looks at, in lower case. */
export function searchText(file: SourceFile): string {
  return [
    file.path,
    roleName(file.role),
    (file.workspace && project.workspaces[file.workspace]?.name) || '',
    ...file.importsUnresolved,
    ...file.buildEdges.map((edge) => edge.output ?? ''),
    ...file.exports,
    ...file.signals,
    ...file.importsInternal,
    ...file.importsExternal,
  ]
    .join(' ')
    .toLowerCase();
}
