import { escapeHtml, plural } from '../../shared/dom.ts';
import { project } from '../project.ts';
import { count, type ChangeKind, type Diff } from './diff.ts';

const KINDS: [kind: ChangeKind, title: string, color: string][] = [
  ['added', 'Criados', 'green'],
  ['modified', 'Modificados', 'blue'],
  ['roleChanged', 'Mudança de papel', 'purple'],
  ['removed', 'Removidos', 'red'],
];

/** The package that holds a file or, outside of packages, its first folder. */
export function areaOf(path: string): string {
  if (!path.includes('/')) return '.';
  let dir = path.slice(0, path.lastIndexOf('/'));
  while (dir.includes('/') && !Object.hasOwn(project.workspaces, dir)) dir = dir.slice(0, dir.lastIndexOf('/'));
  return dir;
}

export function hasArea(diff: Diff, area: string): boolean {
  return KINDS.some(([kind]) => diff[kind].some((entry) => areaOf(entry.path) === area));
}

/** Bars with the number of changes by area, which filter the list when clicked. */
export function areasHtml(diff: Diff, selected: string): string {
  const total = count(diff);
  if (!total) return '';
  const areas = new Map<string, { total: number } & Record<ChangeKind, number>>();
  for (const [kind] of KINDS) {
    for (const { path } of diff[kind]) {
      const name = areaOf(path);
      const area = areas.get(name) ?? { total: 0, added: 0, modified: 0, roleChanged: 0, removed: 0 };
      areas.set(name, area);
      area[kind]++;
      area.total++;
    }
  }
  const rows = [...areas].sort(([a, x], [b, y]) => y.total - x.total || a.localeCompare(b));
  const largest = rows[0][1].total;
  const buttons = rows.map(([name, area]) => {
    const label = escapeHtml(name === '.' ? 'Raiz do projeto' : name);
    const details = KINDS.map(([kind, title]) => `${title}: ${area[kind]}`).join(' · ');
    const bars = KINDS.map(([kind, , color]) => `<em style="--kind:var(--${color});width:${(100 * area[kind]) / largest}%"></em>`);
    return `<button type="button" data-area="${escapeHtml(name)}" aria-pressed="${name === selected}"
          title="${details}" aria-label="${label} · ${details}">
          <span>${label}</span><i>${bars.join('')}</i><b>${area.total}</b></button>`;
  });
  const legend = KINDS.map(([kind, title, color]) => `<span style="--kind:var(--${color})">${title} · ${diff[kind].length}</span>`);
  return `<section class="changes"><div class="changes-title"><h2>Onde o projeto mudou</h2>
        ${selected ? '<button type="button" data-area="">Ver todas as áreas</button>' : ''}</div>
        <p>${plural(total, 'arquivo', 'arquivos')} em ${plural(rows.length, 'área', 'áreas')} · Selecione uma barra para filtrar a lista.</p>
        <div class="changes-list">${buttons.join('')}</div><div class="changes-legend">${legend.join('')}</div></section>`;
}
