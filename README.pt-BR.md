<p align="center">
  <img src="docs/souei.svg" alt="Souei" width="100%">
</p>

<p align="center">
  <strong>Reconhece o terreno e volta com o relatório</strong><br>
  Mapeia as dependências e a interface de um projeto em páginas HTML offline.
</p>

<p align="center"><a href="README.md">English</a> · <strong>Português</strong></p>

<p align="center">
  <a href="#instalação">Instalação</a> ·
  <a href="docs/usage.md">Guia de uso</a> ·
  <a href="docs/interfaces.md">Guia de interfaces</a> ·
  <a href="docs/architecture.md">Arquitetura</a> ·
  <a href="docs/roadmap.md">Roadmap</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>

O **Souei** lê o código de um projeto e liga arquivos, pacotes e componentes. O resultado é uma página que você abre no navegador e um JSON que scripts e agentes podem consultar. Ele não executa o código analisado, não usa a rede e não chama modelos.

> [!NOTE]
> O comando, as páginas geradas e o restante da documentação estão em inglês.

## O que ele faz

- **Dependências:** mostra quem usa um arquivo, o que uma mudança afeta e o caminho entre dois arquivos.
- **Interfaces React, Next.js, Vue e Nuxt:** abre cada rota em componentes, elementos, textos, estilos e recursos.
- **Páginas HTML:** infere componentes e extrai texto e dados em JSON ou Markdown sem executar os scripts.
- **Interfaces definidas em JSON:** mapeia controles, estado inicial e ações do json-render e liga os blocos do Tiptap aos respectivos registros.
- **Histórico:** compara scans e commits e mostra onde o projeto mudou.
- **Consulta no terminal:** responde em texto ou JSON, com limite de tamanho para caber no contexto de um agente.

Lê imports de JavaScript, TypeScript, Vue, Astro, MDX, HTML, Python e Go. Os demais arquivos entram no inventário.

## Como fica

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/map-dark.png">
    <img src="docs/images/map-light.png" alt="Mapa mental dos diretórios do próprio Souei" width="100%">
  </picture>
  <br><sub><code>souei scan .</code> no próprio Souei</sub>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/interface-dark.png">
    <img src="docs/images/interface-light.png" alt="Estrutura de uma rota Next.js, com o componente ProductGrid no inspetor" width="100%">
  </picture>
  <br><sub><code>souei scan .</code> em uma loja de exemplo em Next.js</sub>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/interface-nuxt-dark.png">
    <img src="docs/images/interface-nuxt-light.png" alt="Estrutura de uma rota Nuxt, com a página dentro do layout e o componente ProductGrid no inspetor" width="100%">
  </picture>
  <br><sub>A mesma loja em Nuxt</sub>
</p>

## Instalação

| | Em um projeto | No computador todo |
|---|---|---|
| Instalar | `npm install --save-dev @altvoratech/souei` | `npm install -g @altvoratech/souei` |
| Rodar | `npx --no-install souei scan .` | `souei scan .` |

O npm baixa só o binário do seu sistema: Linux ou Windows, em x64 ou arm64. No macOS, [compile o código](#compilar). Para experimentar sem instalar, use `npx @altvoratech/souei scan .`.

> [!IMPORTANT]
> O pacote é `@altvoratech/souei`. Sem `--no-install`, `npx souei` pode procurar outro pacote com o nome curto.

Em um projeto, o jeito mais fácil de chamar é por um script no `package.json`:

```json
{ "scripts": { "map": "souei scan ." } }
```

Veja [mais sobre o uso em um projeto](docs/usage.md#install-and-run).

### Atualizar

```sh
npx --no-install souei update    # Ou só souei update, se for global
```

Atualiza o pacote, move os relatórios de versões antigas, mantém o histórico e aponta os seus arquivos que ainda usam nomes antigos. É o único comando que usa a rede.

A versão 0.1.1 e as anteriores não têm esse comando. Nelas, rode uma vez `npx @altvoratech/souei@latest update`. Veja [o que ele atualiza](docs/usage.md#update).

### Compilar

Você precisa de Go 1.26 ou mais novo e de um compilador C.

```sh
git clone https://github.com/altvoratech/souei.git
cd souei
go test ./...
go build -o "$HOME/.local/bin/" ./cmd/souei
```

## Primeiros passos

Em qualquer pasta do projeto:

```sh
souei scan .
```

Os exemplos escrevem só `souei`. Se você instalou no projeto, use `npx --no-install souei`.

Os relatórios ficam em `souei/out/`, na raiz do repositório:

| Arquivo | Conteúdo |
|---|---|
| `souei.html` | Pacotes, árvore, mapa mental, interface, rastreamento e histórico |
| `souei.json`, `ui/` | Os mesmos dados para scripts e agentes |
| `souei.db` | Histórico dos scans, em SQLite. Guarde |
| `cache.db` | Deixa o próximo scan mais rápido. Pode apagar |

O primeiro `scan` cria as regras para o Git ignorar essa pasta.

### Agentes de código

O Souei vem com uma skill que ensina os agentes quando usar cada consulta. Com o Souei instalado no projeto:

```sh
npx library-skills --skill souei --yes
```

Acrescente `--claude` para o Claude Code. Veja as [outras formas de instalar](docs/usage.md#teach-coding-agents-to-use-it).

## Comandos mais usados

| Pergunta | Comando |
|---|---|
| Quem é afetado se eu mudar este arquivo? | `souei impact --all src/auth.ts` |
| Do que ele depende? | `souei deps src/auth.ts` |
| Como dois arquivos se ligam? | `souei trace src/app.ts src/db.ts` |
| Quais scans eu já fiz? | `souei history` |
| O que mudou desde o último scan diferente? | `souei diff` |
| E entre os últimos commits? | `souei scan --commits 5 .` e `souei diff --git` |
| Onde está este botão? | `souei ui search "salvar"` |
| O que há dentro deste componente? | `souei ui read ProductGrid` |

As opções vêm antes do alvo. Mudou o código? Acrescente `--refresh`, como em `souei impact --refresh src/auth.ts`, ou faça outro scan.

Veja [todos os comandos e opções](docs/usage.md#commands) ou rode `souei help <comando>`. O [guia de uso](docs/usage.md), em inglês, também explica o [histórico](docs/usage.md#history-of-scans) e os [limites da análise](docs/usage.md#coverage-and-limits).

## Licença

[MIT](LICENSE)
