resource "homeassistant_schedule" "work_hours" {
  name = "Work hours"
  icon = "mdi:calendar-clock"

  monday {
    from = "08:00"
    to   = "16:00"
  }

  friday {
    from = "08:00"
    to   = "14:00"

    data_yaml = <<YAML
mode: short_day
YAML
  }
}
