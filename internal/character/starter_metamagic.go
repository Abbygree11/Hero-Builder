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
		if seconds := starterSpellSeconds(duration); seconds < 60 || seconds >= 86400 {
			return 0, fmt.Errorf("extended spell requires a duration of at least one minute and under 24 hours")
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

func applySheetMetamagic(d Document, p ProgressionPreview, spells []SheetSpell) {
	if len(p.Progression.Metamagic.Known) == 0 {
		return
	}
	index, err := starterScrollSpells(d.Profile)
	if err != nil {
		return
	}
	for i := range spells {
		spell, ok := index.byID[spells[i].ID]
		if !ok {
			continue
		}
		for j := range spells[i].Modes {
			for k := range spells[i].Modes[j].Options {
				o := &spells[i].Modes[j].Options[k]
				for _, choice := range []string{"quickened", "extended"} {
					if _, err := starterMetamagicCost(d, p, spell, max(spell.Level, int(o.Level)), choice); err == nil {
						o.Metamagic = append(o.Metamagic, choice)
					}
				}
			}
		}
	}
}
