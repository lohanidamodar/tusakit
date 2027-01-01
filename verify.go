package main

import (
	"context"
	"errors"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

var versionOutput = regexp.MustCompile(`(?m)^(4\.[0-9]+(?:\.[0-9]+)?)\.(stable|rc[1-9][0-9]*)\.`)
var godotError = regexp.MustCompile(`(?mi)^[ \t]*(?:SCRIPT ERROR:|ERROR:|Shader compilation failed)`)

type editor struct {
	path string
	tag  string
}

func identifyEditor(ctx context.Context, path string) (editor, error) {
	if path == "" {
		return editor{}, errors.New("verify requires --godot PATH")
	}
	resolved, err := exec.LookPath(path)
	if err != nil {
		return editor{}, err
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return editor{}, err
	}
	query, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(query, resolved, "--version").CombinedOutput()
	if err != nil {
		return editor{}, fmt.Errorf("identify %s: %w: %s", resolved, err, output)
	}
	match := versionOutput.FindStringSubmatch(string(output))
	if match == nil {
		return editor{}, fmt.Errorf("unexpected Godot version output from %s: %q (use the Windows console executable)", resolved, output)
	}
	return editor{resolved, match[1] + "-" + match[2]}, nil
}

type verifyCase struct {
	name, dimension, camera, controller, targets, renderer, features, skills string
	screenshot, alt                                                          bool
	template                                                                 string
	// add lists bricks to put in after the project is made.
	add []string
}

var matrix = []verifyCase{
	{"beacon-map", "2d", "top-down", "", "desktop", "auto", "sample,theme,menu,pause,settings,feel,hints,demo", "none", true, false, "", nil},
	{"beacon-field", "3d", "chase", "", "desktop", "auto", "sample,theme,menu,audio,pause,gamepad,settings,save,locale,controls,comfort,feel,hints,loading,shilpa,wavatlas,music", "none", true, false, "", nil},
	{"phone-lanes", "3d", "portrait-lane", "", "android,ios", "mobile", "sample,menu,pause,settings,theme,touch,perf,audio,feel,comfort", "game-feel", true, false, "", nil},
	{"planar-crowd", "2.5d", "isometric", "", "desktop,android", "auto", "all", "all", true, false, "", nil},
	{"web-side", "2d", "side", "", "web", "auto", "sample,locale,theme,settings", "none", false, false, "", nil},
	{"empty-project", "3d", "top-down", "", "linux", "compatibility", "none", "none", false, false, "", nil},
	{"web-planar", "2.5d", "side", "", "web,windows", "auto", "sample,vat,shilpa", "none", true, false, "", nil},
	{"pinned-editor", "3d", "isometric", "", "windows", "auto", "sample,achievements,steam", "none", false, true, "", nil},
	{"first-look", "3d", "first-person", "first-person", "windows", "auto", "sample,menu,pause,settings,theme,gamepad,locale,controls", "none", true, false, "", nil},
	{"chase-view", "3d", "chase", "third-person", "windows,android", "auto", "sample,menu,pause,settings,theme,gamepad,touch", "none", true, true, "", nil},
	{"menu-shell", "3d", "chase", "third-person", "linux", "compatibility", "menu,pause,settings", "none", false, false, "", nil},
	{"evening-walk", "3d", "first-person", "first-person", "windows", "auto", "menu,pause,settings,save,audio,gamepad,locale,theme,notes,controls,comfort,feel,hints,loading,shilpa,wavatlas", "none", true, false, "explore", nil},
	{"evening-chase", "3d", "chase", "third-person", "windows,android,web", "auto", "all", "none", true, false, "explore", nil},
	{"bare-walk", "3d", "first-person", "first-person", "linux", "compatibility", "none", "none", false, false, "explore", nil},
	{"long-night", "3d", "chase", "", "windows,android", "auto", "menu,pause,settings,save,audio,gamepad,locale,theme,notes,touch,controls,comfort,feel,hints,loading,shilpa,wavatlas,demo", "none", true, false, "survivors", nil},
	{"bare-night", "2.5d", "isometric", "", "web", "auto", "none", "none", false, false, "survivors", nil},
	{"valley-loop", "3d", "chase", "", "windows,android", "auto", "menu,pause,settings,save,audio,gamepad,locale,theme,notes,touch,controls,comfort,feel,hints,loading,shilpa,wavatlas,replay,demo", "none", true, false, "racer", nil},
	{"bare-loop", "2.5d", "top-down", "", "web", "auto", "none", "none", false, false, "racer", nil},
	{"tea-stall", "3d", "first-person", "first-person", "windows", "auto", "menu,pause,settings,save,audio,gamepad,locale,theme,notes,controls,comfort,feel,hints,loading,shilpa,wavatlas,demo", "none", true, false, "shop", nil},
	{"bare-stall", "3d", "first-person", "first-person", "web", "auto", "none", "none", false, false, "shop", nil},
	{"grown-later", "3d", "first-person", "first-person", "windows", "auto", "sample", "none", false, false, "", []string{"interact", "dialogue", "quest", "notes", "menu", "pause", "settings", "gamepad", "locale", "hints", "feel", "comfort", "loading", "wavatlas"}},
}

func verify(ctx context.Context, opts cliArgs, out io.Writer) error {
	primary, err := identifyEditor(ctx, opts.values["godot"])
	if err != nil {
		return err
	}
	alternate := primary
	if path := opts.values["godot-alt"]; path != "" {
		if alternate, err = identifyEditor(ctx, path); err != nil {
			return err
		}
	}
	output := opts.values["out"]
	if output == "" {
		output = "verification"
	}
	base, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(base, 0755); err != nil {
		return err
	}
	scratch, err := os.MkdirTemp(base, "matrix-")
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Matrix artifacts:", scratch)
	var failures []error
	only := csv(opts.values["only"])
	for _, name := range only {
		if !slices.ContainsFunc(matrix, func(test verifyCase) bool { return test.name == name }) {
			return fmt.Errorf("unknown matrix case %q", name)
		}
	}
	ran := 0
	for _, test := range matrix {
		if len(only) != 0 && !contains(only, test.name) {
			continue
		}
		ran++
		binary := primary
		if test.alt {
			binary = alternate
		}
		if err := runCase(ctx, test, binary, scratch, opts.flags["screenshots"]); err != nil {
			fmt.Fprintf(out, "FAIL %s (%s): %v\n", test.name, binary.tag, err)
			failures = append(failures, fmt.Errorf("%s: %w", test.name, err))
		} else {
			fmt.Fprintf(out, "PASS %s (%s)\n", test.name, binary.tag)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	fmt.Fprintf(out, "%d/%d matrix cases passed\n", ran-len(failures), ran)
	return errors.Join(failures...)
}

func runCase(ctx context.Context, test verifyCase, binary editor, parent string, screenshot bool) error {
	noGit := false
	orientation := "landscape"
	if test.camera == "portrait-lane" {
		orientation = "portrait"
	}
	cfg, err := normalize(spec{
		Name: test.name, Template: test.template, Dimension: test.dimension, Camera: test.camera, Controller: test.controller,
		Targets: csv(test.targets), Orientation: orientation, Renderer: test.renderer,
		Version: binary.tag, Features: csv(test.features), Skills: csv(test.skills), Git: &noGit,
	})
	if err != nil {
		return err
	}
	files, err := plan(cfg)
	if err != nil {
		return err
	}
	game, err := createProject(ctx, parent, cfg, files)
	if err != nil {
		return err
	}
	if len(test.add) != 0 {
		if err := addBricks(ctx, game, test.add, false, false, io.Discard); err != nil {
			return err
		}
	}
	home := join(game, "verification", "user-data")
	if err := os.Mkdir(home, 0755); err != nil {
		return err
	}
	if err := runGodot(ctx, binary, game, home, "import", "", "--headless", "--editor", "--import"); err != nil {
		return err
	}
	if err := runGodot(ctx, binary, game, home, "tests", "TUSAKIT_TEST_FAILURES=0", "--headless", "--script", "res://tests/run_tests.gd"); err != nil {
		return err
	}
	if cfg.Playable() {
		marker := templateOf(cfg.Template).marker
		if err := runGodot(ctx, binary, game, home, "bot", marker, "--headless", "--script", "res://tools/bot.gd", "--", "--seed=14"); err != nil {
			return err
		}
	}
	if screenshot && test.screenshot {
		type capture struct{ name, option string }
		shots := []capture{{"sample", "--screenshot="}}
		if test.name == "beacon-field" {
			shots = append(shots, capture{"main-menu", "--menu-screenshot="},
				capture{"settings-menu", "--settings-screenshot="}, capture{"pause-menu", "--pause-screenshot="})
		}
		for _, shot := range shots {
			pngPath := filepath.ToSlash(join(game, "verification", shot.name+".png"))
			if err := runGodot(ctx, binary, game, home, "window-"+shot.name, "Screenshot:", "--", shot.option+pngPath); err != nil {
				return err
			}
			if err := checkScreenshot(pngPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func runGodot(ctx context.Context, binary editor, game, home, log, marker string, args ...string) error {
	timed, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()
	cmd := exec.CommandContext(timed, binary.path, append([]string{"--path", game}, args...)...)
	cmd.Dir = game
	cmd.Env = append(os.Environ(), "APPDATA="+home, "LOCALAPPDATA="+home, "XDG_DATA_HOME="+home, "XDG_CONFIG_HOME="+home, "XDG_CACHE_HOME="+home)
	output, err := cmd.CombinedOutput()
	logPath := join(game, "verification", log+".log")
	if writeErr := os.WriteFile(logPath, output, 0644); writeErr != nil {
		return writeErr
	}
	if timed.Err() != nil {
		return fmt.Errorf("%s timed out or was cancelled: %w (see %s)", log, timed.Err(), logPath)
	}
	if err != nil || godotError.Match(output) || marker != "" && !strings.Contains(string(output), marker) {
		return fmt.Errorf("%s failed (process: %v); see %s", log, err, logPath)
	}
	return nil
}

func checkScreenshot(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	image, err := png.Decode(f)
	if err != nil {
		return err
	}
	bounds := image.Bounds()
	if bounds.Dx() < 320 || bounds.Dy() < 240 {
		return fmt.Errorf("screenshot has unexpected dimensions: %v", bounds)
	}
	reference := image.At(bounds.Min.X, bounds.Min.Y)
	for y := bounds.Min.Y; y < bounds.Max.Y; y += 8 {
		for x := bounds.Min.X; x < bounds.Max.X; x += 8 {
			if image.At(x, y) != reference {
				return nil
			}
		}
	}
	return fmt.Errorf("screenshot is blank: %s", path)
}
