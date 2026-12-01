// Package webui serves the opt-in starter sheet, not production gameplay.
package webui

import "embed"

//go:embed index.html classic.css classic.mjs controller.mjs sheet-inputs.mjs theme.mjs media-controller.mjs media-cache.mjs creator.html creator.css creator.mjs creator-model.mjs
var assets embed.FS

func Read(name string) ([]byte, error) {
	return assets.ReadFile(name)
}
