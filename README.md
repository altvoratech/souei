# Souei

Reconhece o terreno e volta com o relatório: o Souei lê um projeto, liga arquivos, pacotes e componentes de interface e entrega **páginas HTML offline** e JSON para consulta.

- Não executa o código analisado, não inicia servidor, não usa a rede e não chama modelos.
- Mapeia imports de JS/TS, Astro, MDX, Python e Go. Outras linguagens entram no inventário.
- Mapeia interfaces React e Next.js: rotas, componentes, estilos e recursos.
- Compara scans e commits.

[Histórico de mudanças](CHANGELOG.md) · [Licença MIT](LICENSE)

## Instalação

Como dependência de desenvolvimento do projeto:

```sh
npm install --save-dev @altvoratech/souei
npx souei scan .
npx souei ui scan .
```

O npm baixa só o binário do seu sistema: Linux, macOS ou Windows, em x64 ou arm64. Os mapas ficam em `project-map/out/`, na raiz do projeto, e já nascem ignorados pelo Git depois do primeiro `scan`.

Os exemplos abaixo usam `souei` direto. Num projeto com npm, use `npx souei` ou um script do `package.json`.

### Compilar

Requer Go 1.24+ e um compilador C, por causa das gramáticas do Tree-sitter.

```sh
git clone https://github.com/altvoratech/souei && cd souei
go test ./...
go build -o "$HOME/.local/bin/souei" ./cmd/souei
```

## Organização do código

Cada diretório é um pacote Go com uma responsabilidade. As dependências vão só de cima para baixo:

| Pasta | Responsabilidade |
|---|---|
| `cmd/souei` | Ponto de entrada |
| `internal/cli` | Lê os comandos e liga os pacotes |
| `internal/scan` | Inventário, análise de imports e leitura de commits |
| `internal/project` | Modelo do mapa, consultas de dependência e validação |
| `internal/history` | Versões, deltas e comparação |
| `internal/web` | Páginas HTML offline e a inserção dos dados |
| `internal/ui/extract` | Lê JSX, rotas e estilos durante a análise |
| `internal/ui/graph` | Modelo do mapa de interface |
| `internal/ui/css`, `tailwind` | Leitura de CSS e das classes |
| `internal/ui/store` | Índice e partes em JSON |
| `internal/ui/query`, `contract`, `preview`, `capture`, `page` | Consultas, contratos, prévias, Chromium e dados da página |
| `internal/files`, `set`, `diag`, `progress` | Apoio |
| `npm` | Pacotes para o npm |

`scan`, `project` e `history` não conhecem a interface. `ui/extract` participa da análise como visitante (`scan.Visitor`), por isso cada arquivo é lido uma só vez. As páginas em `internal/web` recebem apenas JSON, no lugar de `{{MAP_DATA}}`.

## Interfaces React e Next.js

As consultas `ui` leem o último mapa salvo. Para atualizar, execute `ui scan` ou use `--refresh`. O Tree-sitter identifica JSX/TSX, instâncias, props, condições e rotas do App Router. Regiões e composição são inferências, não medições. Cada regra de CSS guarda a posição e as condições ao redor, como `@media` e `@supports`. As classes originais ficam nas props; o extrator cobre um subconjunto de Tailwind e CSS, sem simular a cascata. Expressões dinâmicas, componentes indiretos e layouts dependentes de dados podem ficar sem resolução.

```sh
souei ui scan .
souei ui routes
souei ui search "botão salvar"
souei ui read HomeContent
souei ui tree /
souei ui inspect / --region hero
souei ui styles / --region hero
souei ui assets /
souei ui context / --region hero --format markdown --budget 16000
souei ui contract / --region hero --out home.ui.json
souei ui check --contract home.ui.json --target .
souei ui diff --reference ../original --target . --route /
```

### Arquivos gerados

