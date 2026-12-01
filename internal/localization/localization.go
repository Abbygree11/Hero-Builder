// Package localization contains presentation text, never game mechanics.
package localization

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const Version = 1

type Locale string

const (
	English Locale = "en"
	Russian Locale = "ru"
)

func (l Locale) Valid() bool { return l == English || l == Russian }

//go:embed resources/*.json client.mjs
var assets embed.FS

type resourceFile struct {
	Version int               `json:"version"`
	Locale  Locale            `json:"locale"`
	Entries map[string]string `json:"entries"`
}

// Bundle is detached from embedded data. It is safe to modify a returned
// copy without changing any future request or another locale.
type Bundle struct {
	Version int               `json:"version"`
	Locale  Locale            `json:"locale"`
	UI      map[string]string `json:"ui"`
	Content map[string]string `json:"content"`
}

var segment = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func readResource(kind string, locale Locale) (map[string]string, error) {
	b, err := assets.ReadFile("resources/" + kind + "." + string(locale) + ".json")
	if err != nil {
		return nil, err
	}
	var f resourceFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	if f.Version != Version || f.Locale != locale || len(f.Entries) == 0 {
		return nil, fmt.Errorf("invalid localization resource metadata")
	}
	for key, value := range f.Entries {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("empty localization entry")
		}
	}
	return f.Entries, nil
}

func Load(locale Locale) (Bundle, error) {
	if !locale.Valid() {
		return Bundle{}, fmt.Errorf("unsupported locale")
	}
	ui, err := readResource("ui", locale)
	if err != nil {
		return Bundle{}, err
	}
	content, err := readResource("content", locale)
	if err != nil {
		return Bundle{}, err
	}
	return Bundle{Version: Version, Locale: locale, UI: ui, Content: content}, nil
}

// ContentKey never falls back to another ruleset or catalog version.
func ContentKey(profile ruleset.Ref, catalog, version, kind, id, field string) (string, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return "", err
	}
	parts := []string{string(profile.System), string(profile.Edition), string(profile.Version), catalog, version, kind, id, field}
	for _, part := range parts {
		if !segment.MatchString(part) {
			return "", fmt.Errorf("invalid content key segment")
		}
	}
	return strings.Join(parts, "/"), nil
}

// Lookup reports the actual language; false means neither exact key exists.
// The caller may show a diagnostic or an unchanged original source name.
func Lookup(preferred, fallback Bundle, content bool, key string) (string, Locale, bool) {
	if !preferred.Locale.Valid() || fallback.Locale != English || preferred.Version != Version || fallback.Version != Version {
		return "", "", false
	}
	first, second := preferred.UI, fallback.UI
	if content {
		first, second = preferred.Content, fallback.Content
	}
	if value, ok := first[key]; ok {
		return value, preferred.Locale, true
	}
	if value, ok := second[key]; ok {
		return value, English, true
	}
	return "", "", false
}

func ClientModule() ([]byte, error) {
	return assets.ReadFile("client.mjs")
}
