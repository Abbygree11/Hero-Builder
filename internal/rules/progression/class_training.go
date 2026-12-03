package progression

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type TrainingKind string

const (
	ArmorTraining  TrainingKind = "armor"
	WeaponGroup    TrainingKind = "weapon_group"
	WeaponProperty TrainingKind = "weapon_property"
	SpecificWeapon TrainingKind = "weapon"
)

// TrainingGrant describes a class entitlement, not an item instance or an
// automatic attack modifier. IDs are local to the resolved profile.
type TrainingGrant struct {
	ClassID string
	Kind    TrainingKind
	Target  string
}

// classTraining returns independently allocated grants by edition and order of
// class entry. Origin and item-specific proficiency are separate sources.
func classTraining(r Result) []TrainingGrant {
	var out []TrainingGrant
	add := func(classID string, kind TrainingKind, targets ...string) {
		for _, target := range targets {
			out = append(out, TrainingGrant{ClassID: classID, Kind: kind, Target: target})
		}
	}
	for i, class := range r.Classes {
		switch class.ClassID {
		case "fighter":
			if i == 0 || r.Profile.Edition == ruleset.DnD2014 {
				add("fighter", WeaponGroup, "simple")
			}
			add("fighter", WeaponGroup, "martial")
			add("fighter", ArmorTraining, "light", "medium", "shield")
			if i == 0 {
				add("fighter", ArmorTraining, "heavy")
			}
		case "wizard":
			if i != 0 {
				continue
			}
			if r.Profile.Edition == ruleset.DnD2014 {
				add("wizard", SpecificWeapon, "dagger", "dart", "sling", "quarterstaff", "light-crossbow")
			} else {
				add("wizard", WeaponGroup, "simple")
			}
		default:
			out = append(out, expandedTraining(r.Profile, class.ClassID, i == 0)...)
		}
		if r.Profile.Edition == ruleset.DnD2014 && class.ClassID == "cleric" && class.SubclassID == "life-domain" {
			add("cleric", ArmorTraining, "heavy")
		}
	}
	return out
}

// ScholarOptions is limited to the independent 2024 wizard definition.
func ScholarOptions(profile ruleset.Ref) ([]check.Skill, error) {
	if _, err := StarterClasses(profile, "srd-progression", "v1"); err != nil {
		return nil, err
	}
	if profile.Edition != ruleset.DnD2024 {
		return nil, fmt.Errorf("scholar unavailable for profile")
	}
	return []check.Skill{check.Arcana, check.History, check.Investigation, check.Medicine, check.Nature, check.Religion}, nil
}

func validateScholar(profile ruleset.Ref, classID string, classLevel int, skill check.Skill) error {
	if skill == "" {
		return nil
	}
	options, err := ScholarOptions(profile)
	if err != nil || classID != "wizard" || classLevel != 2 || !slices.Contains(options, skill) {
		return fmt.Errorf("invalid scholar choice or acquisition level")
	}
	return nil
}

// FixedClassTools returns unconditional tool grants at class entry.
// Chosen tools are separate acquisitions. IDs are local to the profile.
func FixedClassTools(profile ruleset.Ref, classID string, first bool) []string {
	if profile.Edition != ruleset.DnD2014 && profile.Edition != ruleset.DnD2024 {
		return nil
	}
	switch classID {
	case "rogue":
		return []string{"thieves-tools"}
	case "druid":
		if first {
			return []string{"herbalism-kit"}
		}
	}
	return nil
}

// ClassToolTraining preserves the granting class for the sheet and other projections.
func ClassToolTraining(r Result) []TrainingGrant {
	var out []TrainingGrant
	for i, class := range r.Classes {
		for _, id := range FixedClassTools(r.Profile, class.ClassID, i == 0) {
			out = append(out, TrainingGrant{ClassID: class.ClassID, Kind: "tool", Target: id})
		}
	}
	return out
}
