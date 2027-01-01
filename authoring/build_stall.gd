extends "scene_builder.gd"
## Writes templates/game/stall/stall.tscn. Run it inside a generated shop project
## with a window:
##     godot --path PROJECT --script /full/path/authoring/build_stall.gd
##
## The player stands between the counter (towards -z, where people come) and the
## bench with the stove (towards +z).


func _build() -> void:
	rng.seed = 21
	_sky()
	_ground()
	_stall()
	_counter()
	_bench()
	_street()
	_backdrop()
	var start := Marker3D.new()
	start.position = Vector3(0, 0.05, 0.4)
	_add(world, start, "Start")
	_save("Stall", "res://game/stall/stall.tscn")


func _use(parent: Node, id: String, prompt: String, at: Vector3, reach := 2.6) -> void:
	var node := Node3D.new()
	node.set_script(load("res://game/interact/interactable.gd"))
	node.position = at
	node.set("id", StringName(id))
	node.set("prompt", prompt)
	node.set("reach", reach)
	_add(parent, node, "Use")


func _sky() -> void:
	var sky_material := ProceduralSkyMaterial.new()
	sky_material.sky_top_color = Color("#4f93cf")
	sky_material.sky_horizon_color = Color("#dfe9e4")
	sky_material.sky_curve = 0.1
	sky_material.ground_bottom_color = Color("#8fa79a")
	sky_material.ground_horizon_color = Color("#dfe9e4")
	var sky := Sky.new()
	sky.sky_material = sky_material
	var environment := Environment.new()
	environment.background_mode = Environment.BG_SKY
	environment.sky = sky
	environment.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	environment.ambient_light_color = Color("#d6cfd0")
	environment.ambient_light_energy = 0.42
	environment.tonemap_mode = Environment.TONE_MAPPER_FILMIC
	environment.fog_enabled = true
	environment.fog_light_color = Color("#cfdde0")
	environment.fog_density = 0.0022
	environment.fog_sky_affect = 0.0
	environment.glow_enabled = true
	environment.glow_intensity = 0.4
	environment.glow_hdr_threshold = 1.2
	var node := WorldEnvironment.new()
	node.environment = environment
	_add(world, node, "Environment")
	var sun := DirectionalLight3D.new()
	sun.rotation_degrees = Vector3(-38, 150, 0)
	sun.light_color = Color("#fff3dc")
	sun.light_energy = 0.95
	sun.shadow_enabled = true
	sun.directional_shadow_max_distance = 40.0
	_add(world, sun, "Sun")
	var lamp := OmniLight3D.new()
	lamp.position = Vector3(0, 2.3, 0.5)
	lamp.light_color = Color("#ffc98a")
	lamp.light_energy = 0.9
	lamp.omni_range = 5.0
	_add(world, lamp, "Lamp")
	_ball(world, "Bulb", 0.07, Vector3(0, 2.42, 0.5), _paint("bulb", "#ffe3b0", 3.0))
	_tube(world, "Cord", 0.01, 0.01, 0.3, Vector3(0, 2.6, 0.5), _paint("dark", "#2b2a30"))


func _ground() -> void:
	_solid(world, "Floor", Vector3(30, 1, 30), Vector3(0, -0.5, 0))
	_box(world, "Grass", Vector3(90, 0.4, 90), Vector3(0, -0.27, 0), _paint("grass", "#6f9152"))
	_box(world, "Street", Vector3(90, 0.06, 4.6), Vector3(0, -0.05, -4.3), _paint("street", "#a5917a"))
	_box(world, "StallFloor", Vector3(6.6, 0.06, 4.2), Vector3(0, -0.02, 0.5), _paint("floor", "#7a5a48"))


