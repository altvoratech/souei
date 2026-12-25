import { button, el } from '../shared/dom.ts';
import { goNode } from './navigation.ts';
import { index, page, pane } from './page.ts';
import type { Issue } from './types.ts';

// Unresolved items say where static analysis stops. Only the others need action.
const all = page.Issues ?? [];
export const problems = all.filter((d) => d.Level !== 'UNRESOLVED');
const limits = all.filter((d) => d.Level === 'UNRESOLVED');

function groupName({ Message }: Issue): string {
  if (Message === 'dynamic') return 'dynamic asset';
  if (Message === 'external') return 'external asset';
  return Message.split(': ')[0];
}

function item(d: Issue, withLevel: boolean): HTMLElement {
  const colon = d.Message.indexOf(': ');
  const parts = [d.At];
  if (colon >= 0) parts.push(d.Message.slice(colon + 2));
  if (withLevel) parts.push(d.Level);
  const text = parts.join(' · ');
  return index.owner.has(d.At) ? button(text, () => goNode(d.At), 'link') : el('div', 'muted', text);
}

function show(list: Issue[], open: boolean): void {
  const groups = [...Map.groupBy(list, groupName)].sort((a, b) => b[1].length - a[1].length);
  for (const [name, items] of groups) {
    const details = el('details', '', el('summary', '', `${name} (${items.length})`));
    // Large groups only become elements when opened.
    let filled = false;
    const fill = () => {
      if (filled) return;
      filled = true;
      details.append(...items.map((d) => item(d, open)));
    };
    details.ontoggle = () => {
      if (details.open) fill();
    };
    if (open) {
      fill();
      details.open = true;
    }
    pane.canvas.append(details);
  }
}

export function diagnostics(): void {
  const { canvas } = pane;
  canvas.append(el('h3', '', `Problems (${problems.length})`));
  if (problems.length) show(problems, true);
  else canvas.append(el('p', 'empty', 'PASS · No problems found.'));
  if (!limits.length) return;
  canvas.append(
    el(
      'div',
      'section',
      el('h3', '', `Limits of static analysis (${limits.length})`),
      el('p', 'empty', 'Common in React. They depend on data or external packages and do not mean an error.'),
    ),
  );
  show(limits, false);
}
