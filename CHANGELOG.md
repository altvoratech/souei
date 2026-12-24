# Histórico do Souei

## 0.1.0

- O Project Map passa a se chamar **Souei**, e o comando, `souei`. Os mapas continuam em `project-map/out/`, com os mesmos nomes de arquivo.
- Instalação por projeto com `npm install --save-dev @altvoratech/souei`, com binários para Linux, macOS e Windows.
- Licença MIT e `souei --version`.

## 2026-12-24 — Código organizado por responsabilidade

- O código passa a ficar em `cmd/project-map` e `internal/`, com um pacote por responsabilidade. O comando de build mudou para `go build -o DESTINO ./cmd/project-map`.
- `ui` com um comando inexistente informa que ele não existe, em vez de "alvo não encontrado".

## 2026-12-24 — Condições de CSS e de retorno antecipado

- O CSS deixa de ser lido por regex. As regras mantêm a ordem e o `@media`, `@supports` ou `@layer` em que estão, com suporte a aninhamento, comentários, strings e diretivas do Tailwind. A prévia não aplica mais regras condicionais como se valessem sempre.
- `if (...) return` e `switch` aparecem como condições na árvore, nos blocos, em `ui read` e em `ui tree`. O que vem depois do retorno é marcado como "senão".
- O mapa salvo passa à versão 3. Rode `ui scan` de novo.

## 2026-12-24 — Mapa de interface dividido e navegável

- `ui scan` troca o `ui/manifest.json` único por `ui/index.json`, um JSON por arquivo-fonte em `ui/components/` e `ui/styles.json`, sem campos repetidos. O próximo `ui scan` remove o arquivo antigo.
- Novos comandos `ui search` e `ui read`, com limite de bytes na saída.
- O HTML expande os componentes no lugar, encaixa a página nos layouts e ganha busca, filtros, inspetor e visão em blocos. Os diagnósticos separam problemas de limites da análise.
- `ui components` e `indexes --components` listam linhas e dependências. A árvore completa fica em `ui read` e `ui inspect`.

## 2026-12-24 — Mapas sempre na raiz do projeto

- `scan` e `ui scan` executados numa subpasta, ou com uma subpasta como alvo, analisam o projeto inteiro e salvam em `project-map/out/` na raiz do repositório Git. Antes, criavam um `project-map/out/` na subpasta.
- As consultas, `--target` e `--reference` localizam o mapa pela mesma regra. Sem Git, a raiz continua sendo o diretório indicado.
- Com `--out`, o scan continua analisando exatamente o diretório indicado.

## 2026-12-24 — Consultas do mapa salvo e exportação de interfaces

- `scan` continua gerando HTML, JSON e histórico. O novo `export` recria o HTML a partir do mapa salvo.
- `ui scan` gera o HTML da interface e o mapa. Com `--all`, inclui índices, validação e previews. Consultas usam o mapa salvo; `--input` seleciona outro JSON e `--refresh` solicita atualização.
- Adicionados índices seletivos, validação, exportação HTML independente, previews e comparação com captura real.

## 2026-12-24 — Interfaces JSX/TSX e comparação visual

- Adicionado `project-map ui` para consultar rotas, componentes, regiões, estilos e recursos, gerar contexto e verificar contratos estáticos.
- Captura opcional com Chromium e comparação de estrutura, caixas, estilos e pixels por resolução.
- O visualizador offline abre o manifesto de interface e exibe duas capturas lado a lado. O scan comum não abre navegador.

## 2026-12-17 — Compactação do histórico por deltas e redução dos JSONs

- `project-map.json` agora armazena apenas o grafo atual (`meta`, `files`,
  `workspaces`), sem duplicar `history.json`, e omite `"path"` redundante e
  arrays vazios por arquivo. O comando `project-map inspect` continua exibindo
  o JSON completo com `path` e arrays vazios `[]`.
- `history.json` (e o histórico embutido em `project-map.html`) passa a gravar
  o snapshot mais recente completo e compactar scans anteriores e commits
  importados como **deltas reversos** sem perdas (`delta` e `absent`), com
  recompactação automática de arquivos legados no próximo `scan` (inclusive sem
  alterações locais) e hidratação transparente no `viewer.html`.
- Correções de integridade no histórico: `nextID()` monotônico no `journal`
  (mantido sem limite de entradas), guarda para `contentHash` vazio em
  `returnTo()`, comparação estrutural via `slices.Equal` em vez de
  `reflect.DeepEqual` e persistência da migração de históricos legados sem
  `journal`.
- Exclusão universal de `.git/`, `.agents/`, `.claude/`, `node_modules/`,
  `.venv/`, `__pycache__/`, `.turbo/`, `.next/`, `.astro/`, `.wrangler/` e
  `project-map/out/` em scans locais e commits importados (invalidando caches
  antigos em `--commits`), além de criação automática de `.gitignore` em
  qualquer pasta `--out` dentro da raiz analisada.

