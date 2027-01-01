package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
)

const version = "0.4.0"

const usage = `TusaKit v` + version + ` — Godot project generator

Usage:
  tusakit create [game] [options]
  tusakit add BRICK... [--project DIR] [--dry-run] [--keep-mine]
  tusakit language CODE [NAME] [--project DIR]
  tusakit skill FOLDER_OR_NAME [--project DIR] [--update]
  tusakit templates
  tusakit bricks
  tusakit verify --godot PATH [--godot-alt PATH] [--only CASES] [--out DIR] [--screenshots]
  tusakit install-editor --godot-version TAG --editor-sha256 HEX --templates-sha256 HEX [--out DIR]

Use tusakit create --help for generation options.
`

const createUsage = `Usage: tusakit create [game] [options]

  --yes                 Take defaults for unanswered choices
  --spec FILE           Read a game.yaml, which may supply the game name
  --dry-run             Print the resolved settings and file plan
  --out DIR             Existing parent directory (default current directory)
  --template VALUE      starter, explore, survivors, racer, shop (see tusakit templates)
  --dimension VALUE     2d, 3d, 2.5d
  --camera VALUE        top-down, side, chase (third-person), isometric, portrait-lane
  --controller VALUE    none, first-person, third-person (3D only)
  --targets LIST        desktop, windows, linux, macos, android, ios, web
  --orientation VALUE   landscape, portrait
  --renderer VALUE      auto, forward_plus, mobile, compatibility
  --godot-version TAG   Exact release, e.g. 4.8-stable, 4.7-stable, 4.8-rc3
  --features LIST       all, none, or comma-separated modules:
                        menu, pause, settings, controls, comfort, save, audio,
                        music, feel, hints, loading, perf, touch, gamepad, locale,
                        achievements, steam, vat, shilpa, wavatlas, theme, interact,
                        dialogue, quest, swarm, waves, upgrades, track, race,
                        orders, stations, notes, replay, demo, sample
                        (see tusakit bricks)
  --skills LIST         all, none, or comma-separated skills:
                        game-feel, maximizing-game-feel, game-ui-ux, input-systems,
                        godot-ui-designer
  --mcp-command CMD      Executable for the optional Godot MCP config
  --no-git              Skip git init in the generated directory
  --help                Show this help
`

const addUsage = `Usage: tusakit add BRICK... [options]

Puts bricks into a project that TusaKit made, and keeps your edits.

  --project DIR         The project (default current directory)
  --dry-run             Print what would change
  --keep-mine           Where you edited the same lines, keep your file and write
                        the new one beside it as .tusakit-new
  --help                Show this help

Run tusakit bricks to see what you can add.
`

const languageUsage = `Usage: tusakit language CODE [NAME] [--project DIR]

Makes assets/i18n/CODE.po with every English line, or adds the lines that are new.
NAME is what the language calls itself, such as: tusakit language hi हिन्दी
`

const skillUsage = `Usage: tusakit skill FOLDER_OR_NAME [options]

Copies a skill of your own into a project, for Claude Code and other AI tools.
A name is looked up in ~/.claude/skills, ~/.agents/skills, ~/.codex/skills and the
folders in TUSAKIT_SKILLS.

  --project DIR         The project (default current directory)
  --update              Replace the files of a skill that is already here
  --help                Show this help
`

type cliArgs struct {
	values map[string]string
	flags  map[string]bool
	name   string
}

func parseArgs(args []string, valueOptions, flagOptions string, positional bool) (cliArgs, error) {
	result := cliArgs{values: map[string]string{}, flags: map[string]bool{}}
	valueKeys := strings.Fields(valueOptions)
	flagKeys := strings.Fields(flagOptions + " help")
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if arg == "-h" {
			arg = "--help"
		}
		if !strings.HasPrefix(arg, "--") {
			if !positional || result.name != "" || strings.HasPrefix(arg, "-") {
				return result, fmt.Errorf("unexpected argument %q", arg)
			}
			result.name = arg
			continue
		}
		key, value, inline := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		switch {
		case contains(flagKeys, key) && !inline:
			result.flags[key] = true
		case contains(valueKeys, key):
			if !inline {
				if len(args) == 0 || strings.HasPrefix(args[0], "--") {
					return result, fmt.Errorf("--%s requires a value", key)
				}
				value, args = args[0], args[1:]
			}
			result.values[key] = value
		default:
			return result, fmt.Errorf("unknown option %q", arg)
		}
	}
	return result, nil
}

