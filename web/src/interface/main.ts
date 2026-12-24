import { byId, plural } from '../shared/dom.ts';
import { compare } from './compare.ts';
import { problems } from './issues.ts';
import { draw, keyFromHash, openTab, show } from './navigation.ts';
import { index, page, pane, state } from './page.ts';
import { list, scopes } from './sidebar.ts';

if (page.Other) {
  compare(page.Other);
} else {
  const { routes, components } = index;
  byId('status').textContent = [
    plural(routes.length, 'rota', 'rotas'),
    plural(components.length, 'componente', 'componentes'),
    plural(problems.length, 'problema', 'problemas'),
  ].join(' · ');
  pane.search.oninput = list;
  scopes();
  if (![keyFromHash(), routes[0], components[0]].some((key) => key && show(key))) {
    list();
    draw();
  }
  if (page.Mode === 'validation') openTab('issues');
  addEventListener('hashchange', () => {
    const key = keyFromHash();
    if (key && key !== state.key) show(key);
  });
}
