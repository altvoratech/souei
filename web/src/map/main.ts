import { byId } from '../shared/dom.ts';
import { renderChips } from './filters.ts';
import { versions } from './history/versions.ts';
import { renderMindMap, setupMindMap } from './mindmap/index.ts';
import { openAll, project } from './project.ts';
import { state } from './state.ts';
import { openTab, renderTab, setupTabs, syncHeaderHeight, tabFromHash } from './tabs.ts';
import { setupTrace } from './trace.ts';
import { renderTree } from './tree.ts';

const { meta, workspaces } = project;
const packages = Object.keys(workspaces).length;

document.title += ` · ${meta.project}`;
byId('project-title').textContent = `Mapa de Diretórios · ${meta.project}`;
byId('project-meta').textContent = [
  `${meta.totals.files} arquivos`,
  `${meta.totals.lines.toLocaleString('pt-BR')} linhas`,
  `${packages} pacotes`,
  ...(meta.commit ? [meta.commit.slice(0, 10)] : []),
  `gerado em ${new Date(meta.generatedAt).toLocaleString('pt-BR')}`,
].join(' · ');
byId('tab-btn-history').textContent = `Histórico / Diff (${versions.length})`;

addEventListener('resize', () => {
  syncHeaderHeight();
  if (state.tab === 'mindmap') renderMindMap(false);
});
byId<HTMLInputElement>('search-input').oninput = (e) => {
  state.search = (e.target as HTMLInputElement).value;
  renderTab(true);
};
byId('btn-expand').onclick = () => {
  openAll(state.open);
  renderTab(true);
};
byId('btn-collapse').onclick = () => {
  state.open.clear();
  state.open.add('.');
  renderTab(true);
};
setupTabs();
setupTrace();
setupMindMap();

renderChips();
syncHeaderHeight();
const tab = tabFromHash() ?? (!location.hash && packages > 1 ? 'packages' : 'tree');
if (tab === 'tree') renderTree();
else openTab(tab, tab === 'mindmap');
