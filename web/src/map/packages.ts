import { byId, escapeHtml } from '../shared/dom.ts';
import { query } from './filters.ts';
import { inspectPackage } from './folder.ts';
import { project } from './project.ts';

export function renderPackages(): void {
  const pane = byId('packages-pane');
  const q = query();
  const rows = Object.entries(project.workspaces)
    .filter(([dir, w]) => `${dir} ${w.name}`.toLowerCase().includes(q))
    .map(([dir, w]) => {
      const cells = [
        `<button type="button" data-package="${escapeHtml(dir)}">${escapeHtml(w.name)}</button><br><span class="muted">${escapeHtml(dir)}</span>`,
        w.files,
        (w.bytes / 1048576).toFixed(2),
        Object.keys(w.dependencies).length,
        w.usedBy.length,
        w.references.length,
      ];
      return `<tr>${cells.map((c) => `<td>${c}</td>`).join('')}</tr>`;
    });
  pane.innerHTML =
    '<h2>Pacotes locais</h2><p>Selecione um pacote para ver os vínculos diretos. As referências de caminho incluem scripts, infraestrutura e workflows.</p>' +
    '<table><thead><tr><th>Pacote</th><th>Arquivos</th><th>MiB</th><th>Depende de</th><th>Usado por</th><th>Referências</th></tr></thead>' +
    `<tbody>${rows.join('')}</tbody></table>${rows.length ? '' : '<p>Nenhum pacote encontrado.</p>'}`;
  for (const b of pane.querySelectorAll<HTMLElement>('[data-package]')) {
    b.onclick = () => inspectPackage(b.dataset.package ?? '');
  }
}
