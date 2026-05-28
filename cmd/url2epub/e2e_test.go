//go:build e2e

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestE2E_FetchAndConvert(t *testing.T) {
	tmp := t.TempDir()

	bin := filepath.Join(tmp, "url2epub")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("build: %v", err)
	}

	cmd := exec.Command(bin, "-o", tmp,
		"https://danluu.com/everything-is-broken/")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}

	matches, err := filepath.Glob(filepath.Join(tmp, "*.epub"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatal("no .epub files produced")
	}
	info, _ := os.Stat(matches[0])
	if info.Size() < 5000 {
		t.Errorf("epub suspiciously small: %d bytes", info.Size())
	}
}
