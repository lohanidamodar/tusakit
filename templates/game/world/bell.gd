extends Node3D
## Swings when rung, then settles.

@onready var _swing: Node3D = $Swing
var _time := 10.0


func ring() -> void:
	_time = 0.0


func _process(delta: float) -> void:
	_time += delta
	_swing.rotation.x = sin(_time * 8.0) * 0.45 * exp(-_time * 1.4)
