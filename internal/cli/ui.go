package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/altvoratech/souei/internal/diag"
	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/ui/capture"
	"github.com/altvoratech/souei/internal/ui/contract"
	"github.com/altvoratech/souei/internal/ui/extract"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/page"
	"github.com/altvoratech/souei/internal/ui/preview"
	"github.com/altvoratech/souei/internal/ui/query"
	"github.com/altvoratech/souei/internal/ui/store"
	"github.com/altvoratech/souei/internal/web"
)

type uiOptions struct {
	cmd, pos                                 string
	input, root, out, region, route, format  string
	reference, target, contractFile, url     string
	views, component, mode, shots, prototype string
	refresh, visual, all, strict, stdout     bool
	Embed, source, snapshots, portable       bool
	budget, limit, maxBytes                  int
	indexes                                  []string
	routeSet                                 bool
	dir                                      string // reports of the selected project
}

func parseUI(cmd string, args []string) (*uiOptions, error) {
	o := &uiOptions{cmd: cmd}
	fs := flag.NewFlagSet("ui "+cmd, flag.ContinueOnError)
	fs.Usage = func() { fmt.Println(uiHelp) }
	fs.StringVar(&o.input, "input", "", "")
	fs.BoolVar(&o.refresh, "refresh", false, "")
	fs.StringVar(&o.root, "root", ".", "")
	fs.StringVar(&o.out, "out", "", "")
	fs.StringVar(&o.region, "region", "", "")
	fs.StringVar(&o.route, "route", "/", "")
	fs.IntVar(&o.budget, "budget", 32000, "")
	fs.StringVar(&o.format, "format", "", "")
	fs.StringVar(&o.reference, "reference", "", "")
	fs.StringVar(&o.target, "target", "", "")
	fs.StringVar(&o.contractFile, "contract", "", "")
	fs.StringVar(&o.url, "url", "", "")
	fs.StringVar(&o.views, "views", capture.DefaultViews, "")
	fs.BoolVar(&o.visual, "visual", false, "")
	fs.BoolVar(&o.all, "all", false, "")
	fs.BoolVar(&o.strict, "strict", false, "")
	fs.BoolVar(&o.stdout, "stdout", false, "")
	fs.StringVar(&o.component, "component", "", "")
	fs.StringVar(&o.mode, "mode", "reconstructed", "")
	fs.StringVar(&o.shots, "snapshots", "", "")
	fs.BoolVar(&o.Embed, "embed-assets", false, "")
	fs.BoolVar(&o.source, "include-source", false, "")
	fs.BoolVar(&o.snapshots, "include-snapshots", false, "")
	fs.BoolVar(&o.portable, "portable", false, "")
	fs.StringVar(&o.prototype, "preview", "", "")
	fs.IntVar(&o.limit, "limit", 10, "")
	fs.IntVar(&o.maxBytes, "max-bytes", 24000, "")
	selected := map[string]*bool{}
	for _, name := range query.IndexNames {
		selected[name] = fs.Bool(name, false, "")
	}
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		o.pos, args = args[0], args[1:]
	}
	if e := fs.Parse(args); e != nil {
		return nil, e
	}
	if fs.NArg() > 1 || o.pos != "" && fs.NArg() > 0 {
		return nil, fmt.Errorf("duplicate target")
	}
	if o.pos == "" {
		o.pos = fs.Arg(0)
	}
	for _, name := range query.IndexNames {
		if o.all || *selected[name] {
			o.indexes = append(o.indexes, name)
		}
	}
	fs.Visit(func(f *flag.Flag) { o.routeSet = o.routeSet || f.Name == "route" })
	return o, o.locate()
}

