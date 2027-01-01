extends SceneTree
## Helpers for the scripts that write the template scenes. They need a window:
## headless Godot does not keep MultiMesh data.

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
	_build()
	quit()


func _build() -> void:
	pass


func _save(root_name: String, path: String) -> void:
	world.name = root_name
	var scene := PackedScene.new()
	scene.pack(world)
	print("Saved %s: %s" % [path, error_string(ResourceSaver.save(scene, path))])
	world.free()
	world = Node3D.new()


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