- `scan` gera o HTML, o mapa em JSON e o histórico. `export` recria o HTML a partir do mapa salvo, sem reanalisar o projeto.
- `ui scan` gera `project-map/out/project-map-ui.html` e o mapa em `project-map/out/ui/`: `index.json` (rotas, recursos e, por arquivo, os componentes com linhas e dependências), `components/<arquivo>.json` (a árvore de cada arquivo-fonte) e `styles.json`. Para encontrar algo, leia o índice e abra só a parte necessária, ou use `ui search` e `ui read`. O índice guarda o hash de cada parte: se elas não forem do mesmo scan, a consulta pede um novo `ui scan`. `ui scan . --all` inclui índices, relatório de validação e previews estáticos, sem navegador.
- Use `--input arquivo.json` para consultar sem reanalisar a origem. Em `ui diff` e `ui check`, os projetos precisam ter um `ui scan` salvo. Para saídas personalizadas, informe o caminho de `ui/index.json`.
- `--root DIR` localiza código e recursos. Mapas no formato antigo (`ui/manifest.json`) exigem um novo `ui scan`, que remove esse arquivo. O orçamento do contexto é em caracteres (0 desativa). Revise os dados antes de compartilhar.

```sh
souei ui indexes --routes --components
souei ui tokens
souei ui assets / --region hero
souei ui validate --strict
souei ui validate --format html
souei ui export
xdg-open project-map/out/project-map-ui.html
souei ui export --route / --region hero --portable --include-source --out hero.html
souei ui export --stdout > interface.html
souei ui preview / --mode wireframe
souei ui preview / --mode reconstructed --embed-assets
souei ui export --reference ../original --target . --route /
```

O HTML dedicado abre cada rota com os componentes expandidos no lugar, dentro dos layouts. **Estrutura** mostra a árvore e **Blocos**, um esboço das caixas. A busca procura em nomes, textos, classes e arquivos. **Diagnósticos** separa problemas de limites da análise estática. Um `if (...) return` ou `switch` aparece como condição, e o que vem depois do retorno, como "senão". A prévia reconstruída é uma aproximação: não executa React, presume o ramo verdadeiro de condições desconhecidas (e falso no retorno antecipado) e resolve parte do CSS. Regras em `@media` entram nela só quando a condição é a largura mínima de um breakpoint padrão do Tailwind. `--portable` incorpora recursos locais suportados sem baixar fontes externas. Para incluir capturas, use `--include-snapshots --snapshots DIR --views 390x844`. Os índices ficam em `ui/indexes/`; as prévias em `ui/previews/`. A validação sinaliza HTMLs padrão desatualizados sem regenerá-los.

O contrato v1 verifica requisitos da referência, incluindo classes, camadas e tokens globais. Texto e URL da imagem podem mudar. A comparação estática é sensível a mudanças de estrutura e classes mesmo quando o resultado visual é equivalente. Um PASS não prova equivalência visual.

### Comparar renderizações

`ui capture` e `ui verify` precisam de Chrome/Chromium. A captura executa a página sem iniciar a aplicação. A verificação serve a prévia em um servidor temporário local com scripts da página bloqueados. Use aplicações confiáveis já em execução, no mesmo estado, com dados e fontes estáveis.

```sh
souei ui capture --url http://localhost:3000 --route / --views 390x844,1366x768 --out referencia
souei ui capture --url http://localhost:3001 --route / --views 390x844,1366x768 --out destino
souei ui check --visual --reference referencia --target destino --views 390x844,1366x768
souei ui export --visual --reference referencia --target destino --views 390x844,1366x768
souei ui preview / --mode captured --snapshots referencia --views 390x844 --out real.html
souei ui verify --reference referencia --preview project-map/out/ui/previews/home.html --views 390x844
```

Cada resolução gera PNG e JSON com a imagem, caixas e estilos computados. A comparação é estrita: até um pixel diferente reprova. Sem `--views`, os perfis são 390x844, 768x1024, 1366x768, 1440x900 e 1920x1080. Se houver divergências, a CLI retorna código não zero. Para incluir os testes de navegador: `UI_BROWSER=1 go test ./...`.

## Uso

Use `souei --help` para ver o guia rápido. Cada comando tem exemplos próprios: `souei help scan` e `souei scan --help` mostram a mesma ajuda.

