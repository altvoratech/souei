package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/history"
	"github.com/altvoratech/souei/internal/progress"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/scan"
	"github.com/altvoratech/souei/internal/web"
)

type coreOptions struct {
	cmd, help                        string
	input, root, note, page          string
	refresh, stdout, all, gitDiff    bool
	noHistory                        bool
	commits                          int
	args                             []string
	dir, dest, jsonPath, historyPath string
}

func parseCore(cmd string, args []string) (*coreOptions, error) {
	help, ok := commandHelp[cmd]
	if !ok {
		return nil, fmt.Errorf("comando desconhecido: %s\nVeja os comandos com souei --help", cmd)
	}
	o := &coreOptions{cmd: cmd, help: help + commonOptions}
	out := ""
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprintln(flags.Output(), o.help) }
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		flags.SetOutput(os.Stdout)
	}
	flags.StringVar(&o.input, "input", "", "")
	flags.BoolVar(&o.refresh, "refresh", false, "")
	flags.BoolVar(&o.stdout, "stdout", false, "")
	flags.StringVar(&o.root, "root", ".", "")
	flags.StringVar(&out, "out", "", "")
	flags.BoolVar(&o.all, "all", false, "")
	flags.StringVar(&o.note, "note", "", "")
	flags.BoolVar(&o.noHistory, "no-history", false, "")
	if cmd == "scan" {
		flags.Func("commits", "", func(value string) error {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 10 {
				return errors.New("use de 1 a 10 commits")
			}
			o.commits = n
			return nil
		})
		if len(args) > 1 && !strings.HasPrefix(args[0], "-") {
			args = append(slices.Clone(args[1:]), args[0])
		}
	}
	if cmd == "diff" {
		flags.BoolVar(&o.gitDiff, "git", false, "")
	}
	if err := flags.Parse(args); err != nil {
		return nil, err
	}
	o.args = flags.Args()
	if err := o.check(); err != nil {
		return nil, err
	}
	if cmd == "export" {
		o.page, out = out, ""
	}
	return o, o.locate(out)
}

func (o *coreOptions) check() error {
	want := len(o.args)
	switch o.cmd {
	case "scan":
		if len(o.args) > 1 {
			return errors.New(o.help)
		}
		if o.noHistory && o.note != "" {
			return errors.New("--note precisa do histórico. Remova --no-history para registrar a nota.")
		}
		if o.noHistory && o.commits > 0 {
			return errors.New("--commits precisa do histórico. Remova --no-history para importar commits.")
		}
		if len(o.args) == 1 {
			o.root = o.args[0]
		}
	case "diff", "orphans", "history":
		want = 0
	case "inspect", "deps", "impact":
		want = 1
	case "trace":
		want = 2
	}
	if len(o.args) != want {
		return errors.New(o.help)
	}
	return nil
}

// locate resolves the project root and the saved files.
func (o *coreOptions) locate(out string) error {
	// An explicit --out keeps the given directory as the exact scan root.
	resolve := filepath.Abs
	if out == "" {
		resolve = files.ProjectRoot
	}
	var err error
	if o.dir, err = resolve(o.root); err != nil {
		return err
	}
	if out == "" {
		out = files.ReportsDir(o.dir)
	}
	if o.dest, err = filepath.Abs(out); err != nil {
		return err
	}
	if o.dest == o.dir || strings.HasPrefix(o.dir, o.dest+string(filepath.Separator)) {
		return errors.New("use uma pasta de saída separada da raiz")
	}
	o.jsonPath = filepath.Join(o.dest, "project-map.json")
	if o.input != "" {
		if o.refresh || o.cmd == "scan" {
			return errors.New("--input incompatível com scan e --refresh")
		}
		o.jsonPath = o.input
	}
	o.historyPath = filepath.Join(filepath.Dir(o.jsonPath), "history.json")
	return nil
}

func (o *coreOptions) htmlPath() string {
	return filepath.Join(filepath.Dir(o.jsonPath), "project-map.html")
}

func runCore(cmd string, args []string) error {
	o, err := parseCore(cmd, args)
	if err != nil {
		return err
	}
	if cmd == "scan" {
		return o.scan()
	}
	if o.refresh {
		if err := o.updateMap(); err != nil {
			return err
		}
	}
	switch cmd {
	case "diff":
		return history.PrintDiff(o.historyPath, o.gitDiff)
	case "history":
		return history.Print(o.historyPath)
	}
	p, err := project.Load(o.jsonPath)
	if err != nil {
		return err
	}
	switch cmd {
	case "validate":
		stale, err := web.Outdated([]string{o.htmlPath()}, web.Fingerprint(p))
		if err != nil {
			return err
		}
		return showDiagnostics(append(project.Validate(p), stale...), false)
	case "export":
		return o.export(p)
	case "orphans":
		for _, name := range slices.Sorted(maps.Keys(p.Files)) {
			if p.Files[name].Orphan {
				fmt.Println(name)
			}
		}
		return nil
	case "trace":
		return showTrace(p, o.target(0), o.target(1))
	}
	target := o.target(0)
	for d, w := range p.Workspaces {
		if w.Name == target {
			target = d
			break
		}
	}
	if p.Workspaces[target] == nil && p.Files[target] == nil {
		return fmt.Errorf("arquivo ou pacote não encontrado no mapa: %s", target)
	}
	if cmd == "inspect" {
		return showEntry(p, target)
	}
	showRelations(p, target, cmd == "impact", o.all)
	return nil
}

func (o *coreOptions) target(i int) string { return filepath.ToSlash(filepath.Clean(o.args[i])) }

