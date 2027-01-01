extends SceneTree
## Writes templates/game/world/courtyard.tscn. Run it inside a generated explore
## project, because the scene uses that project's scripts. It needs a window:
## headless Godot does not keep the paving.
##     godot --path PROJECT --script /full/path/authoring/build_courtyard.gd

const SCRIPTS := {
	"interactable": "res://game/interact/interactable.gd",
	"lamp": "res://game/world/lamp.gd",
	"bell": "res://game/world/bell.gd",
}
const HALF := Vector2(12.0, 10.0)

var world := Node3D.new()
var materials := {}
var meshes := {}
var rng := RandomNumberGenerator.new()


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if DisplayServer.get_name() == "headless":
		push_error("Run this with a window.")
		quit(1)
		return
	rng.seed = 31
	world.name = "Courtyard"
	_sky()
	_ground()
	_walls()
	_rest_house()
	_tree_seat()
	for at: Array in [[1, Vector3(-9.6, 0, 3.0)], [2, Vector3(0.6, 0, -7.6)], [3, Vector3(9.6, 0, 3.6)]]:
		_lamp(at[0], at[1])
	_spout()
	_bell()
	_caretaker()
	_oil_jar()
	_hills()
	var start := Marker3D.new()
	start.position = Vector3(0, 0.05, 7.4)
	_add(world, start, "Start")
	var scene := PackedScene.new()
	scene.pack(world)
	var failure := ResourceSaver.save(scene, "res://game/world/courtyard.tscn")
	print("Saved courtyard: ", error_string(failure))
	world.free()
	quit(failure)


# ---- helpers

func _add(parent: Node, child: Node, name: String) -> Node:
	child.name = name
	parent.add_child(child, true)
	child.owner = world
	return child


func _group(name: String, at: Vector3, parent: Node = world) -> Node3D:
	var node := Node3D.new()
	node.position = at
	_add(parent, node, name)
	return node


func _paint(name: String, color: String, glow := 0.0, rough := 0.9) -> StandardMaterial3D:
	if name not in materials:
		var material := StandardMaterial3D.new()
		material.resource_name = name
		material.albedo_color = Color(color)
		material.roughness = rough
		if glow > 0.0:
			material.emission_enabled = true
			material.emission = Color(color)
			material.emission_energy_multiplier = glow
		materials[name] = material
	return materials[name]


func _shape(parent: Node, name: String, mesh: Mesh, at: Vector3, paint: Material, turn := Vector3.ZERO) -> MeshInstance3D:
	# Equal meshes are shared, which keeps the scene file small.
	var key := "%s %s" % [mesh.get_class(), var_to_str(_facts(mesh))]
	if key not in meshes:
		meshes[key] = mesh
	var node := MeshInstance3D.new()
	node.mesh = meshes[key]
	node.material_override = paint
	node.position = at
	node.rotation_degrees = turn
	_add(parent, node, name)
	return node


func _facts(mesh: Mesh) -> Dictionary:
	var facts := {}
	for property in mesh.get_property_list():
		if property.usage & PROPERTY_USAGE_STORAGE and property.name not in ["resource_path", "resource_name", "script", "material"]:
			facts[property.name] = mesh.get(property.name)
	return facts


func _box(parent: Node, name: String, size: Vector3, at: Vector3, paint: Material, turn := Vector3.ZERO) -> MeshInstance3D:
	var mesh := BoxMesh.new()
	mesh.size = size
	return _shape(parent, name, mesh, at, paint, turn)


func _tube(parent: Node, name: String, top: float, bottom: float, height: float, at: Vector3, paint: Material, turn := Vector3.ZERO, sides := 12) -> MeshInstance3D:
	var mesh := CylinderMesh.new()
	mesh.top_radius = top
	mesh.bottom_radius = bottom
	mesh.height = height
	mesh.radial_segments = sides
	mesh.rings = 1
	return _shape(parent, name, mesh, at, paint, turn)


