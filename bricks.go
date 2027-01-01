package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// A brick is a feature that can be chosen in create or put in later with add.
type brick struct {
	name, about string
	only3D      bool
	paths       []string
}

var bricks = []brick{
	{"menu", "Main menu", false, []string{"game/ui/main_menu.tscn", "game/ui/main_menu.gd"}},
	{"pause", "Pause menu, also when the window loses focus", false, []string{"game/services/pause.gd", "game/ui/pause_menu.gd"}},
	{"settings", "Settings screen for sound, display and language", false, []string{"game/services/settings.gd", "game/ui/settings_menu.gd"}},
	{"save", "Saved progress with a version number", false, []string{"game/services/save.gd"}},
	{"audio", "Audio buses and a sample sound", false, []string{"default_bus_layout.tres", "game/services/audio_feedback.gd"}},
	{"perf", "Frame rate display in debug builds", false, []string{"game/ui/perf_hud.gd"}},
	{"touch", "Touch stick", false, []string{"game/ui/touch_joystick.gd"}},
	{"gamepad", "Gamepad buttons and sticks", false, nil},
	{"locale", "English and Nepali text", false, []string{"game/services/locale.gd", "docs/LOCALIZATION.md"}},
	{"achievements", "Achievement stub", false, []string{"game/services/achievements.gd"}},
	{"steam", "GodotSteam stub", false, []string{"game/services/steam.gd", "docs/STEAM.md"}},
	{"vat", "Large animated crowds from vertex textures", false, []string{"game/crowds/vat_crowd.gd", "game/crowds/vat_crowd.gdshader", "docs/VAT.md"}},
	{"shilpa", "Import settings for Shilpa Studio kits", false, []string{"assets/shilpa/README.md", "assets/shilpa/vat_texture.import.example", "tools/shilpa_glb_import.gd"}},
	{"theme", "Editable UI theme", false, []string{"game/ui/starter_theme.tres", "docs/THEME.md"}},
	{"interact", "Walk up to things and use them, with a prompt", true, []string{"game/interact/interactable.gd", "game/interact/interactor.gd", "game/interact/interact_prompt.gd", "tests/bricks/test_interact.gd", "docs/bricks/interact.md"}},
	{"dialogue", "Dialogue box for people and thoughts", false, []string{"game/dialogue/dialogue_box.gd", "tests/bricks/test_dialogue.gd", "docs/bricks/dialogue.md"}},
	{"quest", "Quest steps that save and restore", false, []string{"game/quest/quest.gd", "tests/bricks/test_quest.gd", "docs/bricks/quest.md"}},
	{"swarm", "Hundreds of moving things without a node for each", true, []string{"game/swarm/spatial_grid.gd", "game/swarm/swarm_view.gd", "tests/bricks/test_swarm.gd", "docs/bricks/swarm.md"}},
	{"waves", "A table of who arrives when", false, []string{"game/waves/waves.gd", "tests/bricks/test_waves.gd", "docs/bricks/waves.md"}},
	{"upgrades", "Upgrades with ranks, and cards to pick one of three", false, []string{"game/upgrades/upgrades.gd", "game/upgrades/upgrade_picker.gd", "tests/bricks/test_upgrades.gd", "docs/bricks/upgrades.md"}},
	{"notes", "Debug tool: press F3, fly around and pin notes to things", true, []string{"game/debug/notes.gd", "game/debug/note_store.gd", "game/debug/note_picker.gd", "game/debug/note_hand.gd", "game/debug/note_shapes.gd", "game/debug/note_panel.gd", "tools/notes.gd", "tests/bricks/test_notes.gd", "docs/bricks/notes.md"}},
	{"sample", "The three beacons sample of the starter template", false, []string{"tools/bot.gd"}},
}

// A template decides what kind of game the project starts as.
type gameTemplate struct {
	name, about string
	needs       []string
}

var templates = []gameTemplate{
	{"starter", "A small arena with three beacons, in 2D, 3D or 2.5D", nil},
	{"explore", "Walk around a place, talk, use things and follow a quest, in first or third person", []string{"interact", "dialogue", "quest"}},
	{"survivors", "Hold out against a growing swarm for one night and choose upgrades, seen from above", []string{"swarm", "waves", "upgrades"}},
}

var survivorsCameras = []string{"chase", "top-down", "isometric"}

func brickNames() []string {
	names := []string{}
	for _, b := range bricks {
		names = append(names, b.name)
	}
	return names
}

func templateNames() []string {
	names := []string{}
	for _, t := range templates {
		names = append(names, t.name)
	}
	return names
}

func templateNeeds(name string) []string {
	for _, t := range templates {
		if t.name == name {
			return t.needs
		}
	}
	return nil
}

// fits explains why a brick cannot go into a project, or returns "".
func (b brick) fits(cfg spec) string {
	if b.only3D && cfg.Is2D() {
		return b.name + " needs a 3D or 2.5D project"
	}
	if b.name == "sample" && !cfg.Starter() {
		return "sample belongs to the starter template"
	}
	return ""
}

// resolveBricks expands "all", adds what the template needs and rejects bricks
// that do not fit.
func resolveBricks(cfg spec) ([]string, error) {
	everything := slices.Equal(cfg.Features, []string{"all"})
	chosen, err := selection(cfg.Features, features, "features")
	if err != nil {
		return nil, err
	}
	needs := templateNeeds(cfg.Template)
	out := []string{}
	for _, b := range bricks {
		if !contains(chosen, b.name) && !contains(needs, b.name) {
			continue
		}
		if reason := b.fits(cfg); reason != "" {
			if everything {
				continue
			}
			return nil, fmt.Errorf("%s", reason)
		}
		out = append(out, b.name)
	}
	return out, nil
}

func printBricks(w io.Writer) {
	fmt.Fprintln(w, "Bricks. Choose them with create --features, or put one in later with tusakit add.")
	for _, b := range bricks {
		note := ""
		if b.only3D {
			note = " (3D)"
		}
		fmt.Fprintf(w, "  %-13s %s%s\n", b.name, b.about, note)
	}
}

func printTemplates(w io.Writer) {
	fmt.Fprintln(w, "Templates. Choose one with create --template.")
	for _, t := range templates {
		fmt.Fprintf(w, "  %-13s %s\n", t.name, t.about)
		if len(t.needs) != 0 {
			fmt.Fprintf(w, "  %-13s Includes %s\n", "", strings.Join(t.needs, ", "))
		}
	}
}
