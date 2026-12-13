package main

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateFromSpecAndDryRun(t *testing.T) {
	base := t.TempDir()
	specPath := join(base, "game.yaml")
	body := "name: lantern\norientation: portrait\ndimension: 3d\ntargets: [web, windows]\nfeatures: [none]\nskills: [none]\n"
	if err := os.WriteFile(specPath, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"create", "--spec", specPath, "--out", base, "--dimension", "2d", "--yes", "--no-git"}
	withDryRun := append(append([]string{}, args...), "--dry-run")
	var output bytes.Buffer
	if err := run(context.Background(), withDryRun, strings.NewReader(""), &output, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "(2d, top-down, portrait)") {
		t.Fatalf("unexpected plan:\n%s", &output)
	}
	entries, err := os.ReadDir(base)
	if err != nil || len(entries) != 1 {
		t.Fatalf("dry run created entries: %v (%v)", entries, err)
	}
	if err := run(context.Background(), args, strings.NewReader(""), &output, false); err != nil {
		t.Fatal(err)
	}
	scene, err := os.ReadFile(join(base, "lantern", "main.tscn"))
	if err != nil || !bytes.Contains(scene, []byte("Node2D")) {
		t.Fatalf("expected a 2D scene: %s (%v)", scene, err)
	}
	if err := run(context.Background(), args, strings.NewReader(""), &output, false); err == nil {
		t.Fatal("expected a repeated create to reject the existing project")
	}
}

func TestRejectsUnsafeZipEntry(t *testing.T) {
	dir := t.TempDir()
	archive := join(dir, "test.zip")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	entry, err := w.Create("../escaped")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("outside")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := unpackZip(archive, filepath.Join(dir, "unpacked")); err == nil {
		t.Fatal("expected traversal to be rejected")
	}
	if _, err := os.Stat(join(dir, "escaped")); !os.IsNotExist(err) {
		t.Fatalf("archive escaped directory: %v", err)
	}
}
