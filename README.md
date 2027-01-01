# TusaKit

TusaKit plants a playable Godot project with PopupBits' conventions. The CLI
embeds the templates and licensed assets in one native executable. Generating a
project requires Git if git initialization is enabled. Running it requires the
Godot release written to `godot.version`.

## Install

| Channel | Install |
| --- | --- |
| Native download | Download the archive for your OS and architecture from [GitHub Releases](https://github.com/lohanidamodar/tusakit/releases). Extract it and run `tusakit` or `tusakit.exe`. |
| Go | `go install github.com/lohanidamodar/tusakit@latest`. Use `@main` to build from the current branch. |
| npm | `npm install -g tusakit` or `npx tusakit --help` once the npm package is published. The package contains the native binaries. |
| Scoop | Run `scoop install https://github.com/lohanidamodar/tusakit/releases/latest/download/tusakit.scoop.json`. |

Native archives cover x64 and ARM64 on Windows, macOS, and Linux. Releases
also include SHA-256 checksums and a Homebrew formula ready for a tap.
See [distribution and release instructions](docs/DISTRIBUTION.md).

## Build and try

Build with Go 1.24 or newer. On Windows:

```powershell
go build -o tusakit.exe .
.\tusakit.exe create lantern --yes --dry-run
.\tusakit.exe create lantern --yes --dimension 2d
```

On macOS or Linux, use `go build -o tusakit .` and `./tusakit`. Open the generated
`lantern/project.godot` in the pinned editor and run the project. Choose **Play**
to start, or **Settings** to adjust audio and display. Escape or the gamepad
Start button opens the pause menu. Use `tusakit create lantern` in a terminal for
prompts.

For a 3D project with a reusable player and camera scene:

```sh
tusakit create village-walk --yes --controller first-person
tusakit create ridge-trail --yes --controller third-person
```

## Templates and bricks

A template decides what kind of game you start with. A brick is one feature.

```sh
tusakit templates                                    # see the templates
tusakit create evening-walk --yes --template explore # first person
tusakit create evening-walk --yes --template explore --controller third-person
tusakit create long-night --yes --template survivors
tusakit create valley-loop --yes --template racer
tusakit create tea-stall --yes --template shop

tusakit bricks                                       # see the bricks
cd my-game
tusakit add quest dialogue                           # put some in later
```

| Template | What you get |
| --- | --- |
| `starter` (default) | A small arena with three beacons, in 2D, 3D or 2.5D. |
| `explore` | A courtyard at dusk. Talk to the caretaker, take the oil jar and light three lamps. The words and quest steps are in `game/story.gd`, and the place is an ordinary scene you can edit. A bot plays the whole quest as a test. |
| `survivors` | A swarm of moths comes for your lantern, and you have to hold out until dawn. Seen from above, in 3D or 2.5D, with a `chase`, `top-down` or `isometric` camera. Every number is in `game/balance.gd`, and a bot plays whole nights to show whether it can be won. |
| `racer` | Race five rivals for three laps in small three-wheelers. Hold Space in a bend to drift, and let go for a boost. The track is a list of points in `game/course.gd`, and the road, fence, fields and crowd are built around it. In 3D or 2.5D, with a `chase` or `top-down` camera. |
| `shop` | Keep a tea stall for three days, in first person. Brew tea, fry sel roti before it burns, and serve people before they lose patience. After a good day you choose an improvement. What is sold, the days and every number are in `game/goods.gd`, and a bot shows if the goals are fair for a quick or a slow player. |

The templates are built from bricks that also work alone:

| Brick | What it does |
| --- | --- |
| `interact` | Walk up to something, see a prompt and use it with the keyboard, a gamepad or a tap. |
| `dialogue` | A dialogue box for people and thoughts. |
| `quest` | Quest steps that save and restore. |
| `swarm` | Hundreds of moving things in one draw, with a fast way to find neighbours. |
| `waves` | A table of who arrives when. |
| `upgrades` | Upgrades with ranks, and cards to pick one of three. |
| `track` | A closed track from a few points: the road, and where anything is on it. |
| `race` | Countdown, laps, places and times. |
| `orders` | People who come, want things and wait for a while. |
| `stations` | Things that take time, get ready and can spoil, such as a stove. |
| `controls` | Change every key and gamepad button, and show pictures of the right ones for the device in use. |
| `comfort` | Larger text, subtitles, color blind help and less motion. |
| `feel` | Shake, swell, vibration, flying bits and a short stop. |
| `hints` | Teach a control once, with its button. |
| `loading` | A loading screen for every change of scene. |
| `music` | One piece at a time with soft changes, and its own volume. |
| `replay` | Record where things are and play it back. |
| `demo` | A demo from the same project, with its own export presets and limits. |
| `notes` | Press F3 in a debug build to stop the game, fly around, write notes on things, mark an area, or move things by hand. Open and fixed notes are listed with before and after pictures. `notes/OPEN.md` gives an agent each open note with its picture and the line that made the object. With `quest`, it can start any quest step. |

`tusakit add` reads `tusakit.yaml` in the project, which records how it was made.
It merges only what the brick changes, so your edits stay. If you edited the same
lines, it changes nothing and names the files. `--keep-mine` then keeps your file
and writes the new one beside it as `.tusakit-new`. `--dry-run` shows the plan.
A project made with an older TusaKit can need this for a few files, because the
files themselves have changed since. Projects made before 0.3.0 have no `tusakit.yaml`, so `add` does not work in them.

## Languages, models, sounds and your own skills

```sh
tusakit language hi हिन्दी           # make a Hindi catalog with every line to translate
tusakit language hi                  # later: add the lines that are new
tusakit skill ~/.claude/skills/mine  # copy a skill of your own into the project
```

The game lists every catalog in `assets/i18n/` by itself. A line without a
translation shows in English.

The `shilpa` and `wavatlas` bricks, on by default, write `.mcp.json`. Your AI can
then make 3D models in [Shilpa Studio](https://shilpastudio.appwrite.network) and
find sounds and check their licences in [Wavatlas](https://wavatlas.appwrite.network).
Shilpa Studio asks you to sign in. No key is kept in the project. The generated
`docs/CONNECTIONS.md` has the steps for other AI tools.

`tusakit skill` also finds a skill by its name in the skill folders of Claude Code
and Codex, and in the folders of `TUSAKIT_SKILLS`. The skill becomes part of the
project, so keep a private one out of a public repository.

## Options

| Flag | Choices and defaults |
| --- | --- |
| `--template` | `starter` (default), `explore`, `survivors`, `racer` or `shop`. `explore` is 3D and uses `first-person` unless you choose `third-person`. `shop` is 3D and `first-person`. `survivors` and `racer` have no controller. |
| `--dimension` | `2d`, `3d` (default), `2.5d`. The 2.5D sample renders in 3D and simulates on the ground plane. |
| `--camera` | `top-down` (2D default), `side`, `chase` (3D/2.5D default), `isometric`, or `portrait-lane`. |
| `--controller` | `none` (default), `first-person`, or `third-person`. The optional controllers require `3d` and select their matching camera. |
| `--targets` | Comma-separated `desktop` (Windows, Linux and macOS), `windows`, `linux`, `macos`, `android`, `ios`, `web`. Defaults to `desktop`. |
| `--orientation` | `landscape` by default. `portrait-lane` requires and defaults to `portrait`. |
| `--renderer` | `auto`, `forward_plus`, `mobile`, `compatibility`. Auto uses Forward+ for desktop 3D, Compatibility for Android and Mobile for iOS alone, and Compatibility for 2D or Web-enabled projects. |
| `--godot-version` | Exact Godot 4 release tag. Defaults to `4.8-stable`. Examples include `4.7-stable` and `4.8-rc3`. |
| `--features` | `all`, `none`, or a comma-separated list. Defaults to menu, pause, settings, controls, comfort, save, audio, feel, hints, loading, gamepad, locale, shilpa, wavatlas, theme and sample, plus touch for Android or iOS. Templates other than `starter` get notes instead of sample. |
| `--skills` | `all` (default), `none`, or a list of `game-feel`, `maximizing-game-feel`, `game-ui-ux`, `input-systems`, `godot-ui-designer`. Both agent directories receive the selected skills and licences. |
| `--mcp-command` | Executable for an optional Godot MCP configuration. Set `mcp_args` in YAML to include arguments. |
| `--out` | Existing parent directory, default current directory. The project slug names a new child directory. |
| `--spec` | YAML file. Flags take precedence over the spec, followed by prompt answers and defaults. |
| `--yes` | Skip prompts and apply defaults to unresolved choices. Use in CI or another non-interactive shell. |
| `--dry-run` | Resolve choices and print the file plan without performing writes or git initialization. |
| `--no-git` | Skip git initialization. |
| `--help` | Show usage. |

Feature names are `menu`, `pause`, `settings`, `controls`, `comfort`, `save`,
`audio`, `music`, `feel`, `hints`, `loading`, `perf`, `touch`, `gamepad`,
`locale`, `achievements`, `steam`, `vat`, `shilpa`, `wavatlas`, `theme`,
`interact`, `dialogue`, `quest`, `swarm`, `waves`, `upgrades`, `track`,
`race`, `orders`, `stations`, `notes`, `replay`, `demo`, and `sample`. `comfort`
and `controls` bring `settings`, and `hints` brings `controls`. `interact`, `swarm` and `notes` need 3D or 2.5D, and `all` leaves them
out in 2D. The Steam and achievement modules provide integration stubs. The
3D starter previews a generic VAT renderer. For Shilpa's own atlas format,
retain the shader and metadata supplied with the kit.

The main menu and pause menu share a single settings screen and restore focus
when it closes. The theme includes editable menu cards, primary buttons, and
focus states. Open `game/ui/starter_theme.tres` in Godot's Theme editor and see
the generated `docs/THEME.md` for styling entry points.

New projects include English and Nepali by default. Switch in **Settings →
Language**, or edit the generated gettext catalogs at
`assets/i18n/en.po` and `assets/i18n/ne.po`. The generated
`docs/LOCALIZATION.md` explains how to add strings and languages.

## YAML spec

Save as `game.yaml` and run `tusakit create --spec game.yaml --yes`.

```yaml
name: lantern-lane
dimension: 2.5d
camera: portrait-lane
targets: [windows, android]
renderer: auto
godot_version: 4.8-stable
features: [sample, theme, menu, touch, locale, pause, settings, shilpa]
skills: [game-feel, godot-ui-designer]
git: true
```

Use `features: []` and `skills: []` for an empty selection. The optional
`mcp_command` string and `mcp_args` list configure tools you have installed.
For a `3d` spec you can also set `controller: first-person` or
`controller: third-person` and leave `camera` unset.

## Editor and templates

Use your existing editor or install the pinned editor and templates side by
side. Supply the SHA-256 for each exact release asset from the official release
asset metadata. For example:

```sh
tusakit install-editor --godot-version 4.8-stable \
  --editor-sha256 "$EDITOR_SHA256" --templates-sha256 "$TEMPLATES_SHA256"
```

The default destination is `.tools/godot/<tag>/`. The installer verifies each
archive before extraction and refuses an existing destination. Point Godot's
custom export templates at the files in `export_templates/templates/` or
install the matching release through Godot's Export Template Manager.
[Official Godot builds](https://github.com/godotengine/godot-builds/releases)

## Verify

```sh
go test ./...
tusakit verify --godot /path/to/4.8-stable/godot \
  --godot-alt /path/to/4.8-rc3/godot --out .work --screenshots
```

Use the Godot console executable on Windows. The matrix stores generated
projects, logs and screenshots in a unique directory under `--out`. The
optional alternate engine is used in one case. Omit `--screenshots` to run on a
headless machine. Use `--only evening-walk,bare-walk` to run some of the cases.

See the [verification results and sample screenshots](verification/README.md).

One CGO-free executable builds for each supported OS/architecture. Set
`CGO_ENABLED=0`, `GOOS` and `GOARCH` before running `go build` to build for another
platform. The generated game has its own GitHub Actions workflow for import,
tests and the selected debug exports.
