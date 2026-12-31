import { byId, plural } from '../shared/dom.ts';
import { setupTheme } from '../shared/theme.ts';
import { openFirst, summary } from './app.ts';
import { compare } from './compare.ts';
import { problems } from './issues.ts';
import { keyFromHash, openTab, show } from './navigation.ts';
import { index, page, pane, state } from './page.ts';
import { list } from './sidebar.ts';

setupTheme();
if (page.Other) {
  compare(page.Other);
} else {
  byId('status').textContent = `${summary(index)} · ${plural(problems.length, 'problem', 'problems')}`;
  pane.search.oninput = list;
  openFirst();
  if (page.Mode === 'validation') openTab('issues');
  addEventListener('hashchange', () => {
    const key = keyFromHash();
    if (key && key !== state.key) show(key);
  });
}
