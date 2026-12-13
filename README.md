# TusaKit

TusaKit plants a playable Godot project with PopupBits' conventions. The CLI
embeds the templates and licensed assets in one native executable. Generating a
project requires Git if git initialization is enabled. Running it requires the
Godot release written to `godot.version`.

## Install

| Channel | Install |
| --- | --- |
| Native download | Download the archive for your OS and architecture from [GitHub Releases](https://github.com/lohanidamodar/tusakit/releases) once the first release is available. Extract it and run `tusakit` or `tusakit.exe`. |
| Go | `go install github.com/lohanidamodar/tusakit@latest` after the first tag. Use `@main` to build from the current branch. |
| npm | `npm install -g tusakit` or `npx tusakit --help` once the npm package is published. The package contains the native binaries. |
| Scoop | Once release assets are live, run `scoop install https://github.com/lohanidamodar/tusakit/releases/latest/download/tusakit.scoop.json`. |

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

## Options

| Flag | Choices and defaults |
| --- | --- |
| `--dimension` | `2d`, `3d` (default), `2.5d`. The 2.5D sample renders in 3D and simulates on the ground plane. |
| `--camera` | `top-down` (2D default), `side`, `chase` (3D/2.5D default), `isometric`, or `portrait-lane`. |
| `--controller` | `none` (default), `first-person`, or `third-person`. The optional controllers require `3d` and select their matching camera. |
| `--targets` | Comma-separated `desktop` (Windows, Linux and macOS), `windows`, `linux`, `macos`, `android`, `ios`, `web`. Defaults to `desktop`. |
| `--orientation` | `landscape` by default. `portrait-lane` requires and defaults to `portrait`. |
| `--renderer` | `auto`, `forward_plus`, `mobile`, `compatibility`. Auto uses Forward+ for desktop 3D, Mobile for phones, and Compatibility for 2D or Web-enabled projects. |
| `--godot-version` | Exact Godot 4 release tag. Defaults to `4.8-stable`. Examples include `4.7-stable` and `4.8-rc3`. |
| `--features` | `all`, `none`, or a comma-separated list. Defaults to menu, pause, settings, save, audio, gamepad, locale, theme and sample, plus touch for Android or iOS. |
| `--skills` | `all` (default), `none`, or a list of `game-feel`, `maximizing-game-feel`, `game-ui-ux`, `input-systems`, `godot-ui-designer`. Both agent directories receive the selected skills and licences. |
| `--mcp-command` | Executable for an optional Godot MCP configuration. Set `mcp_args` in YAML to include arguments. |
| `--out` | Existing parent directory, default current directory. The project slug names a new child directory. |
| `--spec` | YAML file. Flags take precedence over the spec, followed by prompt answers and defaults. |
| `--yes` | Skip prompts and apply defaults to unresolved choices. Use in CI or another non-interactive shell. |
| `--dry-run` | Resolve choices and print the file plan without performing writes or git initialization. |
| `--no-git` | Skip git initialization. |
| `--help` | Show usage. |

Feature names are `menu`, `pause`, `settings`, `save`, `audio`, `perf`, `touch`,
`gamepad`, `locale`, `achievements`, `steam`, `vat`, `shilpa`, `theme`, and
`sample`. The Steam and achievement modules provide integration stubs. The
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
headless machine.

See the [verification results and sample screenshots](verification/README.md).

One CGO-free executable builds for each supported OS/architecture. Set
`CGO_ENABLED=0`, `GOOS` and `GOARCH` before running `go build` to build for another
platform. The generated game has its own GitHub Actions workflow for import,
tests and the selected debug exports.
