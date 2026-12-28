resource "homeassistant_input_boolean" "guest_mode" {
  name    = "Guest mode"
  icon    = "mdi:account-group"
  initial = false
}