## 2026-12-16 — Restauração do analisador e preservação do histórico

- Restaurados o analisador e o visualizador validados no Oh My Pi, com
  rastreamento de dependências, vínculos de build e histórico Git.
- Scans locais e commits importados ignoram `.agents/` e `.claude/` em qualquer nível.
- Mudanças de análise e novas notas criam snapshots separados. Repetir uma
  análise idêntica sem nota nova mantém o registro anterior. Os campos de
  alcance e rota dos mapas antigos são preservados.
- O [README](README.md#plano-de-suporte-a-pacotes-go) explica o contador de
  pacotes JS/TS e registra o plano de suporte a pacotes Go.

## 2026-12-16 — Rastreamento e recursos de build

- `project-map trace <origem> <destino>` e aba **Rastrear** para investigar um
  caminho mínimo entre arquivos e abrir cada etapa no inspetor.
- Leituras locais, entradas de build e geradores inferidos em JS/TS passam a
  participar do grafo. `inspect` identifica os vínculos em `buildEdges`.
- Linha do tempo horizontal e gráfico por área em **Histórico / Diff**.
  As barras filtram a lista de mudanças entre as versões escolhidas.
- O diff identifica mudanças de conteúdo restritas a LF/CRLF sem perder a
  impressão original dos arquivos.
- `--commits` renova mapas em cache de analisadores anteriores.

## 2026-12-16 — Primeira versão independente em Go

O Project Map nasceu no Editorial Manager, ganhou um motor em Go durante a
análise do Ciel Agent e passou a ter repositório e binário próprios. O
[README](README.md) descreve a instalação e os comandos.

### Mapeamento e visualização

- `project-map scan .` gera JSON e HTML offline em `project-map/out/` na raiz
  analisada. A pasta padrão recebe regras locais para ignorar os relatórios no
  Git. `--out` permite escolher outro destino.
- O scanner usa o inventário do Git quando disponível e também funciona fora
  de repositórios. Analisa TS/JS e Python com Tree-sitter, Go com o parser
  nativo e imports em Astro e MDX. Outros arquivos entram no inventário.
- Resolução de workspaces, aliases de `tsconfig.json`, `exports`, `imports`
  condicionais, imports dinâmicos literais e referências a fontes TypeScript
  escritas com extensão `.js`.
- O visualizador do Editorial Manager foi adaptado com árvore, mapa mental de
  diretórios e conexões, busca, filtros, inspetor, histórico e guia de uso.
  A nova aba **Pacotes** distingue dependências declaradas, imports observados,
  caminhos de build e referências em scripts e workflows.
- `inspect`, `deps`, `impact` e `orphans` consultam o último mapa. `--all`
  segue vínculos indiretos em `deps` e `impact`. A ausência de consumidores
  detectados é uma pista para revisão, não uma prova de código morto.
- Ajuda geral e por comando em português. O progresso no terminal mostra
  etapa, arquivos, tempo e projeto. `NO_COLOR=1` desativa as cores.

### Histórico e auditoria de alterações

- `--commits N` reconstrói de 1 a 10 commits locais a partir de `HEAD`,
  seguindo o primeiro pai dos merges. Lê os objetos do Git sem checkout e
  reaproveita os commits da seleção anterior. Scans comuns mantêm a seleção.
- `history.json` mantém até 10 scans locais detalhados e até 10 commits
  importados. `--note` anota o scan e `--no-history` gera um mapa avulso.
- O hash estrutural foi preservado. A impressão SHA-256 de conteúdo detecta
  mudanças mesmo quando o número de linhas e os imports continuam iguais.
  Scans antigos sem essa impressão permitem comparação estrutural.
- `project-map history` e o **Registro de passagens** preservam as identidades
  dos estados observados depois que os mapas detalhados expiram. Em A → B → A,
  a última passagem aponta o retorno a A. O registro não guarda o código.
- `diff` compara o scan atual com a versão anterior diferente. `diff --git`
  compara os dois últimos commits importados.
- **Histórico / Diff** permite escolher base e alvo, comparar **HEAD × Atual**
  e listar arquivos adicionados, removidos, alterados e mudanças de papel.
  A tela informa quantas mudanças os filtros ocultaram e permite mostrar todas.

### Validação inicial

- Testes Go e `go vet`. Cobertura de resolução, ciclos, histórico, checkout,
  hashes, retornos após expiração e incorporação segura do JSON no HTML.
- Ciel Agent: 40 workspaces e os quatro consumidores do exportador HTML.
  O mapa identificou o vínculo de build entre CLI e Web e o workflow de Posts.
- Editorial Manager e Trad: varredura fora do projeto de origem do binário.
  Editorial Guardian: comparação de cinco commits com o scan local.
- Kroma: comparação no navegador entre `ca92197` e o scan local, com
  13 arquivos adicionados, 2 removidos e 15 alterados. O filtro de componentes
  mostrou 7 das 30 mudanças e a ação de limpar filtros recuperou a lista completa.
