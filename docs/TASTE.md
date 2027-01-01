# PopupBits Godot project conventions

This survey covers the active Godot projects for Goru Race (Ox Rush), Momo Chowk, Astra Route, and Astra Barsha (A Thousand Daemons Apart). It also covers beej, Proc Nepal, Shilpa Studio, and the Tresmith theme generator as references for the scaffolder.

## What the games share

All four games use Godot 4 with Forward+ as the desktop baseline and a `canvas_items` stretch mode. Each has game code, project documentation, and repeatable verification tools. Astra Route and Barsha use the layout closest to the proposed starter, with `project.godot` at the root and separate `game/`, `docs/`, `tests/`, `tools/`, and `verification/` directories. Momo Chowk puts implementation in `scenes/` and `scripts/`. Goru Race's actual Godot project is under `goru-race/game/`, with code grouped by subsystem and tests alongside tools.

| Reference | Display, renderer, and simulation | Exports and verification |
| --- | --- | --- |
| Goru Race | 1600 × 900 landscape with expand stretch, Forward+, Windows D3D12, Jolt | Windows full and demo, Linux, and Steam Deck in the project goals. Custom headless progression tests, seeded race replay and bot tools, windowed HUD and race captures. |
| Momo Chowk | 1600 × 900 landscape with expand stretch, Forward+, Windows D3D12, Jolt. First-person 3D with keyboard and gamepad actions. | Windows and Linux presets, with Steam Deck in scope. Pure GDScript rules under `scripts/core/`, custom unit/simulation/smoke tests, multi-day bots, tiered checks, and windowed screenshots. |
| Astra Route | 720 × 1280 portrait with a 540 × 960 desktop window, Forward+ with Mobile override, ETC2/ASTC import, 3D MSAA off, VSync off and Android Swappy off. Packed enemy/projectile simulation feeds the rendered scene. | Android debug and bot APKs plus Windows. Custom headless test and compile scripts, seeded bot and renderer sweeps, and device performance evidence in `verification/`. |
| Astra Barsha | 1280 × 720 landscape, 3D presentation with planar simulation, Forward+ with Mobile override, TAA explicitly off. | Windows demo and Android debug. Custom GDScript core and scene checks, a joystick test interface, balance probes, bot runs, and logs and captures in `verification/`. |

No single input map, AA setting, theme, export list, or set of autoloads is shared across all four. Goru Race registers settings and a scene loader, and Momo Chowk registers settings, save, game data, audio feedback, effects and app lifecycle services. Astra Route and Barsha have no `[autoload]` section in their checked-in project files. Use these services as selectable modules. Momo Chowk's named actions and input-device tests, Goru Race's glyphs and pause driver, and Barsha's joystick interface are starting points for shared input behavior.

## Defaults worth standardising

| Area | Proposal |
| --- | --- |
| Project and camera | Put `project.godot` at the root and keep gameplay in `game/`. Use 1280 × 720 landscape or 720 × 1280 portrait as the logical viewport with a smaller portrait desktop preview. Offer separate 2D, 3D, and 2.5D samples. Simulate 2.5D movement on a plane and make camera choice explicit. |
| Render and physics | Default to Forward+ for desktop 3D and Compatibility for 3D on Android, where a mid-range phone ran it as fast as Mobile and showed the first picture in about half the time. Use Mobile for iOS. Use Compatibility for 2D and Web, and offer it as a fallback for desktop. For a project shared with Web, verify a Compatibility configuration and document which effects are supported. Enable Jolt for a 3D gameplay option that uses physics. Start with TAA and 3D MSAA off and measure before enabling either. Keep VSync a separate choice. For the Android preset, carry Astra Route's `display/window/frame_pacing/android/swappy_mode=0` starting point and verify frame pacing on device. |
| Controls and services | Use named movement, primary action, and pause actions. Bind WASD/arrows and optional gamepad axes and buttons. Route touch through the same movement interface with a dead-zone and reset touch state on release or focus loss. Put pause, settings, versioned saves, audio buses, and a development performance HUD behind feature switches. Save to `user://` and isolate each test run's data. Separate Master, Music, SFX, and UI audio where the audio module is selected. |
| UI and locales | Supply an original neutral `Theme` resource with shared typography, spacing, focus and control states. Goru and Momo use Noto Sans, Noto Sans Devanagari and Baloo 2 with OFL files. Astra Route uses Mukta and Rozha One. Use a licensed Latin/Devanagari pairing for optional English/Nepali localisation. Tresmith has a working `research-validation/ui/fantasy_theme.tres` fixture and exports themes with a texture atlas, fonts and licences, recipe, and a demo scene. Follow that package shape for richer kits. |
| Exports and Steam | Generate presets for the requested Windows, Linux, macOS, Android, Web, and iOS targets. The references demonstrate Windows, Linux, and Android. Verify other targets against their own requirements. Keep Android debug setup and output separate from release signing. Make Steam readiness opt-in with a GodotSteam adapter and achievement IDs, and guard native integration when the extension or app ID is absent. The desktop/Deck goals do not establish a common GodotSteam configuration. |
| Engine pin | Record the exact editor and official export-template version. Goru Race and both Astra projects now point to 4.8 stable. Barsha retains `build/godot-4.8-rc3/` alongside stable. Momo and Proc Nepal still point to 4.7 at `C:/Godot.exe`. Resolve explicit editor paths and store downloaded tools side by side with checked release digests. Astra Route documents a SHA-512 check for its existing build. A downloader should accept a verified SHA-256 digest when supplied and use the digest algorithm actually published for a release. |