func _ball(parent: Node, name: String, radius: float, at: Vector3, paint: Material, squash := 1.0, detail := 14) -> MeshInstance3D:
	var mesh := SphereMesh.new()
	mesh.radius = radius
	mesh.height = radius * 2.0 * squash
	mesh.radial_segments = detail
	mesh.rings = detail / 2
	return _shape(parent, name, mesh, at, paint)


func _solid(parent: Node, name: String, size: Vector3, at: Vector3) -> void:
	var body := StaticBody3D.new()
	body.position = at
	_add(parent, body, name)
	var shape := CollisionShape3D.new()
	var box := BoxShape3D.new()
	box.size = size
	shape.shape = box
	_add(body, shape, "Shape")


func _post(parent: Node, name: String, radius: float, height: float) -> void:
	var body := StaticBody3D.new()
	body.position.y = height * 0.5
	_add(parent, body, name)
	var shape := CollisionShape3D.new()
	var round := CylinderShape3D.new()
	round.radius = radius
	round.height = height
	shape.shape = round
	_add(body, shape, "Shape")


func _use(parent: Node, id: String, prompt: String, at: Vector3, reach := 2.4) -> void:
	var node := Node3D.new()
	node.set_script(load(SCRIPTS.interactable))
	node.position = at
	node.set("id", StringName(id))
	node.set("prompt", prompt)
	node.set("reach", reach)
	_add(parent, node, "Use")


func _ramp(size: Vector3, at: Vector3, turn: float) -> void:
	_solid(world, "Ramp", size, at)
	(world.get_child(-1) as Node3D).rotation_degrees.x = turn


# ---- the place

func _sky() -> void:
	var sky_material := ProceduralSkyMaterial.new()
	sky_material.sky_top_color = Color("#33407a")
	sky_material.sky_horizon_color = Color("#f0a873")
	sky_material.sky_curve = 0.12
	sky_material.ground_bottom_color = Color("#2c3350")
	sky_material.ground_horizon_color = Color("#e09c78")
	sky_material.sun_angle_max = 18.0
	var sky := Sky.new()
	sky.sky_material = sky_material
	var environment := Environment.new()
	environment.background_mode = Environment.BG_SKY
	environment.sky = sky
	environment.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	environment.ambient_light_color = Color("#8f97cf")
	environment.ambient_light_energy = 0.5
	environment.tonemap_mode = Environment.TONE_MAPPER_FILMIC
	environment.tonemap_exposure = 1.05
	environment.fog_enabled = true
	environment.fog_light_color = Color("#8e7fa6")
	environment.fog_density = 0.0028
	environment.fog_sky_affect = 0.0
	environment.glow_enabled = true
	environment.glow_intensity = 0.5
	environment.glow_hdr_threshold = 1.1
	var node := WorldEnvironment.new()
	node.environment = environment
	_add(world, node, "Environment")
	var sun := DirectionalLight3D.new()
	sun.rotation_degrees = Vector3(-19, -128, 0)
	sun.light_color = Color("#ffb27a")
	sun.light_energy = 0.95
	sun.shadow_enabled = true
	sun.directional_shadow_max_distance = 45.0
	_add(world, sun, "EveningSun")


