# Changelog do Souei

Mudanças que afetam quem usa o Souei. O formato segue o [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/), e as versões, o [versionamento semântico](https://semver.org/lang/pt-BR/).

## [Não publicado]

Primeira versão numerada, `0.1.0`. O Project Map passa a se chamar **Souei**.

### Mudanças incompatíveis

- O comando `project-map` agora é `souei`. A pasta `project-map/out/` e os nomes dos relatórios continuam iguais.
- `scan` e `ui scan` analisam sempre o projeto inteiro e salvam na raiz do repositório Git, mesmo quando executados em uma subpasta. Antes, criavam um `project-map/out/` ali. Com `--out`, a análise continua restrita ao diretório indicado.
- O mapa de interface mudou de formato. Rode `souei ui scan .` para gerar o novo, que substitui `ui/manifest.json` por `ui/index.json`, um JSON por arquivo em `ui/components/` e `ui/styles.json`.
- `ui components` e `indexes --components` listam só linhas e dependências. A árvore completa está em `ui read` e `ui inspect`.

### Adicionado

- **Mapa de interfaces React e Next.js.** `souei ui scan .` gera uma página com rotas, componentes, blocos, estilos, recursos e diagnósticos. A página expande componentes no lugar, encaixa cada rota nos layouts e tem busca, filtros e inspetor.
- `ui search` e `ui read` localizam e abrem componentes no terminal, com limite de bytes na saída.
- `ui contract` e `ui check` verificam se uma interface mantém a estrutura combinada. Com `--visual`, `ui check` compara a renderização das duas versões no Chromium.
- `export` recria o HTML a partir do mapa salvo, sem nova análise.
- `if (...) return` e `switch` aparecem como condições na estrutura; o que vem depois do retorno é marcado como "senão".
- Pacote npm `@altvoratech/souei`, com binários para Linux, macOS e Windows.
- `souei --version` e licença MIT.

### Alterado

- As páginas HTML ficaram menores: a do mapa passa de 121 KB para 64 KB, sem contar os dados do projeto.
- As consultas, `--target` e `--reference` encontram o mapa na raiz do projeto, de qualquer subpasta.
- O CSS é lido por um parser próprio, que preserva a ordem das regras e os blocos `@media`, `@supports` e `@layer`, com aninhamento e diretivas do Tailwind.

### Corrigido

- A prévia de interface aplicava regras condicionais de CSS como se valessem sempre.
- `ui` com um comando inexistente dizia "alvo não encontrado". Agora informa que o comando não existe.

---

As entradas abaixo são de quando o projeto se chamava Project Map. Não havia versões numeradas, e os comandos aparecem com o nome da época.

## 2026-12-17

### Alterado

- `project-map.json` guarda só o mapa atual, sem repetir o histórico nem gravar listas vazias. `inspect` continua mostrando o JSON completo.
- `history.json` guarda a versão mais recente inteira e as anteriores como diferenças. Históricos antigos são convertidos no próximo `scan`.
- Scans e commits importados ignoram também `.venv/`, `__pycache__/`, `.turbo/`, `.next/`, `.astro/` e `.wrangler/`.
- Qualquer pasta indicada em `--out` dentro do projeto recebe um `.gitignore`.

### Corrigido

- A numeração das passagens não se repete mais depois que os mapas antigos expiram.

## 2026-12-16

Primeira versão independente. O projeto nasceu no Editorial Manager e ganhou o motor em Go durante a análise do Ciel Agent.

### Adicionado

- `scan` gera JSON e HTML offline a partir do inventário do Git, ou do diretório quando não há repositório.
- Leitura de imports em TypeScript, JavaScript, Python, Go, Astro e MDX, com workspaces, aliases do `tsconfig.json`, `exports`, `imports` condicionais e imports dinâmicos literais.
- Leituras de arquivos e entradas de build em JS/TS entram no mapa como vínculos.
- `inspect`, `deps`, `impact` e `orphans` consultam o último mapa. `--all` segue os vínculos indiretos.
- `trace` e a aba **Rastrear** mostram um caminho mínimo entre dois arquivos.
- Página com pacotes, árvore, mapa mental de diretórios e conexões, busca, filtros e inspetor.
- `scan --commits N` lê de 1 a 10 commits sem checkout. `diff --git` compara os dois últimos.
- `history` e a aba **Histórico / Diff** registram cada estado analisado, com notas, e apontam quando o projeto volta a um estado anterior.
- O diff separa mudanças só de fim de linha (LF/CRLF) das mudanças de conteúdo.
- Ajuda em português por comando e progresso no terminal. `NO_COLOR=1` desativa as cores.

[Não publicado]: https://github.com/altvoratech/souei/commits/main