## Godot code and verification

Goru Race and Momo Chowk make the title and pause screens clear entry points
to settings, and Astra Barsha tests keyboard/controller focus and live volume
changes. The starter uses one settings screen from both places, restores focus
to the opening button, and pauses gameplay on focus loss. Player controllers
are optional. The first-person scene follows Momo Chowk's captured mouse-look
and pause/refocus behavior. The third-person scene uses an elevated chase
camera and separate movement/look inputs, with a spring arm for collision.

Use typed GDScript, explicit `preload("res://…")` references, and small rules classes that can run away from a scene. Momo Chowk and Proc Nepal document cold class-cache failures with inter-script `class_name` dependencies. Proc Nepal also records several useful review checks. Godot's text-scene `Transform3D` order and clockwise front faces matter when generating meshes or scenes. Guard deferred tool rebuilds, annotate values originating from Variants, keep serialized enum values stable, and pass script CLI flags after Godot's `--` separator.

Use a small custom `SceneTree` runner for v1, following the references. Run a fresh import and the runner as separate processes, with timeouts, exit codes, and captured logs. Check for Godot error lines as well as exit status. Add deterministic bot runs with a fixed seed and named result fields. Use the same named inputs for bot and sample where practical. Save windowed screenshots to `verification/` and inspect them. Headless import and playtests check logic and resource loading, and a real renderer gives visual evidence. Use the shared local slot wrapper when running on the same workstation as the games. Keep that workstation-specific path out of generated projects.

## Assets and agent guidance

Shilpa Studio exports GLBs, matching Godot scenes and optional collision and gameplay code. Use `res://assets/shilpa/<asset-id>/` for new kits and keep the recipe JSON and provenance with the assets. Change the recipe to regenerate a GLB. Preserve kit paths, vertex colour flags, and authored import settings. Preserve lossless/no-mipmap VAT texture imports. Shilpa's crowd exporter supplies baked meshes, vertex animation textures and clip metadata, plus a shader and a MultiMesh example. Make crowd rendering optional and test its shader on every renderer that claims support. Older project paths such as Goru's `models/shilpa/` and Momo's `nepal_asset_studio/` explain why the generated starter needs one documented convention.

Use `AGENTS.md` for repo rails and `CLAUDE.md` as an `@AGENTS.md` pointer. Include the exact engine, commands, evidence requirements, asset provenance, and signing exclusions. Keep a generic instruction to seek culturally informed review if a project uses living religious traditions, sacred sites, or deities. Projects with such subject matter should spell out their own limits in design docs. The two Astra games, for example, make the player a mortal champion and document how divine boons, avatars and places can appear. Those are project design decisions.

All four references have a `popupbits-gamedev` skill in at least one agent directory. Momo also carries gameplay, UI, input and Godot UI skills. beej supplies licensed templates for `game-feel`, `maximizing-game-feel`, `game-ui-ux`, and `input-systems`. Build the skill catalog from approved sources with their original licences and attribution, and provide all, none, or explicit selection. Verify redistribution rights before bundling any additional Godot-specific skill. Generate `.mcp.json` only for explicitly selected tools with known commands and no machine-specific paths or credentials.

## What to carry over from beej

Use `create <game>` with prompts, `--yes`, `--spec game.yaml`, and a side-effect-free `--dry-run`. Resolve flags over the spec, then prompt answers, then defaults. Reuse the YAML conventions, licence-bearing skill mechanism, additive feature templates, and generated-project matrix. Keep the game-specific schema with its own dimension, camera, target, and renderer keys. beej's `--kind game` is the UX precedent for a complete sample, with a pause overlay, local records, input actions, and bot tests. Its generated docs, agent config, Fastlane and release workflows are precedents for documented integration points. The Godot starter needs workflows for Godot import, tests, and selected exports.

The matrix should include 2D Compatibility, 3D Forward+, portrait Android Mobile, a planar 2.5D example, a Web configuration, and both minimal and feature-rich configurations. A native tool distribution and the generated game's platform exports are separate deliverables. A clean matrix requires running the generated projects, including one windowed 2D and one windowed 3D sample.

## Reference files

- beej `README.md`, `pubspec.yaml`, `tool/embed_templates.dart`, `tool/verify_matrix.dart`, and `templates/`.
- Each game's `project.godot`, `export_presets.cfg`, and `AGENTS.md`; Goru and Momo's verification notes; Astra Route `docs/ASSETS.md`; Barsha's asset and engine notes.
- Proc Nepal `CLAUDE.md`; Shilpa Studio `README.md` and `src/lib/godot/vat-crowd.ts`; Tresmith `README.md` and `research-validation/ui/`.