func _ground() -> void:
	_solid(world, "Floor", Vector3(26, 1, 22), Vector3(0, -0.5, 0))
	_box(world, "Earth", Vector3(26, 0.5, 22), Vector3(0, -0.29, 0), _paint("earth", "#4f3c36"))
	# Brick paving as one MultiMesh, so it is a single draw.
	var tile := BoxMesh.new()
	tile.size = Vector3(0.96, 0.08, 0.46)
	var paint := StandardMaterial3D.new()
	paint.vertex_color_use_as_albedo = true
	paint.vertex_color_is_srgb = true
	paint.roughness = 0.95
	tile.material = paint
	var many := MultiMesh.new()
	many.transform_format = MultiMesh.TRANSFORM_3D
	many.use_colors = true
	many.mesh = tile
	var columns := 24
	var rows := 40
	many.instance_count = columns * rows
	for index in many.instance_count:
		var row := index / columns
		var shift := 0.25 if row % 2 == 0 else -0.25
		var at := Vector3(index % columns - 11.5 + shift, -0.04 + rng.randf_range(-0.008, 0.0), row * 0.5 - 9.75)
		many.set_instance_transform(index, Transform3D(Basis.from_euler(Vector3(0, rng.randf_range(-0.012, 0.012), 0)), at))
		many.set_instance_color(index, Color("#a5634a").lerp(Color("#7f5248"), rng.randf()).lightened(rng.randf_range(0.0, 0.09)))
	var paving := MultiMeshInstance3D.new()
	paving.multimesh = many
	_add(world, paving, "Paving")


func _walls() -> void:
	var stone := _paint("wall stone", "#8c8290")
	var cap := _paint("wall cap", "#b0a3a4")
	var walls := _group("Walls", Vector3.ZERO)
	for side: float in [-1.0, 1.0]:
		_box(walls, "Side", Vector3(0.5, 1.1, 20.5), Vector3(side * 12.25, 0.5, 0), stone)
		_box(walls, "SideCap", Vector3(0.66, 0.12, 20.7), Vector3(side * 12.25, 1.1, 0), cap)
		_solid(walls, "SideEdge", Vector3(0.5, 4, 21), Vector3(side * 12.25, 2, 0))
		_box(walls, "End", Vector3(25, 1.1, 0.5), Vector3(0, 0.5, side * 10.25), stone)
		_box(walls, "EndCap", Vector3(25.2, 0.12, 0.66), Vector3(0, 1.1, side * 10.25), cap)
		_solid(walls, "EndEdge", Vector3(25, 4, 0.5), Vector3(0, 2, side * 10.25))
	# Marigolds in pots along the wall.
	var pot := _paint("clay", "#b5613c")
	var leaf := _paint("leaf", "#4d7a45")
	for at: Vector3 in [Vector3(-11.3, 0, 7.8), Vector3(-11.3, 0, -1.2), Vector3(11.3, 0, 7.6), Vector3(11.3, 0, -1.0), Vector3(-4.4, 0, 9.3), Vector3(4.6, 0, 9.3), Vector3(5.2, 0, -9.3)]:
		var plant := _group("Marigolds", at, walls)
		_tube(plant, "Pot", 0.3, 0.2, 0.42, Vector3(0, 0.21, 0), pot)
		_ball(plant, "Leaves", 0.36, Vector3(0, 0.6, 0), leaf, 0.8, 10)
		for petal in 7:
			var angle := TAU * petal / 7.0 + at.x
			_ball(plant, "Flower", 0.1, Vector3(cos(angle) * 0.27, 0.74 + 0.1 * (petal % 2), sin(angle) * 0.27), _paint("marigold", "#ff9d1e"), 0.8, 8)


