resource "homeassistant_input_text" "announcement" {
  name       = "Announcement"
  min_length = 0
  max_length = 255
  mode       = "text"
}
