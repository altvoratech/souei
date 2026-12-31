// What internal/project and internal/history send. test/contract.test.ts checks these
// types against real output.

import type { Page, SavedNode } from '../interface/types.ts';

export interface BuildEdge {
  path: string;
  /** "read", "entry", "generated" or "component", which the framework imports by itself. */
  kind: string;
  output?: string;
}

/** A file as saved: the path and empty lists are omitted. */
export interface SavedFile {
  path?: string;
  bytes: number;
  workspace?: string;
  role: string;
  lines: number;
  exports?: string[];
  importsInternal?: string[];
  importsExternal?: string[];
  importsUnresolved?: string[];
  importedBy?: string[];
  buildEdges?: BuildEdge[];
  signals?: string[];
  orphan?: boolean;
}

export type SourceFile = Required<Omit<SavedFile, 'workspace'>> & { workspace?: string };

export interface Workspace {
  name: string;
  files: number;
  bytes: number;
  /** Kinds of dependency by package folder. */
  dependencies: Record<string, string[]>;
  usedBy: string[];
  references: string[];
}

export interface Totals {
  files: number;
  bytes: number;
  lines: number;
  unresolved: number;
}

/** The structure of a file in a saved version. */
export interface FileStructure {
  role: string;
  route?: string;
  directive?: string;
  lines: number;
  exports?: string[];
  importsInternal?: string[];
  signals?: string[];
  /** Hash of the content, and of the content with LF line endings when it differs. */
  digest?: string;
  lfDigest?: string;
}

/** A recorded pass over the project: a scan or an imported commit. */
export interface Stamp {
  id: number;
  returnTo?: number;
  imported?: boolean;
  hash: string;
  contentHash?: string;
  note?: string;
  timestamp: string;
  commit?: string;
  subject?: string;
}

/** What a version keeps of a route, a component or a group of CSS tokens. */
export interface InterfaceElement {
  /** "route", "component" or "tokens". */
  kind: string;
  uses?: string[];
  nodes?: number;
  tokens?: Partial<Record<string, string>>;
  hash?: string;
}

/** With delta, files and absent hold only what differs from the next saved version. */
export interface SavedSnapshot extends Stamp {
  totals: Totals;
  delta?: boolean;
  absent?: string[];
  /** The files are those of the map, and only the digests come here. */
  current?: boolean;
  files?: Record<string, Partial<FileStructure>>;
  interface?: { absent?: string[]; elements?: Record<string, InterfaceElement> };
}

export interface Snapshot extends Stamp {
  totals: Totals;
  files: Record<string, FileStructure>;
  /** Absent in versions saved up to 0.1.1. */
  interface?: Record<string, InterfaceElement>;
}

export interface History<S = Snapshot> {
  snapshots: S[] | null;
  commits?: S[];
  journal?: Stamp[];
  status: string;
}

export interface ProjectMap<F = SourceFile, S = Snapshot> {
  meta: { project: string; generatedAt: string; commit?: string; totals: Totals };
  files: Record<string, F>;
  workspaces: Record<string, Workspace>;
  history?: History<S>;
  /** Absent when the project has no React components or CSS. */
  interface?: Page<SavedNode>;
}

export type SavedMap = ProjectMap<SavedFile, SavedSnapshot>;