func _rest_house() -> void:
	# An open rest house. Everything you can see into, you can walk into.
	var house := _group("RestHouse", Vector3(-6.6, 0, -6.6))
	var stone := _paint("step stone", "#9a8d90")
	var wood := _paint("dark wood", "#5b3526")
	var brick := _paint("brick", "#9c4f3a")
	_box(house, "Base", Vector3(7.0, 0.3, 4.6), Vector3(0, 0.15, 0), stone)
	_solid(house, "BaseSolid", Vector3(7.0, 0.3, 4.6), Vector3(0, 0.15, 0))
	_box(house, "Step", Vector3(7.0, 0.15, 0.6), Vector3(0, 0.075, 2.6), stone)
	_ramp(Vector3(7.0, 0.1, 1.5), Vector3(-6.6, 0.095, -3.68), 11.5)
	_box(house, "Back", Vector3(6.6, 2.4, 0.3), Vector3(0, 1.5, -2.05), brick)
	_solid(house, "BackSolid", Vector3(6.6, 3, 0.3), Vector3(0, 1.8, -2.05))
	for x: float in [-3.0, -1.0, 1.0, 3.0]:
		var post := _group("Post", Vector3(x, 0.3, 1.9), house)
		_box(post, "Foot", Vector3(0.36, 0.2, 0.36), Vector3(0, 0.1, 0), stone)
		_box(post, "Shaft", Vector3(0.2, 2.1, 0.2), Vector3(0, 1.2, 0), wood)
		_box(post, "Head", Vector3(0.9, 0.18, 0.24), Vector3(0, 2.25, 0), wood)
		_post(post, "Solid", 0.17, 2.4)
	_box(house, "Beam", Vector3(7.2, 0.2, 0.3), Vector3(0, 2.75, 1.9), wood)
	_box(house, "BackBeam", Vector3(7.2, 0.2, 0.3), Vector3(0, 2.75, -1.95), wood)
	var tiles := _paint("roof tile", "#a34c34")
	var dark := _paint("roof edge", "#713526")
	for side: float in [-1.0, 1.0]:
		_box(house, "Roof", Vector3(8.2, 0.14, 3.5), Vector3(0, 3.55, side * 1.5), tiles, Vector3(side * 28.0, 0, 0))
		for row in 5:
			var along := -1.35 + row * 0.68
			var tilt := deg_to_rad(28.0)
			_box(house, "TileRow", Vector3(8.24, 0.07, 0.09), Vector3(0, 3.55 - along * sin(tilt) + 0.1, side * (1.5 + along * cos(tilt))), dark, Vector3(side * 28.0, 0, 0))
		var gable := PrismMesh.new()
		gable.size = Vector3(4.6, 1.3, 0.16)
		_shape(house, "Gable", gable, Vector3(side * 3.5, 3.42, 0), brick, Vector3(0, 90, 0))
	_box(house, "Ridge", Vector3(8.4, 0.2, 0.3), Vector3(0, 4.38, 0), dark)
	# A flower garland between the posts.
	for span in 3:
		for bead in 13:
			var t := bead / 12.0
			_ball(house, "Garland", 0.065, Vector3(-3.0 + span * 2.0 + t * 2.0, 2.58 - 0.3 * 4.0 * t * (1.0 - t), 2.08), _paint("marigold", "#ff9d1e"), 0.8, 8)
	var glow := OmniLight3D.new()
	glow.position = Vector3(0, 2.3, 0.2)
	glow.light_color = Color("#ffb066")
	glow.light_energy = 1.3
	glow.omni_range = 5.5
	_add(house, glow, "InsideLight")
	_tube(house, "HangingLamp", 0.13, 0.17, 0.26, Vector3(0, 2.35, 0.2), _paint("lamp glow", "#ffc56b", 2.2), Vector3.ZERO, 8)
	_tube(house, "HangingCord", 0.012, 0.012, 1.1, Vector3(0, 3.0, 0.2), wood, Vector3.ZERO, 6)


