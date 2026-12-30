package cli

const usage = `Souei — find out how the files and packages of your project connect.

First use, at the root of the project:
  souei scan .
  xdg-open souei/out/souei.html

The HTML works offline. Queries read the last saved map.
After changing the code, run scan again to update the map.

Usage: souei <command> [options] [target]

  scan [directory]   Maps dependencies and interface at the project root.
  ui                 Queries routes, components and styles. See souei help ui.
  update [directory] Updates Souei and what older versions saved.
  export             Rebuilds the offline HTML from the saved map.
  validate           Checks integrity and outdated HTML.
  inspect <target>   Shows the details of a file or package in JSON.
  deps <target>      What does the target depend on?
  impact <target>    Who depends on the target and may be affected by a change?
  trace <from> <to>  Explains the shortest dependency path between two files.
  orphans            Lists files without detected consumers for review.
  history            Lists the scans you made of this project.
  diff [A B]         Compares local scans or, with --git, imported commits.

The target can be a file relative to the root, a package folder or its name.
Put the options before the target. Use --all in deps or impact to follow
indirect dependencies too.

To include the last 5 commits of another project without leaving this one:
  souei scan --commits 5 ~/projects/app
  souei inspect --root ~/projects/app main.go

By default, scan analyzes the whole project and saves to
souei/out/ at the root of the Git repository, even from a subfolder.
Without Git, the root is the given directory.
To save somewhere else, use --out DIR in scan and in the queries.

Help for a command: souei help scan  or  souei impact --help`

const uiHelp = `Usage: souei ui <command> [target] [options]
  scan [directory]              The same as souei scan, which maps both. The
                                queries read ui/index.json and ui/components/
                                (one JSON per source file)
  export [--input map.json] [--out file.html | --stdout]
  export --route / --region hero --portable --include-source
  export --component HomePage --include-snapshots --snapshots DIR
  export --reference A --target B [--visual]
  validate [--strict] [--format html]
  indexes --routes --tokens --components --assets | --all
  search "terms" [--limit 10]   Searches names, tags, text, classes and script data
  read <component|file>         Shows saved structure, bindings and data
                                Both: --max-bytes 24000 (0 = no limit)
  read page.html --format markdown --out page.md
                                Saves text in reading order and extracted data
  read app/spec.json            Inspects a json-render spec or Tiptap document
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
UI queries read the saved map. Use --input DIR/ui/index.json or --refresh. Use a route or a component name.
Scan and reconstructed previews do not run project scripts. Capture runs the
page in Chromium. check exits with an error on differences.
Example: souei ui context / --region hero --budget 16000`

const commonOptions = `

Common options (before the target):
  --root DIR    Project or one of its subfolders. Default: current directory.
  --out DIR     Reports folder (in export, the HTML file).
  --input FILE  Uses a saved JSON. Do not combine with --refresh.
  --refresh     Updates the map before the query. Only diff and history
                record it: the other queries leave the history alone.
  -h, --help    Shows this help.`

const targetHelp = `
Use the path of the file or package folder relative to the analyzed root,
or the name of the local package. The query uses the last saved scan.`

