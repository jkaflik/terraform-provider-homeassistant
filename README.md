# Terraform Provider for Home Assistant

Manage Home Assistant automations, scripts, dashboards and helpers with Terraform.

## Usage

Requires Terraform 1.11 or later and a long-lived access token of a Home Assistant administrator.

```hcl
terraform {
  required_providers {
    homeassistant = {
      source  = "jkaflik/homeassistant"
      version = "~> 0.1"
    }
  }
}

provider "homeassistant" {
  endpoint = "https://hass.example.com"
}

resource "homeassistant_input_boolean" "guest_mode" {
  name = "Guest mode"
}

resource "homeassistant_automation" "hallway_light" {
  automation_id = "hallway_light"
  alias         = "Hallway light"

  trigger {
    type       = "state"
    entity_ids = ["binary_sensor.hallway_motion"]
    to         = "on"
  }

  condition {
    type      = "state"
    entity_id = homeassistant_input_boolean.guest_mode.entity_id
    state     = "off"
  }

  action {
    type   = "call_service"
    action = "light.turn_on"

    target {
      entity_ids = ["light.hallway"]
    }
  }
}
```

Set the token in `HOMEASSISTANT_TOKEN`. `HOMEASSISTANT_ENDPOINT` can replace `endpoint`.

## Resources

| Resource | Import ID |
| --- | --- |
| `homeassistant_automation` | `automation_id` |
| `homeassistant_script` | `script_id` |
| `homeassistant_lovelace_dashboard` | `url_path` |
| `homeassistant_template_entity`, `homeassistant_history_stats` | Config entry ID |
| `homeassistant_counter`, `homeassistant_input_*`, `homeassistant_schedule`, `homeassistant_timer` | Helper ID |

See the [documentation](https://registry.terraform.io/providers/jkaflik/homeassistant/latest/docs) for all arguments.

## Limitations

- YAML packages, `template:` blocks and YAML-mode dashboards are not supported.
- Helpers are managed by definition. Their current values stay in Home Assistant.
- A helper's `initial` value is used only on creation and is not stored in state.

## Development

```sh
go test ./...
go generate ./...
go build -o bin/terraform-provider-homeassistant
```

`go generate` updates `docs/`. To use a local build, set [`dev_overrides`](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers) to the `bin` directory.

## License

[MIT](LICENSE)
