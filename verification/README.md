# TusaKit verification

## v0.3.0

All 21 generated configurations passed on Godot 4.8 stable for Linux, without a
window: cold import, tests and bot runs. The new cases play
the explore, survivors, racer and shop games with bots, with and without the optional
features, and put bricks into an existing project with `tusakit add`. The captures below use the Compatibility
renderer with software drawing. Forward+ and Mobile captures, 4.8 RC3, and
Windows, Android and Web exports of the new templates were not checked.

- [Explore, first person](explore-first-person.png)
- [Explore, third person](explore-third-person.png)
- [Survivors](survivors.png)
- [Racer](racer.png)
- [Shop](shop.png)
- [Notes brick](notes.png)

## v0.2.0

The matrix passed all 11 generated configurations on Godot 4.8 stable and
4.8 RC3. The menu cases exercise title-to-gameplay transitions, focus return
from Settings, pause and resume, and persisted master volume. The controller
cases exercise camera placement, collision grounding, and movement with
the project's input actions. The arena-free case also verifies menus with
a reusable controller scene and the sample disabled.

In a windowed check, injected D-pad, A and B events navigated and opened
Settings and returned focus. A keyboard Escape event released the
first-person mouse capture on pause, and Resume restored it. The third-person
configuration also produced a signed Android debug APK. Go tests and vet
passed, and the CLI built for Windows x64, Linux x64 and macOS ARM64.

### Windowed captures

- [Main menu](main-menu.png)
- [Settings menu](settings-menu.png)
- [Pause menu](pause-menu.png)
- [First-person controller](first-person.png)
- [Third-person controller](third-person.png)

## v0.1.0

The matrix passed **8 of 8** fresh-project imports and test runs on Windows
using side-by-side Godot 4.8 stable and 4.8 RC3. Every playable configuration
also passed its seeded bot run. The windowed checks exercised Compatibility,
Forward+ and Mobile.

| Configuration | Engine | What ran |
| --- | --- | --- |
| Beacon Map | 4.8 stable | 2D top-down, Compatibility, desktop presets, windowed capture |
| Beacon Field | 4.8 stable | 3D chase, Forward+, desktop presets, windowed capture |
| Phone Lanes | 4.8 stable | 3D portrait lane, Mobile, Android and iOS presets, windowed capture |
| Planar Crowd | 4.8 stable | 2.5D isometric, Forward+, all features and skills, windowed VAT capture |
| Web Side | 4.8 stable | 2D side view, Compatibility, Web and English/Nepali |
| Empty Project | 4.8 stable | 3D top-down, Linux, empty feature and skill selections |
| Web Planar | 4.8 stable | 2.5D side view, Compatibility, Web and Windows, windowed VAT capture |
| Pinned Editor | 4.8 RC3 | 3D isometric, Windows, achievement and GodotSteam stubs |

### Windowed samples

- [Beacon Map (2D)](beacon-map.png)
- [Beacon Field (3D)](beacon-field.png)

### Build and export checks

`go test -count=1 ./...` and `go vet ./...` passed. Native CLI binaries built for
Windows x64, Linux x64 and macOS ARM64. The Windows binary also generated a
default project with a Git repository, and its dry run left its output folder
empty.

Godot 4.8 RC3 produced local debug exports for Windows, Linux, macOS, Web and
Android. Android's `apksigner verify` validated the APK using signature schemes
v2 and v3. The iOS export, Android device runtime and GitHub-hosted workflow
remain unverified.

To rerun the matrix with the two editors:

```sh
tusakit verify --godot /path/to/4.8-stable/godot \
  --godot-alt /path/to/4.8-rc3/godot --out .work --screenshots
```
