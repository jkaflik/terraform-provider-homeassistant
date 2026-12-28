package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRenderLovelaceConfig(t *testing.T) {
	t.Parallel()

	model := lovelaceDashboardModel{
		Views: []lovelaceViewModel{
			{
				Title:      types.StringValue("Covers"),
				Path:       types.StringValue("covers"),
				Icon:       types.StringValue("mdi:window-shutter"),
				Type:       types.StringValue("sections"),
				MaxColumns: types.Int64Value(3),
				RawYAML: types.StringValue(`
title: Wrong
path: wrong
background: center / cover no-repeat url('/local/bg.jpg')
`),
				SectionsYAML: types.StringValue(`
- type: grid
  cards:
    - type: heading
      heading: Living room
    - type: tile
      entity: cover.living_room
      features:
        - type: cover-open-close
        - type: cover-position
`),
			},
		},
	}

	config, err := renderLovelaceConfig(model)
	if err != nil {
		t.Fatalf("renderLovelaceConfig() error = %v", err)
	}

	views, ok := config["views"].([]any)
	if !ok || len(views) != 1 {
		t.Fatalf("views = %#v, want one view", config["views"])
	}

	view, ok := views[0].(map[string]any)
	if !ok {
		t.Fatalf("view = %#v, want object", views[0])
	}

	if view["title"] != "Covers" {
		t.Fatalf("typed title did not override raw title: %#v", view["title"])
	}
	if view["path"] != "covers" {
		t.Fatalf("typed path did not override raw path: %#v", view["path"])
	}
	if view["background"] == nil {
		t.Fatalf("raw_yaml background was not merged")
	}
	if view["max_columns"] != int64(3) {
		t.Fatalf("max_columns = %#v, want int64(3)", view["max_columns"])
	}

	sections, ok := view["sections"].([]any)
	if !ok || len(sections) != 1 {
		t.Fatalf("sections = %#v, want one section", view["sections"])
	}
}

func TestParseYAMLListOrObjectKey(t *testing.T) {
	t.Parallel()

	fromList, err := parseYAMLListOrObjectKey("- type: grid\n", "sections")
	if err != nil {
		t.Fatalf("parse list error = %v", err)
	}
	if _, ok := fromList.([]any); !ok {
		t.Fatalf("parse list = %#v, want list", fromList)
	}

	fromObject, err := parseYAMLListOrObjectKey("sections:\n  - type: grid\n", "sections")
	if err != nil {
		t.Fatalf("parse object error = %v", err)
	}
	if _, ok := fromObject.([]any); !ok {
		t.Fatalf("parse object = %#v, want list", fromObject)
	}
}