// locate decides what the positional argument means and where the reports are.
func (o *uiOptions) locate() error {
	if o.pos != "" {
		if o.cmd == "scan" || o.cmd == "export" && !strings.HasPrefix(o.pos, "/") {
			o.root = o.pos
		} else {
			o.route = o.pos
		}
	}
	if o.cmd == "search" || o.cmd == "read" {
		if strings.TrimSpace(o.pos) == "" {
			return fmt.Errorf("usage: souei ui %s <target>", o.cmd)
		}
		if o.limit < 1 || o.maxBytes < 0 {
			return fmt.Errorf("--limit must be positive and --max-bytes zero or more")
		}
	}
	if o.cmd != "export" && o.target != "" {
		o.root = o.target
	}
	// Custom outputs and maps keep the given directory as the exact root.
	if o.input == "" && (o.cmd != "scan" || o.out == "") {
		dir, e := files.ProjectRoot(o.root)
		if e != nil {
			return e
		}
		o.root = dir
	}
	o.dir = files.ReportsDir(o.root)
	if o.cmd == "scan" && o.out != "" {
		o.dir = o.out
	}
	return nil
}

// Commands that read the saved map.
var uiQueries = map[string]func(*uiOptions, *graph.Graph) error{
	"search":     (*uiOptions).search,
	"read":       (*uiOptions).read,
	"preview":    (*uiOptions).preview,
	"export":     (*uiOptions).export,
	"validate":   (*uiOptions).export,
	"routes":     (*uiOptions).index,
	"components": (*uiOptions).index,
	"assets":     (*uiOptions).index,
	"tokens":     (*uiOptions).index,
	"indexes":    (*uiOptions).index,
	"contract":   (*uiOptions).contract,
	"diff":       (*uiOptions).compare,
	"check":      (*uiOptions).compare,
	"tree":       (*uiOptions).Nodes,
	"context":    (*uiOptions).Nodes,
	"inspect":    (*uiOptions).Nodes,
	"styles":     (*uiOptions).Nodes,
}

func runUI(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Println(uiHelp)
		return nil
	}
	cmd := args[0]
	command := uiQueries[cmd]
	if command == nil && cmd != "scan" && cmd != "verify" && cmd != "capture" {
		return fmt.Errorf("unknown ui command: %s", cmd)
	}
	o, e := parseUI(cmd, args[1:])
	if e != nil {
		return e
	}
	switch {
	case cmd == "export" && (o.reference != "" || o.target != ""):
		return o.exportComparison()
	case o.visual:
		return o.checkVisual()
	case cmd == "verify":
		return o.verify()
	case cmd == "capture":
		return o.capture()
	case o.input != "" && (o.refresh || cmd == "scan"):
		return fmt.Errorf("--input cannot be used with scan or --refresh")
	case cmd == "scan":
		return o.scan()
	}
	if o.refresh {
		if _, e := o.updateMap(); e != nil {
			return e
		}
	}
	g, e := o.load()
	if e != nil {
		return e
	}
	return command(o, g)
}

func (o *uiOptions) load() (*graph.Graph, error) {
	if o.input == "" {
		o.input = store.IndexPath(o.dir)
		if o.target != "" && !o.refresh {
			o.input = store.Locate(o.target)
		}
	}
	return store.Load(o.input)
}

// beside returns a path in the folder of the map in use.
func (o *uiOptions) beside(name string) string { return filepath.Join(filepath.Dir(o.input), name) }

func (o *uiOptions) updateMap() (*graph.Graph, error) {
	g, e := extract.Scan(o.root, o.dir)
	if e != nil {
		return nil, e
	}
	if e = files.PrepareReports(o.root, o.dir); e != nil {
		return nil, e
	}
	return g, store.Save(g, o.dir)
}

func (o *uiOptions) scan() error {
	g, e := o.updateMap()
	if e != nil {
		return e
	}
	doc, e := page.New(g, "", "")
	if e != nil {
		return e
	}
	htmlPath := filepath.Join(o.dir, files.InterfacePage)
	if e = web.Render(htmlPath, web.Interface, doc, doc.Hash); e != nil {
		return e
	}
	fmt.Printf("%s\n%s\n", htmlPath, store.IndexPath(o.dir))
	if o.all {
		return page.WriteAll(g, doc, o.dir)
	}
	return nil
}

