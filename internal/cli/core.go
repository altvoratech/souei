package cli

import (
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
	"github.com/altvoratech/souei/internal/ui/page"
	"github.com/altvoratech/souei/internal/ui/store"
	"github.com/altvoratech/souei/internal/web"
)

type coreOptions struct {
	cmd, help                        string
	input, root, note, page          string
	refresh, stdout, all, gitDiff    bool
	noHistory, noInstall             bool
	ui                               bool // Asked through "souei ui".
	commits                          int
	args                             []string
	dir, dest, jsonPath, historyPath string
}

func parseCore(cmd string, args []string) (*coreOptions, error) {
	help, ok := commandHelp[cmd]
	if !ok {
		return nil, fmt.Errorf("unknown command: %s\nSee the commands with souei --help", cmd)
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
	if cmd == "update" {
		flags.BoolVar(&o.noInstall, "no-install", false, "")
	}
	if cmd == "scan" {
		flags.Func("commits", "", func(value string) error {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 10 {
				return errors.New("use 1 to 10 commits")
			}
			o.commits = n
			return nil
		})
	}
	if cmd == "scan" || cmd == "update" {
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
	case "scan", "update":
		if len(o.args) > 1 {
			return errors.New(o.help)
		}
		if o.noHistory && o.note != "" {
			return errors.New("--note needs the history. Remove --no-history to record the note.")
		}
		if o.noHistory && o.commits > 0 {
			return errors.New("--commits needs the history. Remove --no-history to import commits.")
		}
		if len(o.args) == 1 {
			o.root = o.args[0]
		}
	case "diff":
		if want = 0; len(o.args) > 0 && !o.gitDiff {
			want = 2
		}
	case "orphans", "history":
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
		return errors.New("use an output folder other than the root")
	}
	o.jsonPath = filepath.Join(o.dest, files.MapFile)
	if o.input != "" {
		if o.refresh || o.cmd == "scan" || o.cmd == "update" {
			return errors.New("--input cannot be used with scan, update or --refresh")
		}
		o.jsonPath = o.input
	}
	o.historyPath = filepath.Join(filepath.Dir(o.jsonPath), files.HistoryFile)
	return nil
}

func (o *coreOptions) htmlPath() string {
	return filepath.Join(filepath.Dir(o.jsonPath), files.MapPage)
}

func runCore(cmd string, args []string) error {
	o, err := parseCore(cmd, args)
	if err != nil {
		return err
	}
	switch cmd {
	case "scan":
		return o.scan()
	case "update":
		return o.update()
	}
	if o.input == "" {
		if err := adoptReports(o.dir, o.dest); err != nil {
			return err
		}
	}
	if o.refresh {
		a := o.analysis()
		a.mapOnly = cmd != "diff" && cmd != "history"
		if err := a.run(nil); err != nil {
			return err
		}
	}
	switch cmd {
	case "diff":
		if len(o.args) == 0 {
			return history.PrintDiff(o.historyPath, o.gitDiff)
		}
		var ids [2]int
		for i, arg := range o.args {
			id, err := strconv.Atoi(strings.TrimPrefix(arg, "#"))
			if err != nil {
				return fmt.Errorf("%s is not a record. See souei history", arg)
			}
			ids[i] = id
		}
		return history.PrintRecords(o.historyPath, ids[0], ids[1])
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
		return fmt.Errorf("file or package not found in the map: %s", target)
	}
	if cmd == "inspect" {
		return showEntry(p, target)
	}
	showRelations(p, target, cmd == "impact", o.all)
	return nil
}

func (o *coreOptions) target(i int) string { return filepath.ToSlash(filepath.Clean(o.args[i])) }

func (o *coreOptions) analysis() *analysis {
	return &analysis{root: o.dir, out: o.dest, note: o.note, commits: o.commits, noHistory: o.noHistory, ui: o.ui}
}

func (o *coreOptions) scan() error {
	former := files.NeedsConversion(o.dir, o.dest)
	status := progress.Start(filepath.Base(o.dir))
	defer status.Stop()
	a := o.analysis()
	if err := a.run(status); err != nil {
		return err
	}
	if err := writePage(o.htmlPath(), a.project, a.graph, a.history); err != nil {
		return err
	}
	if o.all {
		doc, err := page.New(a.graph, "", "")
		if err != nil {
			return err
		}
		if err := page.WriteAll(a.graph, doc, o.dest); err != nil {
			return err
		}
	}
	status.Stop()
	if former {
		fmt.Println("Converted the reports of a former version. To find what still uses its names: souei update --no-install")
	}
	p := a.project
	fmt.Printf("Content SHA-256: %.12s", p.Meta.ContentHash)
	if a.history != nil {
		last := a.history.Snapshots[len(a.history.Snapshots)-1]
		fmt.Printf(" · record #%d", last.ID)
		if last.ReturnTo > 0 {
			fmt.Printf(" · return to the content of #%d", last.ReturnTo)
		}
	}
	fmt.Println()
	if o.commits > 0 {
		fmt.Printf("History / Diff · Git commits: %d · local scans: %d\n", len(a.history.Commits), len(a.history.Snapshots))
	}
	fmt.Printf("%s · packages: %d · files: %d · lines: %d · unresolved local imports: %d\n", p.Meta.Project, len(p.Workspaces), p.Meta.Totals.Files, p.Meta.Totals.Lines, p.Meta.Totals.Unresolved)
	if hasInterface(a.graph) {
		fmt.Printf("Interface · routes: %d · components: %d\n", len(a.graph.Routes), len(a.graph.Components))
	}
	fmt.Printf("%s\n%s\n", o.htmlPath(), o.jsonPath)
	return nil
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
	g, err := store.Load(store.IndexPath(filepath.Dir(o.jsonPath)))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return writePage(dest, p, g, h)
}

func showTrace(p *project.Project, start, end string) error {
	for _, name := range []string{start, end} {
		if p.Files[name] == nil {
			return fmt.Errorf("file not found in the map: %s", name)
		}
	}
	steps := p.Trace(start, end)
	if len(steps) == 0 {
		return fmt.Errorf("no dependency path detected from %s to %s", start, end)
	}
	fmt.Println(start)
	for i, name := range steps[1:] {
		label := "dependency"
		for _, edge := range p.Files[steps[i]].Build {
			if edge.Path != name {
				continue
			}
			switch edge.Kind {
			case "entry":
				label = "build entry"
			case "read":
				label = "file read"
			case "generated":
				label = "generator of " + edge.Output
			case "component":
				label = "auto-imported component"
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
			labels = []string{"indirect"}
		}
		fmt.Printf("%s [%s]\n", name, strings.Join(labels, ", "))
	}
	if reverse && w != nil {
		for _, name := range w.References {
			fmt.Printf("%s [path reference]\n", name)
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