func (o *coreOptions) scan() error {
	status := progress.Start(filepath.Base(o.dir))
	defer status.Stop()
	p, err := scan.Run(o.dir, o.dest, status)
	if err != nil {
		return err
	}
	if o.commits > 0 && p.Meta.Commit == "" {
		return errors.New("--commits requer um repositório Git com pelo menos um commit local")
	}
	if err := os.MkdirAll(o.dest, 0755); err != nil {
		return err
	}
	if strings.HasPrefix(o.dest, o.dir+string(filepath.Separator)) {
		if err := ignoreReports(o.dest); err != nil {
			return err
		}
	}
	h, err := history.Update(p, o.historyPath, o.note, o.noHistory, o.commits, status)
	if err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err := files.Write(o.jsonPath, data); err != nil {
		return err
	}
	if err := web.Render(o.htmlPath(), web.Viewer, history.Document{Project: p, History: h}, web.Fingerprint(p)); err != nil {
		return err
	}
	status.Stop()
	fmt.Printf("Conteúdo SHA-256: %.12s", p.Meta.ContentHash)
	if h != nil {
		last := h.Snapshots[len(h.Snapshots)-1]
		fmt.Printf(" · registro #%d", last.ID)
		if last.ReturnTo > 0 {
			fmt.Printf(" · retorno ao conteúdo de #%d", last.ReturnTo)
		}
	}
	fmt.Println()
	if o.commits > 0 {
		fmt.Printf("Histórico / Diff · commits Git: %d · scans locais: %d\n", len(h.Commits), len(h.Snapshots))
	}
	fmt.Printf("%s · %d pacotes · %d arquivos · %d linhas · %d imports locais não resolvidos\n%s\n%s\n", p.Meta.Project, len(p.Workspaces), p.Meta.Totals.Files, p.Meta.Totals.Lines, p.Meta.Totals.Unresolved, o.htmlPath(), o.jsonPath)
	return nil
}

// ignoreReports hides only our own generated files, without changing the project's rules.
func ignoreReports(dest string) error {
	f, err := os.OpenFile(filepath.Join(dest, ".gitignore"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = f.WriteString("/.gitignore\n/project-map.html\n/project-map.json\n/history.json\n/ui/\n/project-map-*.html\n")
	return errors.Join(err, f.Close())
}

// updateMap refreshes the saved map and history before a query, without the page.
func (o *coreOptions) updateMap() error {
	p, err := scan.Run(o.dir, o.dest, nil)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(o.dest, 0755); err != nil {
		return err
	}
	if _, err := history.Update(p, o.historyPath, "", o.noHistory, 0, nil); err != nil {
		return err
	}
	return files.EmitJSON(o.jsonPath, p)
}

func (o *coreOptions) export(p *project.Project) error {
	h, err := history.Load(o.historyPath)
	if err != nil {
		return err
	}
	dest := o.page
	if dest == "" {
		dest = o.htmlPath()
	}
	if o.stdout {
		dest = ""
	}
	return web.Render(dest, web.Viewer, history.Document{Project: p, History: h}, web.Fingerprint(p))
}

func showTrace(p *project.Project, start, end string) error {
	for _, name := range []string{start, end} {
		if p.Files[name] == nil {
			return fmt.Errorf("arquivo não encontrado no mapa: %s", name)
		}
	}
	steps := p.Trace(start, end)
	if len(steps) == 0 {
		return fmt.Errorf("nenhum caminho de dependências detectado de %s até %s", start, end)
	}
	fmt.Println(start)
	for i, name := range steps[1:] {
		label := "dependência"
		for _, edge := range p.Files[steps[i]].Build {
			if edge.Path != name {
				continue
			}
			switch edge.Kind {
			case "entry":
				label = "entrada de build"
			case "read":
				label = "leitura"
			case "generated":
				label = "gerador de " + edge.Output
			}
			break
		}
		fmt.Printf("  → %s [%s]\n", name, label)
	}
	return nil
}

func showRelations(p *project.Project, target string, reverse, all bool) {
	w := p.Workspaces[target]
	for _, name := range p.Relations(target, reverse, all) {
		if w == nil {
			fmt.Println(name)
			continue
		}
		labels := w.Deps[name]
		if reverse {
			labels = p.Workspaces[name].Deps[target]
		}
		if len(labels) == 0 {
			labels = []string{"indireta"}
		}
		fmt.Printf("%s [%s]\n", name, strings.Join(labels, ", "))
	}
	if reverse && w != nil {
		for _, name := range w.References {
			fmt.Printf("%s [referência de caminho]\n", name)
		}
	}
}

// showEntry prints every field of a package or file, including the empty ones that
// the saved map leaves out.
func showEntry(p *project.Project, target string) error {
	if w := p.Workspaces[target]; w != nil {
		return files.EmitJSON("", w)
	}
	f := p.Files[target]
	return files.EmitJSON("", struct {
		Path       string              `json:"path"`
		Bytes      int64               `json:"bytes"`
		Workspace  string              `json:"workspace,omitempty"`
		Role       string              `json:"role"`
		Lines      int                 `json:"lines"`
		Exports    []string            `json:"exports"`
		Imports    []string            `json:"importsInternal"`
		External   []string            `json:"importsExternal"`
		Unresolved []string            `json:"importsUnresolved"`
		UsedBy     []string            `json:"importedBy"`
		Build      []project.BuildEdge `json:"buildEdges,omitempty"`
		Signals    []string            `json:"signals"`
		Orphan     bool                `json:"orphan,omitempty"`
	}{f.Path, f.Bytes, f.Workspace, f.Role, f.Lines, f.Exports, f.Imports, f.External, f.Unresolved, f.UsedBy, f.Build, f.Signals, f.Orphan})
}