Em qualquer pasta do projeto que quer analisar:

```sh
souei scan .
xdg-open project-map/out/project-map.html
```

`scan` e `ui scan` sempre analisam o projeto inteiro e salvam em `project-map/out/` na raiz do repositório Git mais próximo, mesmo se executados numa subpasta ou se receberem uma como alvo. As consultas localizam o mapa pela mesma regra. Sem Git, a raiz é o diretório indicado. O `xdg-open` acima considera que você está na raiz.

Durante o scan, a animação mostra a etapa, o contador de arquivos, o tempo e o projeto. Use `NO_COLOR=1 souei scan .` para desligar as cores. A animação só aparece se `stderr` for um terminal interativo.

As consultas usam o **último scan**. Rode `scan` de novo após alterar o projeto. Exemplos no Ciel Agent:

```sh
souei scan --note "antes da limpeza" .
souei inspect packages/client/src/session-html.ts
souei impact packages/posts
souei impact --all @opencode/client
souei deps packages/cli
souei trace packages/client/src/session-html.ts packages/client/src/session-html/viewer.html
souei orphans
souei history
souei diff
```

### O que conta como pacote local?

Hoje, a aba **Pacotes** e o contador da CLI mostram pacotes JS/TS com `name` em `package.json`. Se a raiz declara `workspaces`, os padrões ali definidos selecionam as pastas. Uma pasta por si só não cria um pacote.

**Em um projeto só de Go, `0 pacotes` é esperado nesta versão.** O scanner lê `go.mod` para resolver imports locais entre arquivos, mas ainda não lista os pacotes Go nessa aba. Por exemplo, o próprio Souei tem um pacote Go (`main`, caminho `souei`).

`inspect`, `deps` e `impact` aceitam o nome de um pacote local, sua pasta ou o caminho de um arquivo relativo à raiz mapeada. `--all` segue vínculos transitivos. Os resultados de pacotes distinguem dependências declaradas (`runtime`, `dev`, `peer`, `optional`), imports observados (`import`, `script`, `test`) e caminhos de build. Referências textuais de scripts, infraestrutura e workflows aparecem separadamente.

### Rastrear uma dependência

`trace` mostra um caminho mínimo entre **dois arquivos**, na direção consumidor → dependência. Por exemplo, no Oh My Pi:

```sh
souei trace packages/coding-agent/src/export/html/index.ts packages/stats/src/client/traces/TraceView.tsx
```

O caminho passa pelo gerador de `viewer.generated.json`, pela entrada do build e pelos componentes compartilhados da interface. Na aba **Rastrear**, digite parte de cada caminho, selecione uma sugestão e clique em **Rastrear caminho**. Cada etapa abre o inspetor. Também é possível escolher os extremos pelo inspetor ou começar pela lista de leituras e vínculos de build.

O resultado é estático: inclui tipos e alternativas de build, sem afirmar que a aplicação percorre esse caminho em execução. `inspect` detalha as relações especiais em `buildEdges`: `read` (leitura), `entry` (entrada de build) e `generated` (gerador inferido, com o nome do artefato em `output`). Essas dependências participam de `deps`, `impact`, `orphans` e do mapa mental.

Para analisar outro projeto sem gravar nele, ou mapear só uma subpasta, use `--out`: o scan analisa exatamente o diretório indicado. Nas consultas do núcleo, passe a mesma pasta `--out`:

```sh
souei scan --out /tmp/mapa-app ~/projetos/app
souei inspect --out /tmp/mapa-app backend/src/editorial_backend/posts/service.py
```

Por padrão, `<raiz>/project-map/out/` recebe `project-map.html`, `project-map.json` e `history.json`. O comando cria um `.gitignore` para excluir os relatórios do Git em qualquer pasta de saída dentro de `<raiz>` (padrão ou `--out`), se ainda não houver um ali. `project-map.json` guarda apenas o mapa atual (em formato compacto), sem duplicar `history.json`.

Use `--no-history` para uma consulta avulsa. Reserve uma saída por projeto.

