extends "scene_builder.gd"
## Writes templates/game/loop/loop.tscn: the sky, the valley floor and the hills
## around it. The track and what stands beside it are made from game/course.gd
## when the game starts. Run it inside a generated racer project with a window:
##     godot --path PROJECT --script /full/path/authoring/build_loop.gd


func _build() -> void:
	rng.seed = 12
	_sky()
	_box(world, "Valley", Vector3(620, 0.5, 620), Vector3(0, -0.28, 0), _paint("valley", "#6f9a4b"))
	_hills()
	_save("Loop", "res://game/loop/loop.tscn")


func _sky() -> void:
	var sky_material := ProceduralSkyMaterial.new()
	sky_material.sky_top_color = Color("#3d86cf")
	sky_material.sky_horizon_color = Color("#cfe6ee")
	sky_material.sky_curve = 0.1
	sky_material.ground_bottom_color = Color("#9fb8b8")
	sky_material.ground_horizon_color = Color("#cfe6ee")
	var sky := Sky.new()
	sky.sky_material = sky_material
	var environment := Environment.new()
	environment.background_mode = Environment.BG_SKY
	environment.sky = sky
	environment.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	environment.ambient_light_color = Color("#b9d0e8")
	environment.ambient_light_energy = 0.34
	environment.tonemap_mode = Environment.TONE_MAPPER_FILMIC
	environment.fog_enabled = true
	environment.fog_light_color = Color("#bfd9e6")
	environment.fog_density = 0.0016
	environment.fog_sky_affect = 0.0
	var node := WorldEnvironment.new()
	node.environment = environment
	_add(world, node, "Environment")
	var sun := DirectionalLight3D.new()
	sun.rotation_degrees = Vector3(-48, -35, 0)
	sun.light_color = Color("#fff0d0")
	sun.light_energy = 0.78
	sun.shadow_enabled = true
	sun.directional_shadow_max_distance = 90.0
	_add(world, sun, "Sun")


# Far outside the course, so nobody can think of driving there.
func _hills() -> void:
	var hills := _group("Hills", Vector3.ZERO)
	for index in 26:
		var angle := TAU * index / 26.0 + rng.randf_range(-0.08, 0.08)
		var away := rng.randf_range(185, 225)
		var size := rng.randf_range(34, 58)
		var hill := _ball(hills, "Hill", 1.0, Vector3(cos(angle) * away, -6, sin(angle) * away), _paint("hill %d" % (index % 3), ["#5f9152", "#6d9a5a", "#4f8350"][index % 3]), 1.0, 18)
		hill.scale = Vector3(size, size * rng.randf_range(0.55, 0.85), size)
	for index in 15:
		var angle := TAU * index / 15.0 + rng.randf_range(-0.1, 0.1)
		var away := rng.randf_range(290, 330)
		var tall := rng.randf_range(85, 135)
		var at := Vector3(cos(angle) * away, tall * 0.5 - 12, sin(angle) * away)
		_tube(hills, "Peak", 0.0, tall * 0.75, tall, at, _paint("rock", "#6b7d99"), Vector3(0, rng.randf() * 90, 0), 7)
		var snow := 0.3
		_tube(hills, "Snow", 0.0, tall * 0.75 * snow + 0.8, tall * snow + 0.6, at + Vector3.UP * (tall * (1.0 - snow) * 0.5 + 0.5), _paint("snow", "#f4f7fb"), Vector3(0, hills.get_child(-1).rotation_degrees.y, 0), 7)
