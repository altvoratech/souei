import { StrictMode, useState } from 'react';
import { createRoot } from 'react-dom/client';
import './shell.css';
import { components } from './souei.ts';

const files = Map.groupBy(Object.keys(components), (key) => key.slice(0, key.lastIndexOf('#')));
for (const keys of files.values()) keys.sort((a, b) => components[a].At[0] - components[b].At[0]);
const first = Object.keys(components)[0];

function App() {
  const [key, setKey] = useState(first);
  const [json, setJson] = useState(false);
  return (
    <>
      <nav>
        <h1>Souei JSON</h1>
        {[...files].map(([file, keys]) => (
          <section key={file}>
            <h2 title={file}>{file}</h2>
            {keys.map((k) => (
              <button key={k} type="button" aria-current={k === key} onClick={() => setKey(k)}>
                {components[k].Tag}
                {components[k].Data && <small>data</small>}
              </button>
            ))}
          </section>
        ))}
      </nav>
      <main>
        <header>
          <strong>{components[key].Tag}</strong>
          <label>
            <input type="checkbox" checked={json} onChange={(e) => setJson(e.target.checked)} /> Show JSON
          </label>
        </header>
        <iframe title={components[key].Tag} src={`/view.html?c=${encodeURIComponent(key)}`} />
        {json && <pre>{JSON.stringify(components[key], null, 2)}</pre>}
      </main>
    </>
  );
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
