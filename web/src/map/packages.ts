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
    '<h2>Local packages</h2><p>Select a package to see its direct links. Path references include scripts, infrastructure and workflows.</p>' +
    '<table><thead><tr><th>Package</th><th>Files</th><th>MiB</th><th>Depends on</th><th>Used by</th><th>References</th></tr></thead>' +
    `<tbody>${rows.join('')}</tbody></table>${rows.length ? '' : '<p>No packages found.</p>'}`;
  for (const b of pane.querySelectorAll<HTMLElement>('[data-package]')) {
    b.onclick = () => inspectPackage(b.dataset.package ?? '');
  }
}
