package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestExtensionUsesCallerDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the source extension uses a POSIX shell")
	}

	wrapper, err := filepath.Abs("../../gh-patch")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "section.md"), []byte("updated\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const fakeGH = `#!/bin/sh
test -f section.md || exit 1
printf '%s\n' '{"number":123,"body":"<!-- section:start -->\nold\n<!-- section:end -->"}'
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fakeGH), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	for _, run := range []string{"build", "cached"} {
		cmd := exec.Command("sh", wrapper, "body", "write", "123", "--marker", "section", "--file", "section.md", "--dry-run")
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v: %s", run, err, out)
		}
	}
}
