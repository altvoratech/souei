package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/testkit"
)

// A shared renderer must not confuse its instances, and changing only the
// data must invalidate the saved UI even when every JSX file is cached.
func TestJSONRenderContract(t *testing.T) {
	const spec = `{"root":"card","state":{"show":false,"user":"Sam"},"elements":{
		"card":{"type":"Stack","props":{"direction":"horizontal"},"children":["first","second"]},
		"first":{"type":"Text","props":{"text":{"$template":"Hello ${/user}"}}},
		"second":{"type":"Button","props":{"label":"Show more"},"visible":{"$state":"/show","eq":false},
		"on":{"press":{"action":"setState","params":{"statePath":"/show","value":true}}}}
	}}`
	root := testkit.Dir(t, map[string]string{
		"app/page.tsx":    `import card from './card.json'; import top from './header.json'; import View from './view';export default function Page(){return <><header><View spec={top}/></header><main><View spec={card}/></main></>}`,
		"app/view.tsx":    `import {Renderer} from '@json-render/react';export default function View({spec}){return <Renderer spec={spec}/>}`,
		"app/header.json": `{"root":"top","elements":{"top":{"type":"Heading","props":{"text":"Header"}}}}`,
		"app/card.json":   spec,
	})
	out := t.TempDir()
	scan := func() { mustRun(t, "scan", "--out", out, root) }
	idx := filepath.Join(out, "ui/index.json")
	contract := filepath.Join(out, "contract.json")
	scan()
	mustRun(t, "ui", "contract", "/", "--input", idx, "--region", "main", "--out", contract)
	preview := filepath.Join(out, "preview.html")
	mustRun(t, "ui", "preview", "/", "--input", idx, "--out", preview, "--mode", "reconstructed")
	b, e := os.ReadFile(preview)
	if e != nil || strings.Count(string(b), "Hello Sam") != 1 || !strings.Contains(string(b), "Show more") || !strings.Contains(string(b), "Header") {
		t.Fatal(e, string(b))
	}
	for _, c := range []struct {
		from, to string
		change   bool
	}{
		{"Show more", "Details", false}, {`"value":true`, `"value":false`, true}, {`"eq":false`, `"eq":true`, true},
		{`"first","second"`, `"second","first"`, true}, {"horizontal", "vertical", true}, {"${/user}", "${/other}", true},
	} {
		write(t, root, "app/card.json", strings.Replace(spec, c.from, c.to, 1))
		scan()
		err := Run([]string{"ui", "check", "--contract", contract, "--target", idx})
		if (err != nil) != c.change || err != nil && !strings.HasPrefix(err.Error(), "differences:") {
			t.Error(c, err)
		}
	}
}
