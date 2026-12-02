package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
)

func starterDefenseProperty(target string) bool {
	return target == string(damage.Resistance) || target == string(damage.Immunity) || target == string(damage.Vulnerability)
}

func starterRollMode(row StarterItemModifier) bool {
	return row.Operation == "advantage" || row.Operation == "disadvantage"
}

func starterNonnumericProperty(row StarterItemModifier) bool {
	return starterDefenseProperty(row.Target) || starterConditionProperty(row.Target) || row.Target == "walking_speed" || starterRollMode(row)
}

func starterExtendedProperty(row StarterItemModifier) bool {
	return row.TargetID != "" || row.Operation != "" || row.Target == "walking_speed" || row.Target == string(effect.Initiative) || starterDefenseProperty(row.Target) || starterConditionProperty(row.Target)
}

func starterPropertyStat(id string) bool {
	switch effect.Stat(id) {
	case effect.STR, effect.DEX, effect.CON, effect.INT, effect.WIS, effect.CHA:
		return true
	}
	return false
}

func validateStarterExtendedProperty(row StarterItemModifier) error {
	if !starterExtendedProperty(row) {
		return nil
	}
	if row.Component != nil {
		return fmt.Errorf("extended property cannot contain a damage component")
	}
	switch effect.TargetKind(row.Target) {
	case effect.SkillBonus:
		if _, err := check.DefaultStat(check.Skill(row.TargetID)); err != nil {
			return err
		}
	case effect.SaveBonus, effect.AbilityCheckBonus:
		if !starterPropertyStat(row.TargetID) {
			return fmt.Errorf("invalid ability check or save target")
		}
	case effect.Initiative, effect.WeaponAttack, effect.SpellAttack:
		if row.TargetID != "" {
			return fmt.Errorf("unexpected property target ID")
		}
	default:
		if starterConditionProperty(row.Target) {
			if !validStarterPersonalCondition(row.TargetID) && row.TargetID != "incapacitated" || row.Operation != "" || row.Amount != 0 || row.PerLevel != 0 {
				return fmt.Errorf("invalid condition protection property")
			}
			return nil
		}
		if starterDefenseProperty(row.Target) {
			if row.Operation != "" || row.Amount != 0 || row.PerLevel != 0 {
				return fmt.Errorf("invalid damage defense property")
			}
			return damage.ValidateDefenses([]damage.Defense{{Type: damage.Type(row.TargetID), Kind: damage.DefenseKind(row.Target)}})
		}
		if row.TargetID != "" {
			return fmt.Errorf("unexpected property target ID")
		}
		if starterPropertyStat(row.Target) {
			if (row.Operation != "minimum" && row.Operation != "maximum") || row.Amount < 1 || row.Amount > 30 || row.PerLevel != 0 {
				return fmt.Errorf("invalid ability bound property")
			}
			return nil
		}
		if row.Target == "walking_speed" && row.Operation == "" && row.PerLevel == 0 && row.Amount != 0 && row.Amount >= -100 && row.Amount <= 100 {
			return nil
		}
		return fmt.Errorf("unsupported extended property")
	}
	if starterRollMode(row) {
		if row.Amount != 0 || row.PerLevel != 0 {
			return fmt.Errorf("roll mode does not have a numerical amount")
		}
		return nil
	}
	if row.Operation != "" || row.Amount < -20 || row.Amount > 20 || row.PerLevel < -5 || row.PerLevel > 5 || row.Amount == 0 && row.PerLevel == 0 {
		return fmt.Errorf("invalid check modifier")
	}
	return nil
}

// Global wearer properties and immutable timed snapshots, plus the selected
// weapon's local rows when requested. An unrelated weapon never grants a mode.
func activeStarterProperties(s *StarterState, weaponID string) []StarterItemModifier {
	var out []StarterItemModifier
	for _, item := range s.Items {
		if item.Origin != nil || item.Details.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, item.ID) {
			continue
		}
		active := starterCustomItemActive(s, item)
		for _, row := range s.CustomItemModifiers[item.ID] {
			applicable := active
			if item.Details.Kind == inventory.Weapon && starterWeaponProperty(row) {
				applicable = item.ID == weaponID
			}
			if applicable && starterModifierApplies(s, row) {
				out = append(out, row)
			}
		}
	}
	for _, e := range s.Lifecycle.Active {
		if def, ok := s.CustomEffects[e.ID]; ok {
			for _, row := range def.Modifiers {
				if starterModifierApplies(s, row) {
					out = append(out, row)
				}
			}
		}
	}
	return out
}

