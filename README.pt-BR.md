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
  <a href="docs/interfaces.md">Interfaces React</a> ·
  <a href="docs/architecture.md">Arquitetura</a> ·
  <a href="docs/roadmap.md">Roadmap</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>

O **Souei** lê o código de um projeto e liga arquivos, pacotes e componentes. O resultado é uma página que você abre no navegador e um JSON que scripts e agentes podem consultar. Ele não executa o código analisado, não usa a rede e não chama modelos.

> [!NOTE]
> O comando, as páginas geradas e o restante da documentação estão em inglês.

## O que ele faz

- **Dependências:** mostra quem usa um arquivo, o que uma mudança afeta e o caminho entre dois arquivos.
- **Interfaces React e Next.js:** abre cada rota em componentes, elementos, textos, estilos e recursos.
- **Histórico:** compara scans e commits e mostra onde o projeto mudou.
- **Consulta no terminal:** responde em texto ou JSON, com limite de tamanho para caber no contexto de um agente.

Lê imports de JavaScript, TypeScript, Astro, MDX, Python e Go. Os demais arquivos entram no inventário.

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
  <br><sub><code>souei scan .</code> em uma loja de exemplo</sub>
</p>

## Instalação

Como dependência de desenvolvimento do projeto:

```sh
npm install --save-dev @altvoratech/souei
```

O npm baixa só o binário do seu sistema: Linux, macOS ou Windows, em x64 ou arm64. Rode com `npx souei` ou por um script do `package.json`.

Para experimentar sem instalar, use `npx @altvoratech/souei scan .`.

### Compilar

Você precisa de Go 1.26 ou mais novo e de um compilador C.

```sh
git clone https://github.com/altvoratech/souei.git
cd souei
go test ./...
go build -o "$HOME/.local/bin/souei" ./cmd/souei
```

## Primeiros passos

Em qualquer pasta do projeto:

```sh
souei scan .
```

Os relatórios ficam em `souei/out/`, na raiz do repositório:

| Arquivo | Conteúdo |
|---|---|
| `souei.html` | Pacotes, árvore, mapa mental, interface, rastreamento e histórico |
| `souei.json`, `ui/` | Os mesmos dados para scripts e agentes |
| `souei.db` | Histórico dos scans, em SQLite |

O primeiro `scan` cria as regras para o Git ignorar essa pasta.

### Agentes de código

O Souei vem com uma skill que ensina os agentes quando usar cada consulta. Com o Souei instalado no projeto:

```sh
npx library-skills --skill souei
```

Veja as [outras formas de instalar](docs/usage.md#teach-coding-agents-to-use-it).

## Comandos mais usados

| Pergunta | Comando |
|---|---|
| Quem é afetado se eu mudar este arquivo? | `souei impact --all src/auth.ts` |
| Do que ele depende? | `souei deps src/auth.ts` |
| Como dois arquivos se ligam? | `souei trace src/app.ts src/db.ts` |
| O que mudou desde o último scan? | `souei diff` |
| E entre os últimos commits? | `souei scan --commits 5 .` e `souei diff --git` |
| Onde está este botão? | `souei ui search "salvar"` |
| O que há dentro deste componente? | `souei ui read ProductGrid` |

`souei help <comando>` mostra as opções com exemplos. O [guia de uso](docs/usage.md) explica cada relatório, além da [cobertura e dos limites](docs/usage.md#coverage-and-limits) da análise.

## Licença

[MIT](LICENSE)
