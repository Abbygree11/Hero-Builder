package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const starterInnateSorceryPool = "class:sorcerer:innate-sorcery"
const starterInnateSorceryEffectID = "class-effect:sorcerer:innate-sorcery"

func starterInnateSorceryAction(id string) bool {
	return id == "sorcerer-innate" || id == "sorcerer-incarnate"
}

func starterInnateSorceryActive(s *StarterState) bool {
	return slices.ContainsFunc(s.Lifecycle.Active, func(e lifecycle.Effect) bool { return e.ID == starterInnateSorceryEffectID })
}

func startStarterInnateSorcery(s *StarterState) {
	s.Lifecycle.Active = append(s.Lifecycle.Active, lifecycle.Effect{
		ID: starterInnateSorceryEffectID, SourceID: starterInnateSorceryEffectID,
		Triggers: []lifecycle.Trigger{{Kind: lifecycle.GameSeconds, Remaining: 60}},
	})
}

func validateStarterInnateSorcery(p ProgressionPreview, s *StarterState, e lifecycle.Effect) error {
	if p.Progression.Profile.Edition != ruleset.DnD2024 || starterClassLevels(p)["sorcerer"] < 1 ||
		s.Conditions.Status == health.TerminalLife || e.SourceID != starterInnateSorceryEffectID ||
		len(e.Triggers) != 1 || e.Triggers[0].Kind != lifecycle.GameSeconds || e.Triggers[0].Key != "" ||
		e.Triggers[0].Remaining < 1 || e.Triggers[0].Remaining > 60 {
		return fmt.Errorf("invalid innate sorcery effect")
	}
	return nil
}

// The bonus belongs to a Sorcerer spell access mode, never the spell ID
// alone: a multiclass character can acquire the same spell more than once.
func applySheetInnateSorcery(spells []SheetSpell) {
	for i := range spells {
		for j := range spells[i].Modes {
			m := &spells[i].Modes[j]
			if m.Source != magic.ClassSource || m.SourceID != "sorcerer" {
				continue
			}
			if m.SaveDC != nil {
				n := *m.SaveDC + 1
				m.SaveDC = &n
			}
			m.AttackAdvantage = m.AttackBonus != nil
		}
	}
}
