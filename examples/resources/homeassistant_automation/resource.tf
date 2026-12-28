resource "homeassistant_automation" "kitchen_motion" {
  automation_id = "kitchen_motion"
  alias         = "Kitchen motion light"
  description   = "Turn the kitchen light on when motion is detected"
  mode          = "restart"

  trigger {
    type       = "state"
    id         = "motion"
    entity_ids = ["binary_sensor.kitchen_motion"]
    to         = "on"

    for_duration {
      minutes = 1
    }
  }

  condition {
    type   = "sun"
    after  = "sunset"
    before = "sunrise"
  }

  action {
    type   = "call_service"
    action = "light.turn_on"

    target {
      entity_ids = ["light.kitchen"]
    }

    data_yaml = <<YAML
brightness_pct: 80
YAML
  }
}
