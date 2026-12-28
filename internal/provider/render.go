package provider

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func renderLovelaceConfig(model lovelaceDashboardModel) (map[string]any, error) {
	if !model.ConfigYAML.IsNull() && !model.ConfigYAML.IsUnknown() && model.ConfigYAML.ValueString() != "" {
		return parseYAMLObject(model.ConfigYAML.ValueString())
	}

	views := make([]any, 0, len(model.Views))
	for i, view := range model.Views {
		rendered, err := renderView(view)
		if err != nil {
			return nil, fmt.Errorf("view[%d]: %w", i, err)
		}
		views = append(views, rendered)
	}

	return map[string]any{"views": views}, nil
}

func renderView(view lovelaceViewModel) (map[string]any, error) {
	rendered := map[string]any{}

	if !view.RawYAML.IsNull() && !view.RawYAML.IsUnknown() && view.RawYAML.ValueString() != "" {
		raw, err := parseYAMLObject(view.RawYAML.ValueString())
		if err != nil {
			return nil, fmt.Errorf("raw_yaml: %w", err)
		}
		mergeMap(rendered, raw)
	}

	mergeTypedViewFields(rendered, view)

	if !view.SectionsYAML.IsNull() && !view.SectionsYAML.IsUnknown() && view.SectionsYAML.ValueString() != "" {
		sections, err := parseYAMLListOrObjectKey(view.SectionsYAML.ValueString(), "sections")
		if err != nil {
			return nil, fmt.Errorf("sections_yaml: %w", err)
		}
		rendered["sections"] = sections
	}

	if !view.CardsYAML.IsNull() && !view.CardsYAML.IsUnknown() && view.CardsYAML.ValueString() != "" {
		cards, err := parseYAMLListOrObjectKey(view.CardsYAML.ValueString(), "cards")
		if err != nil {
			return nil, fmt.Errorf("cards_yaml: %w", err)
		}
		rendered["cards"] = cards
	}

	if !view.BadgesYAML.IsNull() && !view.BadgesYAML.IsUnknown() && view.BadgesYAML.ValueString() != "" {
		badges, err := parseYAMLListOrObjectKey(view.BadgesYAML.ValueString(), "badges")
		if err != nil {
			return nil, fmt.Errorf("badges_yaml: %w", err)
		}
		rendered["badges"] = badges
	}

	return rendered, nil
}

func mergeTypedViewFields(target map[string]any, view lovelaceViewModel) {
	if !view.Title.IsNull() && !view.Title.IsUnknown() {
		target["title"] = view.Title.ValueString()
	}
	if !view.Path.IsNull() && !view.Path.IsUnknown() {
		target["path"] = view.Path.ValueString()
	}
	if !view.Icon.IsNull() && !view.Icon.IsUnknown() {
		target["icon"] = view.Icon.ValueString()
	}
	if !view.Type.IsNull() && !view.Type.IsUnknown() {
		target["type"] = view.Type.ValueString()
	}
	if !view.Theme.IsNull() && !view.Theme.IsUnknown() {
		target["theme"] = view.Theme.ValueString()
	}
	if !view.Visible.IsNull() && !view.Visible.IsUnknown() {
		target["visible"] = view.Visible.ValueBool()
	}
	if !view.Subview.IsNull() && !view.Subview.IsUnknown() {
		target["subview"] = view.Subview.ValueBool()
	}
	if !view.BackPath.IsNull() && !view.BackPath.IsUnknown() {
		target["back_path"] = view.BackPath.ValueString()
	}
	if !view.MaxColumns.IsNull() && !view.MaxColumns.IsUnknown() {
		target["max_columns"] = view.MaxColumns.ValueInt64()
	}
	if !view.DenseSectionPlacement.IsNull() && !view.DenseSectionPlacement.IsUnknown() {
		target["dense_section_placement"] = view.DenseSectionPlacement.ValueBool()
	}
	if !view.TopMargin.IsNull() && !view.TopMargin.IsUnknown() {
		target["top_margin"] = view.TopMargin.ValueBool()
	}
}

func parseYAMLObject(input string) (map[string]any, error) {
	value, err := parseYAML(input)
	if err != nil {
		return nil, err
	}

	object, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected YAML object, got %T", value)
	}

	return object, nil
}

func parseYAMLListOrObjectKey(input, key string) (any, error) {
	value, err := parseYAML(input)
	if err != nil {
		return nil, err
	}

	if object, ok := value.(map[string]any); ok {
		selected, ok := object[key]
		if !ok {
			return nil, fmt.Errorf("expected YAML list or object with %q key", key)
		}
		return selected, nil
	}

	if _, ok := value.([]any); ok {
		return value, nil
	}

	return nil, fmt.Errorf("expected YAML list or object with %q key, got %T", key, value)
}

func parseYAML(input string) (any, error) {
	var value any
	if err := yaml.Unmarshal([]byte(input), &value); err != nil {
		return nil, err
	}
	return normalizeYAML(value), nil
}

func normalizeYAML(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(typed))
		for key, value := range typed {
			result[key] = normalizeYAML(value)
		}
		return result
	case []any:
		result := make([]any, len(typed))
		for i, value := range typed {
			result[i] = normalizeYAML(value)
		}
		return result
	default:
		return typed
	}
}

func mergeMap(target, source map[string]any) {
	for key, value := range source {
		target[key] = value
	}
}
