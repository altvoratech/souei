# Interfaces React e Next.js

[← Souei](../README.md)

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

## Arquivos gerados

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

## Comparar renderizações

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
