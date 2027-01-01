package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newProject(t *testing.T, args ...string) string {
	t.Helper()
	base := t.TempDir()
	all := append([]string{"create", "trail", "--yes", "--no-git", "--skills", "none", "--out", base}, args...)
	if err := run(context.Background(), all, strings.NewReader(""), &bytes.Buffer{}, false); err != nil {
		t.Fatal(err)
	}
	return join(base, "trail")
}

func tusakit(args ...string) (string, error) {
	var out bytes.Buffer
	err := run(context.Background(), args, strings.NewReader(""), &out, false)
	return out.String(), err
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		name, _ := filepath.Rel(dir, path)
		files[filepath.ToSlash(name)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func edit(t *testing.T, dir, name string, change func(string) string) {
	t.Helper()
	path := join(dir, filepath.FromSlash(name))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	next := change(string(data))
	if next == string(data) {
		t.Fatalf("edit of %s changed nothing", name)
	}
	if err := os.WriteFile(path, []byte(next), 0644); err != nil {
		t.Fatal(err)
	}
}

// Adding bricks later must give the same project as choosing them at the start.
func TestAddMatchesCreate(t *testing.T) {
	grown := newProject(t, "--controller", "first-person", "--features", "sample,gamepad")
	if _, err := tusakit("add", "interact", "quest,notes", "menu", "pause", "--project", grown); err != nil {
		t.Fatal(err)
	}
	fresh := snapshot(t, newProject(t, "--controller", "first-person", "--features", "sample,gamepad,interact,quest,notes,menu,pause"))
	got := snapshot(t, grown)
	for name, want := range fresh {
		if name == "project.godot" {
			for _, s := range readProject([]byte(want)) {
				if s.key != "" && !strings.Contains(got[name], s.text+"\n") {
					t.Errorf("project.godot misses [%s] %s", s.section, s.text)
				}
			}
		} else if got[name] != want {
			t.Errorf("%s differs from a fresh project", name)
		}
	}
	if len(got) != len(fresh) {
		t.Errorf("%d files, want %d", len(got), len(fresh))
	}
}

func TestAddKeepsEdits(t *testing.T) {
	dir := newProject(t, "--controller", "first-person", "--features", "sample,menu")
	edit(t, dir, "game/hud.gd", func(s string) string {
		return strings.Replace(s, "Light the three beacons", "Find the lanterns", 1)
	})
	// What the editor does when it saves: new comments, sorted keys, spread values.
	edit(t, dir, "project.godot", func(s string) string {
		s = strings.Replace(s, "config/name=\"Trail\"\n", "config/description=\"Mine [a] \\\" b\"\nconfig/name=\"My Trail\"\n", 1)
		s = strings.Replace(s, "\"events\": [Object(", "\"events\": [\nObject(", 1)
		return "; Engine configuration file.\n" + strings.ReplaceAll(s, "\n", "\r\n")
	})
	out, err := tusakit("add", "pause", "interact", "--project", dir)
	if err != nil {
		t.Fatal(err, out)
	}
	files := snapshot(t, dir)
	if !strings.Contains(files["game/hud.gd"], "Find the lanterns") || !strings.Contains(files["game/hud.gd"], "pause_menu") {
		t.Error("hud.gd should have the edit and the pause menu")
	}
	project := files["project.godot"]
	for _, want := range []string{"config/name=\"My Trail\"", "config/description=\"Mine [a] \\\" b\"", "GamePause=", "[autoload]", "interact={"} {
		if strings.Count(project, want) != 1 {
			t.Errorf("project.godot should have %q once:\n%s", want, project)
		}
	}
	if strings.Count(project, "\n") != strings.Count(project, "\r\n") {
		t.Error("line endings were mixed")
	}
	if out, err := tusakit("add", "pause", "--project", dir); err != nil || !strings.Contains(out, "already here") {
		t.Errorf("second add: %s %v", out, err)
	}
}

func TestAddStopsOnConflict(t *testing.T) {
	dir := newProject(t, "--features", "sample,menu")
	edit(t, dir, "game/hud.gd", func(s string) string {
		return strings.Replace(s, "\tupdate_progress(0)", "\tupdate_progress(1)", 1)
	})
	before := snapshot(t, dir)
	_, err := tusakit("add", "pause", "--project", dir)
	if err == nil || !strings.Contains(err.Error(), "game/hud.gd") {
		t.Fatalf("expected a conflict in hud.gd, got %v", err)
	}
	after := snapshot(t, dir)
	if len(before) != len(after) {
		t.Fatal("a refused add wrote files")
	}
	for name := range before {
		if before[name] != after[name] {
			t.Fatalf("a refused add changed %s", name)
		}
	}
	if _, err := tusakit("add", "pause", "--keep-mine", "--project", dir); err != nil {
		t.Fatal(err)
	}
	after = snapshot(t, dir)
	if after["game/hud.gd"] != before["game/hud.gd"] || !strings.Contains(after["game/hud.gd.tusakit-new"], "pause_menu") {
		t.Error("--keep-mine should leave hud.gd alone and write the new one beside it")
	}
}

func TestAddDryRunAndErrors(t *testing.T) {
	dir := newProject(t, "--dimension", "2d")
	before := snapshot(t, dir)
	if out, err := tusakit("add", "quest", "--dry-run", "--project", dir); err != nil || !strings.Contains(out, "game/quest/quest.gd") {
		t.Errorf("dry run: %s %v", out, err)
	}
	for brick, want := range map[string]string{"interact": "3D", "nonsense": "unknown brick"} {
		if _, err := tusakit("add", brick, "--project", dir); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("add %s: %v", brick, err)
		}
	}
	if after := snapshot(t, dir); len(after) != len(before) {
		t.Error("these must not write files")
	}
	if _, err := tusakit("add", "quest", "--project", t.TempDir()); err == nil {
		t.Error("expected an error outside a TusaKit project")
	}
}

func TestExploreTemplate(t *testing.T) {
	files := snapshot(t, newProject(t, "--template", "explore", "--features", "none"))
	for _, name := range []string{"game/story.gd", "game/world/courtyard.tscn", "game/quest/quest.gd", "game/dialogue/dialogue_box.gd", "game/interact/interactor.gd", "tools/bot.gd"} {
		if files[name] == "" {
			t.Errorf("missing %s", name)
		}
	}
	for name, data := range files {
		if strings.HasSuffix(name, ".gd") && strings.Contains(data, "BEACONS") {
			t.Errorf("%s still has the starter sample", name)
		}
	}
	for _, args := range [][]string{{"--dimension", "2d"}, {"--controller", "none"}, {"--features", "sample"}} {
		all := append([]string{"create", "x", "--yes", "--dry-run", "--template", "explore"}, args...)
		if _, err := tusakit(all...); err == nil {
			t.Errorf("expected explore with %v to fail", args)
		}
	}
}

func TestTemplatesSeenFromAbove(t *testing.T) {
	for _, kind := range templates {
		if len(kind.cameras) == 0 {
			continue
		}
		files := snapshot(t, newProject(t, "--template", kind.name, "--features", "none"))
		for _, name := range append([]string{"game/main.gd", "tools/bot.gd"}, kind.files...) {
			if files[name] == "" {
				t.Errorf("%s: missing %s", kind.name, name)
			}
		}
		if !strings.Contains(files["main.tscn"], kind.scene) {
			t.Errorf("%s: main.tscn does not hold %s", kind.name, kind.scene)
		}
		for _, args := range [][]string{{"--dimension", "2d"}, {"--controller", "first-person"}, {"--camera", "side"}, {"--features", "sample"}} {
			all := append([]string{"create", "x", "--yes", "--dry-run", "--template", kind.name}, args...)
			if _, err := tusakit(all...); err == nil {
				t.Errorf("expected %s with %v to fail", kind.name, args)
			}
		}
	}
}

// A project's own manifest must make the same project again.
func TestManifestRoundTrip(t *testing.T) {
	first := newProject(t, "--template", "explore", "--targets", "windows,web")
	base := t.TempDir()
	if _, err := tusakit("create", "--spec", join(first, manifestName), "--yes", "--no-git", "--out", base); err != nil {
		t.Fatal(err)
	}
	want, got := snapshot(t, first), snapshot(t, join(base, "trail"))
	if len(want) != len(got) {
		t.Fatal("different files")
	}
	for name := range want {
		if want[name] != got[name] {
			t.Errorf("%s differs", name)
		}
	}
}
