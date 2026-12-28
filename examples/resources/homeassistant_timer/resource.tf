resource "homeassistant_timer" "porch_light" {
  name     = "Porch light timer"
  duration = "00:10:00"
  restore  = true
}