func _tree_seat() -> void:
	var seat := _group("TreeSeat", Vector3(6.2, 0, -3.6))
	_tube(seat, "Platform", 2.3, 2.4, 0.46, Vector3(0, 0.23, 0), _paint("step stone", "#9a8d90"), Vector3.ZERO, 20)
	_tube(seat, "Rim", 2.42, 2.42, 0.09, Vector3(0, 0.45, 0), _paint("wall cap", "#b0a3a4"), Vector3.ZERO, 20)
	_tube(seat, "Soil", 1.3, 1.3, 0.05, Vector3(0, 0.49, 0), _paint("earth", "#6b5345"), Vector3.ZERO, 20)
	_post(seat, "Solid", 2.4, 0.5)
	var trunk := _group("Trunk", Vector3.ZERO, seat)
	var bark := _paint("bark", "#66483a")
	_tube(trunk, "Base", 0.36, 0.62, 2.0, Vector3(0, 1.45, 0), bark, Vector3.ZERO, 9)
	_tube(trunk, "Upper", 0.24, 0.37, 1.7, Vector3(0.12, 3.2, 0), bark, Vector3(0, 0, -8), 9)
	_post(trunk, "Solid", 0.5, 4.0)
	for branch: Array in [[Vector3(0.9, 3.6, 0.3), Vector3(0, 0, -48)], [Vector3(-0.7, 3.5, -0.2), Vector3(0, 0, 46)], [Vector3(0.1, 3.6, -0.8), Vector3(-46, 0, 0)], [Vector3(0.0, 3.5, 0.8), Vector3(46, 0, 0)]]:
		_tube(trunk, "Branch", 0.09, 0.2, 1.9, branch[0], bark, branch[1], 7)
	var greens := [_paint("leaf deep", "#3f6a42"), _paint("leaf", "#4d7a45"), _paint("leaf light", "#6d9148")]
	for index in 26:
		var angle := index * 2.4
		var spread := 2.5 * sqrt(index / 26.0)
		var radius := rng.randf_range(0.75, 1.1)
		_ball(trunk, "Leaves", snappedf(radius, 0.12), Vector3(cos(angle) * spread, 5.9 - spread * 0.55 + rng.randf_range(-0.35, 0.35), sin(angle) * spread), greens[index % 3], 0.78, 10)
	_use(seat, "seat", "Sit and rest", Vector3(-1.3, 0.75, 1.7), 2.2)


func _lamp(number: int, at: Vector3) -> void:
	var lamp := _group("Lamp%d" % number, at)
	var stone := _paint("lamp stone", "#a79aa0")
	_tube(lamp, "Foot", 0.38, 0.48, 0.3, Vector3(0, 0.15, 0), stone, Vector3.ZERO, 8)
	_tube(lamp, "Shaft", 0.15, 0.22, 0.8, Vector3(0, 0.68, 0), stone, Vector3.ZERO, 8)
	_tube(lamp, "Dish", 0.42, 0.2, 0.2, Vector3(0, 1.15, 0), stone, Vector3.ZERO, 12)
	_tube(lamp, "Oil", 0.33, 0.33, 0.02, Vector3(0, 1.255, 0), _paint("old oil", "#3a2b26", 0.0, 0.25))
	_post(lamp, "Solid", 0.42, 1.25)
	var flame := _group("Flame", Vector3(0, 1.3, 0), lamp)
	_ball(flame, "Core", 0.085, Vector3(0, 0.1, 0), _paint("flame", "#ffd27a", 4.0), 2.2, 10)
	_ball(flame, "Halo", 0.13, Vector3(0, 0.08, 0), _flame_halo(), 1.9, 10)
	var light := OmniLight3D.new()
	light.position.y = 0.5
	light.light_color = Color("#ffab57")
	light.light_energy = 2.6
	light.omni_range = 7.5
	_add(flame, light, "Light")
	_use(lamp, "lamp_%d" % number, "Light the lamp", Vector3(0, 1.3, 0))
	lamp.set_script(load(SCRIPTS.lamp))


func _flame_halo() -> StandardMaterial3D:
	var paint := _paint("flame edge", "#ff8a2a", 1.6)
	paint.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	paint.albedo_color.a = 0.38
	return paint