var commandHelp = map[string]string{
	"export":   "Usage: souei export [--input map.json] [--out file.html | --stdout]",
	"validate": "Usage: souei validate [--input map.json]",
	"update": `Usage: souei update [--no-install] [directory]

Updates everything that an older version left behind:
  1. The package, to the latest version, with the npm, pnpm, Yarn or Bun of the
     project. It changes package.json and the lockfile. A global Souei updates
     the global installation.
  2. The saved reports: moves project-map/out/ to souei/out/, keeps the history
     and maps the project again, without recording a scan.
  3. Lists the lines of your files that use former names, and copies of the
     skill for agents from another version. It does not change them.

This is the only command that uses the network. With --no-install, it skips
the package and works offline.

Examples:
  souei update
  npx --no-install souei update
  souei update --no-install ~/projects/app`,

	"scan": `Usage: souei scan [options] [directory]

Analyzes the project of the given directory or, if omitted, of --root.
The root is that of the Git repository; without Git, the directory itself.
With --out, analyzes exactly the given directory, even if it is a subfolder.
In souei/out/ at the project root, you will find:
  souei.html   Dependencies, interface and history. It works offline.
  souei.json   Data used by inspect, deps, impact, trace and orphans.
  ui/          Data used by the souei ui queries.
  souei.db     History: the log and the maps of the last 50 scans.
  cache.db     Makes the next scan faster. It can be deleted.

  --note "text"    A different note creates another snapshot, even without edits.
  --commits N      Rebuilds the last 1 to 10 commits, including HEAD.
                   Follows the first parent of merges. Each new version needs
                   an analysis. Repeat the option to update the selection.
  --no-history     Does not read or update the history or the cache.
  --all            Adds validation, indexes and static previews of the interface.

Examples:
  souei scan .
  souei scan --commits 5 .
  xdg-open souei/out/souei.html
  souei scan --note "before the refactoring" .
  souei history

To try another project without writing to it, use a separate output:
  souei scan --out /tmp/app-map ~/projects/app
  souei inspect --out /tmp/app-map main.go`,

	"inspect": `Usage: souei inspect [options] <file-or-package>

Shows in JSON the imports, exports and consumers of a file, or the
links and references of a package.` + targetHelp + `

Examples:
  souei inspect src/index.ts
  souei inspect packages/client
  souei inspect @scope/client`,

	"deps": `Usage: souei deps [options] <file-or-package>

Lists the direct local dependencies of the target. If A imports B and B
imports C, deps A shows B; deps --all A shows B and C.` + targetHelp + `

  --all   Also follows indirect dependencies.

Examples:
  souei deps src/index.ts
  souei deps --all packages/cli

In packages, runtime, dev, peer and optional come from package.json.
import, test and script are uses found in the code; build is a path
used in the build.`,

	"impact": `Usage: souei impact [options] <file-or-package>

Lists who depends on the target. If A imports B and B imports C, impact C
shows B; impact --all C shows A and B.` + targetHelp + `

  --all   Also follows indirect consumers.

Examples:
  souei impact src/utils.ts
  souei impact --all @scope/client

For packages, check the path references too: a script or workflow may
use the folder without importing the package.`,

	"trace": `Usage: souei trace [options] <source> <destination>

Shows a shortest path from source to destination, following dependencies
of the last scan. Use two files relative to the root, in consumer → resource order.
Includes static read links, build entries and detected generators.
It is a structural relation, not a record of execution.

Example:
  souei trace src/index.ts src/lib/format.ts`,

	"orphans": `Usage: souei orphans [options]

Lists JS/TS modules, components and Python files without internal dependents
detected in the last scan. Dynamic entries and framework conventions may go
unnoticed. Review the candidates before removing files.

Examples:
  souei orphans
  souei inspect src/file.ts`,

	"history": `Usage: souei history [options]

Lists scans and imported commits in the order they were recorded. Each one
has a number and a SHA-256 fingerprint of the mapped paths and bytes.
If the scans show A → B → A, the third one points out the return to the first.
A scan identical to the previous one, on the same commit, is not recorded again.

  souei scan .
  # After changing or restoring files, run another scan.
  souei scan .
  souei history

The local log stays in souei.db even when a detailed map expires.
It does not store the files or watch for changes between scans.`,

	"diff": `Usage: souei diff [options] [A B]

Compares the last two distinct scans. If there is only one scan, its base
is the last imported commit with different content or structure.
  +  file created
  -  file removed
  ~  change in content or structure
After the files come the routes, components and CSS tokens.

  A B     Two records of souei history, among the last 50 scans.

  --git   Compares the two most recent commits imported by scan.

To look at versions from before the first scan:
  souei scan --commits 5 .
  souei diff --git
  # In the HTML, choose any pair in History / Diff.

Example:
  souei scan --note "before" .
  # Change the structure of the project.
  souei scan --note "after" .
  souei diff

Old versions without SHA-256 only allow comparing the structure.
To compare the content of the lines, use git diff.`,
}
