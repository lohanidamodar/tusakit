# Brief: a beej-like CLI that plants new Godot projects with PopupBits' taste

**"godot-scaffold" is a working folder name only.** Propose a real name (beej means "seed"; something in that family would fit, e.g. "ankur", sprout). Check conflicts on GitHub, pub.dev or Go modules, and Homebrew/Scoop/winget, and ask the person in your tab.

## 1. Study first (READ-ONLY; never edit these repos)

**beej** (`C:\Users\dlohani\projects\popupbits\projects\beej-app\beej`) is our Flutter app scaffolder:
- **CLI UX:** `beej create`, interactive prompts or `--yes`, `--spec app.yaml`, `--dry-run`;
- **Templates:** embedded templates (`templates/`, `tool/embed_templates.dart`);
- **Choices:** the choice matrix, including `--kind game`;
- **Generated extras:** skills copied with their licences, `AGENTS.md`, `.mcp.json`, fastlane/release workflow, a verify matrix (`tool/verify_matrix.dart`), and distribution (`dart pub global activate`, a compiled binary).

**The 4 Godot games:**
- **Goru Race:** `C:\Users\dlohani\projects\games\goru-race`
- **Momo Chowk:** `C:\Users\dlohani\projects\games\momo-3d`
- **Astra Route:** `C:\Users\dlohani\projects\games\astra-route`, a portrait lane shooter. Godot 4.8 RC3; first Android export; VAT crowds.
- **Astra Barsha:** `C:\Users\dlohani\projects\games\astra-barsha`, a 3D survivors-like. Godot 4.8 RC3, side-by-side in `build/`.

**Also learn from:**
- `proc-nepal` (Godot gotchas in its CLAUDE.md);
- Shilpa Studio (`nepal-asset-studio`): GLB plus Godot kit export, VAT crowds, `res://assets/shilpa/<asset-id>`;
- the Godot theme generator project: `C:\Users\dlohani\projects\personal\godot-theme-generator`, if it has output.

**Extract the shared "taste" these games converge on:**
- the project layout (`game/`, `docs/`, `tests/`, `tools/`, `verification/`);
- `project.godot` settings: renderer choices (Forward+ desktop / Mobile phone / Compatibility fallback), physics (Jolt), AA/TAA choices, input map (keyboard, gamepad, touch joystick), window/portrait settings, Android frame pacing (`swappy_mode=0`), export presets (Windows, Linux, macOS, Android, Web, iOS);
- autoloads such as settings, save, audio bus, pause/focus handling, performance HUD;
- UI theme and fonts;
- GDScript conventions and headless test setup (GUT or custom), bot/automated playtests, screenshot verification;
- the game skills in `.claude/skills` / `.agents/skills` (game-feel, maximizing-game-feel, game-ui-ux, input-systems, godot skills, …) with their licences;
- `AGENTS.md`/`CLAUDE.md` rails, including the cultural-sensitivity rules where relevant;
- the Shilpa asset import conventions;
- Steam (GodotSteam) readiness;
- the Godot version pinning approach (side-by-side editor builds, export templates).

Write `docs/TASTE.md`: what's common, what differs, and what's worth standardising.

## 2. Pick the language: Go or Dart

**Compare:**
- distribution: a single static binary for Windows/macOS/Linux vs needing the Dart SDK. Game devs may not have Dart, while the person does.
- template embedding; prompts/TUI libraries; cross-compiling in CI; release via GitHub Releases plus Scoop/Homebrew/winget;
- code reuse with beej: shared spec format, verify-matrix approach, skills mechanism.

**Recommend one, with reasons,** and ask the person in your tab before building if it's a close call.

## 3. Build v1

**CLI:** `<name> create <game> [options]`, with interactive prompts, `--yes`, `--spec game.yaml`, `--dry-run` and `--help`, mirroring beej.

**Choices:**
- **Dimension and camera:** 2D / 3D / 2.5D (3D rendered, plane-simulated); top-down, side, third-person/chase, isometric, portrait lane.
- **Targets and orientation:** desktop, Android, iOS, Web; landscape or portrait.
- **Renderer defaults per target.**
- **Godot version:** e.g. stable 4.7 vs a pinned RC. Optionally download the editor and export templates side by side, with SHA-256 verification.
- **Features:** pause/settings/save, audio buses, performance HUD, touch controls (virtual joystick), gamepad, localisation (en/ne), achievements stub, GodotSteam stub, crowd/VAT renderer module, Shilpa asset folder plus import presets, theme/UI kit, a sample scene.
- **Agent config:** `AGENTS.md`/`CLAUDE.md`, skills (all / none / list, each with its LICENSE), `.mcp.json` if the Godot MCP or tools apply.
- **Tests and quality:** a headless test runner setup, CI workflow (GitHub Actions headless import plus tests plus exports), Android debug export setup notes, git init plus `.gitignore`.

**Quality bar:**
- **Verify matrix:** generate several configurations and, for each, run Godot headless import plus the test suite with zero errors. Use the side-by-side Godot builds; don't overwrite `c:\Godot.exe` (4.7).
- **Run the sample:** for at least one 3D and one 2D configuration, run the sample scene windowed and take a screenshot.

**Docs:** README, CHANGELOG, and the option table, as in beej.

## Rules

- Work in this folder: git init, and commit as you go.
- **Don't create a GitHub repo, push or publish** without the person's go-ahead.
- **The 4 games and beej are read-only.** If you find bugs or improvements in them, list them in `docs/FEEDBACK.md`.

## Report

Use `report_to_parent` to report:
- the language choice and why;
- the name options;
- the taste summary;
- the CLI shape and options;
- the verify-matrix results;
- how to try it.