func (o *uiOptions) exportComparison() error {
	doc, e := page.Compare(o.reference, o.target, o.route, o.region, o.views, o.visual)
	if e != nil {
		return e
	}
	if o.out == "" && !o.stdout {
		if e = files.PrepareReports(o.root, o.dir); e != nil {
			return e
		}
		o.out = filepath.Join(o.dir, files.ComparisonPage)
	}
	return web.Render(o.out, web.Interface, doc, doc.Hash)
}

func (o *uiOptions) checkVisual() error {
	if (o.cmd != "check" && o.cmd != "diff") || o.target == "" || o.reference == "" {
		return fmt.Errorf("use check --visual --reference DIR --target DIR")
	}
	d, e := capture.Diff(o.reference, o.target, o.views)
	if e != nil {
		return e
	}
	return showDiff(d)
}

func (o *uiOptions) verify() error {
	if o.prototype == "" {
		name, e := o.temporaryPreview()
		if e != nil {
			return e
		}
		defer os.Remove(name)
		o.prototype = name
	}
	address := o.url
	if address != "" {
		address = o.address()
	}
	d, e := capture.Verify(o.reference, address, o.prototype, o.views)
	if e != nil {
		return e
	}
	if o.out != "" {
		if e = files.EmitJSON(o.out, d); e != nil {
			return e
		}
	}
	return showDiff(d)
}

func (o *uiOptions) temporaryPreview() (string, error) {
	if o.input == "" {
		o.input = store.IndexPath(o.dir)
	}
	g, e := store.Load(o.input)
	if e != nil {
		return "", e
	}
	p, e := page.New(g, o.route, o.region)
	if e != nil {
		return "", e
	}
	if e = p.Embed(o.root, "", "", true, false, false); e != nil {
		return "", e
	}
	doc, e := preview.HTML(g, o.route, o.region, "reconstructed", p.Images, nil)
	if e != nil {
		return "", e
	}
	tmp, e := os.CreateTemp("", "ui-preview-*.html")
	if e != nil {
		return "", e
	}
	_, e = tmp.WriteString(doc)
	if ce := tmp.Close(); e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(tmp.Name())
		return "", e
	}
	return tmp.Name(), nil
}

// address joins the application URL and the selected route.
func (o *uiOptions) address() string {
	if o.route == "/" {
		return o.url
	}
	return strings.TrimSuffix(o.url, "/") + o.route
}

func (o *uiOptions) capture() error {
	if o.out == "" {
		if e := files.PrepareReports(o.root, o.dir); e != nil {
			return e
		}
		o.out = filepath.Join(o.dir, "ui/snapshots")
	}
	return capture.Capture(o.address(), o.views, o.out)
}

func (o *uiOptions) search(g *graph.Graph) error {
	fmt.Print(query.Cap(query.SearchText(g, o.pos, o.limit), o.maxBytes))
	return nil
}

func (o *uiOptions) read(g *graph.Graph) error {
	text, e := query.ReadText(g, o.pos)
	if e != nil {
		return e
	}
	fmt.Print(query.Cap(text, o.maxBytes))
	return nil
}

func (o *uiOptions) preview(g *graph.Graph) error {
	p, e := page.New(g, o.route, o.region)
	if e != nil {
		return e
	}
	if e = p.Embed(o.root, o.shots, o.views, o.Embed || o.portable, false, false); e != nil {
		return e
	}
	var shot []byte
	if o.mode == "captured" {
		if o.shots == "" {
			o.shots = o.beside("snapshots")
		}
		v := strings.Split(o.views, ",")[0]
		if _, _, e := capture.Size(v); e != nil {
			return e
		}
		s, e := capture.Read(o.shots, v)
		if e != nil {
			return e
		}
		shot = s.PNG
	}
	doc, e := preview.HTML(g, o.route, o.region, o.mode, p.Images, shot)
	if e != nil {
		return e
	}
	if o.out == "" && !o.stdout {
		o.out = o.beside(filepath.Join("previews", preview.FileName(o.route)))
	}
	return files.Stream(o.out, strings.NewReader(web.StampDocument(doc, p.Hash)))
}

