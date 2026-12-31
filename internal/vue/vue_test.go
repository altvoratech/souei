package vue

import (
	"bytes"
	"strings"
	"testing"
)

const sample = "<script setup lang=\"ts\" generic=\"T extends Array<string>\">\r\nimport A from './A.vue'\r\n</script>\r\n" +
	"<template>\r\n  <!-- <X> -->\r\n  <Link :to=\"a > b ? x : y\" disabled>é {{ n < 2 ? 'a' : 'b' }} fim</Link>\r\n  <img src=\"/a.png\">\r\n  <br/>\r\n</template>\r\n"

// elements returns the children of n that are tags.
func elements(n *Node) []*Node {
	var out []*Node
	for _, c := range n.Children {
		if c.Kind == Element {
			out = append(out, c)
		}
	}
	return out
}

func TestParse(t *testing.T) {
	f := Parse([]byte(sample))
	root, ok := f.Template()
	if f.Broken || !ok || root == nil || len(f.Blocks) != 2 {
		t.Fatalf("%+v", f)
	}
	tags := elements(root)
	if len(tags) != 3 || tags[0].Tag != "Link" || tags[1].Tag != "img" || tags[2].Tag != "br" {
		t.Fatalf("%+v", tags)
	}
	link := tags[0]
	to, _ := link.Attr(":to")
	if _, disabled := link.Attr("disabled"); to != "a > b ? x : y" || !disabled || link.Attrs[1].HasValue {
		t.Fatalf("%+v", link.Attrs)
	}
	if c := link.Children; len(c) != 3 || c[0].Text != "é " || c[1].Kind != Interpolation || c[1].Text != "{{ n < 2 ? 'a' : 'b' }}" || c[2].Text != " fim" {
		t.Fatalf("%+v", c)
	}
	lines := NewLines([]byte(sample))
	if line, column := lines.At(link.Start); line != 6 || column != 3 {
		t.Error(line, column)
	}
	if line, column := lines.At(link.Children[1].Start); line != 6 || column != 41 {
		t.Error(line, column)
	}
}

func TestMask(t *testing.T) {
	src := []byte(sample)
	got := Parse(src).Mask(src, func(n *Node) bool { return n.Tag == "script" })
	if len(got) != len(src) || bytes.Count(got, []byte("\n")) != strings.Count(sample, "\n") ||
		bytes.Index(got, []byte("import A")) != strings.Index(sample, "import A") || bytes.ContainsAny(got, "<>") {
		t.Fatalf("%q", got)
	}
}

func TestBrokenTemplates(t *testing.T) {
	for src, broken := range map[string]bool{
		"<template><div></template>": true,
		"<template></b></template>":  true,
		"<template><div":             true,
		"<template>{{ a</template>":  false,
	} {
		f := Parse([]byte(src))
		if root, ok := f.Template(); root == nil || !ok || f.Broken != broken {
			t.Errorf("%s: %+v", src, f)
		}
	}
}

func TestTemplateLanguage(t *testing.T) {
	f := Parse([]byte("<template lang=\"pug\">\ndiv\n  p a < b\n</template>"))
	if root, ok := f.Template(); root == nil || ok || f.Broken || len(root.Children) != 0 {
		t.Fatalf("%+v", f)
	}
}

func TestPascal(t *testing.T) {
	for name, want := range map[string]string{"media-card": "MediaCard", "MediaCard": "MediaCard", "nuxt-link": "NuxtLink", "": ""} {
		if got := Pascal(name); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{sample, "<template><div", "<template>{{", "<a b='", "<!--", "</", "<template><a><b></a></template>", "<script>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			t.Skip()
		}
		src := []byte(s)
		file := Parse(src)
		var check func(*Node)
		check = func(n *Node) {
			if n.Start < 0 || n.Start > n.BodyStart || n.BodyStart > n.BodyEnd || n.BodyEnd > n.End || n.End > len(src) {
				t.Fatalf("%+v", n)
			}
			for _, c := range n.Children {
				check(c)
			}
		}
		for _, b := range file.Blocks {
			check(b)
		}
		if got := file.Mask(src, func(*Node) bool { return true }); len(got) != len(src) {
			t.Fatal(len(got), len(src))
		}
	})
}
