resource "homeassistant_input_number" "target_temperature" {
  name                = "Target temperature"
  icon                = "mdi:thermometer"
  min                 = 16
  max                 = 24
  step                = 0.5
  mode                = "slider"
  unit_of_measurement = "°C"
}
