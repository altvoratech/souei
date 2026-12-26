/** Finds an element that the page always has. */
export function byId<T extends Element = HTMLElement>(id: string): T {
  const found = document.getElementById(id);
  if (!found) throw new Error(`missing element #${id}`);
  return found as Element as T;
}

type Kid = Node | string | null | undefined;

export function el<K extends keyof HTMLElementTagNameMap>(tag: K, cls = '', ...kids: Kid[]): HTMLElementTagNameMap[K] {
  const x = document.createElement(tag);
  if (cls) x.className = cls;
  x.append(...kids.filter((k): k is Node | string => k != null && k !== ''));
  return x;
}

export function button(text: string, onClick: () => void, cls = ''): HTMLButtonElement {
  const b = el('button', cls, text);
  b.type = 'button';
  b.onclick = onClick;
  return b;
}

export function plural(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`;
}

export function escapeHtml(value: unknown): string {
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

const payloads = new Map<string, unknown>();

/** Reads the JSON that Go puts in place of {{MAP_DATA}}, once. */
export function payload<T>(id: string): T {
  if (!payloads.has(id)) payloads.set(id, JSON.parse(byId(id).textContent));
  return payloads.get(id) as T;
}
