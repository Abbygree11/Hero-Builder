package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestOrdinaryClassMagicAdvancementChoices(t *testing.T) {
	profile := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}
	d := BuilderDraft{Progression: BuilderProgression{Profile: profile}}
	d.Choices.ClassSpells = []magic.ClassSpellChoices{{ClassID: "warlock", Cantrips: []string{"eldritch-blast", "mage-hand"}, Spells: []string{"hex", "armor-of-agathys"}}}
	choice := d.Choices.ClassSpells[0]
	beforeLimit, err := magic.OrdinaryClassSpellLimit(profile, magic.ClassLevel{ClassID: "warlock", Level: 1}, 16)
	if err != nil {
		t.Fatal(err)
	}
	afterLimit, err := magic.OrdinaryClassSpellLimit(profile, magic.ClassLevel{ClassID: "warlock", Level: 2}, 16)
	if err != nil {
		t.Fatal(err)
	}
	before := magic.ClassSpellAcquisition{Limits: map[string]magic.ClassSpellLimit{"warlock": beforeLimit}}
	after := magic.ClassSpellAcquisition{Selection: magic.SpellSelection{Profile: profile, CatalogID: "srd-spells", Version: "v4"}, Limits: map[string]magic.ClassSpellLimit{"warlock": afterLimit}}
	plan, err := classMagicPlan(profile, "warlock", d.Choices.ClassSpells, before, after)
	if err != nil || plan == nil || plan.SpellCount != 1 || plan.CantripCount != 0 {
		t.Fatal(plan, err)
	}
	if err := applyClassMagicAdditions(&d, "warlock", before, after, nil); err == nil {
		t.Fatal("omitted new choice accepted")
	}
	picks := &magic.ClassSpellChoices{ClassID: "warlock", Spells: []string{"hellish-rebuke"}}
	if err := applyClassMagicAdditions(&d, "warlock", before, after, picks); err != nil {
		t.Fatal(err)
	}
	if len(d.Choices.ClassSpells[0].Spells) != 3 || len(choice.Spells) != 2 {
		t.Fatal("addition rewrote previous selections")
	}
}
