package progression

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type MasteryGap struct {
	ClassID    string
	ClassLevel int
	Missing    int
}

type MasterySelection struct {
	ClassID  string
	WeaponID string
}

type WeaponMasteryState struct {
	Limit      int
	Weapons    []string
	Selections []MasterySelection
	Missing    []MasteryGap
}

func (s WeaponMasteryState) Has(id string) bool {
	return slices.Contains(s.Weapons, id)
}

func (s WeaponMasteryState) HasForClass(classID, id string) bool {
	return slices.Contains(s.Selections, MasterySelection{ClassID: classID, WeaponID: id})
}

func (s *WeaponMasteryState) rebuildWeapons() {
	s.Weapons = nil
	for _, choice := range s.Selections {
		if !s.Has(choice.WeaponID) {
			s.Weapons = append(s.Weapons, choice.WeaponID)
		}
	}
}

// Quotas belong to the acquiring class, never total character level.
func newMasteryChoices(profile ruleset.Ref, classID string, level int) int {
	if profile.Edition != ruleset.DnD2024 {
		return 0
	}
	switch classID {
	case "fighter":
		switch level {
		case 1:
			return 3
		case 4, 10, 16:
			return 1
		}
	case "barbarian":
		switch level {
		case 1:
			return 2
		case 4, 10:
			return 1
		}
	case "paladin", "ranger", "rogue":
		if level == 1 {
			return 2
		}
	}
	return 0
}

// Weapon mastery eligibility is separate from possession and attack mode.
// A melee weapon with Thrown remains eligible for a Barbarian.
func masteryEligible(r Result, classID string, w weapon.Definition) bool {
	if r.Profile.Edition != ruleset.DnD2024 || w.Mastery == "" {
		return false
	}
	switch classID {
	case "fighter":
		return true
	case "barbarian":
		return w.Kind == weapon.Melee
	case "paladin", "ranger", "rogue":
		for _, g := range classTraining(r) {
			if g.Kind == WeaponGroup && g.Target == string(w.Category) ||
				g.Kind == SpecificWeapon && g.Target == w.ID ||
				g.Kind == WeaponProperty && string(w.Category) == "martial" && w.Has(weapon.Property(g.Target)) {
				return true
			}
		}
	}
	return false
}

// MasteryOptions supplies class-specific candidates using the same gate as
// acquisition and replacement. A prospective class entry includes its own
// training without mutating the actual class history.
func MasteryOptions(r Result, classID string) ([]string, error) {
	if newMasteryChoices(r.Profile, classID, 1) == 0 {
		return nil, nil
	}
	if !slices.ContainsFunc(r.Classes, func(c magic.ClassLevel) bool { return c.ClassID == classID }) {
		r.Classes = append(slices.Clone(r.Classes), magic.ClassLevel{ClassID: classID, Level: 1})
	}
	c, err := weapon.StarterCatalog(r.Profile, weapon.StarterCatalogID, weapon.StarterVersion)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, w := range c.Weapons {
		if masteryEligible(r, classID, w) && !r.WeaponMastery.HasForClass(classID, w.ID) {
			out = append(out, w.ID)
		}
	}
	return out, nil
}

func applyWeaponMastery(out *Result, step Step, classLevel int) error {
	required := newMasteryChoices(out.Profile, step.ClassID, classLevel)
	if len(step.WeaponMastery) > required {
		return fmt.Errorf("too many weapon mastery acquisitions for class level")
	}
	s := &out.WeaponMastery
	s.Limit += required
	for _, id := range step.WeaponMastery {
		w, err := weapon.Lookup(out.Profile, weapon.StarterCatalogID, weapon.StarterVersion, id)
		if err != nil || !masteryEligible(*out, step.ClassID, w) || s.HasForClass(step.ClassID, id) {
			return fmt.Errorf("invalid or duplicate weapon mastery choice: %q", id)
		}
		s.Selections = append(s.Selections, MasterySelection{ClassID: step.ClassID, WeaponID: id})
	}
	s.rebuildWeapons()
	if missing := required - len(step.WeaponMastery); missing > 0 {
		s.Missing = append(s.Missing, MasteryGap{ClassID: step.ClassID, ClassLevel: classLevel, Missing: missing})
	}
	return nil
}

