# Changelog

## 0.4.0

- Added `controls`: change every key and gamepad button in Settings, with button pictures that follow the device and know Xbox, PlayStation and Nintendo names.
- Added `feel`: screen shake, a short swell, vibration, flying bits and a short stop. The templates use it.
- Added `comfort`: larger text, subtitles, color blind help and Reduce motion.
- Added `hints`, which teach a control once with its button, and `loading`, a loading screen for every change of scene.
- Added `music`, `replay` and `demo`. The racer can show the race again, and every template can make a shorter demo from the same project.
- On phones there is a Drift or Jump button for the thumb, the picture fills long screens, and the display stays clear of the camera.
- 3D games are lighter on phones: one shadow picture instead of four, no glow, and a smaller 3D picture under sharp text. Text and buttons are larger there. `game/core/phone.gd` and the `.mobile` values in Project Settings decide this.
- 3D games for Android use the Compatibility renderer, which opens about twice as fast on a mid-range phone. The loading screen draws everything once, so a phone does not stop later when something new comes into view. The sun is now equally strong on phones, on the web and on a computer. With `--renderer mobile`, exports can bake shaders. Debug builds print how long loading took.
- The pause menu lies over prompts and hints, and a finger can pull a list from any row.
- Games pause when a phone puts them in the background, and go silent when another window is in front.
- Added `tusakit language`, which makes or updates a catalog for any language. The game finds new catalogs by itself.
- Added `tusakit skill`, which copies a skill of your own into a project.
- `shilpa` and the new `wavatlas` connect your AI to Shilpa Studio for 3D models and to Wavatlas for sounds. Neither keeps a key in the project.
- A brick can bring the bricks that it needs, and `add` keeps your own entries in `.mcp.json`.

## 0.3.0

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
