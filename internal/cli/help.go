package cli

const usage = `Project Map — descubra como os arquivos e pacotes do projeto se conectam.

Primeiro uso, na raiz do projeto:
  project-map scan .
  xdg-open project-map/out/project-map.html

O HTML funciona offline. As consultas leem o último mapa salvo.
Depois de mudar o código, rode scan novamente para atualizar o mapa.

Uso: project-map <comando> [opções] [alvo]

  ui                 Mapeia interfaces JSX/TSX. Veja project-map help ui.
  scan [diretório]   Gera HTML, JSON e histórico na raiz do projeto.
  export             Recria o HTML offline a partir do mapa salvo.
  validate           Verifica integridade e HTML desatualizado.
  inspect <alvo>     Mostra os detalhes de um arquivo ou pacote em JSON.
  deps <alvo>        De que o alvo depende?
  impact <alvo>      Quem depende do alvo e pode ser afetado por uma mudança?
  trace <de> <até>   Explica o menor caminho de dependências entre dois arquivos.
  orphans            Lista arquivos sem consumidores detectados para revisão.
  history            Mostra impressões SHA-256 e retornos a estados anteriores.
  diff               Compara scans locais ou, com --git, commits importados.

O alvo pode ser um arquivo relativo à raiz, a pasta de um pacote ou seu nome.
Coloque as opções antes do alvo. Use --all em deps ou impact para seguir
também as dependências indiretas.

Para incluir os 5 últimos commits de outro projeto sem sair daqui:
  project-map scan --commits 5 ~/projetos/trad
  project-map inspect --root ~/projetos/trad main.go

Por padrão, scan e ui scan analisam o projeto inteiro e salvam em
project-map/out/ na raiz do repositório Git, mesmo a partir de uma subpasta.
Sem Git, a raiz é o diretório indicado.
Para salvar em outro lugar, use --out DIR no scan e nas consultas.

Ajuda por comando: project-map help scan  ou  project-map impact --help`

const uiHelp = `Uso: project-map ui <comando> [alvo] [opções]
  scan [diretório]              Salva em project-map/out/, na raiz do projeto:
                                project-map-ui.html, ui/index.json e
                                ui/components/ (um JSON por arquivo-fonte)
  scan [diretório] --out DIR    Analisa só o diretório e grava os arquivos em DIR
  scan . --all                  Inclui validação, índices e previews estáticos
  export [--input mapa.json] [--out arquivo.html | --stdout]
  export --route / --region hero --portable --include-source
  export --component HomePage --include-snapshots --snapshots DIR
  export --reference A --target B [--visual]
  validate [--strict] [--format html]
  indexes --routes --tokens --components --assets | --all
  search "termos" [--limit 10]  Procura em nomes, tags, textos e classes
  read <componente|arquivo>     Mostra a estrutura salva em texto
                                Ambos: --max-bytes 24000 (0 = sem limite)
  components | tokens
  preview / --mode reconstructed|wireframe|captured [--embed-assets]
  verify --reference DIR --preview home.html --views 390x844
  verify --url http://localhost:3000 --route /
  routes | tree | inspect | context | styles | assets
  --root DIR --route / --region hero --budget 32000 --format markdown
  contract / --region hero --out home.ui.json
  check --contract home.ui.json --target DIR
  diff --reference DIR --target DIR --route /
  capture --url http://localhost:3000 --views 390x844,1366x768 --out DIR
  check --visual --reference DIR --target DIR --views 390x844,1366x768
Consultas UI leem o mapa salvo. Use --input DIR/ui/index.json ou --refresh. Use uma rota ou nome de componente.
A captura executa a página no Chromium. check sai com erro em divergências.
Exemplo: project-map ui context / --region hero --budget 16000`

const commonOptions = `

Opções comuns (antes do alvo):
  --root DIR   Projeto ou uma subpasta dele. Padrão: diretório atual.
  --out DIR    Pasta de relatórios (em export, arquivo HTML).
  --input ARQ  Usa JSON salvo. Não combine com --refresh.
  --refresh    Atualiza o mapa antes de consultar.
  -h, --help   Mostra esta ajuda.`

const targetHelp = `
Use o caminho do arquivo ou da pasta do pacote relativo à raiz analisada,
ou o nome do pacote local. A consulta usa o último scan salvo.`

