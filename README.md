# Project Map

CLI local em Go. O visualizador offline foi adaptado do `project-map.mjs` do Editorial Manager. O analisador não executa o código do projeto, não inicia servidor e não chama modelos.

## Instalação para o usuário

Requer Go 1.24+ e compilador C para compilar as gramáticas do Tree-sitter (CGO). Depois do build, basta o binário e, em repositórios, o Git.

```sh
cd ~/projetos/project-map
mkdir -p "$HOME/.local/bin"
go build -p 2 -o "$HOME/.local/bin/project-map" .
```

Com `~/.local/bin` no `PATH`, execute `project-map` em qualquer diretório. Para atualizar o binário, repita o build.

## Uso

Na raiz do projeto que quer analisar:

```sh
project-map scan .
xdg-open project-map/out/project-map.html
```

Durante o scan, a animação mostra a etapa, o contador de arquivos, o tempo e o projeto. Use `NO_COLOR=1 project-map scan .` para desligar as cores. A animação só aparece se `stderr` for um terminal interativo.

As consultas usam o **último scan**. Rode `scan` de novo após alterar o projeto. Exemplos no Ciel Agent:

```sh
project-map scan --note "antes da limpeza" .
project-map inspect packages/client/src/session-html.ts
project-map impact packages/posts
project-map impact --all @opencode/client
project-map deps packages/cli
project-map orphans
project-map diff
```

`inspect`, `deps` e `impact` aceitam o nome de um pacote local, sua pasta ou o caminho de um arquivo relativo à raiz mapeada. `--all` segue vínculos transitivos. Os resultados de pacotes distinguem dependências declaradas (`runtime`, `dev`, `peer`, `optional`), imports observados (`import`, `script`, `test`) e caminhos de build. Referências textuais de scripts, infraestrutura e workflows aparecem separadamente.

Para analisar outro projeto sem gravar nele, passe a mesma pasta `--out` nas consultas:

```sh
project-map scan --out /tmp/mapa-editorial ~/Documentos/editorial-manager
project-map inspect --out /tmp/mapa-editorial backend/src/editorial_backend/posts/service.py
```

Por padrão, `<raiz>/project-map/out/` recebe `project-map.html`, `project-map.json` e `history.json`. O comando cria um `.gitignore` nessa pasta para excluir os relatórios do Git, se ainda não houver um ali.

Os 10 últimos snapshots estruturais distintos ficam disponíveis para comparação. O hash inclui caminhos, papéis, linhas, exports, vínculos internos e sinais. Não é diff do texto. Use `--no-history` para uma consulta avulsa. Reserve uma saída por projeto.

## Cobertura e limites

- Git: arquivos rastreados e novos não ignorados; sem Git, percorre o diretório com exclusões de build e caches. Omite `.env*`, `sessions/` na raiz e a saída do mapa. Binários e arquivos acima de 4 MiB entram no inventário sem análise do conteúdo.
- TS/JS: imports, reexports, `require` e `import()` literais. Workspaces de `package.json`, `exports`, `imports`, aliases `paths` no `tsconfig.json` mais próximo e substituição de `.js` por fontes TypeScript. As variantes condicionais e imports de tipos entram juntos. Não simula o bundler nem resolve herança de `tsconfig`.
- Astro: frontmatter e scripts. MDX: imports em uma linha fora de cercas de código. Python: módulos locais, relativos e estrutura `src/`. Go: imports locais por `go.mod` e padrões simples de `go:embed`. Outras linguagens entram no inventário.
- **Sem dependentes** é uma pista, não uma autorização de remoção. `orphans` mostra candidatos entre módulos JS/TS, componentes e Python. Entradas implícitas, caminhos calculados e convenções de framework podem passar despercebidos. O filtro **Parse parcial** aponta arquivos onde o parser recuperou apenas parte da estrutura.

Verificação dentro de `project-map/`: `go test -p 2 ./...` e `go vet ./...`.
