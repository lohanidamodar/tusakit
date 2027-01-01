package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestLanguage(t *testing.T) {
	dir := newProject(t, "--features", "locale")
	if _, err := tusakit("language", "../x", "--project", dir); err == nil {
		t.Error("a path is not a language")
	}
	if out, err := tusakit("language", "pt-BR", "Português", "--project", dir); err != nil {
		t.Fatal(err, out)
	}
	edit(t, dir, "assets/i18n/pt_BR.po", func(s string) string {
		return strings.Replace(s, "msgid \"Resume\"\nmsgstr \"\"", "# mine\nmsgid \"Resume\"\nmsgstr \"Conti\"\n\"nuar\"", 1)
	})
	edit(t, dir, "assets/i18n/en.po", func(s string) string { return s + "\nmsgid \"New \\\"%d\\\"\"\nmsgstr \"New \\\"%d\\\"\"\n" })
	if out, err := tusakit("language", "pt_BR", "--project", dir); err != nil || !strings.Contains(out, "1 new lines") {
		t.Fatal(err, out)
	}
	text := snapshot(t, dir)["assets/i18n/pt_BR.po"]
	for _, want := range []string{"Language: pt_BR", "msgstr \"Português\"", "# mine\nmsgid \"Resume\"\nmsgstr \"Continuar\"", "msgid \"New \\\"%d\\\"\"\nmsgstr \"\""} {
		if !strings.Contains(text, want) {
			t.Errorf("the catalog misses %q", want)
		}
	}
}

// Every English line has a Nepali one, and reading and writing loses nothing.
func TestCatalogsMatch(t *testing.T) {
	texts := map[string]map[string]string{}
	for _, code := range []string{"en", "ne"} {
		data, err := embedded.ReadFile("templates/assets/i18n/" + code + ".po")
		if err != nil {
			t.Fatal(err)
		}
		messages, err := readCatalog(data)
		if err != nil {
			t.Fatal(err)
		}
		again, err := readCatalog(writeCatalog(messages))
		if err != nil || len(again) != len(messages) {
			t.Fatalf("%s does not survive writing: %v", code, err)
		}
		texts[code] = map[string]string{}
		for i, m := range messages {
			if again[i] != m {
				t.Errorf("%s changed: %q", code, m.id)
			}
			if _, twice := texts[code][m.id]; twice {
				t.Errorf("%s has %q twice", code, m.id)
			}
			texts[code][m.id] = m.text
		}
	}
	for id := range texts["en"] {
		if texts["ne"][id] == "" {
			t.Errorf("no Nepali for %q", id)
		}
	}
	if len(texts["ne"]) != len(texts["en"]) {
		t.Error("the catalogs have different lines")
	}
}

func TestOwnSkill(t *testing.T) {
	dir := newProject(t, "--features", "none")
	library := t.TempDir()
	t.Setenv("TUSAKIT_SKILLS", library)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	skill := join(library, "house-style")
	write := func(name, text string) {
		t.Helper()
		if err := replaceFile(join(skill, name), outputFile{name, []byte(text), 0644}); err != nil {
			t.Fatal(err)
		}
	}
	write("SKILL.md", "one")
	write("references/godot.md", "two")
	write(".env", "KEY=secret")
	if out, err := tusakit("skill", "house-style", "--project", dir); err != nil {
		t.Fatal(err, out)
	}
	files := snapshot(t, dir)
	for _, folder := range []string{".agents", ".claude"} {
		if files[folder+"/skills/house-style/references/godot.md"] != "two" {
			t.Error(folder, "misses a file")
		}
		if _, ok := files[folder+"/skills/house-style/.env"]; ok {
			t.Error("a hidden file came along")
		}
	}
	if strings.Contains(files[manifestName], "house-style") || strings.Contains(files[manifestName], library) {
		t.Error("the manifest tells where the skill came from")
	}
	write("SKILL.md", "newer")
	if _, err := tusakit("skill", skill, "--project", dir); err == nil {
		t.Error("a changed skill should need --update")
	}
	if _, err := tusakit("skill", skill, "--update", "--project", dir); err != nil {
		t.Error(err)
	}
	if _, err := tusakit("skill", "nowhere", "--project", dir); err == nil {
		t.Error("an unknown skill should fail")
	}
}

func TestConnections(t *testing.T) {
	dir := newProject(t, "--features", "sample")
	if _, err := os.Stat(join(dir, ".mcp.json")); err == nil {
		t.Error("no connection was asked for")
	}
	mine := `{"mcpServers": {"mine": {"command": "x"}, "wavatlas": {"type": "http", "url": "https://example.com"}}, "other": 1}`
	if err := os.WriteFile(join(dir, ".mcp.json"), []byte(mine), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := tusakit("add", "shilpa", "wavatlas", "--project", dir); err != nil {
		t.Fatal(err, out)
	}
	var got map[string]any
	data := []byte(snapshot(t, dir)[".mcp.json"])
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	servers := got["mcpServers"].(map[string]any)
	if len(servers) != 3 || got["other"] == nil || servers["wavatlas"].(map[string]any)["url"] != "https://example.com" {
		t.Errorf("the person's connections changed: %s", data)
	}
	if bytes.Contains(bytes.ToLower(data), []byte("authorization")) {
		t.Error("connections hold no keys")
	}
}

func TestBricksBringWhatTheyNeed(t *testing.T) {
	out, err := tusakit("create", "trail", "--yes", "--dry-run", "--features", "hints", "--skills", "none")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Features: settings, controls, hints\n", "game/input/controls_menu.gd"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}

func TestDemoPresets(t *testing.T) {
	files := snapshot(t, newProject(t, "--template", "shop", "--features", "demo", "--targets", "windows,android"))
	presets := files["export_presets.cfg"]
	for _, want := range []string{"[preset.3]", "custom_features=\"demo\"", "build/demo/"} {
		if !strings.Contains(presets, want) {
			t.Errorf("presets miss %q", want)
		}
	}
	if strings.Count(presets, "package/unique_name=") != 2 || strings.Count(presets, "demo\"\n") < 3 {
		t.Errorf("the demo needs its own app id:\n%s", presets)
	}
}
