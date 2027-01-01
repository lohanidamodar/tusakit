# Changelog

## Unreleased (0.3.0)

- Added templates. `--template explore` starts a first- or third-person game with a place, a caretaker, a quest and a bot that plays it.
- `--template survivors` starts a game about holding out against a swarm for one night, with a bot that plays whole nights.
- `--template racer` starts a three-lap race against five rivals, with drifting, a map, and a track made from a list of points.
- `--template shop` starts three days at a first-person tea stall, with people who order, things that cook and burn, and improvements between days.
- Added the `interact`, `dialogue`, `quest`, `swarm`, `waves`, `upgrades`, `track`, `race`, `orders`, `stations` and `notes` bricks.
- `notes` is a debug tool on F3: write notes on things or marked areas, move things by hand, see collisions, walk from any spot, start any quest step, and compare before and after. `notes/OPEN.md` and `tools/notes.gd` let an agent work through the notes.
- Added `tusakit add`, which puts bricks into an existing project and keeps your edits, and the `tusakit templates` and `tusakit bricks` lists.
- New projects include `tusakit.yaml`, which also works as a `--spec` file.
- Enabled English and Nepali by default, with editable gettext catalogs, a bundled Devanagari font fallback, and a live, saved language setting.

## 0.2.0

- Added a main menu, a shared settings screen, and a pause menu with keyboard and gamepad focus.
- Added opt-in first-person and third-person CharacterBody3D scenes.
- Expanded the editable Godot theme and added menu and controller verification.
- Added native CLI build workflows and packaging for GitHub Releases, npm, Homebrew, and Scoop.

## 0.1.0

- Added the TusaKit CLI with interactive and YAML project generation, a dry-run plan, and embedded Godot templates.
- Added playable 2D, 3D and 2.5D starters, selectable camera and export settings, optional runtime modules, agent guidance and licensed skills.
- Added pinned editor and template installation, a generated CI workflow, a headless verification matrix and windowed sample capture.
