import { byId, escapeHtml, plural } from '../shared/dom.ts';
import { inspectFile } from './file.ts';
import { findPath } from './paths.ts';
import { project } from './project.ts';
import { roleName } from './roles.ts';
import { state } from './state.ts';
import { openTab } from './tabs.ts';

const form = byId<HTMLFormElement>('trace-form');
const inputs = { from: byId<HTMLInputElement>('trace-from'), to: byId<HTMLInputElement>('trace-to') };
const result = byId('trace-result');
const options = byId('trace-options');
const paths = Object.keys(project.files);

/** Names a link that is not a common import, such as a build entry. */
export function edgeLabel(from: string, to: string): string {
  const edge = project.files[from].buildEdges.find((e) => e.path === to);
  if (!edge) return '';
  if (edge.kind === 'generated') return `Generator of ${edge.output}`;
  if (edge.kind === 'component') return 'Auto-imported component';
  return edge.kind === 'entry' ? 'Build entry' : 'File read';
}

const EXAMPLE_ORDER = ['generated', 'entry', 'read'];

function renderExamples(): void {
  const edges = paths
    .flatMap((from) => project.files[from].buildEdges.map(({ path, kind }) => ({ from, path, kind })))
    .filter((edge) => edge.kind !== 'component')
    .sort((a, b) => EXAMPLE_ORDER.indexOf(a.kind) - EXAMPLE_ORDER.indexOf(b.kind));
  if (!edges.length) {
    result.innerHTML = '<p>You can also set the source and destination from the file inspector.</p>';
    return;
  }
  const cards = edges.map(
    ({ from, path }) => `<button class="trace-card" data-from="${escapeHtml(from)}" data-to="${escapeHtml(path)}">
          <span class="edge-label">${escapeHtml(edgeLabel(from, path))}</span>${escapeHtml(from)}<strong>→ ${escapeHtml(path)}</strong></button>`,
  );
  result.innerHTML = `<h2>Reads and build · ${edges.length}</h2>
        <p>Choose a detected link to start. You can change the destination and keep exploring.</p>${cards.join('')}`;
}

export function renderTrace(): void {
  const from = inputs.from.value;
  const to = inputs.to.value;
  if (!from || !to) {
    renderExamples();
    return;
  }
  const unknown = [from, to].find((name) => !Object.hasOwn(project.files, name));
  if (unknown !== undefined) {
    result.textContent = `File not found: ${unknown}. Select a path from the list.`;
    return;
  }
  const steps = findPath(from, to, (path) => project.files[path].importsInternal);
  if (!steps) {
    result.innerHTML =
      '<p>No path detected in this direction. Use “Swap” to check the opposite one.</p>';
    return;
  }
  const items = steps.map((path, i) => {
    const file = project.files[path];
    const label = i ? edgeLabel(steps[i - 1], path) || 'Dependency' : 'Source';
    return `<li><button type="button" class="trace-card" data-step="${escapeHtml(path)}" aria-pressed="${path === state.selected}">
            <span class="edge-label">${escapeHtml(label)}</span><strong>${escapeHtml(path)}</strong>
            <small>${escapeHtml(roleName(file.role))} · ${plural(file.lines, 'line', 'lines')} · ${plural(file.importedBy.length, 'consumer', 'consumers')}</small>
          </button></li>`;
  });
  const count = steps.length - 1;
  const title = count ? plural(count, 'link', 'links') : 'Same file';
  result.innerHTML = `<h2>${title}</h2><ol class="trace-list">${items.join('')}</ol>`;
}

/** Fills one end of the path with a file and opens the tab. */
export function useInTrace(path: string, end: 'from' | 'to'): void {
  inputs[end].value = path;
  openTab('trace', false);
  if (!inputs.from.value) inputs.from.focus();
  else if (!inputs.to.value) inputs.to.focus();
}

function suggest(input: HTMLInputElement): void {
  const q = input.value.toLowerCase();
  options.innerHTML = paths
    .filter((path) => path.toLowerCase().includes(q))
    .slice(0, 40)
    .map((path) => `<option value="${escapeHtml(path)}"></option>`)
    .join('');
}

export function setupTrace(): void {
  for (const input of Object.values(inputs)) {
    input.onfocus = () => suggest(input);
    input.oninput = () => {
      suggest(input);
      result.textContent = '';
    };
  }
  form.onsubmit = (e) => {
    e.preventDefault();
    renderTrace();
  };
  form.onreset = renderExamples;
  byId('trace-swap').onclick = () => {
    [inputs.from.value, inputs.to.value] = [inputs.to.value, inputs.from.value];
    renderTrace();
  };
  result.onclick = (e) => {
    const card = (e.target as Element).closest('button');
    if (!card) return;
    const { from, to, step } = card.dataset;
    if (from && to) {
      inputs.from.value = from;
      inputs.to.value = to;
      renderTrace();
      form.scrollIntoView({ block: 'center' });
    }
    state.selected = step ?? from ?? '';
    for (const b of result.querySelectorAll<HTMLElement>('[data-step]')) {
      b.setAttribute('aria-pressed', String(b.dataset.step === state.selected));
    }
    inspectFile(project.files[state.selected]);
  };
}
