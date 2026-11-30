package rest

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestShortRestHealingByEdition(t *testing.T) {
	s := fixture()
	s.ConstitutionModifier = -5
	before := cloneState(s)
	for _, tc := range []struct {
		edition ruleset.EditionID
		want    int64
	}{
		{ruleset.DnD2014, 0},
		{ruleset.DnD2024, 1},
	} {
		policy := editionPolicy(t, tc.edition)
		p, err := PreviewWithPolicy(s, policy, resource.ShortRest, []HitDieRoll{{PoolID: "fighter", Face: 1}}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		next, err := p.ConfirmWithPolicy(s, policy)
		if err != nil || p.View.Rolls[0].Potential != tc.want || next.HP.Current != s.HP.Current+tc.want || next.HitDice[0].Pool.State.Remaining != 2 {
			t.Fatal(tc.edition, p.View, next, err)
		}
	}
	if !reflect.DeepEqual(s, before) {
		t.Fatal("input mutated")
	}
}

func TestShortRestStartingHPByEdition(t *testing.T) {
	s := fixture()
	s.HP.Current = 0
	// The caller confirms a living, eligible creature and a completed rest.
	old := editionPolicy(t, ruleset.DnD2014)
	modern := editionPolicy(t, ruleset.DnD2024)
	rolls := []HitDieRoll{{PoolID: "fighter", Face: 4}}
	p, err := PreviewWithPolicy(s, old, resource.ShortRest, rolls, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	next, err := p.ConfirmWithPolicy(s, old)
	if err != nil || next.HP.Current != 6 {
		t.Fatal(next, err)
	}
	if p, err := PreviewWithPolicy(s, modern, resource.ShortRest, rolls, nil, nil); err == nil || !reflect.DeepEqual(p, Plan{}) {
		t.Fatal("2024 accepted zero starting HP")
	}
	for _, policy := range []Policy{old, modern} {
		if p, err := PreviewWithPolicy(s, policy, resource.LongRest, nil, nil, nil); err == nil || !reflect.DeepEqual(p, Plan{}) {
			t.Fatal("long rest accepted zero starting HP")
		}
	}
}

func TestIndependentShortRestOverride(t *testing.T) {
	base := editionPolicy(t, ruleset.DnD2014)
	policy, err := base.WithHitDiceRecovery(RecoverAll, "campaign:long:v1")
	if err != nil {
		t.Fatal(err)
	}
	rule := ShortRestRule{MinimumHealing: 2, RequiresPositiveHP: true, Source: "campaign:short:v1"}
	both, err := policy.WithShortRestRule(rule)
	if err != nil || both.ShortRest != rule || both.Source != policy.Source || both.HitDiceRecovery != RecoverAll || both.Profile != base.Profile {
		t.Fatal(both, err)
	}
	reverse, err := base.WithShortRestRule(rule)
	if err != nil {
		t.Fatal(err)
	}
	reverse, err = reverse.WithHitDiceRecovery(RecoverAll, "campaign:long:v1")
	if err != nil || reverse != both {
		t.Fatal("independent overrides depend on order", reverse, err)
	}
	s := fixture()
	s.ConstitutionModifier = -5
	p, err := PreviewWithPolicy(s, both, resource.ShortRest, []HitDieRoll{{PoolID: "fighter", Face: 1}}, nil, nil)
	if err != nil || p.View.Rolls[0].Potential != 2 {
		t.Fatal(p.View, err)
	}
	if _, err := p.ConfirmWithPolicy(s, policy); err == nil {
		t.Fatal("accepted changed short rest policy")
	}
	if _, err := both.WithShortRestRule(rule); err != nil {
		t.Fatal("identical override rejected", err)
	}
	for _, invalid := range []ShortRestRule{
		{MinimumHealing: -1, Source: "other"},
		{Source: ""},
		{Source: "base"},
		{MinimumHealing: 3, Source: rule.Source},
		{MinimumHealing: 2, RequiresPositiveHP: true, Source: "different"},
	} {
		if _, err := both.WithShortRestRule(invalid); err == nil {
			t.Fatal("accepted invalid or conflicting override", invalid)
		}
	}
	if _, err := base.WithShortRestRule(ShortRestRule{MinimumHealing: -1, Source: "other"}); err == nil {
		t.Fatal("negative minimum accepted")
	}
	policy.ShortRest.MinimumHealing = 7
	if _, err := PreviewWithPolicy(s, policy, resource.ShortRest, nil, nil, nil); err == nil {
		t.Fatal("modified base short rest rule accepted under long rest override")
	}
	modern := editionPolicy(t, ruleset.DnD2024)
	modern.ShortRest = rule
	modern.HitDiceRecovery = RecoverHalf
	if _, err := PreviewWithPolicy(s, modern, resource.ShortRest, nil, nil, nil); err == nil {
		t.Fatal("modified base recovery accepted under short rest override")
	}
}
