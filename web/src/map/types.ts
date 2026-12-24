// What internal/project and internal/history send. test/contract.test.ts checks these
// types against real output.

export interface BuildEdge {
  path: string;
  /** "read", "entry" or "generated". */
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

/** With delta, files and absent hold only what differs from the next saved version. */
export interface SavedSnapshot extends Stamp {
  totals: Totals;
  delta?: boolean;
  absent?: string[];
  files?: Record<string, FileStructure>;
}

export interface Snapshot extends Stamp {
  totals: Totals;
  files: Record<string, FileStructure>;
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
}

export type SavedMap = ProjectMap<SavedFile, SavedSnapshot>;
