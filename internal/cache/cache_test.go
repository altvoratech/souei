package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKeepsOnlyWhatTheLastScanUsed(t *testing.T) {
	name := filepath.Join(t.TempDir(), "cache.db")
	c := Open(name)
	c.Put("a.ts", "1", []byte("A"))
	c.Put("b.ts", "1", []byte("B"))
	if e := c.Save(); e != nil {
		t.Fatal(e)
	}
	c = Open(name)
	if string(c.Get("a.ts", "1")) != "A" || c.Get("a.ts", "2") != nil {
		t.Fatal("wrong content")
	}
	if e := c.Save(); e != nil {
		t.Fatal(e)
	}
	c = Open(name)
	if c.Get("b.ts", "1") != nil || string(c.Get("a.ts", "1")) != "A" {
		t.Fatal("kept a file that left the project, or lost one that did not")
	}
	// Another build may read files in another way.
	c.program = "other"
	if c.Get("a.ts", "1") != nil {
		t.Fatal("used the cache of another program")
	}
}

func TestDamagedFileOnlyEmptiesTheCache(t *testing.T) {
	name := filepath.Join(t.TempDir(), "cache.db")
	if e := os.WriteFile(name, []byte("this is not a database, but it is long enough to look like one"), 0600); e != nil {
		t.Fatal(e)
	}
	c := Open(name)
	c.Put("a.ts", "1", []byte("A"))
	if e := c.Save(); e != nil {
		t.Fatal(e)
	}
	if string(Open(name).Get("a.ts", "1")) != "A" {
		t.Fatal("did not start again")
	}
}
