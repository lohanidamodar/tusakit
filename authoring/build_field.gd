extends "scene_builder.gd"
## Writes templates/game/field/field.tscn. Run it inside a generated survivors
## project with a window:
##     godot --path PROJECT --script /full/path/authoring/build_field.gd

const RADIUS := 24.0


func _build() -> void:
	rng.seed = 8
	_sky()
	_ground()
	_hedge()
	_backdrop()
	_keeper()
	_save("Field", "res://game/field/field.tscn")


func _sky() -> void:
	var environment := Environment.new()
	environment.background_mode = Environment.BG_COLOR
	environment.background_color = Color("#141c3a")
	environment.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	environment.ambient_light_color = Color("#6f7fc4")
	environment.ambient_light_energy = 0.55
	environment.tonemap_mode = Environment.TONE_MAPPER_FILMIC
	environment.fog_enabled = true
	environment.fog_light_color = Color("#141c3a")
	environment.fog_density = 0.006
	environment.glow_enabled = true
	environment.glow_intensity = 0.6
	environment.glow_hdr_threshold = 1.0
	var node := WorldEnvironment.new()
	node.environment = environment
	_add(world, node, "Environment")
	var moon := DirectionalLight3D.new()
	moon.rotation_degrees = Vector3(-52, 38, 0)
	moon.light_color = Color("#9db4ff")
	moon.light_energy = 0.5
	moon.shadow_enabled = true
	moon.directional_shadow_max_distance = 50.0
	_add(world, moon, "Moon")


# Nothing here is taller than a step, because the rules know only the hedge.
func _ground() -> void:
	_tube(world, "Meadow", RADIUS + 3.0, RADIUS + 3.0, 0.4, Vector3(0, -0.2, 0), _paint("meadow", "#4c7a4f"), Vector3.ZERO, 64)
	_tube(world, "Beyond", 110, 110, 0.4, Vector3(0, -0.4, 0), _paint("beyond", "#35563f"), Vector3.ZERO, 48)
	var patch := CylinderMesh.new()
	patch.top_radius = 1.0
	patch.bottom_radius = 1.0
	patch.height = 0.02
	patch.radial_segments = 14
	patch.rings = 1
	_many("Patches", patch, 46, func(index: int) -> Array:
		var size := rng.randf_range(0.8, 2.6)
		var at := _inside(RADIUS - 1.0)
		return [Transform3D(Basis.from_scale(Vector3(size, 1, size * 0.7)), Vector3(at.x, 0.002 + index * 0.0004, at.y)),
			Color("#568a55").lerp(Color("#416b47"), rng.randf())])
	var blade := PrismMesh.new()
	blade.size = Vector3(0.09, 0.34, 0.03)
	_many("Grass", blade, 900, func(_index: int) -> Array:
		var at := _inside(RADIUS + 1.5)
		var turn := Basis.from_euler(Vector3(rng.randf_range(-0.3, 0.3), rng.randf() * TAU, 0))
		return [Transform3D(turn.scaled(Vector3.ONE * rng.randf_range(0.7, 1.4)), Vector3(at.x, 0.14, at.y)),
			Color("#6ea862").lerp(Color("#4b7f52"), rng.randf())])
	var bloom := SphereMesh.new()
	bloom.radius = 0.1
	bloom.height = 0.13
	bloom.radial_segments = 7
	bloom.rings = 3
	var colors := ["#ffb14d", "#f3ead8", "#e78ab0"]
	_many("Flowers", bloom, 190, func(_index: int) -> Array:
		var at := _inside(RADIUS)
		return [Transform3D(Basis.IDENTITY, Vector3(at.x, 0.2, at.y)), Color(colors[rng.randi() % 3])])
	var stone := CylinderMesh.new()
	stone.top_radius = 0.42
	stone.bottom_radius = 0.5
	stone.height = 0.08
	stone.radial_segments = 8
	stone.rings = 1
	# A worn path of flat stones from hedge to hedge.
	_many("Path", stone, 64, func(index: int) -> Array:
		var along := (index / 2) * 1.5 - 23.25
		var at := Vector3(along, 0.03, sin(along * 0.16) * 4.0 + (index % 2) * 0.95 + rng.randf_range(-0.15, 0.15))
		return [Transform3D(Basis(Vector3.UP, rng.randf() * TAU).scaled(Vector3(rng.randf_range(0.8, 1.15), 1, rng.randf_range(0.75, 1.0))), at),
			Color("#8b8a90").lerp(Color("#716f7c"), rng.randf())])


