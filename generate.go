package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/template"
)

//go:embed all:templates
var embedded embed.FS

var join = filepath.Join

type outputFile struct {
	path string
	data []byte
	mode fs.FileMode
}

func templateFile(src, dest string, cfg spec) (outputFile, error) {
	content, err := embedded.ReadFile("templates/" + src)
	if err != nil {
		return outputFile{}, err
	}
	var data bytes.Buffer
	tmpl, err := template.New(src).Delims("<<", ">>").Funcs(template.FuncMap{
		"quote": strconv.Quote, "title": displayName, "has": contains, "exports": exportTargets,
	}).Parse(string(content))
	if err != nil {
		return outputFile{}, err
	}
	if err := tmpl.Execute(&data, cfg); err != nil {
		return outputFile{}, err
	}
	mode := fs.FileMode(0644)
	if strings.HasSuffix(dest, ".sh") {
		mode = 0755
	}
	return outputFile{dest, data.Bytes(), mode}, nil
}

func displayName(slug string) string {
	words := strings.Split(slug, "-")
	for i, word := range words {
		if word != "" {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}

func plan(cfg spec) ([]outputFile, error) {
	var files []outputFile
	render := func(src, dest string) error {
		f, err := templateFile(src, dest, cfg)
		if err != nil {
			return err
		}
		files = append(files, f)
		return nil
	}
	copyTree := func(src, dest string) error {
		return fs.WalkDir(embedded, src, func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			content, err := embedded.ReadFile(name)
			if err != nil {
				return err
			}
			files = append(files, outputFile{path.Join(dest, strings.TrimPrefix(name, src+"/")), content, 0644})
			return nil
		})
	}
	if err := copyTree("templates/assets/branding", "assets/branding"); err != nil {
		return nil, err
	}
	for _, name := range []string{"project.godot", "main.tscn", "README.md", "AGENTS.md", "CLAUDE.md", ".gitignore", ".gitattributes", "docs/DESIGN.md",
		"game/core/movement.gd", "game/hud.gd", "game/ui/ui.gd", "game/ui/screenshot.gd", "tests/run_tests.gd", "tools/check.sh",
		"verification/.gdignore", ".github/workflows/godot.yml"} {
		if err := render(name+".tmpl", name); err != nil {
			return nil, err
		}
	}
	if !cfg.Is2D() {
		if err := render("game/core/sun.gd.tmpl", "game/core/sun.gd"); err != nil {
			return nil, err
		}
	}
	if cfg.NativeMobile() {
		if err := render("game/core/phone.gd.tmpl", "game/core/phone.gd"); err != nil {
			return nil, err
		}
	}
	kind := templateOf(cfg.Template)
	controller := "game/starter.gd"
	if kind.main != "" {
		controller = kind.main
	} else if cfg.Has("sample") {
		controller = "game/beacons_3d.gd"
		if cfg.Is2D() {
			controller = "game/beacons_2d.gd"
		}
	}
	if err := render(controller+".tmpl", "game/main.gd"); err != nil {
		return nil, err
	}
	for _, b := range bricks {
		if !cfg.Has(b.name) {
			continue
		}
		for _, name := range b.paths {
			if err := render(name+".tmpl", name); err != nil {
				return nil, err
			}
		}
	}
	if kind.bot != "" {
		if err := render(kind.bot+".tmpl", "tools/bot.gd"); err != nil {
			return nil, err
		}
	}
	for _, name := range kind.files {
		// Scenes are written by the scripts in authoring, so they have no template tags.
		if content, err := embedded.ReadFile("templates/" + name); err == nil {
			files = append(files, outputFile{name, content, 0644})
		} else if err := render(name+".tmpl", name); err != nil {
			return nil, err
		}
	}
	if cfg.HasController() {
		for _, name := range []string{"game/player/player_controller.gd", "game/player/player_controller.tscn", "docs/CONTROLLER.md"} {
			if err := render(name+".tmpl", name); err != nil {
				return nil, err
			}
		}
	}
	if cfg.Has("locale") {
		if err := copyTree("templates/assets/i18n", "assets/i18n"); err != nil {
			return nil, err
		}
		if err := copyTree("templates/assets/fonts", "assets/fonts"); err != nil {
			return nil, err
		}
	}
	for _, skill := range cfg.Skills {
		for _, dest := range []string{".agents/skills/", ".claude/skills/"} {
			if err := copyTree("templates/skills/"+skill, dest+skill); err != nil {
				return nil, err
			}
		}
	}
	manifest, err := renderManifest(cfg)
	if err != nil {
		return nil, err
	}
	files = append(files,
		outputFile{manifestName, manifest, 0644},
		outputFile{"godot.version", []byte(cfg.Version + "\n"), 0644},
		outputFile{"export_presets.cfg", []byte(renderExports(cfg)), 0644},
	)
	if servers := cfg.Servers(); len(servers) != 0 {
		data, err := json.MarshalIndent(map[string]any{"mcpServers": servers}, "", "  ")
		if err != nil {
			return nil, err
		}
		files = append(files, outputFile{mcpName, append(data, '\n'), 0644})
	}
	if cfg.Has("shilpa") || cfg.Has("wavatlas") {
		if err := render("docs/CONNECTIONS.md.tmpl", "docs/CONNECTIONS.md"); err != nil {
			return nil, err
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files, nil
}

func printPlan(w io.Writer, base string, cfg spec, files []outputFile) {
	fmt.Fprintf(w, "Project: %s (%s, %s, %s)\nTemplate: %s\n", join(base, cfg.Name), cfg.Dimension, cfg.Camera, cfg.Orientation, cfg.Template)
	fmt.Fprintf(w, "Godot: %s | targets: %s\n", cfg.Version, strings.Join(cfg.Targets, ", "))
	if cfg.HasController() {
		fmt.Fprintf(w, "Player controller: %s\n", cfg.Controller)
	}
	fmt.Fprintf(w, "Renderers: desktop=%s mobile=%s web=%s\n", cfg.DesktopRenderer(), cfg.PhoneRenderer(), cfg.WebRenderer())
	fmt.Fprintf(w, "Features: %s\nSkills: %s\n", strings.Join(cfg.Features, ", "), strings.Join(cfg.Skills, ", "))
	for _, file := range files {
		fmt.Fprintln(w, " ", file.path)
	}
	if *cfg.Git {
		fmt.Fprintln(w, "  git init")
	}
}

func createProject(ctx context.Context, base string, cfg spec, files []outputFile) (string, error) {
	base, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	dest := join(base, cfg.Name)
	err = stageDirectory(base, cfg.Name, func(stage string) error {
		for _, file := range files {
			if err := ctx.Err(); err != nil {
				return err
			}
			target := join(stage, filepath.FromSlash(file.path))
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			if err := os.WriteFile(target, file.data, file.mode); err != nil {
				return err
			}
		}
		if *cfg.Git {
			cmd := exec.CommandContext(ctx, "git", "init", "--quiet", "--initial-branch=main")
			cmd.Dir = stage
			if logs, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("git init: %w\n%s", err, logs)
			}
		}
		return ctx.Err()
	})
	return dest, err
}

// The stage lives on the same volume as the destination. Publish only after
// all writes succeed, and keep concurrent TusaKit writers out of the same name.
func stageDirectory(base, name string, fill func(stage string) error) error {
	dest := join(base, name)
	lock := join(base, ".tusakit-"+name+".lock")
	f, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("reserve %s: %w", dest, err)
	}
	f.Close()
	defer os.Remove(lock)
	if err := requireAbsent(dest); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(base, ".tusakit-stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := fill(stage); err != nil {
		return err
	}
	if err := requireAbsent(dest); err != nil {
		return err
	}
	return os.Rename(stage, dest)
}

func requireAbsent(path string) error {
	_, err := os.Lstat(path)
	if err == nil {
		return fmt.Errorf("destination already exists: %s", path)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

type exportTarget struct {
	Key, Name, Platform, Output, Options string
}

func exportTargets(cfg spec) []exportTarget {
	n := cfg.Name
	pkg := "com.example." + strings.ReplaceAll(n, "-", "")
	// Shaders made during the export are not made on the phone at the first start.
	bake := ""
	if !cfg.Is2D() && cfg.PhoneRenderer() == "mobile" {
		bake = "shader_baker/enabled=true\n"
	}
	available := []exportTarget{
		{"windows", "Windows", "Windows Desktop", "build/windows/" + n + ".exe", "binary_format/architecture=\"x86_64\"\napplication/modify_resources=false\n"},
		{"linux", "Linux", "Linux", "build/linux/" + n + ".x86_64", "binary_format/architecture=\"x86_64\"\n"},
		{"macos", "macOS", "macOS", "build/macos/" + n + ".zip", "application/bundle_identifier=\"" + pkg + "\"\ncodesign/codesign=0\n"},
		{"android", "Android", "Android", "build/android/" + n + ".apk", "gradle_build/use_gradle_build=false\narchitectures/arm64-v8a=true\npackage/unique_name=\"" + pkg + "\"\nscreen/immersive_mode=true\n" + bake},
		{"ios", "iOS", "iOS", "build/ios/" + strings.ReplaceAll(n, "-", "_") + ".ipa", "application/bundle_identifier=\"" + pkg + "\"\napplication/export_project_only=true\n" + bake},
		{"web", "Web", "Web", "build/web/index.html", "variant/thread_support=false\nprogressive_web_app/enabled=false\n"},
	}
	selected := []exportTarget{}
	for _, target := range available {
		if contains(cfg.Targets, target.Key) {
			selected = append(selected, target)
		}
	}
	return selected
}

func renderExports(cfg spec) string {
	var output strings.Builder
	number := 0
	preset := func(name, platform, features, path, options string) {
		fmt.Fprintf(&output, "[preset.%d]\n\nname=%q\nplatform=%q\nrunnable=%t\n", number, name, platform, features == "")
		fmt.Fprintf(&output, "custom_features=%q\nexport_filter=\"all_resources\"\ninclude_filter=\"\"\n", features)
		output.WriteString("exclude_filter=\"tests/*,tools/*,docs/*,verification/*\"\n")
		fmt.Fprintf(&output, "export_path=%q\nencrypt_pck=false\nencrypt_directory=false\n\n[preset.%d.options]\n\n%s\n", path, number, options)
		number++
	}
	targets := exportTargets(cfg)
	for _, target := range targets {
		preset(target.Name, target.Platform, "", target.Output, target.Options)
	}
	if cfg.Has("demo") {
		// The demo is its own app, so both can be on one device.
		for _, target := range targets {
			preset(target.Name+" Demo", target.Platform, "demo", strings.Replace(target.Output, "build/", "build/demo/", 1),
				strings.ReplaceAll(target.Options, "\"com.example."+strings.ReplaceAll(cfg.Name, "-", ""), "\"com.example."+strings.ReplaceAll(cfg.Name, "-", "")+"demo"))
		}
	}
	return output.String()
}
