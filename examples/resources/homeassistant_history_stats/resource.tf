resource "homeassistant_history_stats" "tv_today" {
  name             = "TV time today"
  source_entity_id = "media_player.living_room_tv"
  states           = ["on", "playing"]
  type             = "time"
  start            = "{{ today_at() }}"
  end              = "{{ now() }}"
}