func _stall() -> void:
	var stall := _group("Walls", Vector3.ZERO)
	var clay := _paint("clay", "#c98f62")
	var lower := _paint("lower wall", "#8f4f38")
	var wood := _paint("wood", "#6b4630")
	_box(stall, "Back", Vector3(6.8, 2.8, 0.15), Vector3(0, 1.4, 2.65), clay)
	_box(stall, "BackLow", Vector3(6.8, 0.8, 0.17), Vector3(0, 0.4, 2.64), lower)
	_solid(stall, "BackSolid", Vector3(7, 4, 0.3), Vector3(0, 2, 2.7))
	for side: float in [-1.0, 1.0]:
		_box(stall, "Side", Vector3(0.15, 2.8, 4.1), Vector3(side * 3.35, 1.4, 0.65), clay)
		_box(stall, "SideLow", Vector3(0.17, 0.8, 4.1), Vector3(side * 3.35, 0.4, 0.65), lower)
		_solid(stall, "SideSolid", Vector3(0.3, 4, 4.4), Vector3(side * 3.4, 2, 0.5))
		_box(stall, "Post", Vector3(0.16, 2.8, 0.16), Vector3(side * 3.3, 1.4, -1.55), wood)
	_box(stall, "Beam", Vector3(6.9, 0.16, 0.16), Vector3(0, 2.72, -1.55), wood)
	_box(stall, "Roof", Vector3(7.6, 0.12, 5.6), Vector3(0, 2.98, 0.35), _paint("roof", "#8a4a3a"), Vector3(-5, 0, 0))
	# Shelves with jars and a picture of the mountains.
	for row in 2:
		_box(stall, "Shelf", Vector3(1.9, 0.05, 0.26), Vector3(-2.1, 1.55 + row * 0.5, 2.45), wood)
		for index in 5:
			var color: String = ["#d9a441", "#a7473d", "#5d8a5e", "#d8c9a8", "#6b86a8"][(index + row * 2) % 5]
			_tube(stall, "Jar", 0.1, 0.1, 0.24, Vector3(-2.85 + index * 0.37, 1.7 + row * 0.5, 2.45), _paint("jar " + color, color, 0.0, 0.3))
			_tube(stall, "Lid", 0.07, 0.1, 0.05, Vector3(-2.85 + index * 0.37, 1.84 + row * 0.5, 2.45), wood)
	_box(stall, "Frame", Vector3(1.1, 0.75, 0.04), Vector3(1.9, 1.95, 2.55), wood)
	_box(stall, "Painting", Vector3(0.98, 0.63, 0.04), Vector3(1.9, 1.95, 2.53), _paint("painted sky", "#8fc0df"))
	var peak := PrismMesh.new()
	peak.size = Vector3(0.6, 0.42, 0.03)
	_shape(stall, "PaintedPeak", peak, Vector3(1.8, 1.85, 2.51), _paint("painted peak", "#f0f3f7"))
	# Marigolds along the beam.
	for index in 30:
		var x := -3.1 + index * 0.214
		_ball(stall, "Marigold", 0.07, Vector3(x, 2.56 - 0.16 * absf(sin(index * 0.5)), -1.63), _paint("marigold", "#ff9d1e") if index % 2 == 0 else _paint("marigold dark", "#f06a1d"), 0.8, 8)


func _counter() -> void:
	var counter := _group("Counter", Vector3.ZERO)
	_box(counter, "Front", Vector3(6.4, 0.94, 0.62), Vector3(0, 0.47, -1.35), _paint("counter", "#3f7f78"))
	_box(counter, "Top", Vector3(6.55, 0.07, 0.78), Vector3(0, 0.97, -1.35), _paint("counter top", "#99714a"))
	# Higher than it looks, so nobody hops over it.
	_solid(counter, "Solid", Vector3(6.6, 1.0, 0.7), Vector3(0, 0.5, -1.35))
	for index in 3:
		var seat := _group("Seat%d" % (index + 1), Vector3((index - 1) * 1.9, 0, -1.35))
		_tube(seat, "Mat", 0.24, 0.24, 0.02, Vector3(0, 1.015, 0), _paint("mat", "#b5986a"), Vector3.ZERO, 20)
		_use(seat, "seat_%d" % (index + 1), "Serve", Vector3(0, 1.3, 0))


