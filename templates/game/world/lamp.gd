extends Node3D
## A stone lamp. Set `lit` to light it.

@onready var _flame: Node3D = $Flame
@onready var _light: OmniLight3D = $Flame/Light

var lit := false:
	set(value):
		lit = value
		_flame.visible = lit
		$Use.enabled = not lit


func _ready() -> void:
	lit = false


func _process(_delta: float) -> void:
	if lit:
		var time := Time.get_ticks_msec() * 0.001 + position.x
		_light.light_energy = 2.6 + 0.25 * sin(time * 7.0) + 0.15 * sin(time * 17.0)
