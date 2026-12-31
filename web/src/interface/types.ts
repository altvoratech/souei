// What internal/ui/page sends. test/contract.test.ts checks these types against real output.

export type Attributes = Record<string, string>;

/** Declarative nodes keep expressions alongside their initial display values. */
type Props = Attributes & {
  $data?: string;
  $inference?: string;
  $id?: string;
  $visible?: string;
  $shown?: string;
  $on?: string;
  [key: `$expr.${string}`]: string;
};

/** A node as saved: files, IDs and empty fields that follow from the tree are omitted. */
export interface SavedNode {
  ID?: string;
  File?: string;
  /** Line, column, end line and end column. */
  At: number[];
  Tag?: string;
  Kind?: string;
  Props?: Partial<Props>;
  Style?: Partial<Attributes>;
  Expression?: string;
  Target?: string;
  InferredRegion?: string;
  Composition?: string;
  Children?: SavedNode[];
  /** What the scripts of an HTML page declare for this component, by name. */
  Data?: Record<string, unknown>;
  /** The scripts and stylesheets that an HTML page loads, in order. */
  Resources?: { Kind: string; Head?: boolean; Props?: Partial<Attributes>; Text?: string }[];
}

export interface UINode extends SavedNode {
  ID: string;
  File: string;
  Tag: string;
  Kind: string;
  Props: Props;
  Style: Attributes;
  Expression: string;
  Children: UINode[];
}

export interface CSSRule {
  File: string;
  Line: number;
  Context?: string[];
  Selector: string;
  /** Only applies to the components of its own file. */
  Scoped?: boolean;
  Rules: Attributes;
}

export interface Issue {
  Level: string;
  At: string;
  Message: string;
}

export interface Difference {
  Severity: string;
  Key: string;
  Expected: string;
  Observed: string;
}

export interface Graph<N = UINode> {
  Components: Record<string, N>;
  Routes: Record<string, string[]>;
  CSS: CSSRule[] | null;
  Assets: Attributes;
}

export interface Page<N = UINode> {
  Graph: Graph<N>;
  Issues: Issue[] | null;
  /** Data URLs by "file → src". */
  Images: Attributes;
  /** Source code by node ID. */
  Code: Attributes;
  Shots: Record<string, { PNG: string }>;
  Other: Page<N> | null;
  Diff: Difference[] | null;
  Mode: string;
}
