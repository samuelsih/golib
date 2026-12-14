package oaspec

import (
	"strings"
)

type SpecExtensions struct {
	Extensions map[string]any `json:",embed"`
}

func (v *SpecExtensions) AddExtension(key string, value any) {
	if value == nil || !isExtension(key) {
		return
	}
	if v.Extensions == nil {
		v.Extensions = make(map[string]any)
	}
	v.Extensions[key] = value
}

func isExtension(key string) bool {
	return strings.HasPrefix(strings.ToLower(key), "x-")
}

func filterExtensions(values map[string]any) map[string]any {
	if len(values) == 0 {
		return nil
	}
	extensions := make(map[string]any, len(values))
	for key, value := range values {
		if isExtension(key) {
			extensions[key] = value
		}
	}
	if len(extensions) == 0 {
		return nil
	}
	return extensions
}
