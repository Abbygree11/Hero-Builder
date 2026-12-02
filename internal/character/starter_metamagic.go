package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
)

func starterMetamagicCost(d Document, p ProgressionPreview, spell magic.SpellDefinition, level int, choice string) (int64, error) {
	if choice == "" {
		return 0, nil
	}
	if !slices.Contains(p.Progression.Metamagic.Known, choice) {
		return 0, fmt.Errorf("metamagic not acquired")
	}
	var cost int64
	switch choice {
	case "quickened":
		if spell.Timing != magic.Action {
			return 0, fmt.Errorf("quickened spell requires action timing")
		}
		cost = 2
	case "extended":
		duration, _ := starterCastDuration(d.Profile, spell, level)
		if starterSpellSeconds(duration) < 60 {
			return 0, fmt.Errorf("extended spell requires at least one minute")
		}
		cost = 1
	default:
		return 0, fmt.Errorf("metamagic effect not automated")
	}
	if d.Starter.Remaining[starterSorceryPointPool] < cost {
		return 0, fmt.Errorf("insufficient sorcery points")
	}
	return cost, nil
}
