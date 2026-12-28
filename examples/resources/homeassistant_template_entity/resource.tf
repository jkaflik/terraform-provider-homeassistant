resource "homeassistant_template_entity" "average_temperature" {
  template_type       = "sensor"
  name                = "Average temperature"
  device_class        = "temperature"
  state_class         = "measurement"
  unit_of_measurement = "°C"

  state = <<JINJA
{{ ((states('sensor.bedroom_temperature') | float(0) + states('sensor.kitchen_temperature') | float(0)) / 2) | round(1) }}
JINJA

  availability = <<JINJA
{{ has_value('sensor.bedroom_temperature') and has_value('sensor.kitchen_temperature') }}
JINJA
}

resource "homeassistant_template_entity" "virtual_switch" {
  template_type = "switch"
  name          = "Virtual switch"

  state = "{{ is_state('input_boolean.virtual_switch', 'on') }}"

  turn_on_yaml = <<YAML
action: input_boolean.turn_on
target:
  entity_id: input_boolean.virtual_switch
YAML

  turn_off_yaml = <<YAML
action: input_boolean.turn_off
target:
  entity_id: input_boolean.virtual_switch
YAML
}