func starterCustomDefenseTypes(s *StarterState, kind damage.DefenseKind) []damage.Type {
	var out []damage.Type
	for _, row := range activeStarterProperties(s, "") {
		if row.Target == string(kind) && !slices.Contains(out, damage.Type(row.TargetID)) {
			out = append(out, damage.Type(row.TargetID))
		}
	}
	slices.Sort(out)
	return out
}

func starterCustomCheckModes(s *StarterState, q check.Request, stat check.Stat, initiative bool) (bool, bool) {
	var adv, dis bool
	for _, row := range activeStarterProperties(s, "") {
		target := effect.Target{Kind: effect.TargetKind(row.Target), ID: row.TargetID}
		if matches(q, stat, target) || initiative && target.Kind == effect.Initiative {
			adv = adv || row.Operation == "advantage"
			dis = dis || row.Operation == "disadvantage"
		}
	}
	return adv, dis
}

func starterCustomWeaponModes(s *StarterState, id string) (bool, bool) {
	var adv, dis bool
	for _, row := range activeStarterProperties(s, id) {
		if row.Target == string(effect.WeaponAttack) {
			adv = adv || row.Operation == "advantage"
			dis = dis || row.Operation == "disadvantage"
		}
	}
	return adv, dis
}

// Only observed inventory and personal-condition facts are admitted. No
// formula can depend on its own derived score, HP or attack outcome.
var starterPropertyFacts = []string{"unarmored", "armored", "shield", "no_shield", "blinded", "charmed", "deafened", "frightened", "grappled", "incapacitated", "invisible", "paralyzed", "petrified", "poisoned", "prone", "restrained", "stunned", "unconscious"}

func validateStarterPropertyCondition(w *effect.FactCondition) error {
	if w == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, group := range [][]string{w.All, w.Any, w.None} {
		for _, id := range group {
			if !slices.Contains(starterPropertyFacts, id) || seen[id] {
				return fmt.Errorf("unknown or repeated modifier fact")
			}
			seen[id] = true
		}
	}
	if len(seen) == 0 {
		return fmt.Errorf("empty modifier condition")
	}
	return nil
}

func starterModifierApplies(s *StarterState, row StarterItemModifier) bool {
	if !starterItemConditionApplies(s, row.Condition) {
		return false
	}
	if row.When == nil {
		return true
	}
	facts := make(map[string]bool, len(starterPropertyFacts))
	for _, id := range starterPropertyFacts {
		facts[id] = starterItemConditionApplies(s, id)
	}
	return row.When.MatchesFacts(facts)
}

func starterConditionProperty(target string) bool {
	return target == "condition_immunity" || target == "condition_save_advantage"
}

func starterConditionImmune(s *StarterState, id string) bool {
	return slices.Contains(starterConditionProtections(s, "condition_immunity"), id)
}

func starterConditionProtections(s *StarterState, target string) []string {
	var out []string
	if target == "condition_immunity" && starterHasCondition(s, "petrified") {
		out = append(out, "poisoned")
	}
	for _, row := range activeStarterProperties(s, "") {
		if row.Target == target && !slices.Contains(out, row.TargetID) {
			out = append(out, row.TargetID)
		}
	}
	slices.Sort(out)
	return out
}

func starterCustomSpellModes(s *StarterState) (bool, bool) {
	var adv, dis bool
	for _, row := range activeStarterProperties(s, "") {
		if row.Target == string(effect.SpellAttack) {
			adv = adv || row.Operation == "advantage"
			dis = dis || row.Operation == "disadvantage"
		}
	}
	return adv, dis
}
