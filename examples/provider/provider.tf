terraform {
  required_providers {
    homeassistant = {
      source  = "jkaflik/homeassistant"
      version = "~> 0.1"
    }
  }
}

# The token is read from HOMEASSISTANT_TOKEN.
provider "homeassistant" {
  endpoint = "https://hass.example.com"
}