func run(ctx context.Context, args []string, in io.Reader, out io.Writer, prompt bool) error {
	if len(args) == 0 || contains([]string{"--help", "-h", "help"}, args[0]) {
		fmt.Fprint(out, usage)
		return nil
	}
	switch args[0] {
	case "--version":
		fmt.Fprintln(out, version)
		return nil
	case "create":
		opts, err := parseArgs(args[1:], "spec out template dimension camera controller targets orientation renderer godot-version features skills mcp-command", "yes dry-run no-git", true)
		if err != nil {
			return err
		}
		if opts.flags["help"] {
			fmt.Fprint(out, createUsage)
			return nil
		}
		if !opts.flags["yes"] && !prompt {
			return errors.New("interactive input is unavailable; use --yes")
		}
		cfg, err := resolve(opts, bufio.NewReader(in), out)
		if err != nil {
			return err
		}
		files, err := plan(cfg)
		if err != nil {
			return err
		}
		base := opts.values["out"]
		if base == "" {
			base = "."
		}
		if opts.flags["dry-run"] {
			printPlan(out, base, cfg, files)
			return nil
		}
		dest, err := createProject(ctx, base, cfg, files)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Created %s\nOpen %s in Godot %s.\n", dest, join(dest, "project.godot"), cfg.Version)
		return nil
	case "templates":
		printTemplates(out)
		return nil
	case "bricks":
		printBricks(out)
		return nil
	case "language", "skill":
		words, rest := leading(args[1:])
		flagOptions, help := "", languageUsage
		if args[0] == "skill" {
			flagOptions, help = "update", skillUsage
		}
		opts, err := parseArgs(rest, "project", flagOptions, false)
		if err != nil {
			return err
		}
		if opts.flags["help"] || len(words) == 0 {
			fmt.Fprint(out, help)
			return nil
		}
		dir := opts.values["project"]
		if dir == "" {
			dir = "."
		}
		if args[0] == "language" {
			return addLanguage(dir, words[0], strings.Join(words[1:], " "), out)
		}
		if len(words) != 1 {
			return errors.New("give one skill at a time")
		}
		return addSkill(dir, words[0], opts.flags["update"], out)
	case "add":
		names := []string{}
		rest := args[1:]
		for len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			names = append(names, csv(rest[0])...)
			rest = rest[1:]
		}
		opts, err := parseArgs(rest, "project", "dry-run keep-mine", false)
		if err != nil {
			return err
		}
		if opts.flags["help"] || len(names) == 0 {
			fmt.Fprint(out, addUsage)
			return nil
		}
		dir := opts.values["project"]
		if dir == "" {
			dir = "."
		}
		return addBricks(ctx, dir, names, opts.flags["keep-mine"], opts.flags["dry-run"], out)
	case "verify":
		opts, err := parseArgs(args[1:], "godot godot-alt out only", "screenshots", false)
		if err != nil {
			return err
		}
		if opts.flags["help"] {
			fmt.Fprintln(out, "Usage: tusakit verify --godot PATH [--godot-alt PATH] [--only CASES] [--out DIR] [--screenshots]")
			return nil
		}
		return verify(ctx, opts, out)
	case "install-editor":
		opts, err := parseArgs(args[1:], "godot-version editor-sha256 templates-sha256 out", "", false)
		if err != nil {
			return err
		}
		if opts.flags["help"] {
			fmt.Fprintln(out, "Usage: tusakit install-editor --godot-version TAG --editor-sha256 HEX --templates-sha256 HEX [--out DIR]")
			return nil
		}
		return installEditor(ctx, opts, out)
	default:
		return fmt.Errorf("unknown command %q; see --help", args[0])
	}
}

// leading splits the words before the first option from the rest.
func leading(args []string) ([]string, []string) {
	for i, arg := range args {
		if strings.HasPrefix(arg, "-") {
			return args[:i], args[i:]
		}
	}
	return args, nil
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	info, err := os.Stdin.Stat()
	interactive := err == nil && info.Mode()&os.ModeCharDevice != 0
	if err := run(ctx, os.Args[1:], os.Stdin, os.Stdout, interactive); err != nil {
		fmt.Fprintln(os.Stderr, "tusakit:", err)
		os.Exit(1)
	}
}
