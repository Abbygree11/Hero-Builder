package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func ownedWeaponFixture(t *testing.T, edition ruleset.EditionID) (SavedStarterBuild, action.State) {
	t.Helper()
	s := savedTransitionFixture(t, edition)
	// Fighter 5 and wizard 1: Extra Attack must come from the build.
	s.Draft.Progression.Steps = append(s.Draft.Progression.Steps, BuilderLevel{ClassID: "fighter", HPMode: health.Fixed})
	if edition == ruleset.DnD2024 {
		s.Draft.Progression.Steps[0].WeaponMastery = []string{"dagger", "shortsword", "longbow"}
		s.Draft.Progression.Steps[3].WeaponMastery = []string{"mace"}
	}
	p, err := PreviewBuilderDraft(s.Draft)
	if err != nil {
		t.Fatal(err)
	}
	s, err = CaptureStarterBuild(s.Draft, p.Starter.Session, Conditions{Status: health.ActiveLife})
	if err != nil {
		t.Fatal(err)
	}
	s.Remaining["magic:slot:1"] = 0
	turn, err := action.NewState(s.Draft.Progression.Profile, action.Tracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	turn, err = action.StartTurn(turn, 1, "hero", action.Allowance{AttacksPerAction: 2})
	if err != nil {
		t.Fatal(err)
	}
	return s, turn
}

func starterOwned(t *testing.T, p ruleset.Ref, id, catalogID string, quantity int64, ammo bool) inventory.Instance {
	t.Helper()
	template, err := StarterWeaponTemplate(p, catalogID)
	if ammo {
		template, err = StarterAmmunitionTemplate(p, catalogID)
	}
	if err != nil {
		t.Fatal(err)
	}
	item, err := inventory.FromTemplate(id, template, quantity)
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func TestOwnedWeaponAmmoAndLoadingAtomic(t *testing.T) {
	s, turn := ownedWeaponFixture(t, ruleset.DnD2024)
	p := s.Draft.Progression.Profile
	bow := starterOwned(t, p, "crossbow", "light-crossbow", 1, false)
	ammo := starterOwned(t, p, "bolts", "bolt", 2, true)
	c := OwnedWeaponContext{Items: []inventory.Instance{bow, ammo}, ItemID: bow.ID, AmmunitionItemID: ammo.ID, Mode: weapon.Ranged, Hands: 2, Distance: 20, Eligible: true}
	target := WeaponTarget{AC: 100, Creature: true, Size: "medium"}
	f := roll.Faces{D20: []int{1}}
	v, err := PreviewSavedOwnedWeaponAttack(s, turn, c, WeaponResolutionChoice{})
	if err != nil || !v.Availability.Available || v.Cost != action.BeginAttack {
		t.Fatal(v, err)
	}
	r, err := ExecuteSavedOwnedWeaponAttack(s, turn, c, target, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &f})
	if err != nil || r.Outcome.Kind != inventory.AttackMiss || r.Items[1].Quantity != 1 || r.Turn.AttacksRemaining != 1 || r.Build.Remaining["magic:slot:1"] != 0 || c.Items[1].Quantity != 2 || !turn.MainAvailable {
		t.Fatal(r, err)
	}
	c.Items = r.Items
	v, err = PreviewSavedOwnedWeaponAttack(s, r.Turn, c, WeaponResolutionChoice{})
	if err != nil || v.Availability.Available || v.Availability.Reason != action.BlockLoading {
		t.Fatal(v, err)
	}
	c.Items = []inventory.Instance{bow}
	v, err = PreviewSavedOwnedWeaponAttack(s, turn, c, WeaponResolutionChoice{})
	if err != nil || v.Availability.Available || v.Availability.Reason != action.BlockAmmunition {
		t.Fatal(v, err)
	}
	c.Items = []inventory.Instance{bow, ammo}
	f.D20[0] = 20
	if r, err := ExecuteSavedOwnedWeaponAttack(s, turn, c, target, WeaponResolutionChoice{}, WeaponResolutionDice{Attack: &f}); err == nil || !reflect.DeepEqual(r, OwnedWeaponAttackResult{}) || c.Items[1].Quantity != 2 {
		t.Fatal("invalid damage committed", r, err)
	}
	other := p
	other.Edition = ruleset.DnD2014
	c.Items[0] = starterOwned(t, other, "crossbow", "light-crossbow", 1, false)
	if _, err := PreviewSavedOwnedWeaponAttack(s, turn, c, WeaponResolutionChoice{}); err == nil {
		t.Fatal("foreign profile item accepted")
	}
}

func TestOwnedLightExtraAndThrown(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		s, turn := ownedWeaponFixture(t, edition)
		p := s.Draft.Progression.Profile
		sword := starterOwned(t, p, "sword", "shortsword", 1, false)
		dagger := starterOwned(t, p, "dagger", "dagger", 1, false)
		c := OwnedWeaponContext{Items: []inventory.Instance{sword, dagger}, ItemID: sword.ID, OtherItemID: dagger.ID, Mode: weapon.Melee, Hands: 1, Stat: check.DEX, Distance: 5, Eligible: true}
		target := WeaponTarget{AC: 5, Creature: true, Size: "medium"}
		f := roll.Faces{D20: []int{10}}
		dmg := WeaponDamageFaces{Initial: []int{4}}
		input := WeaponResolutionDice{Attack: &f, Damage: &dmg}
		r, err := ExecuteSavedOwnedWeaponAttack(s, turn, c, target, WeaponResolutionChoice{}, input)
		if err != nil || r.Outcome.Damage.Total != 7 || r.Turn.AttacksRemaining != 1 {
			t.Fatal(r, err)
		}
		c.ItemID, c.OtherItemID = dagger.ID, sword.ID
		c.LightExtra = true
		c.UseNick = edition == ruleset.DnD2024
		c.Mode, c.Distance = weapon.Ranged, 20
		choice := WeaponResolutionChoice{UseMastery: c.UseNick}
		extra, err := ExecuteSavedOwnedWeaponAttack(s, r.Turn, c, target, choice, input)
		if err != nil || extra.Outcome.Damage.Total != 4 || extra.Turn.AttacksRemaining != 1 || extra.Turn.BonusAvailable != c.UseNick || extra.Thrown == nil || extra.Thrown.ID != dagger.ID || len(extra.Items) != 1 || len(c.Items) != 2 {
			t.Fatal(extra, err)
		}
		if _, err := ExecuteSavedOwnedWeaponAttack(s, extra.Turn, c, target, choice, input); err == nil {
			t.Fatal("second light extra accepted")
		}
		s.Draft.Progression.Steps[0].FightingStyle = "two-weapon-fighting"
		extra, err = ExecuteSavedOwnedWeaponAttack(s, r.Turn, c, target, choice, input)
		if err != nil || extra.Outcome.Damage.Total != 7 {
			t.Fatal("two-weapon style not projected", extra, err)
		}
	}
}
