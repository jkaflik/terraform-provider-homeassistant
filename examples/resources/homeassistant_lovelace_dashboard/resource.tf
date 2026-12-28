resource "homeassistant_lovelace_dashboard" "covers" {
  url_path = "home-covers"
  title    = "Covers"
  icon     = "mdi:window-shutter"

  view {
    title       = "Covers"
    path        = "covers"
    type        = "sections"
    max_columns = 3

    sections_yaml = <<YAML
- type: grid
  cards:
    - type: heading
      heading: Living room
    - type: tile
      entity: cover.living_room
      features:
        - type: cover-open-close
        - type: cover-position
YAML
  }
}
