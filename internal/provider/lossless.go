package provider

import (
	"encoding/json"
	"reflect"
	"strconv"
)

// blockKeyAliases maps the legacy key names Home Assistant still accepts to
// the names this provider renders.
var blockKeyAliases = map[string]string{
	"platform": "trigger",
	"service":  "action",
}

// blockListKeys are the keys where Home Assistant treats a single value and a
// one-element list the same way.
var blockListKeys = map[string]bool{
	"allowed_methods": true, "choose": true, "command": true, "conditions": true,
	"default": true, "else": true, "entity_id": true, "if": true, "parallel": true,
	"sequence": true, "then": true, "update_type": true, "wait_for_trigger": true,
	"weekday": true,
}

// typedOrRaw returns the typed model of a trigger, condition or action if it
// renders back to config. Otherwise it returns the raw model, so that no part
// of the config is lost.
func typedOrRaw[T any](config map[string]any, typed, raw T, render func(T) (map[string]any, error)) T {
	rendered, err := render(typed)
	if err != nil || !sameBlock(rendered, config) {
		return raw
	}
	return typed
}

// sameRendered reports whether two models describe the same trigger, condition
// or action, regardless of which attributes they use to do it.
func sameRendered[T any](a, b T, render func(T) (map[string]any, error)) bool {
	left, err := render(a)
	if err != nil {
		return false
	}
	right, err := render(b)
	if err != nil {
		return false
	}
	return sameBlock(left, right)
}

func sameBlock(a, b map[string]any) bool {
	left, ok := canonicalBlock(a)
	if !ok {
		return false
	}
	right, ok := canonicalBlock(b)
	if !ok {
		return false
	}
	return reflect.DeepEqual(left, right)
}

func canonicalBlock(config map[string]any) (map[string]any, bool) {
	data, err := json.Marshal(config)
	if err != nil {
		return nil, false
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, false
	}

	block := make(map[string]any, len(decoded))
	for key, value := range decoded {
		if name, ok := blockKeyAliases[key]; ok {
			if _, exists := decoded[name]; !exists {
				key = name
			}
		}
		if key == "alias" && value == "" {
			continue
		}
		if target, ok := value.(map[string]any); ok && key == "target" {
			for name, ids := range target {
				target[name] = listFromAny(ids)
			}
		}
		if blockListKeys[key] {
			value = listFromAny(value)
		}
		block[key] = canonicalScalars(value)
	}
	return block, true
}

// canonicalScalars turns a number, or numbers in a list, into strings. Typed
// attributes are strings, so `minutes: 5` is rendered as `minutes: "5"`.
func canonicalScalars(value any) any {
	switch typed := value.(type) {
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case []any:
		items := make([]any, len(typed))
		for i, item := range typed {
			if number, ok := item.(float64); ok {
				items[i] = strconv.FormatFloat(number, 'f', -1, 64)
			} else {
				items[i] = item
			}
		}
		return items
	default:
		return value
	}
}
