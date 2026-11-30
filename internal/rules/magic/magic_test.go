package magic

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func profile(edition ruleset.EditionID) ruleset.Ref {
	return ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
}

func wizardWarlock() []ClassLevel {
	return []ClassLevel{{ClassID: "wizard", Level: 15}, {ClassID: "warlock", Level: 5}}
}

func TestSlotsBothEditions(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		l, err := ResolveSlots(profile(edition), wizardWarlock(), "")
		if err != nil {
			t.Fatal(err)
		}
		if l.CharacterLevel != 20 || l.EffectiveCasterLevel != 15 || len(l.Pools) != 9 || l.Classes[0].MaxSpellLevel != 8 || l.Classes[1].MaxSpellLevel != 3 {
			t.Fatal(l)
		}
		want := []int64{4, 3, 3, 3, 2, 1, 1, 1, 2}
		for i, p := range l.Pools {
			if p.Capacity != want[i] {
				t.Fatal(p)
			}
		}
		if l.Pools[8] != (PoolSpec{ID: "magic:pact", Kind: resource.PactSlot, Level: 3, Capacity: 2}) {
			t.Fatal(l.Pools[8])
		}
	}
}

func TestFractionalProgression(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		classes []ClassLevel
		want    int
	}{
		{ruleset.DnD2014, []ClassLevel{{ClassID: "paladin", Level: 1}, {ClassID: "wizard", Level: 1}}, 1},
		{ruleset.DnD2024, []ClassLevel{{ClassID: "paladin", Level: 1}, {ClassID: "wizard", Level: 1}}, 2},
		{ruleset.DnD2014, []ClassLevel{{ClassID: "paladin", Level: 5}, {ClassID: "wizard", Level: 3}}, 5},
		{ruleset.DnD2024, []ClassLevel{{ClassID: "paladin", Level: 5}, {ClassID: "wizard", Level: 3}}, 6},
		{ruleset.DnD2014, []ClassLevel{{ClassID: "paladin", Level: 5}, {ClassID: "warlock", Level: 1}}, 3},
		{ruleset.DnD2024, []ClassLevel{{ClassID: "fighter", Level: 7, SubclassID: "eldritch-knight"}}, 3},
		{ruleset.DnD2024, []ClassLevel{{ClassID: "fighter", Level: 7, SubclassID: "eldritch-knight"}, {ClassID: "wizard", Level: 1}}, 3},
		{ruleset.DnD2024, []ClassLevel{{ClassID: "fighter", Level: 7}}, 0},
	} {
		l, err := ResolveSlots(profile(tc.edition), tc.classes, "")
		if err != nil || l.EffectiveCasterLevel != tc.want {
			t.Fatal(tc, l, err)
		}
	}
	classes := []ClassLevel{{ClassID: "paladin", Level: 3}, {ClassID: "ranger", Level: 3}}
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := profile(edition)
		if _, err := ResolveSlots(p, classes, ""); err == nil {
			t.Fatal("ambiguous rounding accepted")
		}
		group, err := ResolveSlots(p, classes, ByGroup)
		if err != nil || group.EffectiveCasterLevel != 3 {
			t.Fatal(group, err)
		}
		individual, err := ResolveSlots(p, classes, ByClass)
		want := 2
		if edition == ruleset.DnD2024 {
			want = 4
		}
		if err != nil || individual.EffectiveCasterLevel != want {
			t.Fatal(individual, err)
		}
	}
}

func TestPactProgression(t *testing.T) {
	for level := 1; level <= 20; level++ {
		p, err := ResolveSlots(profile(ruleset.DnD2024), []ClassLevel{{ClassID: "warlock", Level: level}}, "")
		if err != nil || len(p.Pools) != 1 || p.EffectiveCasterLevel != 0 {
			t.Fatal(level, p, err)
		}
		wantCount := int64(2)
		switch {
		case level == 1:
			wantCount = 1
		case level >= 17:
			wantCount = 4
		case level >= 11:
			wantCount = 3
		}
		if p.Pools[0].Level != min(5, (level+1)/2) || p.Pools[0].Capacity != wantCount {
			t.Fatal(level, p)
		}
	}
}

