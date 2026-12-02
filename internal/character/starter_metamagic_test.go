package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMetamagicCombinationAndPayment(t *testing.T) {
	profile := completeStarterDocument(t, ruleset.DnD2024).Profile
	p := ProgressionPreview{Progression: progression.Result{Profile: profile, Classes: []magic.ClassLevel{{ClassID: "sorcerer", Level: 7}},
		Metamagic: progression.MetamagicState{Known: []string{"quickened", "extended", "subtle", "transmuted", "twinned"}}}}
	d := Document{Profile: profile, Starter: &StarterState{Remaining: map[string]int64{starterSorceryPointPool: 3}}}
	spell := magic.SpellDefinition{ID: "test", Timing: magic.Action, Level: 1, Duration: "1 minute", Range: "30 ft"}
	use := StarterSpellUse{AdditionalMetamagic: []string{"quickened", "extended"}}
	if _, err := starterMetamagicRecord(d, p, spell, 1, use); err == nil {
		t.Fatal("two ordinary options without Innate Sorcery")
	}
	startStarterInnateSorcery(d.Starter)
	r, err := starterMetamagicRecord(d, p, spell, 1, use)
	if err != nil || r.Cost != 3 || d.Starter.Remaining[starterSorceryPointPool] != 3 {
		t.Fatal(r, err)
	}
	p.Progression.Classes[0].Level = 20
	d.Starter.Turn.Mode = action.Untracked
	d.Starter.Remaining[starterSorceryPointPool] = 1
	use.FreeMetamagic = "quickened"
	r, err = starterMetamagicRecord(d, p, spell, 1, use)
	if err != nil || r.Cost != 1 || r.FreeChoice != "quickened" {
		t.Fatal("apotheosis", r, err)
	}
	use.AdditionalMetamagic = []string{"subtle", "subtle"}
	use.FreeMetamagic = ""
	use.ConfirmMetamagic = true
	if _, err := starterMetamagicRecord(d, p, spell, 1, use); err == nil {
		t.Fatal("duplicate choice")
	}
	use.AdditionalMetamagic = []string{"twinned"}
	use.ConfirmMetamagic = false
	if _, err := starterMetamagicRecord(d, p, spell, 1, use); err == nil {
		t.Fatal("missing external confirmation")
	}
	use.ConfirmMetamagic = true
	r, err = starterMetamagicRecord(d, p, spell, 1, use)
	if err != nil || r.EffectiveLevel != 2 || r.Cost != 1 {
		t.Fatal("twinned", r, err)
	}
	spell.Effects = []magic.Effect{{Kind: magic.Damage, Type: "fire", Sides: 6}}
	use.AdditionalMetamagic = []string{"transmuted"}
	use.DamageFrom, use.DamageTo = "fire", "cold"
	r, err = starterMetamagicRecord(d, p, spell, 1, use)
	if err != nil || r.DamageTo != "cold" {
		t.Fatal("transmuted", r, err)
	}
	use.DamageFrom = "radiant"
	if _, err := starterMetamagicRecord(d, p, spell, 1, use); err == nil {
		t.Fatal("invalid source type")
	}
}

func TestMetamagicCostsByEdition(t *testing.T) {
	spell := magic.SpellDefinition{Level: 1, Save: "dex", Range: "30 ft"}
	for _, tc := range []struct {
		edition ruleset.EditionID
		want    int64
	}{{ruleset.DnD2014, 3}, {ruleset.DnD2024, 2}} {
		cost, err := starterMetamagicRule(ruleset.Ref{Edition: tc.edition}, spell, 1, "heightened")
		if err != nil || cost != tc.want {
			t.Fatal(tc, cost, err)
		}
	}
}