// ActiveWeaponMastery resolves a learned weapon's property for the result's
// exact profile. It does not grant weapon proficiency or implement Tactical Master.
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

// MasteryChange records a completed rest choice at its actual character level.
type MasteryChange struct {
	AfterLevel int    `json:"afterLevel"`
	ClassID    string `json:"classId,omitempty"`
	From       string `json:"from"`
	To         string `json:"to"`
}

const MaxMasteryChanges = 512

// ResolveMasteryChangeClass accepts an omitted source only if exactly one
// class owns the old selection (including old fighter-only documents).
func ResolveMasteryChangeClass(r Result, c MasteryChange) (string, error) {
	if c.ClassID != "" {
		if r.WeaponMastery.HasForClass(c.ClassID, c.From) {
			return c.ClassID, nil
		}
		return "", fmt.Errorf("replaced weapon mastery not acquired by class")
	}
	classID := ""
	for _, choice := range r.WeaponMastery.Selections {
		if choice.WeaponID != c.From {
			continue
		}
		if classID != "" {
			return "", fmt.Errorf("ambiguous mastery replacement class")
		}
		classID = choice.ClassID
	}
	if classID == "" {
		return "", fmt.Errorf("replaced weapon mastery not acquired")
	}
	return classID, nil
}

func applyMasteryChange(r *Result, c MasteryChange) error {
	classID, err := ResolveMasteryChangeClass(*r, c)
	if err != nil {
		return err
	}
	if r.Profile.Edition != ruleset.DnD2024 || c.From == c.To || r.WeaponMastery.HasForClass(classID, c.To) {
		return fmt.Errorf("invalid mastery replacement")
	}
	w, err := weapon.Lookup(r.Profile, weapon.StarterCatalogID, weapon.StarterVersion, c.To)
	if err != nil || !masteryEligible(*r, classID, w) {
		return fmt.Errorf("unavailable replacement weapon mastery")
	}
	at := slices.Index(r.WeaponMastery.Selections, MasterySelection{ClassID: classID, WeaponID: c.From})
	r.WeaponMastery.Selections[at].WeaponID = c.To
	r.WeaponMastery.rebuildWeapons()
	return nil
}

// MasteryRestLimit is the number of different selections a class may
// change in one confirmed long rest.
func MasteryRestLimit(profile ruleset.Ref, classID string) int {
	if profile.Edition != ruleset.DnD2024 {
		return 0
	}
	switch classID {
	case "fighter", "barbarian":
		return 1
	case "paladin", "ranger", "rogue":
		return 2
	}
	return 0
}

// ValidateMasteryRestChanges uses the original selections for every From
// and To, so one rest cannot chain changes to the same slot. A choice held
// by another class is neither consumed nor a duplicate within this class.
func ValidateMasteryRestChanges(r Result, changes []MasteryChange) ([]MasteryChange, error) {
	out := slices.Clone(changes)
	counts := map[string]int{}
	from, to := map[MasterySelection]bool{}, map[MasterySelection]bool{}
	for i, c := range out {
		classID, err := ResolveMasteryChangeClass(r, c)
		if err != nil {
			return nil, err
		}
		c.ClassID = classID
		out[i] = c
		a := MasterySelection{ClassID: classID, WeaponID: c.From}
		b := MasterySelection{ClassID: classID, WeaponID: c.To}
		counts[classID]++
		if counts[classID] > MasteryRestLimit(r.Profile, classID) || from[a] || to[b] || r.WeaponMastery.HasForClass(classID, c.To) {
			return nil, fmt.Errorf("invalid simultaneous mastery replacements")
		}
		w, err := weapon.Lookup(r.Profile, weapon.StarterCatalogID, weapon.StarterVersion, c.To)
		if err != nil || !masteryEligible(r, classID, w) {
			return nil, fmt.Errorf("unavailable replacement weapon mastery")
		}
		from[a], to[b] = true, true
	}
	return out, nil
}
