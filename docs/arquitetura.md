# Arquitetura

[← Souei](../README.md)

O Go lê o projeto e gera os dados; o TypeScript desenha as páginas. Cada diretório em `internal` é um pacote Go com uma responsabilidade. As dependências vão só de cima para baixo.

| Pasta | Responsabilidade |
|---|---|
| `cmd/souei` | Ponto de entrada |
| `internal/cli` | Lê os comandos e liga os pacotes |
| `internal/scan` | Inventário, análise de imports e leitura de commits |
| `internal/project` | Modelo do mapa, consultas de dependência e validação |
| `internal/history` | Versões, deltas e comparação |
| `internal/web` | Páginas prontas e a inserção dos dados |
| `internal/ui/extract` | Lê JSX, rotas e estilos durante a análise |
| `internal/ui/graph` | Modelo do mapa de interface |
| `internal/ui/css`, `tailwind` | Leitura de CSS e das classes |
| `internal/ui/store` | Índice e partes em JSON |
| `internal/ui/query`, `contract`, `preview`, `capture`, `page` | Consultas, contratos, prévias, Chromium e dados da página |
| `internal/files`, `set`, `diag`, `progress` | Apoio |
| `web` | Código das páginas, em TypeScript |
| `npm` | Pacotes para o npm |

## Caminho dos dados

```mermaid
flowchart LR
  A[Arquivos ou commits] --> B[scan]
  B --> C[project]
  B --> D[ui/extract]
  C --> E[history]
  D --> F[ui/graph]
  C & E --> G[web]
  F --> G
  G --> H[HTML offline]
  C --> I[JSON]
  F --> J[ui/store] --> I
```

- `scan`, `project` e `history` não conhecem a interface. `ui/extract` participa da análise como visitante (`scan.Visitor`), por isso cada arquivo é lido uma só vez.
- As páginas em `internal/web` recebem apenas JSON, no lugar de `{{MAP_DATA}}`. Elas não buscam nada na rede.
- O Tree-sitter é compilado em C dentro do binário. Por isso o build exige `CGO_ENABLED=1`.

## Páginas

| Pasta | Página |
|---|---|
| `web/src/map` | `project-map.html`: árvore, pacotes, `mindmap/` e `history/` |
| `web/src/interface` | `project-map-ui.html`: estrutura, blocos, estilos, recursos e comparação |
| `web/src/shared` | Funções de DOM usadas pelas duas |

`web/build.mjs` junta cada página em um único HTML dentro de `internal/web`, que o Go embute no binário. Esses arquivos ficam no repositório, para que `go build` e `go install` não dependam do Node. O CI recusa um HTML diferente do que o código gera.

Os tipos em `web/src/*/types.ts` descrevem o JSON que o Go entrega. O teste `TestWebSamples` grava amostras reais em `web/test/samples`, e o verificador do TypeScript as compara com esses tipos. Mudar um lado sem o outro quebra o teste.

```sh
cd web
npm ci
npm run build   # gera internal/web/*.html
npm run check   # tipos, testes e páginas atualizadas
```

## Nomes que continuam os antigos

A pasta `project-map/out/` e os relatórios (`project-map.json`, `project-map.html`, `project-map-ui.html`) mantêm o nome anterior do projeto. Trocá-los quebraria mapas, históricos e scripts existentes.

## Distribuição

`npm/souei` traz só um lançador em JavaScript. Os binários ficam em pacotes por sistema e arquitetura, declarados em `optionalDependencies`, e o npm instala apenas o que serve à máquina. `npm/pack.mjs` monta os pacotes e os avisos de licença. O CI compila e instala os seis alvos antes de publicar.
