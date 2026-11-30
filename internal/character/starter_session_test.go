package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterSessionFixture(t *testing.T, edition ruleset.EditionID) (Input, OriginDraft, progression.Selection) {
	t.Helper()
	in := fixture(t)
	in.History = nil
	in.Sources = nil
	in.BaseCapacities = nil
	in.Checks = []check.Request{
		{Kind: check.SavingThrow, Stat: check.CON},
		{Kind: check.SavingThrow, Stat: check.INT},
	}
	d := starterDraft(edition)
	s := progression.Selection{
		Profile:         d.Selection.Profile,
		CatalogID:       "srd-progression",
		Version:         "v1",
		AllowMulticlass: true,
		Steps: []progression.Step{
			{ClassID: "fighter", HPMode: health.First},
			{ClassID: "fighter", HPMode: health.Fixed},
			{ClassID: "fighter", HPMode: health.Fixed, SubclassID: "champion"},
			{ClassID: "fighter", HPMode: health.Fixed, ASI: []progression.Increase{{Stat: effect.CON, Amount: 2}}},
			{ClassID: "wizard", HPMode: health.Fixed},
		},
	}
	return in, d, s
}

func TestStarterSessionAndSecondWind(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		in, d, s := starterSessionFixture(t, edition)
		initial, err := InitialStarterSession(in, d, s)
		if err != nil {
			t.Fatal(err)
		}
		c := initial.Preview.Progression.Capabilities
		want := int64(1)
		if edition == ruleset.DnD2024 {
			want = 3
		}
		if len(c.InitialHitDice) != 2 || c.InitialHitDice[0].Sides != 10 || c.InitialHitDice[0].Pool.State.Capacity != 4 ||
			c.InitialHitDice[1].Sides != 6 || c.InitialHitDice[1].Pool.State.Capacity != 1 ||
			!reflect.DeepEqual(c.SavingThrows, []check.Stat{check.STR, check.CON}) ||
			c.SecondWind.Bonus != 4 || initial.Preview.Snapshot.Capacities[progression.SecondWindPoolID] != want ||
			initial.Preview.Snapshot.Checks[0].Total != initial.Session.ConstitutionModifier+3 {
			t.Fatal(initial)
		}
		current := copySession(initial.Session)
		current.HP.Current -= 5
		current.HP.Temporary = 2
		current.HitDice[0].Pool.State.Remaining--
		current.Resources[0].Pool.State.Remaining = 0
		turn, err := action.NewState(s.Profile, action.Tracked, "hero")
		if err != nil {
			t.Fatal(err)
		}
		turn, err = action.StartTurn(turn, 1, "hero", action.Allowance{AttacksPerAction: 1})
		if err != nil {
			t.Fatal(err)
		}
		r, err := UseStarterSecondWind(in, d, s, current, turn, 10, true)
		if err != nil || r.Healed != 5 || r.Turn.BonusAvailable || r.Session.HP.Current != current.HP.Maximum ||
			r.Session.HP.Temporary != 2 || r.Session.Resources[1].Pool.State.Remaining != want-1 ||
			r.Session.Resources[0].Pool.State.Remaining != 0 || r.Session.HitDice[0].Pool.State.Remaining != 3 {
			t.Fatal(r, err)
		}
		if _, err := UseStarterSecondWind(in, d, s, r.Session, r.Turn, 1, true); err == nil {
			t.Fatal("second bonus action accepted")
		}
		if current.Resources[1].Pool.State.Remaining != want || !turn.BonusAvailable || current.HP.Current != current.HP.Maximum-5 {
			t.Fatal("mutated inputs")
		}
		r.Session.Resources[1].Pool.State.Remaining = 0
		policy, err := rest.PolicyForProfile(s.Profile)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := rest.PreviewWithPolicy(r.Session, policy, resource.ShortRest, nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		after, err := plan.ConfirmWithPolicy(r.Session, policy)
		if err != nil || after.Resources[1].Pool.State.Remaining != 1 || after.Resources[0].Pool.State.Remaining != 0 {
			t.Fatal(after, err)
		}
	}
}

func TestStarterSessionRejectsForgedMetadata(t *testing.T) {
	in, d, s := starterSessionFixture(t, ruleset.DnD2024)
	initial, err := InitialStarterSession(in, d, s)
	if err != nil {
		t.Fatal(err)
	}
	turn, err := action.NewState(s.Profile, action.Untracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*rest.State){
		func(r *rest.State) { r.HP.Maximum++ },
		func(r *rest.State) { r.HitDice[0].Sides = 12 },
		func(r *rest.State) { r.Resources[1].Pool.State.Capacity++ },
		func(r *rest.State) { r.Resources[1].Rules[0].Mode = resource.FullRecovery },
		func(r *rest.State) { r.Resources[1].Pool.State.Remaining = 0 },
	} {
		current := copySession(initial.Session)
		change(&current)
		if r, err := UseStarterSecondWind(in, d, s, current, turn, 1, true); err == nil || !reflect.DeepEqual(r, SecondWindResult{}) {
			t.Fatal("invalid session accepted", r, err)
		}
	}
	if _, err := UseStarterSecondWind(in, d, s, initial.Session, turn, 11, true); err == nil {
		t.Fatal("invalid roll accepted")
	}
	if _, err := UseStarterSecondWind(in, d, s, initial.Session, turn, 1, false); err == nil {
		t.Fatal("ineligible action accepted")
	}
	in.BaseCapacities = map[string]int64{progression.SecondWindPoolID: 99}
	if _, err := InitialStarterSession(in, d, s); err == nil {
		t.Fatal("materialized pool accepted")
	}
}

func TestStarterMulticlassSavingThrows(t *testing.T) {
	in, d, s := starterSessionFixture(t, ruleset.DnD2024)
	s.Steps = []progression.Step{
		{ClassID: "wizard", HPMode: health.First},
		{ClassID: "fighter", HPMode: health.Fixed},
	}
	r, err := InitialStarterSession(in, d, s)
	if err != nil || !reflect.DeepEqual(r.Preview.Progression.Capabilities.SavingThrows, []check.Stat{check.INT, check.WIS}) ||
		r.Preview.Snapshot.Checks[0].Total != r.Session.ConstitutionModifier ||
		r.Preview.Snapshot.Checks[1].Total != 6 || r.Preview.Progression.Capabilities.SecondWind.Bonus != 1 {
		t.Fatal(r, err)
	}
}