func _spout() -> void:
	var spout := _group("WaterSpout", Vector3(9.4, 0, -9.2))
	var stone := _paint("step stone", "#9a8d90")
	_box(spout, "Wall", Vector3(3.0, 1.9, 0.5), Vector3(0, 0.95, -0.5), stone)
	_box(spout, "Top", Vector3(3.3, 0.18, 0.75), Vector3(0, 1.96, -0.45), _paint("wall cap", "#b0a3a4"))
	_box(spout, "Carving", Vector3(0.7, 0.8, 0.12), Vector3(0, 1.3, -0.2), _paint("lamp stone", "#a79aa0"))
	_box(spout, "Spout", Vector3(0.18, 0.16, 0.55), Vector3(0, 1.2, 0.05), _paint("brass", "#c79a45", 0.0, 0.4))
	for side: Array in [[Vector3(2.4, 0.3, 0.2), Vector3(0, 0.15, 1.1)], [Vector3(0.2, 0.3, 1.5), Vector3(-1.1, 0.15, 0.45)], [Vector3(0.2, 0.3, 1.5), Vector3(1.1, 0.15, 0.45)]]:
		_box(spout, "Basin", side[0], side[1], stone)
	var water := _paint("water", "#8fc7d6", 0.18, 0.12)
	_box(spout, "Pool", Vector3(2.0, 0.05, 1.3), Vector3(0, 0.18, 0.4), water)
	_tube(spout, "Stream", 0.045, 0.06, 0.95, Vector3(0, 0.68, 0.3), water, Vector3.ZERO, 8)
	_solid(spout, "WallSolid", Vector3(3.0, 2, 0.5), Vector3(0, 1, -0.5))
	_solid(spout, "BasinSolid", Vector3(2.4, 0.3, 1.5), Vector3(0, 0.15, 0.45))
	_use(spout, "water", "Drink", Vector3(0, 0.95, 0.35), 2.6)


func _bell() -> void:
	var bell := _group("Bell", Vector3(-10.4, 0, 6.2))
	bell.rotation_degrees.y = 90.0
	var wood := _paint("dark wood", "#5b3526")
	for side: float in [-0.7, 0.7]:
		_box(bell, "Post", Vector3(0.18, 2.3, 0.18), Vector3(side, 1.15, 0), wood)
		_box(bell, "Foot", Vector3(0.4, 0.2, 0.4), Vector3(side, 0.1, 0), _paint("step stone", "#9a8d90"))
	_box(bell, "Beam", Vector3(1.9, 0.2, 0.22), Vector3(0, 2.35, 0), wood)
	_solid(bell, "Solid", Vector3(1.7, 2.3, 0.3), Vector3(0, 1.15, 0))
	var swing := _group("Swing", Vector3(0, 2.25, 0), bell)
	var brass := _paint("brass", "#c79a45", 0.0, 0.4)
	_tube(swing, "Loop", 0.03, 0.03, 0.3, Vector3(0, -0.15, 0), brass, Vector3.ZERO, 8)
	_ball(swing, "Crown", 0.24, Vector3(0, -0.45, 0), brass, 1.0, 16)
	_tube(swing, "Body", 0.24, 0.36, 0.5, Vector3(0, -0.68, 0), brass, Vector3.ZERO, 18)
	_tube(swing, "Lip", 0.4, 0.4, 0.06, Vector3(0, -0.94, 0), brass, Vector3.ZERO, 18)
	_use(bell, "bell", "Ring the bell", Vector3(0, 1.5, 0.3), 2.4)
	bell.set_script(load(SCRIPTS.bell))


