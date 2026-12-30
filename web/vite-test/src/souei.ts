// Loads what `souei scan` wrote. Nothing here reads the original HTML.

export interface Resource {
  Kind: 'script' | 'stylesheet';
  /** Ran before the page had any element. */
  Head?: boolean;
  Props?: Record<string, string>;
  Text?: string;
}

export interface SoueiNode {
  Tag: string;
  Kind: string;
  /** Line, column, end line and end column in the source. */
  At: number[];
  Props?: Record<string, string>;
  Expression?: string;
  Target?: string;
  Children?: SoueiNode[];
  Data?: Record<string, unknown>;
  Resources?: Resource[];
}

interface Rule {
  File: string;
  Context?: string[];
  Selector: string;
  Rules: Record<string, string>;
}

interface Part {
  File: string;
  Components: Record<string, SoueiNode>;
}

// Globs, not imports: the map is generated, and a clean clone builds without it.
const parts = import.meta.glob<Part>('../souei-json/ui/components/**/*.json', { eager: true, import: 'default' });
const [styles = []] = Object.values(import.meta.glob<Rule[]>('../souei-json/ui/styles.json', { eager: true, import: 'default' }));

/** Every component, by its key: "file.html#Name". */
export const components: Record<string, SoueiNode> = {};
for (const { File, Components } of Object.values(parts)) {
  for (const [name, node] of Object.entries(Components)) components[`${File}#${name}`] = node;
}

/** Writes the rules of a file back as CSS. Neighbors in the same at-rule stay in one block. */
export function css(file: string): string {
  let out = '';
  let open: string[] = [];
  for (const { File, Context = [], Selector, Rules } of styles) {
    if (File !== file) continue;
    if (Context.join('\n') !== open.join('\n')) {
      out += '}'.repeat(open.length) + Context.map((c) => `${c}{`).join('');
      open = Context;
    }
    const declarations = Object.entries(Rules).map(([k, v]) => `${k}:${v}`);
    out += `${Selector}{${declarations.join(';')}}\n`;
  }
  return out + '}'.repeat(open.length);
}
