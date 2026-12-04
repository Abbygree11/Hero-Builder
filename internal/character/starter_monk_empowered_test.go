package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMonkEmpoweredStrikesProjection(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		for _, level := range []int{5, 6, 20} {
			p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{{ClassID: "monk", Level: level}}}}
			abilities := starterCatalogAbilities(p, nil)
			byID := map[string]SheetCatalogAbility{}
			for _, a := range abilities {
				byID[a.ID] = a
			}
			for _, id := range []string{"unarmed-str", "monk-unarmed-dex", "monk-bonus-str", "monk-flurry-str", "monk-flurry-dex"} {
				base, ok := byID[id]
				if !ok {
					t.Fatal("missing original strike", id)
				}
				variant, ok := byID[id+"-force"]
				if ok != (edition == ruleset.DnD2024 && level >= 6) {
					t.Fatal("force acquisition", edition, level, id)
				}
				if !ok {
					continue
				}
				if !validStarterCatalogAbilityID(variant.ID) || !starterUnarmedAction(variant.ID) || variant.Action.Cost != base.Action.Cost ||
					variant.Action.Resolution.Damage[0].Type != damage.Force || base.Action.Resolution.Damage[0].Type != damage.Bludgeoning {
					t.Fatal("invalid damage variant", variant)
				}
				s := &StarterState{ArmorID: "armor"}
				s.Turn.Mode, s.Turn.Actor, s.Turn.TurnOwner = action.Tracked, "actor", "actor"
				s.Turn.FlurryRemaining = 1
				if starterMonkActionBlocked(p, s, variant.ID) != starterMonkActionBlocked(p, s, base.ID) {
					t.Fatal("variant bypasses gate", id)
				}
				if starterFlurryStrike(variant.ID) != starterFlurryStrike(base.ID) {
					t.Fatal("variant bypasses Flurry counter", id)
				}
				starterAdjustUnarmed(p, s, &variant)
				if variant.Action.Resolution.Damage[0].Type != damage.Force {
					t.Fatal("force type lost during equipment adjustment", id)
				}
				if id == "monk-flurry-str" && variant.Action.Resolution.Damage[0].Dice != nil {
					t.Fatal("armored monk must not use Martial Arts die")
				}
			}
		}
	}
}