## Registro de passagens

`souei history` lista as passagens registradas em `history.json`. O **hash estrutural** considera caminhos, papéis, linhas, exports, vínculos internos e sinais. A **impressão SHA-256 de conteúdo** considera os caminhos relativos ordenados, o tipo de entrada (arquivo ou link) e os bytes de cada arquivo mapeado, inclusive binários e arquivos grandes. Para links, conta o destino escrito no link. Data, pasta raiz e Git não entram na impressão.

Rode `scan` antes e depois de uma mudança. Se os scans mostrarem **A → B → A**, o terceiro ganha um novo número e aponta o retorno a A. Isso funciona com edição manual, `git restore`, `checkout` e também sem Git. Um novo commit com conteúdo idêntico registra a mudança de commit. Repetir o mesmo scan não duplica o registro.

A aba **Histórico / Diff** mantém os mapas detalhados dos últimos 10 scans distintos e de até 10 commits importados. Em `history.json` (e no payload offline de `project-map.html`), apenas o estado mais recente é gravado completo; scans anteriores e commits importados são compactados como deltas reversos sem perdas e reidratados automaticamente na leitura (arquivos `history.json` antigos são recompactados no próximo `scan`). O **Registro de passagens** mantém identificadores, hashes, datas e notas mesmo após a saída desses mapas da seleção. Registros antigos sem hash de conteúdo continuam disponíveis para comparação estrutural.

Escolha A e B na linha do tempo. O gráfico **Onde o projeto mudou** agrupa os arquivos por pacote do mapa atual ou, fora de pacotes, pela primeira pasta. A busca e os filtros afetam o gráfico. Clique numa barra para restringir a lista àquela área; clique de novo para desfazer. Os totais de arquivos e linhas do projeto continuam globais.

Os snapshots locais gravados são imutáveis. Uma mudança na estrutura detectada, na versão do analisador ou uma nova `--note` cria outra passagem, mesmo com o mesmo conteúdo e commit. `--commits N` reanalisa commits guardados por uma versão anterior do analisador. Comparações com mapas históricos antigos podem mostrar diferenças de detecção.

O registro depende da preservação de `history.json`. Ele não salva o código-fonte, não restaura arquivos e não detecta estados que nunca foram analisados.

## Comparar commits anteriores ao primeiro scan

```sh
souei scan --commits 5 .
souei diff --git
xdg-open project-map/out/project-map.html
```

`--commits N` seleciona de 1 a 10 commits locais a partir de `HEAD`, seguindo o primeiro pai em merges. O analisador lê os arquivos diretamente do Git, sem checkout. O scan local inclui edições ainda não commitadas. Em **Histórico / Diff**, escolha a base (A) e o alvo (B) entre os commits importados e os scans locais. Dois commits podem ter a mesma estrutura.

Os commits ficam em `history.json` separados dos scans e das notas. Um `scan` normal mantém a seleção importada. Repita `--commits N` para atualizá-la: o scanner reaproveita os mapas compatíveis e reanalisa os que ainda incluem diretórios excluídos (como `.agents/`, `.claude/`, `node_modules/` ou `.venv/`). A primeira importação pode levar o tempo de vários scans.

`diff --git` compara os dois commits mais recentes da seleção salva. `diff` compara os dois últimos scans locais distintos ou, se só houver um scan, usa como base o commit importado mais recente com conteúdo ou estrutura diferente.

Em textos UTF-8 analisados, **conteúdo: só LF/CRLF** indica que os bytes coincidem após converter CRLF em LF. Isso pode ocorrer em um checkout limpo com regras de fim de linha do Git. Os hashes originais e a contagem de mudanças continuam considerando os bytes exatos.

## Cobertura e limites

