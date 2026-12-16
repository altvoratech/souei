# Project Map

CLI local em Go. O visualizador offline foi adaptado do `project-map.mjs` do Editorial Manager. O analisador não executa o código do projeto, não inicia servidor e não chama modelos.

[Histórico de mudanças](CHANGELOG.md)

## Instalação para o usuário

Requer Go 1.24+ e compilador C para compilar as gramáticas do Tree-sitter (CGO). Depois do build, basta o binário e, em repositórios, o Git.

```sh
cd ~/projetos/project-map
mkdir -p "$HOME/.local/bin"
go build -p 2 -o "$HOME/.local/bin/project-map" .
```

Com `~/.local/bin` no `PATH`, execute `project-map` em qualquer diretório. Para atualizar o binário, repita o build.

## Uso

Use `project-map --help` para ver o guia rápido. Cada comando tem exemplos próprios: `project-map help scan` e `project-map scan --help` mostram a mesma ajuda.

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
project-map history
project-map diff
```

`inspect`, `deps` e `impact` aceitam o nome de um pacote local, sua pasta ou o caminho de um arquivo relativo à raiz mapeada. `--all` segue vínculos transitivos. Os resultados de pacotes distinguem dependências declaradas (`runtime`, `dev`, `peer`, `optional`), imports observados (`import`, `script`, `test`) e caminhos de build. Referências textuais de scripts, infraestrutura e workflows aparecem separadamente.

Para analisar outro projeto sem gravar nele, passe a mesma pasta `--out` nas consultas:

```sh
project-map scan --out /tmp/mapa-editorial ~/Documentos/editorial-manager
project-map inspect --out /tmp/mapa-editorial backend/src/editorial_backend/posts/service.py
```

Por padrão, `<raiz>/project-map/out/` recebe `project-map.html`, `project-map.json` e `history.json`. O comando cria um `.gitignore` nessa pasta para excluir os relatórios do Git, se ainda não houver um ali.

Use `--no-history` para uma consulta avulsa. Reserve uma saída por projeto.

## Registro de passagens

`project-map history` lista as passagens registradas em `history.json`. O **hash estrutural** considera caminhos, papéis, linhas, exports, vínculos internos e sinais. A **impressão SHA-256 de conteúdo** considera os caminhos relativos ordenados, o tipo de entrada (arquivo ou link) e os bytes de cada arquivo mapeado, inclusive binários e arquivos grandes. Para links, conta o destino escrito no link. Data, pasta raiz e Git não entram na impressão.

Rode `scan` antes e depois de uma mudança. Se os scans mostrarem **A → B → A**, o terceiro ganha um novo número e aponta o retorno a A. Isso funciona com edição manual, `git restore`, `checkout` e também sem Git. Um novo commit com conteúdo idêntico registra a mudança de commit. Repetir o mesmo scan não duplica o registro.

A aba **Histórico / Diff** mantém os mapas detalhados dos últimos 10 scans distintos e de até 10 commits importados. O **Registro de passagens** mantém identificadores, hashes, datas e notas mesmo após a saída desses mapas da seleção. Registros antigos sem hash de conteúdo continuam disponíveis para comparação estrutural.

O registro depende da preservação de `history.json`. Ele não salva o código-fonte, não restaura arquivos e não detecta estados que nunca foram analisados.

## Comparar commits anteriores ao primeiro scan

```sh
project-map scan --commits 5 .
project-map diff --git
xdg-open project-map/out/project-map.html
```

`--commits N` seleciona de 1 a 10 commits locais a partir de `HEAD`, seguindo o primeiro pai em merges. O analisador lê os arquivos diretamente do Git, sem checkout. O scan local inclui edições ainda não commitadas. Em **Histórico / Diff**, escolha a base (A) e o alvo (B) entre os commits importados e os scans locais. Dois commits podem ter a mesma estrutura.

Os commits ficam em `history.json` separados dos scans e das notas. Um `scan` normal mantém a seleção importada. Repita `--commits N` para atualizá-la: só os commits que ainda não estão na seleção salva precisam ser analisados. A primeira importação pode levar o tempo de vários scans.

`diff --git` compara os dois commits mais recentes da seleção salva. `diff` compara os dois últimos scans locais distintos ou, se só houver um scan, usa como base o commit importado mais recente com conteúdo ou estrutura diferente.

## Cobertura e limites

- Git: arquivos rastreados e novos não ignorados; sem Git, percorre o diretório com exclusões de build e caches. Omite `.env*`, `sessions/` na raiz e a saída do mapa. Binários e arquivos acima de 4 MiB entram no inventário sem análise do conteúdo.
- TS/JS: imports, reexports, `require` e `import()` literais. Workspaces de `package.json`, `exports`, `imports`, aliases `paths` no `tsconfig.json` mais próximo e substituição de `.js` por fontes TypeScript. As variantes condicionais e imports de tipos entram juntos. Não simula o bundler nem resolve herança de `tsconfig`.
- Astro: frontmatter e scripts. MDX: imports em uma linha fora de cercas de código. Python: módulos locais, relativos e estrutura `src/`. Go: imports locais por `go.mod` e padrões simples de `go:embed`. Outras linguagens entram no inventário.
- **Sem dependentes** é uma pista, não uma autorização de remoção. `orphans` mostra candidatos entre módulos JS/TS, componentes e Python. Entradas implícitas, caminhos calculados e convenções de framework podem passar despercebidos. O filtro **Parse parcial** aponta arquivos onde o parser recuperou apenas parte da estrutura.

Verificação dentro de `project-map/`: `go test -p 2 ./...` e `go vet ./...`.
