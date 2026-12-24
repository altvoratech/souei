/** Finds a shortest path of imports between two files. */
export function findPath(from: string, to: string, importsOf: (path: string) => string[]): string[] | null {
  const previous = new Map<string, string | null>([[from, null]]);
  const queue = [from];
  for (const path of queue) {
    if (previous.has(to)) break;
    for (const next of importsOf(path)) {
      if (previous.has(next)) continue;
      previous.set(next, path);
      queue.push(next);
    }
  }
  if (!previous.has(to)) return null;
  const steps: string[] = [];
  for (let path: string | null | undefined = to; path; path = previous.get(path)) steps.push(path);
  return steps.reverse();
}