func TestSlotsRejectInvalid(t *testing.T) {
	for _, classes := range [][]ClassLevel{
		nil,
		{{ClassID: "wizard", Level: 0}},
		{{ClassID: "wizard", Level: 1}, {ClassID: "wizard", Level: 1}},
		{{ClassID: "wizard", Level: 20}, {ClassID: "warlock", Level: 1}},
		{{ClassID: "fighter", Level: 2, SubclassID: "eldritch-knight"}},
		{{ClassID: "rogue", Level: 3, SubclassID: "eldritch-knight"}},
		{{ClassID: "unknown", Level: 1}},
	} {
		if got, err := ResolveSlots(profile(ruleset.DnD2024), classes, ""); err == nil || !reflect.DeepEqual(got, Layout{}) {
			t.Fatal(classes, got, err)
		}
	}
	if _, err := ResolveSlots(ruleset.DevelopmentRef(), wizardWarlock(), ""); err == nil {
		t.Fatal("development profile treated as edition")
	}
}

func TestCrossCastAndRecovery(t *testing.T) {
	p := profile(ruleset.DnD2024)
	classes := wizardWarlock()
	l, err := ResolveSlots(p, classes, "")
	if err != nil {
		t.Fatal(err)
	}
	pools := InitialPools(l)
	grant := Grant{ID: "wizard-access", SpellID: "example", ClassID: "wizard", Profile: p, BaseLevel: 1, Quantity: Quantity{Base: 3, PerSlot: 1}}
	preview, err := PreviewCast(p, classes, "", grant, pools)
	if err != nil || preview.Ability != check.INT || len(preview.Options) != 9 || preview.Options[7].Quantity != 10 || preview.Options[8].Quantity != 5 {
		t.Fatal(preview, err)
	}
	next, opt, err := SpendCast(p, classes, "", grant, pools, "magic:pact")
	if err != nil || opt.CastLevel != 3 || next[8].Pool.State.Remaining != 1 || pools[8].Pool.State.Remaining != 2 {
		t.Fatal(next, opt, err)
	}
	grant.ClassID = "warlock"
	grant.ID = "warlock-access"
	preview, err = PreviewCast(p, classes, "", grant, next)
	if err != nil || preview.Ability != check.CHA {
		t.Fatal(preview, err)
	}
	after, opt, err := SpendCast(p, classes, "", grant, next, "magic:slot:8")
	if err != nil || opt.CastLevel != 8 || after[7].Pool.State.Remaining != 0 || next[7].Pool.State.Remaining != 1 {
		t.Fatal(after, opt, err)
	}
	plan, err := resource.PreviewRecovery(after, resource.ShortRest, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range plan.Changes {
		if change.ID == "magic:pact" && change.After.Remaining != 2 || change.ID == "magic:slot:8" && change.After.Remaining != 0 {
			t.Fatal(change)
		}
	}
	long, err := resource.PreviewRecovery(after, resource.LongRest, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range long.Changes {
		if change.After.Remaining != change.After.Capacity {
			t.Fatal(change)
		}
	}
	grant.BaseLevel = 4
	if _, err := PreviewCast(p, classes, "", grant, pools); err == nil {
		t.Fatal("higher pool illegally grants higher class spell")
	}
}

func TestCantripAndPoolValidation(t *testing.T) {
	p := profile(ruleset.DnD2014)
	classes := wizardWarlock()
	l, err := ResolveSlots(p, classes, "")
	if err != nil {
		t.Fatal(err)
	}
	pools := InitialPools(l)
	g := Grant{ID: "cantrip", SpellID: "example", ClassID: "warlock", Profile: p, Quantity: Quantity{Base: 1, At5: 1, At11: 1, At17: 1}}
	next, opt, err := SpendCast(p, classes, "", g, pools, "")
	if err != nil || opt.Quantity != 4 || opt.CastLevel != 0 || !reflect.DeepEqual(next, pools) {
		t.Fatal(next, opt, err)
	}
	next[0].Rules[0].Event = resource.ShortRest
	if pools[0].Rules[0].Event != resource.LongRest {
		t.Fatal("aliased resource metadata")
	}
	if _, _, err := SpendCast(p, classes, "", g, pools, "magic:pact"); err == nil {
		t.Fatal("cantrip consumed slot")
	}
	g.BaseLevel = 1
	g.Quantity = Quantity{Base: 1}
	pools[8].Pool.State.Remaining = 0
	if _, _, err := SpendCast(p, classes, "", g, pools, "magic:pact"); err == nil {
		t.Fatal("spent exhausted slot")
	}
	pools[8].Pool.State.Capacity++
	if _, err := PreviewCast(p, classes, "", g, pools); err == nil {
		t.Fatal("forged capacity")
	}
}
