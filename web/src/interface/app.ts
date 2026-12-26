import { plural } from '../shared/dom.ts';
import type { Index } from './graph.ts';
import { draw, keyFromHash, show } from './navigation.ts';
import { index } from './page.ts';
import { list, scopes } from './sidebar.ts';

export function summary({ routes, components }: Index): string {
  return `${plural(routes.length, 'route', 'routes')} · ${plural(components.length, 'component', 'components')}`;
}

/** Opens what the address asks for or, without that, the first route or component. */
export function openFirst(): void {
  scopes();
  if ([keyFromHash(), index.routes[0], index.components[0]].some((key) => key && show(key))) return;
  list();
  draw();
}