var commandHelp = map[string]string{
	"export":   "Uso: project-map export [--input mapa.json] [--out arquivo.html | --stdout]",
	"validate": "Uso: project-map validate [--input mapa.json]",
	"scan": `Uso: project-map scan [opções] [diretório]

Analisa o projeto do diretório indicado ou, se omitido, o de --root.
A raiz é a do repositório Git; sem Git, é o próprio diretório. Com --out,
analisa exatamente o diretório indicado, mesmo que seja uma subpasta.
Em project-map/out/ na raiz do projeto, você encontra:
  project-map.html   Mapa visual. Abra no navegador, funciona offline.
  project-map.json   Dados usados por inspect, deps, impact, trace e orphans.
  history.json       Registro de passagens e até 10 mapas de cada origem.

  --note "texto"   Uma nota diferente cria outro snapshot, mesmo sem edições.
  --commits N      Reconstrói os últimos 1 a 10 commits, incluindo HEAD.
                   Segue o primeiro pai dos merges. Cada versão nova exige
                   uma análise. Repita a opção para atualizar a seleção.
  --no-history     Não lê nem atualiza o histórico.

Exemplos:
  project-map scan .
  project-map scan --commits 5 .
  xdg-open project-map/out/project-map.html
  project-map scan --note "antes da refatoração" .
  project-map history

Para testar outro projeto sem gravar nele, use uma saída separada:
  project-map scan --out /tmp/mapa-trad ~/projetos/trad
  project-map inspect --out /tmp/mapa-trad main.go`,

	"inspect": `Uso: project-map inspect [opções] <arquivo-ou-pacote>

Exibe em JSON os imports, exports e consumidores de um arquivo ou os
vínculos e referências de um pacote.` + targetHelp + `

Exemplos:
  project-map inspect src/index.ts
  project-map inspect packages/client
  project-map inspect @opencode/client`,

	"deps": `Uso: project-map deps [opções] <arquivo-ou-pacote>

Lista as dependências locais diretas do alvo. Se A importa B e B importa C,
deps A mostra B; deps --all A mostra B e C.` + targetHelp + `

  --all   Segue também as dependências indiretas.

Exemplos:
  project-map deps src/index.ts
  project-map deps --all packages/cli

Nos pacotes, runtime, dev, peer e optional vêm do package.json.
import, test e script indicam usos encontrados no código; build indica
um caminho usado na compilação.`,

	"impact": `Uso: project-map impact [opções] <arquivo-ou-pacote>

Lista quem depende do alvo. Se A importa B e B importa C, impact C
mostra B; impact --all C mostra A e B.` + targetHelp + `

  --all   Segue também os consumidores indiretos.

Exemplos:
  project-map impact src/utils.ts
  project-map impact --all @opencode/client

Para pacotes, confira também as referências de caminho: um script ou
workflow pode usar a pasta mesmo sem importar o pacote.`,

	"trace": `Uso: project-map trace [opções] <origem> <destino>

Mostra um caminho mínimo da origem até o destino, seguindo dependências
do último scan. Use dois arquivos relativos à raiz, na ordem consumidor → recurso.
Inclui vínculos estáticos de leitura, entradas de build e geradores detectados.
É uma relação estrutural, não um registro de execução.

Exemplo:
  project-map trace src/index.ts src/lib/format.ts`,

	"orphans": `Uso: project-map orphans [opções]

Lista módulos JS/TS, componentes e arquivos Python sem dependentes internos
detectados no último scan. Entradas dinâmicas e convenções de frameworks
podem passar despercebidas. Revise os candidatos antes de remover arquivos.

Exemplos:
  project-map orphans
  project-map inspect src/arquivo.ts`,

	"history": `Uso: project-map history [opções]

Lista os scans e commits importados em ordem de registro. Cada passagem
tem um número e uma impressão SHA-256 dos caminhos e bytes mapeados.
Se os scans mostrarem A → B → A, o terceiro aponta o retorno ao primeiro.
Um scan idêntico ao anterior, no mesmo commit, não duplica a passagem.

  project-map scan .
  # Depois de alterar ou restaurar arquivos, rode outro scan.
  project-map scan .
  project-map history

O registro local fica em history.json mesmo quando um mapa detalhado expira.
Ele não guarda os arquivos nem observa mudanças entre scans.`,

	"diff": `Uso: project-map diff [opções]

Compara os dois últimos scans distintos. Se houver só um scan, usa como
base o último commit importado com conteúdo ou estrutura diferente.
  +  arquivo criado
  -  arquivo removido
  ~  mudança de conteúdo ou estrutura

  --git   Compara os dois commits mais recentes importados pelo scan.

Para consultar versões anteriores ao primeiro scan:
  project-map scan --commits 5 .
  project-map diff --git
  # No HTML, escolha qualquer par em Histórico / Diff.

Exemplo:
  project-map scan --note "antes" .
  # Faça uma alteração na estrutura do projeto.
  project-map scan --note "depois" .
  project-map diff

Versões antigas sem SHA-256 só permitem comparar a estrutura.
Para comparar o conteúdo das linhas, use git diff.`,
}