func _caretaker() -> void:
	var person := _group("Caretaker", Vector3(-2.3, 0, -2.6))
	person.rotation_degrees.y = 12.0
	var skin := _paint("skin", "#a96f4c")
	var cloth := _paint("red cloth", "#a32c38")
	_tube(person, "Skirt", 0.24, 0.4, 0.92, Vector3(0, 0.5, 0), cloth, Vector3.ZERO, 14)
	_tube(person, "Hem", 0.405, 0.415, 0.07, Vector3(0, 0.08, 0), _paint("gold thread", "#e0b04f"), Vector3.ZERO, 14)
	_tube(person, "Blouse", 0.19, 0.25, 0.5, Vector3(0, 1.12, 0), _paint("green cloth", "#2f6b5c"), Vector3.ZERO, 12)
	_tube(person, "Sash", 0.265, 0.27, 0.16, Vector3(0, 0.93, 0), _paint("gold thread", "#e0b04f"), Vector3.ZERO, 12)
	_box(person, "Shawl", Vector3(0.2, 0.72, 0.06), Vector3(0.02, 1.1, 0.235), _paint("shawl", "#e9dcc8"), Vector3(-5, 0, 28))
	_ball(person, "Head", 0.17, Vector3(0, 1.53, 0), skin, 1.12, 16)
	_ball(person, "Hair", 0.185, Vector3(0, 1.575, -0.045), _paint("hair", "#2b2428"), 1.0, 16)
	_ball(person, "Bun", 0.085, Vector3(0, 1.57, -0.23), _paint("hair", "#2b2428"), 1.0, 10)
	for side: float in [-1.0, 1.0]:
		_ball(person, "Eye", 0.02, Vector3(side * 0.06, 1.545, 0.158), _paint("hair", "#2b2428"), 1.0, 6)
		_tube(person, "Arm", 0.055, 0.065, 0.48, Vector3(side * 0.235, 1.08, 0.07), _paint("green cloth", "#2f6b5c"), Vector3(-22, 0, side * 10), 8)
		_ball(person, "Hand", 0.06, Vector3(side * 0.2, 0.86, 0.17), skin, 1.0, 8)
	_ball(person, "Tika", 0.016, Vector3(0, 1.6, 0.16), _paint("red cloth", "#a32c38"), 1.0, 6)
	_post(person, "Solid", 0.38, 1.7)
	_use(person, "caretaker", "Talk", Vector3(0, 1.45, 0), 2.8)


func _oil_jar() -> void:
	var jar := _group("OilJar", Vector3(-4.6, 0.3, -4.75))
	var clay := _paint("brass", "#c79a45", 0.0, 0.4)
	_ball(jar, "Belly", 0.21, Vector3(0, 0.2, 0), clay, 0.95, 16)
	_tube(jar, "Neck", 0.09, 0.11, 0.14, Vector3(0, 0.43, 0), clay)
	_tube(jar, "Lip", 0.14, 0.1, 0.05, Vector3(0, 0.51, 0), clay)
	_use(jar, "oil_jar", "Take the oil", Vector3(0, 0.35, 0), 2.4)


func _hills() -> void:
	# Backdrop only. It starts well below and beyond the walls.
	var hills := _group("Backdrop", Vector3.ZERO)
	_tube(hills, "Valley", 260, 260, 1.0, Vector3(0, -9, 0), _paint("valley", "#3d5540"), Vector3.ZERO, 32)
	_tube(hills, "Terrace", 17.5, 24, 9.0, Vector3(0, -5.1, 0), _paint("hill near", "#3c5a38"), Vector3.ZERO, 24)
	for ring: Array in [[70.0, 11, 17.0, "hill far 1", "#3f5f45"], [120.0, 12, 36.0, "hill far 2", "#4a5a72"], [185.0, 13, 66.0, "hill far 3", "#5c5f8c"]]:
		for index in int(ring[1]):
			var angle: float = TAU * (index + rng.randf_range(-0.25, 0.25)) / ring[1]
			var height: float = ring[2] * rng.randf_range(0.7, 1.15)
			var wide: float = ring[0] * rng.randf_range(0.38, 0.5)
			_tube(hills, "Hill", wide * 0.06, wide, height, Vector3(cos(angle) * ring[0], height * 0.5 - 9.0, sin(angle) * ring[0]), _paint(ring[3], ring[4]), Vector3(0, rng.randf_range(0, 90), 0), 7)
	for index in 9:
		var angle := -PI * 0.5 + (index - 4) * 0.3
		var height := rng.randf_range(62.0, 92.0)
		var at := Vector3(cos(angle) * 240.0, height * 0.5 - 9.0, sin(angle) * 240.0)
		_tube(hills, "SnowPeak", 0.5, 62, height, at, _paint("snow", "#e7c9c8", 0.25), Vector3(0, index * 23.0, 0), 6)
