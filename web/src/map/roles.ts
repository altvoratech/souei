import { escapeHtml } from '../shared/dom.ts';

interface Role {
  name: string;
  /** Short form for the mind map; the role itself when absent. */
  tag?: string;
  badge?: string;
  color?: string;
}

// The roles that internal/scan/role.go gives to files.
const ROLES: Record<string, Role> = {
  module: { name: 'Módulo', color: 'var(--blue)' },
  component: { name: 'Componente', color: 'var(--purple)' },
  generated: { name: 'Gerado / tipos' },
  'route-page': { name: 'Página', tag: 'page', badge: 'b-route', color: 'var(--green)' },
  test: { name: 'Teste' },
  config: { name: 'Configuração' },
  script: { name: 'Script' },
  i18n: { name: 'Idiomas' },
  asset: { name: 'Recurso' },
  link: { name: 'Link' },
  docs: { name: 'Conteúdo' },
  styles: { name: 'Estilos', tag: 'css' },
  database: { name: 'Banco', tag: 'db', badge: 'b-client', color: 'var(--blue)' },
  'py-agent': { name: 'Agente', tag: 'agent', badge: 'b-signal', color: 'var(--purple)' },
  'py-service': { name: 'Serviço', tag: 'service', badge: 'b-service', color: 'var(--amber)' },
  'py-router': { name: 'Router', tag: 'router', badge: 'b-route', color: 'var(--green)' },
  go: { name: 'Go', color: 'var(--blue)' },
  python: { name: 'Python', color: 'var(--blue)' },
  rust: { name: 'Rust' },
};

export const roleIds = Object.keys(ROLES);

export function roleName(role: string): string {
  return ROLES[role]?.name ?? role;
}

export function roleTag(role: string): string {
  return ROLES[role]?.tag ?? role;
}

export function roleColor(role: string): string {
  return ROLES[role]?.color ?? 'var(--ink-faint)';
}

export function roleBadge(role: string): string {
  const text = role === 'route-page' ? 'página' : roleName(role);
  return `<span class="badge ${ROLES[role]?.badge ?? 'b-server'}">${escapeHtml(text)}</span>`;
}
