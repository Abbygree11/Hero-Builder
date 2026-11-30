package magic

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestCatalogHealingByEdition(t *testing.T) {
	classes := []ClassLevel{{ClassID: "cleric", Level: 5}, {ClassID: "bard", Level: 3}}
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := profile(edition)
		l, err := ResolveSlots(p, classes, "")
		if err != nil {
			t.Fatal(err)
		}
		s := SpellSelection{Profile: p, CatalogID: "srd-spells", Version: "v1", Access: []SpellAccess{
			{ID: "wis", SpellID: "cure-wounds", Source: ClassSource, SourceID: "cleric"},
			{ID: "cha", SpellID: "cure-wounds", Source: ClassSource, SourceID: "bard"},
		}}
		mods := map[check.Stat]int{check.WIS: 4, check.CHA: 2}
		pools := InitialPools(l)
		views, err := PreviewSpellList(s, classes, "", pools, mods)
		if err != nil || len(views) != 1 || len(views[0].Modes) != 2 {
			t.Fatal(views, err)
		}
		count, school := 4, "evocation"
		if edition == ruleset.DnD2024 {
			count, school = 8, "abjuration"
		}
		cha, wis := views[0].Modes[0], views[0].Modes[1]
		if cha.Ability != check.CHA || wis.Ability != check.WIS || views[0].Definition.School != school ||
			cha.Options[3].Effects[0].Count != count || cha.Options[3].Effects[0].Flat != 2 ||
			wis.Options[3].Effects[0].Flat != 4 || wis.Options[3].Effects[0].Sides != 8 {
			t.Fatal(views)
		}
	}
}

func TestCatalogSourceOptions(t *testing.T) {
	p := profile(ruleset.DnD2024)
	classes := wizardWarlock()
	l, err := ResolveSlots(p, classes, "")
	if err != nil {
		t.Fatal(err)
	}
	s := SpellSelection{Profile: p, CatalogID: "srd-spells", Version: "v1", Access: []SpellAccess{
		{ID: "wizard", SpellID: "burning-hands", Source: ClassSource, SourceID: "wizard"},
		{ID: "feature", SpellID: "burning-hands", Source: FeatureSource, SourceID: "test-feature", Ability: check.CHA, AllowSlots: true},
		{ID: "bolt", SpellID: "fire-bolt", Source: ClassSource, SourceID: "wizard"},
		{ID: "shield", SpellID: "shield", Source: ClassSource, SourceID: "wizard"},
	}}
	mods := map[check.Stat]int{check.INT: 4, check.CHA: 3}
	pools := InitialPools(l)
	v, err := PreviewSpellList(s, classes, "", pools, mods)
	if err != nil || len(v) != 3 || v[0].Definition.ID != "fire-bolt" || v[1].Definition.ID != "burning-hands" || v[2].Definition.ID != "shield" {
		t.Fatal(v, err)
	}
	if *v[0].Modes[0].AttackBonus != 10 || v[0].Modes[0].Options[0].Effects[0].Count != 4 ||
		*v[1].Modes[0].SaveDC != 17 || *v[1].Modes[1].SaveDC != 18 ||
		v[1].Modes[1].Options[7].Effects[0].Count != 10 || v[1].Modes[1].Options[8].Effects[0].Count != 5 ||
		v[2].Modes[0].Options[7].Effects[0].Flat != 5 || v[2].Definition.Timing != Reaction {
		t.Fatal(v)
	}
	next, opt, event, err := SpendCatalogCast(s, classes, "", pools, mods, "feature", "magic:pact", nil)
	if err != nil || opt.Level != 3 || !event.UsesSlot || next[8].Pool.State.Remaining != 1 || pools[8].Pool.State.Remaining != 2 {
		t.Fatal(next, opt, event, err)
	}
	if out, _, _, err := SpendCatalogCast(s, classes, "", next, mods, "shield", "magic:slot:1", []TurnCast{event}); err == nil || out != nil {
		t.Fatal("second slot use accepted")
	}
	c, err := StarterSpellCatalog(p, "srd-spells", "v1")
	if err != nil {
		t.Fatal(err)
	}
	c.Spells[0].Effects[0].Sides = 1
	v[0].Definition.Effects[0].Sides = 2
	again, err := PreviewSpellList(s, classes, "", pools, mods)
	if err != nil || again[0].Modes[0].Options[0].Effects[0].Sides != 10 {
		t.Fatal("catalog mutation escaped", again, err)
	}
}

func TestCatalogRejectsInvalidAccess(t *testing.T) {
	p := profile(ruleset.DnD2024)
	classes := wizardWarlock()
	l, err := ResolveSlots(p, classes, "")
	if err != nil {
		t.Fatal(err)
	}
	pools := InitialPools(l)
	mods := map[check.Stat]int{check.INT: 4, check.CHA: 3}
	base := SpellAccess{ID: "spell", SpellID: "shield", Source: ClassSource, SourceID: "wizard"}
	for _, change := range []func(*SpellSelection){
		func(s *SpellSelection) { s.Version = "latest" },
		func(s *SpellSelection) { s.Access[0].SpellID = "unknown" },
		func(s *SpellSelection) { s.Access[0].SourceID = "warlock" },
		func(s *SpellSelection) { s.Access[0].Ability = check.CHA },
		func(s *SpellSelection) { s.Access = append(s.Access, s.Access[0]) },
		func(s *SpellSelection) {
			s.Access[0].Source = ItemSource
			s.Access[0].Ability = check.INT
		},
	} {
		s := SpellSelection{Profile: p, CatalogID: "srd-spells", Version: "v1", Access: []SpellAccess{base}}
		change(&s)
		if v, err := PreviewSpellList(s, classes, "", pools, mods); err == nil || v != nil {
			t.Fatal("accepted invalid access", v, err)
		}
	}
	s := SpellSelection{Profile: p, CatalogID: "srd-spells", Version: "v1", Access: []SpellAccess{base}}
	if v, err := PreviewSpellList(s, classes, "", pools, nil); err == nil || v != nil {
		t.Fatal("missing modifier")
	}
	for i := range pools {
		pools[i].Pool.State.Remaining = 0
	}
	before := append([]SpellAccess(nil), s.Access...)
	v, err := PreviewSpellList(s, classes, "", pools, mods)
	if err != nil || len(v) != 1 || len(v[0].Modes[0].Options) != 0 || !reflect.DeepEqual(s.Access, before) {
		t.Fatal(v, err)
	}
}
