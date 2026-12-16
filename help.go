package main

const usage = `Project Map — descubra como os arquivos e pacotes do projeto se conectam.

Primeiro uso, na raiz do projeto:
  project-map scan .
  xdg-open project-map/out/project-map.html

O HTML funciona offline. As consultas leem o último mapa salvo.
Depois de mudar o código, rode scan novamente para atualizar o mapa.

Uso: project-map <comando> [opções] [alvo]

  scan [diretório]   Gera o mapa em HTML e JSON e registra o histórico.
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

Por padrão, os relatórios ficam em project-map/out/ na raiz analisada.
Para salvar em outro lugar, use --out DIR no scan e nas consultas.

Ajuda por comando: project-map help scan  ou  project-map impact --help`

const commonOptions = `

Opções comuns (antes do alvo):
  --root DIR   Raiz do projeto. Padrão: diretório atual.
  --out DIR    Pasta dos relatórios. Padrão: <raiz>/project-map/out/.
  -h, --help   Mostra esta ajuda.`

const targetHelp = `
Use o caminho do arquivo ou da pasta do pacote relativo à raiz analisada,
ou o nome do pacote local. A consulta usa o último scan salvo.`

var commandHelp = map[string]string{
	"scan": `Uso: project-map scan [opções] [diretório]

Analisa o diretório indicado ou, se omitido, a raiz definida por --root.
Em project-map/out/ dentro do projeto analisado, você encontra:
  project-map.html   Visualizador offline com busca, árvore e mapa mental.
  project-map.json   Dados usados por inspect, deps, impact, trace e orphans.
  history.json       Registro de passagens e até 10 mapas de cada origem.

  --note "texto"   Anota a versão atual. Se nada mudou, atualiza a última nota.
  --commits N      Reconstrói os últimos 1 a 10 commits, incluindo HEAD.
                   Segue o primeiro pai dos merges. Cada versão nova exige
                   uma análise. Repita a opção para atualizar a seleção.
  --no-history     Gera só HTML e JSON, sem ler nem atualizar o histórico.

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
