package scan

import (
	"encoding/json"
	"path"

	"github.com/tidwall/jsonc"

	"github.com/altvoratech/souei/internal/project"
)

type tsconfig struct {
	CompilerOptions struct {
		Paths   map[string][]string
		BaseURL string
	}
	References []struct{ Path string }
}

func parseConfig(f *project.File, b []byte) (tsconfig, bool) {
	var cfg tsconfig
	if json.Unmarshal(jsonc.ToJSON(b), &cfg) != nil {
		f.Signals = append(f.Signals, "invalid config")
		return cfg, false
	}
	return cfg, true
}

// paths returns the aliases, relative to the root of the project.
func (c tsconfig) paths(dir string) map[string][]string {
	for _, targets := range c.CompilerOptions.Paths {
		for i, t := range targets {
			targets[i] = path.Join(dir, c.CompilerOptions.BaseURL, t)
		}
	}
	return c.CompilerOptions.Paths
}

// readAliases returns the "paths" of a configuration. Some templates, such as the one of Vue,
// split it: tsconfig.json only refers to files next to it, such as tsconfig.app.json.
func readAliases(name string, b []byte, files map[string]*project.File, readFile func(string) ([]byte, error)) (aliases map[string][]string, ok bool, err error) {
	cfg, ok := parseConfig(files[name], b)
	if !ok {
		return nil, false, nil
	}
	dir := path.Dir(name)
	aliases = cfg.paths(dir)
	for _, reference := range cfg.References {
		part := path.Join(dir, reference.Path)
		f := files[part]
		// A folder has its own tsconfig.json, which is read by itself.
		if f == nil || part == name || path.Dir(part) != dir || f.Role == "link" || f.Bytes > project.ParseLimit {
			continue
		}
		b, err := readFile(part)
		if err != nil {
			return nil, false, err
		}
		more, ok := parseConfig(f, b)
		if !ok {
			continue
		}
		for alias, targets := range more.paths(dir) {
			if aliases == nil {
				aliases = map[string][]string{}
			}
			if aliases[alias] == nil {
				aliases[alias] = targets
			}
		}
	}
	return aliases, true, nil
}