func _hedge() -> void:
	var leaf := SphereMesh.new()
	leaf.radius = 1.0
	leaf.height = 1.9
	leaf.radial_segments = 9
	leaf.rings = 5
	_many("Hedge", leaf, 130, func(index: int) -> Array:
		var at := Vector2.from_angle(TAU * index / 130.0) * (RADIUS + 1.6 + rng.randf_range(-0.2, 0.4))
		var size := rng.randf_range(0.8, 1.15)
		return [Transform3D(Basis(Vector3.UP, rng.randf() * TAU).scaled(Vector3(size, size, size)), Vector3(at.x, 0.35, at.y)),
			Color("#2f5f43").lerp(Color("#3f7a4c"), rng.randf())])


func _backdrop() -> void:
	var tree := CylinderMesh.new()
	tree.top_radius = 0.0
	tree.bottom_radius = 1.7
	tree.height = 5.5
	tree.radial_segments = 7
	tree.rings = 1
	_many("Trees", tree, 150, func(_index: int) -> Array:
		var at := Vector2.from_angle(rng.randf() * TAU) * rng.randf_range(RADIUS + 7.0, RADIUS + 34.0)
		return [Transform3D(Basis.from_scale(Vector3.ONE * rng.randf_range(0.7, 1.5)), Vector3(at.x, 2.4, at.y)),
			Color("#27503f").lerp(Color("#1f4038"), rng.randf())])


func _keeper() -> void:
	var keeper := _group("Keeper", Vector3.ZERO)
	var shawl := _paint("shawl", "#c2473f")
	var cloth := _paint("cloth", "#efe3cf")
	var skin := _paint("skin", "#a86b47")
	var dark := _paint("dark", "#2b2430")
	var gold := _paint("brass", "#d79a3c", 0.0, 0.4)
	_tube(keeper, "Skirt", 0.24, 0.42, 0.75, Vector3(0, 0.45, 0), cloth)
	_tube(keeper, "Shawl", 0.15, 0.36, 0.55, Vector3(0, 0.95, 0), shawl)
	_ball(keeper, "Head", 0.2, Vector3(0, 1.36, 0.02), skin)
	_ball(keeper, "Hair", 0.215, Vector3(0, 1.41, -0.05), dark)
	for side: float in [-1.0, 1.0]:
		_ball(keeper, "Foot", 0.1, Vector3(side * 0.14, 0.07, 0.08), dark, 0.7)
		_ball(keeper, "Eye", 0.025, Vector3(side * 0.075, 1.38, 0.205), dark, 1.0, 8)
	_tube(keeper, "Arm", 0.055, 0.07, 0.5, Vector3(0.27, 1.06, 0.2), shawl, Vector3(70, 20, 0))
	_ball(keeper, "Hand", 0.07, Vector3(0.34, 1.14, 0.45), skin, 1.0, 8)
	var lantern := _group("Lantern", Vector3(0.34, 0.9, 0.47), keeper)
	_tube(lantern, "Base", 0.13, 0.15, 0.06, Vector3(0, -0.17, 0), gold)
	_tube(lantern, "Cap", 0.03, 0.15, 0.12, Vector3(0, 0.17, 0), gold)
	_ball(lantern, "Flame", 0.11, Vector3.ZERO, _paint("flame", "#ffc766", 4.0), 1.3)
	var light := OmniLight3D.new()
	light.light_color = Color("#ffc27a")
	light.light_energy = 3.2
	light.omni_range = 11.0
	light.position = Vector3(0, 0.7, 0)
	_add(lantern, light, "Light")


func _inside(radius: float) -> Vector2:
	return Vector2.from_angle(rng.randf() * TAU) * sqrt(rng.randf()) * radius


# One MultiMesh. `place` gets a number and returns [transform, colour].
func _many(name: String, mesh: PrimitiveMesh, count: int, place: Callable) -> void:
	var paint := StandardMaterial3D.new()
	paint.vertex_color_use_as_albedo = true
	paint.vertex_color_is_srgb = true
	paint.roughness = 0.95
	mesh.material = paint
	var many := MultiMesh.new()
	many.transform_format = MultiMesh.TRANSFORM_3D
	many.use_colors = true
	many.mesh = mesh
	many.instance_count = count
	for index in count:
		var made: Array = place.call(index)
		many.set_instance_transform(index, made[0])
		many.set_instance_color(index, made[1])
	var node := MultiMeshInstance3D.new()
	node.multimesh = many
	_add(world, node, name)
