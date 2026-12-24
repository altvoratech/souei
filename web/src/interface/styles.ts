import { el } from '../shared/dom.ts';
import { table } from './inspector.ts';
import { graph, pane } from './page.ts';

function swatch(value: string): HTMLElement | null {
  if (!CSS.supports('color', value) || /var\(/.test(value)) return null;
  const s = el('span', 'swatch');
  s.style.background = value;
  return s;
}

/** Lists CSS variables and fonts by rule. */
export function styles(): void {
  let shown = 0;
  for (const rule of graph.CSS ?? []) {
    const tokens = Object.entries(rule.Rules).filter(([k]) => k.startsWith('--') || k === 'font-family');
    if (!tokens.length) continue;
    const details = el(
      'details',
      '',
      el(
        'summary',
        '',
        `${rule.Selector} (${tokens.length}) `,
        ...(rule.Context ?? []).map((c) => el('span', 'badge b-amber', c)),
        ' ',
        el('span', 'muted', `${rule.File}:${rule.Line}`),
      ),
      table(tokens.map(([k, v]) => [k, el('span', '', swatch(v), v)])),
    );
    details.open = shown < 3;
    shown++;
    pane.canvas.append(details);
  }
  if (!shown) pane.canvas.append(el('p', 'empty', 'Nenhum token de CSS encontrado.'));
}
