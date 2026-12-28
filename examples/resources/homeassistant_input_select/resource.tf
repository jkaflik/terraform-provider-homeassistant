resource "homeassistant_input_select" "house_mode" {
  name    = "House mode"
  options = ["home", "away", "night"]
  initial = "home"
}
