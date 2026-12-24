import { button, byId, el, plural } from '../shared/dom.ts';
import { inspect, table } from './inspector.ts';
import { label } from './labels.ts';
import { page, pane } from './page.ts';
import type { Difference, Page, UINode } from './types.ts';

function outline(n: UINode): HTMLElement {
  const title = [label(n)[0], n.InferredRegion, n.Composition].filter(Boolean).join(' · ');
  const box = el('div', 'box', el('b', '', title));
  box.dataset.region = n.InferredRegion || '';
  box.onclick = (e) => {
    e.stopPropagation();
    inspect(n);
  };
  box.append(...n.Children.map(outline));
  return box;
}

function fill(box: HTMLElement, data: Page, name: string, viewport: string): void {
  box.replaceChildren(el('h3', '', name));
  const shot = data.Shots[viewport];
  if (!shot) {
    box.append(...Object.values(data.Graph.Components).map(outline));
    return;
  }
  const img = el('img', 'shot');
  img.src = `data:image/png;base64,${shot.PNG}`;
  box.append(img);
}

/** Shows two interfaces side by side, or one over the other. */
export function compare(other: Page): void {
  const { canvas, tabs, tree, info } = pane;
  const differences = page.Diff ?? [];
  byId('bar').remove();
  byId('status').textContent = `Referência → destino · ${plural(differences.length, 'divergência', 'divergências')}`;

  const left = el('section');
  const right = el('section');
  Object.assign(canvas.style, { position: 'relative', display: 'grid', gap: '14px', alignContent: 'start' });
  canvas.append(left, right);

  const slider = el('input');
  slider.type = 'range';
  slider.value = '50';
  slider.setAttribute('aria-label', 'Posição da sobreposição');
  let overlay = false;
  const arrange = () => {
    right.style.cssText = overlay
      ? `position:absolute;inset:0;background:var(--bg);clip-path:inset(0 0 0 ${slider.value}%)`
      : '';
    canvas.style.gridTemplateColumns = overlay ? '100%' : '1fr 1fr';
  };
  slider.oninput = arrange;
  const mode = button('Sobrepor', () => {
    overlay = !overlay;
    mode.textContent = overlay ? 'Lado a lado' : 'Sobrepor';
    arrange();
  });
  arrange();
  tabs.replaceChildren(mode, slider);

  const viewport = el('select');
  const refresh = () => {
    fill(left, page, 'Referência', viewport.value);
    fill(right, other, 'Destino', viewport.value);
  };
  for (const v of Object.keys(page.Shots)) viewport.add(new Option(v, v));
  if (viewport.options.length) tabs.append(viewport);
  viewport.onchange = refresh;
  refresh();

  const open = (d: Difference) => {
    info.replaceChildren(
      el('h2', '', d.Key),
      table([
        ['Gravidade', d.Severity],
        ['Esperado', d.Expected],
        ['Observado', d.Observed],
      ]),
    );
    // Keys start with the viewport or the region, as in "hero.columns".
    const [target] = d.Key.split('.');
    if (page.Shots[target]) {
      viewport.value = target;
      refresh();
    }
    for (const side of [left, right]) {
      const match = [...side.querySelectorAll<HTMLElement>('[data-region]')].find((x) => x.dataset.region === target);
      if (!match) continue;
      match.style.outline = '2px solid var(--accent)';
      match.scrollIntoView({ block: 'nearest' });
    }
  };
  tree.append(...differences.map((d) => button(`${d.Severity} · ${d.Key}`, () => open(d), 'item')));
}
