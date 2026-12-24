# Arquitetura

[← Souei](../README.md)

Cada diretório é um pacote Go com uma responsabilidade. As dependências vão só de cima para baixo.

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

## Nomes que continuam os antigos

A pasta `project-map/out/` e os relatórios (`project-map.json`, `project-map.html`, `project-map-ui.html`) mantêm o nome anterior do projeto. Trocá-los quebraria mapas, históricos e scripts existentes.

## Distribuição

`npm/souei` traz só um lançador em JavaScript. Os binários ficam em pacotes por sistema e arquitetura, declarados em `optionalDependencies`, e o npm instala apenas o que serve à máquina. `npm/pack.mjs` monta os pacotes e os avisos de licença. O CI compila e instala os seis alvos antes de publicar.