- Git: arquivos rastreados e novos não ignorados; sem Git, percorre o diretório com exclusões de build e caches. Omite `.git/`, `.agents/`, `.claude/`, `node_modules/`, `.venv/`, `__pycache__/`, `.turbo/`, `.next/`, `.astro/` e `.wrangler/` em qualquer nível, `.env*`, `sessions/` na raiz, `project-map/out/` e a pasta `--out` do mapa. A mesma regra vale para commits importados. Binários e arquivos acima de 4 MiB entram no inventário sem análise do conteúdo.
- TS/JS: imports, reexports, `require` e `import()` literais. Workspaces de `package.json`, `exports`, `imports`, aliases `paths` no `tsconfig.json` mais próximo e substituição de `.js` por fontes TypeScript. As variantes condicionais e imports de tipos entram juntos. Não simula o bundler nem resolve herança de `tsconfig`.
- Recursos JS/TS: reconhece leituras diretas de `Bun.file(...).text()` e similares, `fs.readFile[Sync]`, listas literais com `.map()` e `Bun.build({entrypoints: [...]})`. Resolve `path.join` e `path.resolve` a partir de `import.meta.dir`, `import.meta.dirname` e `__dirname`, inclusive via `const` simples. Se um import relativo ausente corresponder à saída de um único arquivo com `Bun.write` ou `fs.writeFile[Sync]`, liga o consumidor ao possível gerador (incluindo diretório padrão com `??`). Escritores ambíguos ficam sem resolução. Valores de runtime, aliases de funções e caminhos relativos ao diretório de execução podem passar despercebidos.
- Astro: frontmatter e scripts. MDX: imports em uma linha fora de cercas de código. Python: módulos locais, relativos e estrutura `src/`. Go: imports locais por `go.mod` e padrões simples de `go:embed`. Outras linguagens entram no inventário.
- **Sem dependentes** é uma pista, não uma autorização de remoção. `orphans` mostra candidatos entre módulos JS/TS, componentes e Python. Entradas implícitas, caminhos calculados e convenções de framework podem passar despercebidos. O filtro **Parse parcial** aponta arquivos onde o parser recuperou apenas parte da estrutura.

Verificação: `go test ./...` e `go vet ./...`.

## Plano de suporte a pacotes Go

**Planejado.** A primeira etapa é mostrar os pacotes Go e suas dependências na aba **Pacotes** e nas consultas `inspect`, `deps` e `impact`.

1. **Registrar a referência antes de alterar o scanner.** Comparar scans do mesmo conteúdo em saídas separadas. Guardar os nomes dos pacotes JS/TS, seus arquivos, vínculos e resultados das consultas, além dos totais.
2. **Descobrir pacotes Go.** Combinar o `go.mod` mais próximo, o diretório relativo ao módulo e a declaração `package`. Por exemplo, `package auth` em `internal/auth/` no módulo `example.org/app` terá caminho `example.org/app/internal/auth`. Distinguir executáveis, bibliotecas e testes, inclusive testes externos (`auth_test`).
3. **Integrar os resultados.** Usar os imports locais já resolvidos para ligar pacotes. Identificar a linguagem no registro e no inspetor, permitir filtrar por Go ou JS/TS e tratar pacotes que compartilham uma pasta. A finalização do grafo em `internal/scan/scan.go` hoje presume que todo pacote tem `package.json`; essa etapa precisa aceitar pacotes Go.
4. **Validar antes de publicar.** Cobrir módulos aninhados, projetos mistos, exclusões de `.agents/` e `.claude/`, mapas antigos e snapshots imutáveis. Verificar `trace`, `deps` e `impact` por arquivo e confirmar que os vínculos e a composição dos pacotes JS/TS permanecem iguais.

| Projeto de referência | Resultado esperado para o conteúdo analisado em 16/12/2026 |
|---|---|
| Souei | Reconhecer 1 pacote Go na raiz: `souei` (`main`) |
| Ciel Agent | Preservar 40 pacotes JS/TS |
| Oh My Pi | Preservar 17 pacotes JS/TS |
| Editorial Manager | Preservar 3 pacotes JS/TS |

Uma etapa posterior poderá usar `go/types` para resolver chamadas entre funções de arquivos do mesmo pacote. Compartilhar um pacote, por si só, não comprova uma chamada. O suporte a pacotes Python e Rust fica para etapas independentes.
