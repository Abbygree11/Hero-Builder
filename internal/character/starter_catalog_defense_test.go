package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestCatalogUnarmoredBaseSelection(t *testing.T) {
	scores := ability.Scores{STR: 14, DEX: 16, CON: 14, INT: 10, WIS: 18, CHA: 20}
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{
			{ClassID: "barbarian", Level: 1}, {ClassID: "monk", Level: 1},
		}}
		bases := starterCatalogACBases(p)
		want := "class:barbarian:unarmored-defense"
		if edition == ruleset.DnD2024 {
			want = "class:monk:unarmored-defense"
		}
		if got, err := starterBestUnarmoredBase(scores, false, bases); err != nil || got != want {
			t.Fatal("multiclass armor", edition, got, err)
		}
		if got, err := starterBestUnarmoredBase(scores, true, bases); err != nil || got != "class:barbarian:unarmored-defense" {
			t.Fatal("shield excludes monk", edition, got, err)
		}
		p.Classes[0], p.Classes[1] = p.Classes[1], p.Classes[0]
		bases = starterCatalogACBases(p)
		if edition == ruleset.DnD2014 {
			if got, err := starterBestUnarmoredBase(scores, true, bases); err != nil || got != "equipment:unarmored" {
				t.Fatal("second legacy defense not acquired", got, err)
			}
		}
		sub := "draconic-bloodline"
		if edition == ruleset.DnD2024 {
			sub = "draconic-sorcery"
		}
		p.Classes = []magic.ClassLevel{{ClassID: "sorcerer", Level: 3, SubclassID: sub}}
		bases = starterCatalogACBases(p)
		if len(bases) != 1 {
			t.Fatal("draconic base missing")
		}
		v, err := bases[0].Formula.Evaluate(scores, ability.Standard)
		wantAC := int64(16)
		if edition == ruleset.DnD2024 {
			wantAC = 18
		}
		if err != nil || v != wantAC {
			t.Fatal("draconic formula", edition, v, err)
		}
		bases = append(bases, armor.Base{ID: "spell:mage-armor", Formula: armor.Formula{Base: 13, Terms: []armor.Term{{Stat: armor.DEX}}}, Requirement: armor.NoArmor})
		if got, err := starterBestUnarmoredBase(scores, false, bases); err != nil || got != "subclass:sorcerer:draconic-resilience" {
			t.Fatal("base selection", got, err)
		}
	}
}