// export writes the page of the map, or with validate, checks it first.
func (o *uiOptions) export(g *graph.Graph) error {
	reports := filepath.Dir(o.input)
	if filepath.Base(reports) == "ui" {
		reports = filepath.Dir(reports)
	}
	name := files.InterfacePage
	var stale diag.List
	if o.cmd == "validate" {
		var e error
		if stale, e = page.Stale(reports, g); e != nil {
			return e
		}
		if o.format != "html" {
			return showDiagnostics(append(g.Validate(), stale...), o.strict)
		}
		name = files.ValidationPage
	}
	selection := ""
	if o.routeSet || o.region != "" {
		selection = o.route
	}
	if o.component != "" {
		selection = o.component
	}
	doc, e := page.New(g, selection, o.region)
	if e != nil {
		return e
	}
	if o.shots == "" {
		o.shots = o.beside("snapshots")
	}
	if o.cmd == "validate" {
		doc.Mode = "validation"
		doc.Issues = append(doc.Issues, stale...)
	}
	if e = doc.Embed(o.root, o.shots, o.views, o.Embed || o.portable, o.source, o.snapshots); e != nil {
		return e
	}
	if o.out == "" && !o.stdout {
		o.out = filepath.Join(reports, name)
	}
	if e = web.Render(o.out, web.Interface, doc, doc.Hash); e != nil {
		return e
	}
	return doc.Issues.Result(o.strict)
}

func (o *uiOptions) index(g *graph.Graph) error {
	selection := ""
	if o.routeSet || o.pos != "" || o.region != "" {
		selection = o.route
	}
	selected, e := g.Subset(selection, o.region)
	if e != nil {
		return e
	}
	if o.cmd == "indexes" {
		if o.out == "" {
			o.out = o.beside("indexes")
		}
		return query.WriteIndexes(selected, o.out, o.indexes)
	}
	return files.EmitJSON(o.out, query.Index(selected, o.cmd))
}

func (o *uiOptions) contract(g *graph.Graph) error {
	c, e := contract.Of(g, o.route, o.region)
	if e != nil {
		return e
	}
	return files.EmitJSON(o.out, c)
}

// compare checks the project against a saved contract or another project.
func (o *uiOptions) compare(g *graph.Graph) error {
	var a contract.Contract
	if o.cmd == "check" {
		b, e := os.ReadFile(o.contractFile)
		if e != nil {
			return e
		}
		if e = json.Unmarshal(b, &a); e != nil {
			return e
		}
		if a.Version != 1 || len(a.Required) == 0 {
			return fmt.Errorf("invalid contract")
		}
	} else {
		if o.reference == "" {
			return fmt.Errorf("--reference is required")
		}
		ref, e := store.Load(o.reference)
		if e != nil {
			return e
		}
		if a, e = contract.Of(ref, o.route, o.region); e != nil {
			return e
		}
	}
	b, e := contract.Of(g, a.Route, a.Region)
	if e != nil {
		return e
	}
	return showDiff(contract.Compare(a, b))
}

func (o *uiOptions) Nodes(g *graph.Graph) error {
	ns, e := g.Nodes(o.route, o.region)
	if e != nil {
		return e
	}
	switch o.cmd {
	case "tree":
		fmt.Print(query.Tree(ns, false))
		return nil
	case "context":
		if o.format != "" && o.format != "markdown" {
			return fmt.Errorf("use markdown")
		}
		return query.PrintContext(g, o.root, ns, o.budget)
	}
	return files.EmitJSON("", ns)
}

func showDiff(d []diag.Difference) error {
	if len(d) == 0 {
		fmt.Println("PASS")
		return nil
	}
	if e := files.EmitJSON("", d); e != nil {
		return e
	}
	return fmt.Errorf("differences: %d", len(d))
}

func showDiagnostics(d diag.List, strict bool) error {
	if len(d) == 0 {
		fmt.Println("PASS")
	} else if e := files.EmitJSON("", d); e != nil {
		return e
	}
	return d.Result(strict)
}
