package scan

import (
	"testing"

	"github.com/altvoratech/souei/internal/project"
)

// The configurations are needed before the other files, but no file is read twice.
func TestFilesAreReadOnce(t *testing.T) {
	content := map[string]string{
		"package.json":      `{"name":"app"}`,
		"tsconfig.json":     `{"references":[{"path":"./tsconfig.app.json"}]}`,
		"tsconfig.app.json": `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
		"jsconfig.json":     `{}`,
		"go.mod":            "module example.org/app",
		"src/a.ts":          "import '@/b'",
		"src/b.ts":          "",
	}
	files, reads := map[string]*project.File{}, map[string]int{}
	for name, text := range content {
		files[name] = &project.File{Path: name, Role: role(name), Bytes: int64(len(text))}
	}
	p, err := analyze(project.Metadata{}, files, func(name string) ([]byte, error) {
		reads[name]++
		return []byte(content[name]), nil
	}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for name := range content {
		if reads[name] != 1 {
			t.Errorf("%s was read %d times", name, reads[name])
		}
	}
	if p.Files["src/b.ts"].Orphan || p.Files["go.mod"].Digest == "" {
		t.Errorf("%+v", p.Files["src/b.ts"])
	}
}
