package progression

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type MasteryGap struct {
	FighterLevel int
	Missing      int
}

type WeaponMasteryState struct {
	Limit   int
	Weapons []string
	Missing []MasteryGap
}

func (s WeaponMasteryState) Has(id string) bool {
	return slices.Contains(s.Weapons, id)
}

func newMasteryChoices(profile ruleset.Ref, fighterLevel int) int {
	if profile.Edition != ruleset.DnD2024 {
		return 0
	}
	switch fighterLevel {
	case 1:
		return 3
	case 4, 10, 16:
		return 1
	}
	return 0
}

// applyWeaponMastery records acquisitions at the actual class level. The
// fixed progression v1 contract pins srd-weapons/v1. A later long rest
// replacement is a different transition, not a rewrite of history.
func applyWeaponMastery(out *Result, step Step, classLevel int) error {
	required := 0
	if step.ClassID == "fighter" {
		required = newMasteryChoices(out.Profile, classLevel)
	}
	if len(step.WeaponMastery) > required {
		return fmt.Errorf("too many weapon mastery acquisitions for class level")
	}
	s := &out.WeaponMastery
	s.Limit += required
	for _, id := range step.WeaponMastery {
		w, err := weapon.Lookup(out.Profile, weapon.StarterCatalogID, weapon.StarterVersion, id)
		if err != nil || w.Mastery == "" || s.Has(id) {
			return fmt.Errorf("invalid or duplicate weapon mastery choice: %q", id)
		}
		s.Weapons = append(s.Weapons, id)
	}
	if missing := required - len(step.WeaponMastery); missing > 0 {
		s.Missing = append(s.Missing, MasteryGap{FighterLevel: classLevel, Missing: missing})
	}
	return nil
}

// ActiveWeaponMastery resolves a learned weapon's property for the result's
// exact profile. It does not apply the property, establish ownership, grant
// weapon proficiency or implement Tactical Master.
func (r Result) ActiveWeaponMastery(id string) (weapon.Mastery, error) {
	w, err := weapon.Lookup(r.Profile, weapon.StarterCatalogID, weapon.StarterVersion, id)
	if err != nil {
		return "", err
	}
	if r.Profile.Edition == ruleset.DnD2024 && r.WeaponMastery.Has(id) {
		return w.Mastery, nil
	}
	return "", nil
}