func _bench() -> void:
	var bench := _group("Bench", Vector3.ZERO)
	_box(bench, "Body", Vector3(6.4, 0.82, 0.68), Vector3(0, 0.41, 2.2), _paint("bench", "#9a6a4c"))
	_box(bench, "Top", Vector3(6.5, 0.07, 0.76), Vector3(0, 0.86, 2.18), _paint("stone", "#7d7a78"))
	_solid(bench, "Solid", Vector3(6.6, 0.9, 0.75), Vector3(0, 0.45, 2.2))
	var iron := _paint("iron", "#3a3b42", 0.0, 0.5)
	var brass := _paint("brass", "#d1a045", 0.0, 0.35)
	var kettle := _group("Kettle", Vector3(-1.1, 0.9, 2.1))
	_stove(kettle, iron)
	_ball(kettle, "Pot", 0.2, Vector3(0, 0.3, 0), brass, 0.85, 20)
	_tube(kettle, "Lid", 0.05, 0.11, 0.05, Vector3(0, 0.47, 0), brass)
	_ball(kettle, "Knob", 0.03, Vector3(0, 0.51, 0), iron)
	_tube(kettle, "Spout", 0.025, 0.045, 0.24, Vector3(-0.22, 0.36, 0), brass, Vector3(0, 0, 48))
	var handle := TorusMesh.new()
	handle.inner_radius = 0.13
	handle.outer_radius = 0.155
	_shape(kettle, "Handle", handle, Vector3(0, 0.46, 0), iron, Vector3(90, 0, 0))
	_group("Goods", Vector3(0.36, 0.0, -0.1), kettle)
	_use(kettle, "kettle", "Put the kettle on", Vector3(0, 0.4, 0))
	var pan := _group("Pan", Vector3(0.75, 0.9, 2.1))
	_stove(pan, iron)
	_tube(pan, "Bowl", 0.32, 0.2, 0.12, Vector3(0, 0.2, 0), iron, Vector3.ZERO, 24)
	_tube(pan, "Oil", 0.29, 0.29, 0.01, Vector3(0, 0.262, 0), _paint("oil", "#b9822a", 0.0, 0.5), Vector3.ZERO, 24)
	_group("Goods", Vector3(0, 0.26, 0), pan)
	_use(pan, "pan", "Fry sel roti", Vector3(0, 0.35, 0))
	var jar := _group("Biscuits", Vector3(2.3, 0.9, 2.1))
	_tube(jar, "Tin", 0.2, 0.2, 0.3, Vector3(0, 0.15, 0), _paint("tin", "#c4473f", 0.0, 0.4), Vector3.ZERO, 20)
	_tube(jar, "Label", 0.203, 0.203, 0.12, Vector3(0, 0.15, 0), _paint("label", "#f2e3bd"), Vector3.ZERO, 20)
	for index in 5:
		_tube(jar, "Biscuit", 0.085, 0.085, 0.03, Vector3(cos(index * 1.3) * 0.08, 0.31 + index * 0.012, sin(index * 1.3) * 0.08), _paint("biscuit", "#e3b878"), Vector3(rng.randf_range(-14, 14), 0, rng.randf_range(-14, 14)), 16)
	_use(jar, "jar", "Take a biscuit", Vector3(0, 0.35, 0))
	var bin := _group("Basket", Vector3(-2.75, 0.9, 2.1))
	_tube(bin, "Weave", 0.25, 0.18, 0.28, Vector3(0, 0.14, 0), _paint("cane", "#c9a568"), Vector3.ZERO, 16)
	_tube(bin, "Inside", 0.22, 0.22, 0.01, Vector3(0, 0.281, 0), _paint("dark", "#2b2a30"), Vector3.ZERO, 16)
	_use(bin, "bin", "Put everything down", Vector3(0, 0.3, 0))


func _stove(parent: Node, iron: Material) -> void:
	_box(parent, "Stove", Vector3(0.56, 0.1, 0.5), Vector3(0, 0.05, 0), iron)
	var fire := _group("Fire", Vector3(0, 0.12, 0), parent)
	for index in 8:
		var angle := TAU * index / 8.0
		_ball(fire, "Flame", 0.028, Vector3(cos(angle) * 0.17, 0, sin(angle) * 0.17), _paint("flame", "#6fc0ff", 2.5), 1.6, 8)


func _street() -> void:
	# A low wall on the far side, so the street reads as a street.
	_box(world, "Wall", Vector3(60, 0.7, 0.4), Vector3(0, 0.3, -7.2), _paint("field wall", "#9a8f80"))
	var bark := _paint("bark", "#6f4f3a")
	for at: Array in [[-7.5, -9.0, 1.2], [5.5, -9.6, 1.4], [13.0, -8.8, 1.1], [-15.0, -10.0, 1.3]]:
		var tree := _group("Tree", Vector3(at[0], 0, at[1]))
		_tube(tree, "Trunk", 0.16, 0.28, 2.6, Vector3(0, 1.3, 0), bark)
		for puff in 4:
			_ball(tree, "Leaves", 1.15, Vector3(cos(puff * 1.7) * 0.8, 3.0 + puff * 0.45, sin(puff * 1.7) * 0.8) , _paint("leaves %d" % (puff % 2), ["#4f8446", "#659a4e"][puff % 2]), 0.85, 12)


# Starts far beyond the street. The houses are only dots on the hills.
func _backdrop() -> void:
	var hills := _group("Backdrop", Vector3.ZERO)
	for index in 9:
		var x := (index - 4) * 26.0 + rng.randf_range(-5, 5)
		var hill := _ball(hills, "Hill", 1.0, Vector3(x, -6, -95 - rng.randf_range(0, 20)), _paint("hill %d" % (index % 2), ["#5d8a55", "#6c965c"][index % 2]), 1.0, 18)
		hill.scale = Vector3(28, rng.randf_range(20, 30), 24)
	for index in 7:
		var tall := rng.randf_range(70, 105)
		var at := Vector3((index - 3) * 62.0, tall * 0.5 - 8, -230)
		_tube(hills, "Peak", 0.0, tall * 0.72, tall, at, _paint("rock", "#7488a5"), Vector3(0, rng.randf() * 90, 0), 7)
		_tube(hills, "Snow", 0.0, tall * 0.72 * 0.34 + 0.8, tall * 0.34 + 0.6, at + Vector3.UP * (tall * 0.33 + 0.5), _paint("snow", "#f4f7fb"), Vector3(0, hills.get_child(-1).rotation_degrees.y, 0), 7)
