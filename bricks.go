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
	{"track", "A closed track from a few points, with its road and a way to find where you are on it", false, []string{"game/track/track.gd", "tests/bricks/test_track.gd", "docs/bricks/track.md"}},
	{"race", "Countdown, laps, places and times", false, []string{"game/race/race.gd", "tests/bricks/test_race.gd", "docs/bricks/race.md"}},
	{"orders", "People who come, want things and wait for a while", false, []string{"game/orders/orders.gd", "tests/bricks/test_orders.gd", "docs/bricks/orders.md"}},
	{"stations", "Things that take time, get ready and can spoil, such as a stove", false, []string{"game/stations/station.gd", "tests/bricks/test_stations.gd", "docs/bricks/stations.md"}},
	{"notes", "Debug tool: press F3, fly around and pin notes to things", true, []string{"game/debug/notes.gd", "game/debug/note_store.gd", "game/debug/note_picker.gd", "game/debug/note_hand.gd", "game/debug/note_shapes.gd", "game/debug/note_panel.gd", "tools/notes.gd", "tests/bricks/test_notes.gd", "docs/bricks/notes.md"}},
	{"sample", "The three beacons sample of the starter template", false, []string{"tools/bot.gd"}},
}

// A template decides what kind of game the project starts as.
type gameTemplate struct {
	name, about string
	needs       []string
	// What main.tscn holds, the script on it, the bot and what the bot prints
	// when the game can be finished. The starter picks these in plan.
	scene, main, bot, marker string
	files                    []string
	// Empty means any camera and controller. With cameras, there is no controller.
	cameras, controllers []string
}

var templates = []gameTemplate{
	{name: "starter", about: "A small arena with three beacons, in 2D, 3D or 2.5D", marker: "BEACONS=3"},
	{
		name: "explore", about: "Walk around a place, talk, use things and follow a quest, in first or third person",
		needs: []string{"interact", "dialogue", "quest"},
		scene: "game/world/courtyard.tscn", main: "game/explore.gd", bot: "tools/explore_bot.gd", marker: "QUEST=COMPLETE",
		files:       []string{"game/story.gd", "game/world/courtyard.tscn", "game/world/bell.gd", "game/world/lamp.gd"},
		controllers: []string{"first-person", "third-person"},
	},
	{
		name: "survivors", about: "Hold out against a growing swarm for one night and choose upgrades, seen from above",
		needs: []string{"swarm", "waves", "upgrades"},
		scene: "game/field/field.tscn", main: "game/survivors.gd", bot: "tools/survivors_bot.gd", marker: "DAWNS=1/1",
		files:   []string{"game/night.gd", "game/night_hud.gd", "game/balance.gd", "game/field/field.tscn", "game/field/moth.gdshader", "game/field/moth_mesh.gd", "tests/bricks/test_night.gd"},
		cameras: []string{"chase", "top-down", "isometric"},
	},
	{
		name: "racer", about: "Race five rivals for three laps, drift through the bends and boost out of them",
		needs: []string{"track", "race"},
		scene: "game/loop/loop.tscn", main: "game/racer.gd", bot: "tools/racer_bot.gd", marker: "RACE=FINISHED",
		files: []string{"game/rally.gd", "game/cart.gd", "game/driver.gd", "game/course.gd", "game/rally_hud.gd", "game/loop/loop.tscn",
			"game/loop/scenery.gd", "game/loop/cart_model.gd", "tests/bricks/test_rally.gd"},
		cameras: []string{"chase", "top-down"},
	},
	{
		name: "shop", about: "Keep a tea stall for three days: brew, fry, serve, and choose what to improve",
		needs: []string{"interact", "orders", "stations", "upgrades"},
		scene: "game/stall/stall.tscn", main: "game/stall_keeper.gd", bot: "tools/shop_bot.gd", marker: "GOALS=3/3",
		files: []string{"game/shop.gd", "game/goods.gd", "game/shop_hud.gd", "game/stall/stall.tscn", "game/stall/customer.gd",
			"game/stall/goods_model.gd", "game/stall/bar.gd", "tests/bricks/test_shop.gd"},
		controllers: []string{"first-person"},
	},
}

func templateOf(name string) gameTemplate {
	for _, t := range templates {
		if t.name == name {
			return t
		}
	}
	return templates[0]
}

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
	needs := templateOf(cfg.Template).needs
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
