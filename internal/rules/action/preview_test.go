package action

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestPreviewUseParity(t *testing.T) {
	s := ownTurn(t, ruleset.DnD2024)
	pools := []resource.Recoverable{testPool("a", 0)}
	for _, tc := range []struct {
		use  Use
		want Block
	}{
		{Use{Cost: Main, Eligible: true}, ""},
		{Use{Cost: Main}, BlockIneligible},
		{Use{Cost: Reaction, Eligible: true}, BlockReactionTrigger},
		{Use{Cost: AttackPart, Eligible: true}, BlockAttack},
		{Use{Cost: Move, Eligible: true, Distance: 31}, BlockMovement},
		{Use{Cost: Bonus, Eligible: true, Resources: []ResourceCost{{PoolID: "a", Amount: 1}}}, BlockResource},
	} {
		a, err := PreviewUse(s, pools, tc.use)
		_, _, applyErr := Apply(s, pools, tc.use)
		if err != nil || a.Available != (applyErr == nil) || a.Reason != tc.want {
			t.Fatal(tc, a, err, applyErr)
		}
	}
	if _, err := PreviewUse(s, pools, Use{Cost: Main, Resources: []ResourceCost{{PoolID: "unknown", Amount: 1}}}); err == nil {
		t.Fatal("invalid configuration hidden by eligibility")
	}
	if pools[0].Pool.State.Remaining != 0 || !s.MainAvailable {
		t.Fatal("mutated inputs")
	}
}

func TestSpellPreviewAllChoicesParity(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s := ownTurn(t, edition)
		classes := []magic.ClassLevel{{ClassID: "wizard", Level: 5}, {ClassID: "warlock", Level: 5}}
		layout, err := magic.ResolveSlots(s.Profile, classes, "")
		if err != nil {
			t.Fatal(err)
		}
		pools := magic.InitialPools(layout)
		pools[0].Pool.State.Remaining = 0
		selection := magic.SpellSelection{Profile: s.Profile, CatalogID: "srd-spells", Version: "v1", Access: []magic.SpellAccess{
			{ID: "hands", SpellID: "burning-hands", Source: magic.ClassSource, SourceID: "wizard"},
			{ID: "hands-other", SpellID: "burning-hands", Source: magic.FeatureSource, SourceID: "feature", Ability: check.CHA, AllowSlots: true},
			{ID: "shield", SpellID: "shield", Source: magic.ClassSource, SourceID: "wizard"},
		}}
		mods := map[check.Stat]int{check.INT: 4, check.CHA: 3}
		gates := map[string]Gate{"hands": {Eligible: true}, "hands-other": {Eligible: true}, "shield": {Eligible: true, ReactionConfirmed: true}}
		for i := 0; i < 2; i++ {
			views, err := PreviewSpells(s, selection, classes, "", pools, mods, gates)
			if err != nil || len(views) != 2 || len(views[0].Modes) != 2 {
				t.Fatal(views, err)
			}
			for _, row := range views {
				for _, mode := range row.Modes {
					if len(mode.Choices) != 4 || mode.Choices[0].Availability.Reason != BlockNoSlot ||
						mode.Choices[0].Option == nil || mode.Choices[0].Option.Remaining != 0 {
						t.Fatal("exhausted slot disappeared", mode)
					}
					for _, choice := range mode.Choices {
						g := gates[mode.AccessID]
						_, _, _, err := Cast(s, selection, classes, "", pools, mods, mode.AccessID, choice.Option.PoolID, g.Eligible, g.ReactionConfirmed)
						if choice.Availability.Available != (err == nil) {
							t.Fatal("preview/execution mismatch", choice, err)
						}
					}
				}
			}
			if i == 0 {
				s, pools, _, err = Cast(s, selection, classes, "", pools, mods, "hands", "magic:pact", true, false)
				if err != nil {
					t.Fatal(err)
				}
			} else {
				want := Availability{Available: true}
				if edition == ruleset.DnD2024 {
					want = Availability{Reason: BlockSpellLimit}
				}
				if views[1].Modes[0].Choices[1].Availability != want {
					t.Fatal(views)
				}
			}
		}
		before := s
		delete(gates, "shield")
		v, err := PreviewSpells(s, selection, classes, "", pools, mods, gates)
		if err != nil || v[1].Modes[0].Choices[1].Availability.Reason != BlockIneligible || !reflect.DeepEqual(before, s) {
			t.Fatal(v, err)
		}
	}
}
