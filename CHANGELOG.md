# Histórico do Project Map

## Descoberta de entradas e alcance

- Detecção por pacote de Next.js e Astro, diretivas de módulo, entradas de
  manifestos, aplicações FastAPI e executáveis Go.
- Filtros de alcance e isolamento, com estados preservados nos snapshots e
  comparações. `orphans` permanece uma consulta de consumidores diretos.

## 2026-12-16 — Rastreamento e recursos de build

- `project-map trace <origem> <destino>` e aba **Rastrear** para investigar um
  caminho mínimo entre arquivos e abrir cada etapa no inspetor.
- Leituras locais, entradas de build e geradores inferidos em JS/TS passam a
  participar do grafo. `inspect` identifica os vínculos em `buildEdges`.
- Linha do tempo horizontal e gráfico por área em **Histórico / Diff**.
  As barras filtram a lista de mudanças entre as versões escolhidas.
- O diff identifica mudanças de conteúdo restritas a LF/CRLF sem perder a
  impressão original dos arquivos.
- Reanalisar o mesmo conteúdo e commit após a atualização preserva a passagem
  local. `--commits` renova mapas em cache de analisadores anteriores.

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
