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
	"reflect"
	"slices"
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

const usage = `project-map scan [--note "texto"] [--no-history] [diretório]
project-map inspect|deps|impact [--all] arquivo-ou-pacote
project-map orphans|diff

Consultas usam o último mapa salvo. Opções após o comando e antes do alvo:
  --root DIR   raiz do projeto (padrão: diretório atual)
  --out DIR    pasta dos relatórios (padrão: <raiz>/project-map/out)
  --all        incluir dependências indiretas em deps/impact`

func run(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}
	cmd := args[0]
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprintln(os.Stderr, usage) }
	root := flags.String("root", ".", "")
	out := flags.String("out", "", "")
	all := flags.Bool("all", false, "")
	note := flags.String("note", "", "")
	noHistory := flags.Bool("no-history", false, "")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	switch cmd {
	case "scan":
		if flags.NArg() > 1 || *noHistory && *note != "" {
			return errors.New(usage)
		}
		if flags.NArg() == 1 {
			*root = flags.Arg(0)
		}
	case "diff", "orphans":
		if flags.NArg() != 0 {
			return errors.New(usage)
		}
	case "inspect", "deps", "impact":
		if flags.NArg() != 1 {
			return errors.New(usage)
		}
	default:
		return errors.New(usage)
	}
	dir, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	defaultOutput := *out == ""
	if defaultOutput {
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
		status.update("Gravando mapa", 0, 0)
		if err := os.MkdirAll(dest, 0755); err != nil {
			return err
		}
		if defaultOutput {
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
		if err := p.snapshot(historyPath, *note, *noHistory); err != nil {
			return err
		}
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if err := write(jsonPath, data); err != nil {
			return err
		}
		htmlPath := filepath.Join(dest, "project-map.html")
		if err := write(htmlPath, bytes.Replace(viewer, []byte("{{MAP_DATA}}"), data, 1)); err != nil {
			return err
		}
		status.stop()
		fmt.Printf("%s · %d pacotes · %d arquivos · %d linhas · %d imports locais não resolvidos\n%s\n%s\n", p.Meta.Project, len(p.Workspaces), p.Meta.Totals.Files, p.Meta.Totals.Lines, p.Meta.Totals.Unresolved, htmlPath, jsonPath)
		return nil
	}
	if cmd == "diff" {
		return diff(historyPath)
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
		return enc.Encode(f)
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

func (p *project) relations(start string, reverse, all bool) []string {
	seen := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		name := queue[0]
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
			if seen[n] {
				continue
			}
			seen[n] = true
			if all {
				queue = append(queue, n)
			}
		}
	}
	delete(seen, start)
	return slices.Sorted(maps.Keys(seen))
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

type structure struct {
	Role    string   `json:"role"`
	Lines   int      `json:"lines"`
	Exports []string `json:"exports,omitempty"`
	Imports []string `json:"importsInternal,omitempty"`
	Signals []string `json:"signals,omitempty"`
}
type snapshot struct {
	Hash      string               `json:"hash"`
	Note      string               `json:"note,omitempty"`
	Timestamp string               `json:"timestamp"`
	Commit    string               `json:"commit,omitempty"`
	Totals    totals               `json:"totals"`
	Files     map[string]structure `json:"files"`
}
type history struct {
	Snapshots []snapshot `json:"snapshots"`
	Status    string     `json:"status"`
}

func (p *project) snapshot(name, note string, disabled bool) error {
	s := snapshot{Note: note, Timestamp: p.Meta.GeneratedAt, Commit: p.Meta.Commit, Totals: p.Meta.Totals, Files: map[string]structure{}}
	for k, f := range p.Files {
		s.Files[k] = structure{f.Role, f.Lines, f.Exports, f.Imports, f.Signals}
	}
	data, err := json.Marshal(s.Files)
	if err != nil {
		return err
	}
	s.Hash = fmt.Sprintf("%x", sha256.Sum256(data))[:16]
	p.Meta.SnapshotHash = s.Hash
	if disabled {
		return nil
	}
	h := new(history)
	if err := read(name, h); err != nil && !os.IsNotExist(err) {
		return err
	}
	n := len(h.Snapshots)
	switch {
	case n == 0 || h.Snapshots[n-1].Hash != s.Hash:
		h.Status = "created"
		h.Snapshots = append(h.Snapshots, s)
		if len(h.Snapshots) > 10 {
			h.Snapshots = h.Snapshots[len(h.Snapshots)-10:]
		}
	case note != "" && h.Snapshots[n-1].Note != note:
		h.Snapshots[n-1].Note = note
		h.Status = "noted"
	default:
		h.Status = "unchanged"
	}
	p.History = h
	if h.Status == "unchanged" {
		return nil
	}
	data, err = json.Marshal(h)
	if err != nil {
		return err
	}
	return write(name, data)
}

func diff(name string) error {
	var h history
	if err := read(name, &h); err != nil {
		return err
	}
	n := len(h.Snapshots)
	if n < 2 {
		return errors.New("ainda não há dois mapas distintos para comparar")
	}
	a, b := h.Snapshots[n-2].Files, h.Snapshots[n-1].Files
	for _, file := range sorted(append(slices.Collect(maps.Keys(a)), slices.Collect(maps.Keys(b))...)) {
		before, exists := a[file]
		after, remains := b[file]
		switch {
		case !exists:
			fmt.Println("+", file)
		case !remains:
			fmt.Println("-", file)
		case !reflect.DeepEqual(before, after):
			fmt.Println("~", file)
		}
	}
	return nil
}
