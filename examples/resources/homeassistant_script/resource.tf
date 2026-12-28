resource "homeassistant_script" "kitchen_bright" {
  script_id   = "kitchen_bright"
  alias       = "Kitchen bright"
  description = "Turn the kitchen light on brightly"
  icon        = "mdi:script-text-play"
  mode        = "restart"

  fields_yaml = <<YAML
brightness:
  name: Brightness
  selector:
    number:
      min: 1
      max: 100
YAML

  sequence {
    type   = "call_service"
    action = "light.turn_on"

    target {
      entity_ids = ["light.kitchen"]
    }

    data_yaml = <<YAML
brightness_pct: "{{ brightness | default(90) }}"
YAML
  }
}
