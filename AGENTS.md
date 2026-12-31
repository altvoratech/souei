# Regras do Souei

O Souei é uma CLI em Go, com páginas em TypeScript, que mapeia dependências e interfaces React/Next.js e Vue/Nuxt de um projeto e gera HTML offline e JSON. Repositório: `altvoratech/souei`, branch `main`.

## Antes de compilar

**SEMPRE rode a bateria de testes do Go antes de compilar:**

```sh
go vet ./...
go test ./...
go build -o "$HOME/.local/bin/" ./cmd/souei
```

- Mudou a captura ou as páginas? Rode também `UI_BROWSER=1 go test ./...`, que usa o Chromium.
- Mudou `web/`? Rode `npm run build` e `npm run check` em `web/` e inclua no commit os HTMLs de `internal/web`, que são gerados. **Nunca edite esses HTMLs à mão.**
- Mudou o JSON que o Go entrega às páginas? Ajuste os tipos em `web/src/*/types.ts` e atualize as amostras: `UPDATE_SAMPLES=1 go test -run TestWebSamples ./internal/cli`.
- Mudou algo em `npm/`? Os testes estão em `npm/smoke.mjs` e `npm/update-smoke.mjs`, que usa um registro npm local; o CI os executa no Linux e no Windows. O Mac saiu do npm e do CI na 0.2.0: o foco é o Linux.
- O build exige CGO, por causa do Tree-sitter.

## Proteção

Este repositório é protegido pelo Argos, uma ferramenta interna. Os hooks de `.githooks` chamam o comando `argos` em cada commit e cada push, em qualquer branch, e recusam o que quebra as regras do [argos.toml](argos.toml): segredos, links, estrutura e arquivos que mudam juntos. O push também roda os testes.

- Recusou? A mensagem diz a regra. Corrija a causa e tente de novo.
- Num clone novo, ligue os hooks: `git config core.hooksPath .githooks`. O comando `argos` precisa estar no `PATH`; sem ele, deixe os hooks desligados e rode os testes à mão.
- Não use `--no-verify`. Uma exceção vai na mensagem do commit, com o motivo: `Argos-Allow: together/changelog - só move código`.

## Onde fica cada coisa

| Mudança | Lugar |
|---|---|
| Comando, opção ou ajuda | `internal/cli` |
| Inventário, imports e commits | `internal/scan` |
| Modelo do mapa, `deps`, `impact`, `trace` | `internal/project` |
| Versões e diff | `internal/history` |
| Leitura de arquivos `.vue` | `internal/vue` |
| Convenções do Nuxt: aliases, componentes, rotas e layouts | `internal/nuxt` |
| Leitura de JSX, templates Vue, HTML, JSON (json-render e Tiptap), rotas e estilos | `internal/ui/extract` |
| Demais recursos de `ui` | `internal/ui/<pacote>` |
| Páginas HTML, em TypeScript | `web/src/map` e `web/src/interface` |
| Inserção dos dados nas páginas | `internal/web` |
| Pacotes npm | `npm` |
| Skill que ensina os agentes a usar o Souei | `skills/souei` |

A [arquitetura](docs/architecture.md) explica as dependências entre os pacotes. `scan`, `project` e `history` não importam nada de `internal/ui`.

## O que não pode mudar sem combinar

- `scan` faz os dois mapas, dependências e interface, em uma só passada. **Sempre** gera HTML e salva em `souei/out/`, na raiz do repositório Git. `ui scan` é o mesmo comando.
- O histórico fica em `souei.db`, em SQLite, com limite de 10 scans (`keepScans`): o Souei mostra a mudança em curso, não acumula histórico. Nada de acumular histórico em JSON.
- Os nomes dos relatórios (`souei.json`, `souei.html`, `ui/`) são lidos por outras ferramentas, como o Argos. Trocar um nome exige converter os mapas salvos, em `internal/files/reports.go`.
- O Souei não executa o código analisado e não chama modelos. **Só `souei update` usa a rede**, para atualizar o pacote com o npm, pnpm, Yarn ou Bun do usuário. Isso fica em `npm/souei/bin/update.js`, fora do binário em Go, que continua offline.
- Mapas e históricos já salvos continuam legíveis. Se o formato precisar mudar, qualquer comando converte, em `adoptReports` (`internal/cli/update.go`).
- O `souei update` não altera arquivos do usuário, além do `package.json` e do lockfile. O resto ele aponta, com arquivo e linha.
- Trocou o nome de um arquivo, pasta ou comando? Ensine o `souei update` a encontrar o nome antigo.

## Código

- Nomes em inglês: arquivos, pastas, identificadores, comandos e seções do changelog. A ajuda da CLI, as mensagens e as páginas HTML também são em inglês.
- Um pacote por responsabilidade, com nome do que ele faz. Nada de `utils` ou `common`.
- Prefira o parser ao regex para ler código, CSS ou JSX.
- Uma inferência aparece como inferência na saída. O que a análise não resolve vira diagnóstico, nunca palpite.
- Nas páginas, texto vindo do projeto só entra em HTML por `escapeHtml` ou como nó de texto.
- Teste novo cobre um caso de borda ou um erro que alguém perceberia, não a implementação.

## Documentação

- README, `docs/`, changelog e descrições do npm são em inglês, para quem usa. Detalhes internos ficam em `docs/architecture.md`.
- Mudou o `README.md`? Atualize também o `README.pt-BR.md`.
- Mudança visível entra no `CHANGELOG.md`, em **[Unreleased]**, sob Breaking Changes, Added, Changed, Fixed ou Removed.
- Mudou um comando, uma opção ou um limite da análise? Confira `skills/souei/SKILL.md`: ela vai no pacote npm e os agentes seguem o que está lá.
- O README só apresenta. Comandos vão em `docs/usage.md` e `docs/interfaces.md`.

## Commits e versões

- Mensagens no padrão `feat(ui): ...`, em português. Marque quebras com `!`.
- Nunca grave credenciais nem mapas de projetos privados. As imagens de `docs/images` usam só o próprio Souei e um projeto de exemplo.
- Publicar no npm exige confirmação do dono: a tag `v*` dispara o workflow `release.yml`.

## Referências

- Documentação do Go: https://go.dev/doc/
- No recall (MCP): https://genkit.dev/llms-go.txt
