package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterSpellLifecycle(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := scrollWizard(t, edition)
			must := func(next Document, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			scroll := func(spell string, index int, self bool, faces []int) {
				t.Helper()
				id := fmt.Sprintf("acquired:%064x", index)
				must(ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: starterScrollCatalogID, ItemID: spell, Quantity: 1}}, id))
				must(ApplyStarterInventory(d, StarterInventoryChange{CastScroll: &StarterScrollUse{InstanceID: id, ClassID: "wizard", Faces: faces, Self: self}}, ""))
			}
			sheet := func() StarterSheet {
				t.Helper()
				out, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(err)
				}
				return out
			}
			base := sheet()
			const pool = "magic:slot:1"
			must(ApplyStarterCast(d, "wizard:shield", pool, action.Gate{Eligible: true, ReactionConfirmed: true}))
			if got := sheet(); got.ArmorClass != base.ArmorClass+5 || !got.MagicMissileImmune || d.Starter.Remaining[pool] != 1 {
				t.Fatal("shield AC, immunity or slot spend")
			}
			must(ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 5, Type: damage.Force, MagicMissile: true}}))
			if d.Starter.CurrentHP != int64(base.Session.HP.Current) {
				t.Fatal("shield did not block Magic Missile")
			}
			must(ApplyStarterTracking(d, action.Tracked))
			must(StartStarterTurn(d, 1, d.ID, 25))
			if got := sheet(); got.ArmorClass != base.ArmorClass || got.MagicMissileImmune {
				t.Fatal("shield did not expire at the start of the next turn")
			}
			must(ApplyStarterTracking(d, action.Untracked))
			scroll("longstrider", 1, true, nil)
			scroll("longstrider", 2, true, nil)
			if got := sheet(); *got.EffectiveSpeed != *base.EffectiveSpeed+10 || len(got.SpellEffects) != 1 {
				t.Fatal("longstrider should refresh without stacking")
			}
			must(AdvanceStarterTime(d, d.Starter.Lifecycle.Sequence+1, 3600))
			if got := sheet(); *got.EffectiveSpeed != *base.EffectiveSpeed || len(got.SpellEffects) != 0 {
				t.Fatal("longstrider did not expire")
			}
			scroll("detect-magic", 3, false, nil)
			scroll("invisibility", 4, false, []int{1})
			if got := sheet().SpellEffects; len(got) != 1 || got[0].SpellID != "detect-magic" || !got[0].Concentration {
				t.Fatal("failed scroll replaced concentration")
			}
			scroll("invisibility", 5, false, []int{20})
			if got := sheet().SpellEffects; len(got) != 1 || got[0].SpellID != "invisibility" {
				t.Fatal("successful scroll did not replace concentration")
			}
			must(ApplyStarterLife(d, StarterLifeChange{Temporary: &StarterTemporary{Amount: 100, Choice: health.ReplaceTemporary}}))
			hp := d.Starter.CurrentHP
			must(ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 71, ConcentrationFaces: []int{20}}}))
			wantDC := wireDecimal(35)
			if edition == ruleset.DnD2024 {
				wantDC = 30
			}
			got := sheet()
			last := got.RollHistory[len(got.RollHistory)-1]
			if d.Starter.CurrentHP != hp || last.ConcentrationDC != wantDC || last.Outcome != "concentration_lost" || len(got.SpellEffects) != 0 {
				t.Fatal("temporary HP, concentration DC or failure", last)
			}
			scroll("detect-magic", 6, false, nil)
			must(ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 1, ConcentrationFaces: []int{20}}}))
			if starterConcentration(d.Starter) < 0 {
				t.Fatal("successful save ended concentration")
			}
			must(SetStarterIncapacitated(d, true))
			if got := sheet(); len(got.SpellEffects) != 0 || !got.Incapacitated {
				t.Fatal("incapacitation did not end concentration")
			}
			if _, err := ApplyStarterCast(d, "wizard:shield", pool, action.Gate{Eligible: true, ReactionConfirmed: true}); err == nil {
				t.Fatal("incapacitated character cast a spell")
			}
			must(SetStarterIncapacitated(d, false))
			scroll("detect-magic", 7, false, nil)
			must(ApplyStarterManualHP(d, 0))
			if starterConcentration(d.Starter) >= 0 {
				t.Fatal("0 HP retained concentration")
			}
		})
	}
}
