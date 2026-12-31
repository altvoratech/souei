import { byId } from './dom.ts';

const themes = ['system', 'light', 'dark'] as const;
type Theme = (typeof themes)[number];
const key = 'souei-theme';

function saved(): Theme {
  try {
    const value = localStorage.getItem(key);
    return themes.find((theme) => theme === value) ?? 'system';
  } catch {
    return 'system'; // The browser may block storage for local files.
  }
}

function apply(theme: Theme): void {
  if (theme === 'system') delete document.documentElement.dataset.theme;
  else document.documentElement.dataset.theme = theme;
  byId('theme').textContent = `Theme: ${theme}`;
}

/** Lets the reader keep the theme of the system or pick one, which stays for the next pages. */
export function setupTheme(): void {
  let theme = saved();
  apply(theme);
  byId('theme').onclick = () => {
    theme = themes[(themes.indexOf(theme) + 1) % themes.length] ?? 'system';
    apply(theme);
    try {
      localStorage.setItem(key, theme);
    } catch {
      // It still applies to this page.
    }
  };
}
