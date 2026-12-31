package testkit

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A Git hook sets GIT_DIR, and it wins over the folder where git runs. Without care, the
// tests of a push commit their examples to the repository that is being pushed.
func TestGitIgnoresTheRepositoryOfAHook(t *testing.T) {
	const example = "SOUEI_TEST_EXAMPLE"
	if root := os.Getenv(example); root != "" {
		Git(t, root, "init", "-q")
		Git(t, root, "commit", "-q", "--allow-empty", "-m", "example")
		return
	}
	pushed, root := t.TempDir(), t.TempDir()
	Git(t, pushed, "init", "-q")
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), example+"="+root, "GIT_DIR="+filepath.Join(pushed, ".git"))
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	if refs := Git(t, pushed, "for-each-ref"); refs != "" {
		t.Errorf("the example was committed to the repository of the hook: %s", refs)
	}
	if Git(t, root, "for-each-ref") == "" {
		t.Error("the example has no commit")
	}
}
