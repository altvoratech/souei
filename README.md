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
project-map trace packages/client/src/session-html.ts packages/client/src/session-html/viewer.html
project-map orphans
project-map history
project-map diff
```

`inspect`, `deps` e `impact` aceitam o nome de um pacote local, sua pasta ou o caminho de um arquivo relativo à raiz mapeada. `--all` segue vínculos transitivos. Os resultados de pacotes distinguem dependências declaradas (`runtime`, `dev`, `peer`, `optional`), imports observados (`import`, `script`, `test`) e caminhos de build. Referências textuais de scripts, infraestrutura e workflows aparecem separadamente.

### Descoberta de entradas e alcance

O scan identifica entradas declaradas em `package.json` (`exports`, `main`,
`module`, `types`, `bin` e scripts diretos de Node, Bun ou tsx). Na ausência
de `exports`, `main` e `module`, considera também `index` na raiz do pacote.
Next.js e Astro são identificados pelas dependências ou por arquivos de
configuração. Cada manifesto inicia um escopo. Workspaces declarados sem
framework local podem herdar dependências de Next ou Astro da raiz.

O analisador lê opções literais `pageExtensions` (Next) e `srcDir` (Astro)
em objetos de configuração simples. Não executa a configuração. Registra
diretivas de módulo e reconhece instâncias de `FastAPI` e `APIRouter` pelos
imports, inclusive com aliases. O sinal `via import: …` indica uma dependência
direta de um arquivo que importa a tecnologia, não uso direto dela.

O campo `reach` no `inspect` e os filtros no HTML distinguem:

- **Entrada** (`entry`): ponto de partida conhecido, inclusive `func main` do
  pacote `main` em Go e aplicações FastAPI.
- **Alcançável** (`reachable`): existe um caminho a partir de alguma entrada.
  Inclui vínculos de build, tipos e os demais arquivos do mesmo pacote Go.
- **Fora do alcance das entradas conhecidas** (`unreachable`): módulo web
  candidato em um escopo com entradas, sem caminho encontrado no grafo.
- **Alcance indeterminado** (`unknown`): faltam evidências, por exemplo num
  pacote sem entradas conhecidas. O campo é omitido nos itens não avaliados.

`orphans` continua respondendo outra pergunta: quais candidatos, excluídas
as entradas, não têm consumidores internos? **Isolados** também não têm
dependências detectadas. Um ciclo desconectado pode ficar fora do alcance e
ainda ter consumidores. Nenhuma dessas classificações comprova código morto.

### Rastrear uma dependência

`trace` mostra um caminho mínimo entre **dois arquivos**, na direção consumidor → dependência. Por exemplo, no Oh My Pi:

```sh
project-map trace packages/coding-agent/src/export/html/index.ts packages/stats/src/client/traces/TraceView.tsx
```

O caminho passa pelo gerador de `viewer.generated.json`, pela entrada do build e pelos componentes compartilhados da interface. Na aba **Rastrear**, digite parte de cada caminho, selecione uma sugestão e clique em **Rastrear caminho**. Cada etapa abre o inspetor. Também é possível escolher os extremos pelo inspetor ou começar pela lista de leituras e vínculos de build.

O resultado é estático: inclui tipos e alternativas de build, sem afirmar que a aplicação percorre esse caminho em execução. `inspect` detalha as relações especiais em `buildEdges`: `read` (leitura), `entry` (entrada de build) e `generated` (gerador inferido, com o nome do artefato em `output`). Essas dependências participam de `deps`, `impact`, `orphans` e do mapa mental.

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

Escolha A e B na linha do tempo. O gráfico **Onde o projeto mudou** agrupa os arquivos por pacote do mapa atual ou, fora de pacotes, pela primeira pasta. A busca e os filtros afetam o gráfico. Clique numa barra para restringir a lista àquela área; clique de novo para desfazer. Os totais de arquivos e linhas do projeto continuam globais.

Ao atualizar o analisador, um scan do mesmo conteúdo no mesmo commit pode atualizar os vínculos do último mapa sem criar uma nova passagem. `--commits N` reanalisa commits guardados por uma versão anterior do analisador. Comparações com mapas históricos antigos podem mostrar diferenças de detecção.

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

Em textos UTF-8 analisados, **conteúdo: só LF/CRLF** indica que os bytes coincidem após converter CRLF em LF. Isso pode ocorrer em um checkout limpo com regras de fim de linha do Git. Os hashes originais e a contagem de mudanças continuam considerando os bytes exatos.

## Cobertura e limites

- Git: arquivos rastreados e novos não ignorados; sem Git, percorre o diretório com exclusões de build e caches. Omite `.env*`, `sessions/` na raiz e a saída do mapa. Binários e arquivos acima de 4 MiB entram no inventário sem análise do conteúdo.
- TS/JS: imports, reexports, `require` e `import()` literais. Workspaces de `package.json`, `exports`, `imports`, aliases `paths` no `tsconfig.json` mais próximo e substituição de `.js` por fontes TypeScript. As variantes condicionais e imports de tipos entram juntos. Não simula o bundler nem resolve herança de `tsconfig`.
- Recursos JS/TS: reconhece leituras diretas de `Bun.file(...).text()` e similares, `fs.readFile[Sync]`, listas literais com `.map()` e `Bun.build({entrypoints: [...]})`. Resolve `path.join` e `path.resolve` a partir de `import.meta.dir`, `import.meta.dirname` e `__dirname`, inclusive via `const` simples. Se um import relativo ausente corresponder à saída de um único arquivo com `Bun.write` ou `fs.writeFile[Sync]`, liga o consumidor ao possível gerador (incluindo diretório padrão com `??`). Escritores ambíguos ficam sem resolução. Valores de runtime, aliases de funções e caminhos relativos ao diretório de execução podem passar despercebidos.
- Astro: frontmatter e scripts. MDX: imports em uma linha fora de cercas de código. Python: módulos locais, relativos e estrutura `src/`. Go: imports locais por `go.mod` e padrões simples de `go:embed`. Outras linguagens entram no inventário.
- **Sem dependentes** é uma pista, não uma autorização de remoção. `orphans` mostra candidatos entre módulos JS/TS, componentes e Python. Entradas implícitas, caminhos calculados e convenções de framework podem passar despercebidos. O filtro **Parse parcial** aponta arquivos onde o parser recuperou apenas parte da estrutura.

Verificação dentro de `project-map/`: `go test -p 2 ./...` e `go vet ./...`.
