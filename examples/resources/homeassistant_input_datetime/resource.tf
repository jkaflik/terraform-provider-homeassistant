resource "homeassistant_input_datetime" "quiet_hours_start" {
  name     = "Quiet hours start"
  has_date = false
  has_time = true
  initial  = "22:00"
}
