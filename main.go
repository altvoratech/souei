package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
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
)

//go:embed viewer.html
var viewer []byte

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || (len(args) == 1 && args[0] == "help") {
		fmt.Println(usage)
		return nil
	}
	if args[0] == "help" {
		if len(args) != 2 {
			return errors.New("uso: project-map help [comando]")
		}
		args = []string{args[1], "--help"}
	}
	cmd := args[0]
	help, ok := commandHelp[cmd]
	if !ok {
		return fmt.Errorf("comando desconhecido: %s\nVeja os comandos com project-map --help", cmd)
	}
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprintln(flags.Output(), help+commonOptions) }
	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
		flags.SetOutput(os.Stdout)
	}
	root := flags.String("root", ".", "")
	out := flags.String("out", "", "")
	all := flags.Bool("all", false, "")
	note := flags.String("note", "", "")
	noHistory := flags.Bool("no-history", false, "")
	var commits int
	var gitDiff bool
	if cmd == "scan" {
		flags.Func("commits", "", func(value string) error {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 10 {
				return errors.New("use de 1 a 10 commits")
			}
			commits = n
			return nil
		})
	}
	if cmd == "diff" {
		flags.BoolVar(&gitDiff, "git", false, "")
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	switch cmd {
	case "scan":
		if flags.NArg() > 1 {
			return errors.New(help + commonOptions)
		}
		if *noHistory && *note != "" {
			return errors.New("--note precisa do histórico. Remova --no-history para registrar a nota.")
		}
		if *noHistory && commits > 0 {
			return errors.New("--commits precisa do histórico. Remova --no-history para importar commits.")
		}
		if flags.NArg() == 1 {
			*root = flags.Arg(0)
		}
	case "diff", "orphans", "history":
		if flags.NArg() != 0 {
			return errors.New(help + commonOptions)
		}
	case "inspect", "deps", "impact":
		if flags.NArg() != 1 {
			return errors.New(help + commonOptions)
		}
	case "trace":
		if flags.NArg() != 2 {
			return errors.New(help + commonOptions)
		}
	}
	dir, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	if *out == "" {
		*out = filepath.Join(dir, "project-map", "out")
	}
	dest, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	if dest == dir || strings.HasPrefix(dir, dest+string(filepath.Separator)) {
		return errors.New("use uma pasta de saída separada da raiz")
	}
	jsonPath := filepath.Join(dest, "project-map.json")
	historyPath := filepath.Join(dest, "history.json")
	if cmd == "scan" {
		status := startProgress(filepath.Base(dir))
		defer status.stop()
		p, err := scan(dir, dest, status)
		if err != nil {
			return err
		}
		if commits > 0 && p.Meta.Commit == "" {
			return errors.New("--commits requer um repositório Git com pelo menos um commit local")
		}
		if err := os.MkdirAll(dest, 0755); err != nil {
			return err
		}
		if strings.HasPrefix(dest, dir+string(filepath.Separator)) {
			// Ignore only our own generated files, without changing the project's rules.
			ignore, err := os.OpenFile(filepath.Join(dest, ".gitignore"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
			if err == nil {
				_, err = ignore.WriteString("/.gitignore\n/project-map.html\n/project-map.json\n/history.json\n")
				err = errors.Join(err, ignore.Close())
			}
			if err != nil && !os.IsExist(err) {
				return err
			}
		}
		if err := p.snapshot(historyPath, *note, *noHistory, commits, status); err != nil {
			return err
		}
		savedHistory := p.History
		p.History = nil
		mapData, err := json.Marshal(p)
		p.History = savedHistory
		if err != nil {
			return err
		}
		if err := write(jsonPath, mapData); err != nil {
			return err
		}
		htmlData := mapData
		if p.History != nil {
			htmlData, err = json.Marshal(p)
			if err != nil {
				return err
			}
		}
		htmlPath := filepath.Join(dest, "project-map.html")
		if err := write(htmlPath, bytes.Replace(viewer, []byte("{{MAP_DATA}}"), htmlData, 1)); err != nil {
			return err
		}
		status.stop()
		fmt.Printf("Conteúdo SHA-256: %.12s", p.Meta.ContentHash)
		if h := p.History; h != nil {
			last := h.Snapshots[len(h.Snapshots)-1]
			fmt.Printf(" · registro #%d", last.ID)
			if last.ReturnTo > 0 {
				fmt.Printf(" · retorno ao conteúdo de #%d", last.ReturnTo)
			}
		}
		fmt.Println()
		if commits > 0 {
			fmt.Printf("Histórico / Diff · commits Git: %d · scans locais: %d\n", len(p.History.Commits), len(p.History.Snapshots))
		}
		fmt.Printf("%s · %d pacotes · %d arquivos · %d linhas · %d imports locais não resolvidos\n%s\n%s\n", p.Meta.Project, len(p.Workspaces), p.Meta.Totals.Files, p.Meta.Totals.Lines, p.Meta.Totals.Unresolved, htmlPath, jsonPath)
		return nil
	}
	if cmd == "diff" {
		return diff(historyPath, gitDiff)
	}
	if cmd == "history" {
		return showHistory(historyPath)
	}
	p := new(project)
	if err := read(jsonPath, p); err != nil {
		return fmt.Errorf("%w (rode project-map scan primeiro)", err)
	}
	if cmd == "orphans" {
		for _, name := range slices.Sorted(maps.Keys(p.Files)) {
			if p.Files[name].Orphan {
				fmt.Println(name)
			}
		}
		return nil
	}
	target := filepath.ToSlash(filepath.Clean(flags.Arg(0)))
	if cmd == "trace" {
		end := filepath.ToSlash(filepath.Clean(flags.Arg(1)))
		for _, name := range []string{target, end} {
			if p.Files[name] == nil {
				return fmt.Errorf("arquivo não encontrado no mapa: %s", name)
			}
		}
		steps := p.trace(target, end)
		if len(steps) == 0 {
			return fmt.Errorf("nenhum caminho de dependências detectado de %s até %s", target, end)
		}
		fmt.Println(target)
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
	for d, w := range p.Workspaces {
		if w.Name == target {
			target = d
			break
		}
	}
	w, f := p.Workspaces[target], p.Files[target]
	if w == nil && f == nil {
		return fmt.Errorf("arquivo ou pacote não encontrado no mapa: %s", target)
	}
	if cmd == "inspect" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if w != nil {
			return enc.Encode(w)
		}
		type inspectFile struct {
			Path       string      `json:"path"`
			Bytes      int64       `json:"bytes"`
			Workspace  string      `json:"workspace,omitempty"`
			Role       string      `json:"role"`
			Lines      int         `json:"lines"`
			Exports    []string    `json:"exports"`
			Imports    []string    `json:"importsInternal"`
			External   []string    `json:"importsExternal"`
			Unresolved []string    `json:"importsUnresolved"`
			UsedBy     []string    `json:"importedBy"`
			Build      []buildEdge `json:"buildEdges,omitempty"`
			Signals    []string    `json:"signals"`
			Orphan     bool        `json:"orphan,omitempty"`
		}
		return enc.Encode(inspectFile{
			Path:       f.Path,
			Bytes:      f.Bytes,
			Workspace:  f.Workspace,
			Role:       f.Role,
			Lines:      f.Lines,
			Exports:    f.Exports,
			Imports:    f.Imports,
			External:   f.External,
			Unresolved: f.Unresolved,
			UsedBy:     f.UsedBy,
			Build:      f.Build,
			Signals:    f.Signals,
			Orphan:     f.Orphan,
		})
	}
	for _, name := range p.relations(target, cmd == "impact", *all) {
		if w == nil {
			fmt.Println(name)
			continue
		}
		labels := w.Deps[name]
		if cmd == "impact" {
			labels = p.Workspaces[name].Deps[target]
		}
		if len(labels) == 0 {
			labels = []string{"indireta"}
		}
		fmt.Printf("%s [%s]\n", name, strings.Join(labels, ", "))
	}
	if cmd == "impact" && w != nil {
		for _, name := range w.References {
			fmt.Printf("%s [referência de caminho]\n", name)
		}
	}
	return nil
}

func (p *project) trace(start, end string) []string {
	prev := p.walk(start, end, false, true)
	if _, ok := prev[end]; !ok {
		return nil
	}
	var steps []string
	for name := end; name != ""; name = prev[name] {
		steps = append(steps, name)
	}
	slices.Reverse(steps)
	return steps
}

func (p *project) relations(start string, reverse, all bool) []string {
	seen := p.walk(start, "", reverse, all)
	delete(seen, start)
	return slices.Sorted(maps.Keys(seen))
}

// Breadth-first: the first predecessor gives a shortest path, even in cycles.
func (p *project) walk(start, end string, reverse, all bool) map[string]string {
	seen := map[string]string{start: ""}
	queue := []string{start}
	for len(queue) > 0 {
		name := queue[0]
		if name == end {
			break
		}
		queue = queue[1:]
		var next []string
		if w := p.Workspaces[name]; w != nil {
			if reverse {
				next = w.UsedBy
			} else {
				next = slices.Collect(maps.Keys(w.Deps))
			}
		} else {
			f := p.Files[name]
			if reverse {
				next = f.UsedBy
			} else {
				next = f.Imports
			}
		}
		for _, n := range next {
			if _, ok := seen[n]; ok {
				continue
			}
			seen[n] = name
			if all {
				queue = append(queue, n)
			}
		}
	}
	return seen
}

func read(name string, v any) error {
	b, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func write(name string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".map-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), name)
}

// Keep route, directive, orphan and reach from maps produced by newer analyzers.
type structure struct {
	Role      string   `json:"role"`
	Route     string   `json:"route,omitempty"`
	Directive string   `json:"directive,omitempty"`
	Orphan    bool     `json:"orphan,omitempty"`
	Reach     string   `json:"reach,omitempty"`
	Lines     int      `json:"lines"`
	Exports   []string `json:"exports,omitempty"`
	Imports   []string `json:"importsInternal,omitempty"`
	Signals   []string `json:"signals,omitempty"`
	Digest    string   `json:"digest,omitempty"`
	LFDigest  string   `json:"lfDigest,omitempty"`
}
type snapshot struct {
	stamp
	Analyzer int                  `json:"analyzer,omitempty"`
	Totals   totals               `json:"totals"`
	Files    map[string]structure `json:"files,omitempty"`
}
type history struct {
	Snapshots []snapshot `json:"snapshots"`
	Commits   []snapshot `json:"commits,omitempty"`
	Journal   []stamp    `json:"journal,omitempty"`
	Status    string     `json:"status"`
	needsSave bool
}

const analyzerVersion = 1

func nonEmpty(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	return items
}

func (p *project) structure() (snapshot, error) {
	s := snapshot{
		Analyzer: analyzerVersion,
		stamp:    stamp{Timestamp: p.Meta.GeneratedAt, Commit: p.Meta.Commit, ContentHash: p.Meta.ContentHash},
		Totals:   p.Meta.Totals, Files: map[string]structure{},
	}
	for k, f := range p.Files {
		s.Files[k] = structure{Role: f.Role, Lines: f.Lines, Exports: nonEmpty(f.Exports), Imports: nonEmpty(f.Imports), Signals: nonEmpty(f.Signals)}
	}
	data, err := json.Marshal(s.Files)
	if err != nil {
		return snapshot{}, err
	}
	s.Hash = fmt.Sprintf("%x", sha256.Sum256(data))[:16]
	// Keep the structural hash comparable with maps created before content tracking.
	for name, entry := range s.Files {
		entry.Digest = p.Files[name].digest
		entry.LFDigest = p.Files[name].lfDigest
		s.Files[name] = entry
	}
	return s, nil
}

func (p *project) snapshot(name, note string, disabled bool, commits int, status *progress) error {
	status.update("Preparando histórico", 0, 0)
	s, err := p.structure()
	if err != nil {
		return err
	}
	s.Note = note
	p.Meta.SnapshotHash = s.Hash
	if disabled {
		status.update("Gravando mapa", 0, 0)
		return nil
	}
	h := new(history)
	if err := read(name, h); err != nil && !os.IsNotExist(err) {
		return err
	}
	h.indexLegacy()
	h.recordScan(s)
	if commits > 0 {
		if err := h.importCommits(p.Meta.Root, filepath.Dir(name), commits, status); err != nil {
			return err
		}
		h.recordCommits()
	}
	status.update("Gravando mapa", 0, 0)
	p.History = h
	if h.Status == "unchanged" && commits == 0 && !h.needsSave {
		return nil
	}
	data, err := json.Marshal(h)
	if err != nil {
		return err
	}
	if err := write(name, data); err != nil {
		return err
	}
	h.needsSave = false
	return nil
}

func (s structure) normalizedDigest() string {
	if s.LFDigest != "" {
		return s.LFDigest
	}
	return s.Digest
}

func diff(name string, gitDiff bool) error {
	var h history
	if err := read(name, &h); err != nil {
		return err
	}
	versions := h.Snapshots
	if gitDiff {
		versions = h.Commits
		if len(versions) < 2 {
			return errors.New("importe pelo menos dois commits com project-map scan --commits 2 .")
		}
	} else if len(versions) > 0 {
		// Match the viewer: skip identical trees, including a clean HEAD.
		current := versions[len(versions)-1]
		versions = slices.Concat(h.Commits, versions)
		for _, s := range slices.Backward(versions) {
			if s.Hash != current.Hash || (s.ContentHash != "" && current.ContentHash != "" && s.ContentHash != current.ContentHash) {
				versions = []snapshot{s, current}
				break
			}
		}
	}
	n := len(versions)
	if n < 2 {
		return errors.New("faltam versões para comparar; use project-map scan --commits 2 . ou faça outro scan após mudanças")
	}
	a, b := versions[n-2].Files, versions[n-1].Files
	for _, file := range sorted(append(slices.Collect(maps.Keys(a)), slices.Collect(maps.Keys(b))...)) {
		before, exists := a[file]
		after, remains := b[file]
		eol := before.Digest != after.Digest && before.normalizedDigest() == after.normalizedDigest()
		before.LFDigest, after.LFDigest = "", ""
		if before.Digest == "" || after.Digest == "" {
			before.Digest, after.Digest = "", ""
		}
		switch {
		case !exists:
			fmt.Println("+", file)
		case !remains:
			fmt.Println("-", file)
		case eol:
			fmt.Println("~", file, "[conteúdo: só LF/CRLF]")
		case !before.equal(after):
			fmt.Println("~", file)
		}
	}
	return nil
}
