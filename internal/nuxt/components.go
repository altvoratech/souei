package nuxt

import (
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/altvoratech/souei/internal/vue"
)

// Components returns the components that templates can use without an import, by name. A
// name has one file or, when it has variants, the one for the server and then the one for
// the client.
func (a App) Components(files []string) map[string][]string {
	type variants struct{ any, server, client string }
	found := map[string]*variants{}
	for _, file := range slices.Sorted(slices.Values(files)) {
		rest, ok := within(path.Join(a.Src, "components"), file)
		ext := path.Ext(rest)
		if !ok || ext != ".vue" && ext != ".tsx" && ext != ".jsx" {
			continue
		}
		// Nuxt registers these two folders on their own.
		for _, dir := range []string{"islands", "global"} {
			rest = strings.TrimPrefix(rest, dir+"/")
		}
		base := strings.TrimSuffix(path.Base(rest), ext)
		base = strings.TrimSuffix(strings.TrimSuffix(base, ".island"), ".global")
		stem, isClient := strings.CutSuffix(base, ".client")
		stem, isServer := strings.CutSuffix(stem, ".server")
		if strings.Contains(stem, ".") {
			continue // Such as Card.test.tsx.
		}
		name := vue.Pascal(strings.Join(segments(path.Dir(rest), stem), "-"))
		if name == "" {
			continue
		}
		if found[name] == nil {
			found[name] = &variants{}
		}
		slot := &found[name].any
		if isClient {
			slot = &found[name].client
		} else if isServer {
			slot = &found[name].server
		}
		if *slot == "" {
			*slot = file
		}
	}
	out := map[string][]string{}
	for name, v := range found {
		if v.any != "" {
			out[name] = []string{v.any}
			continue
		}
		out[name] = slices.DeleteFunc([]string{v.server, v.client}, func(s string) bool { return s == "" })
	}
	return out
}

// segments joins the words of the folders and of the file, as Nuxt does to name a component:
// the last folders are left out if the file name already starts with them.
func segments(dir, stem string) []string {
	if strings.EqualFold(stem, "index") {
		stem = ""
	}
	file := words(stem)
	var folders []string
	if dir != "." {
		for _, folder := range strings.Split(dir, "/") {
			if !isGroup(folder) {
				folders = append(folders, words(folder)...)
			}
		}
	}
	keep := len(folders)
	for i := range folders {
		suffix := folders[i:]
		if len(suffix) <= len(file) && slices.EqualFunc(suffix, file[:len(suffix)], strings.EqualFold) {
			keep = i
			break
		}
	}
	return append(folders[:keep:keep], file...)
}

// words splits a name by separators and case: "UserCard" gives "User" and "Card".
func words(name string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || r == '.' || r == ' ' }) {
		runes := []rune(part)
		start := 0
		for i := 1; i < len(runes); i++ {
			// "mediaCard" splits before C, and "UICard" before the C that starts a word.
			if unicode.IsUpper(runes[i]) && (!unicode.IsUpper(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
				out = append(out, string(runes[start:i]))
				start = i
			}
		}
		out = append(out, string(runes[start:]))
	}
	return out
}
