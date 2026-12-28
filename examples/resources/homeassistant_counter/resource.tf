resource "homeassistant_counter" "washer_runs" {
  name    = "Washer runs"
  icon    = "mdi:washing-machine"
  initial = 0
  step    = 1
}
