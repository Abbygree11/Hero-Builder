package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const starterRageEffectID = starterCustomEffectPrefix + "catalog:barbarian-rage:barbarian-rage"

func starterRageBecomesUnlimited(before, after ProgressionPreview) bool {
	return before.Progression.Profile.Edition == ruleset.DnD2014 && before.Progression.Profile == after.Progression.Profile &&
		starterClassLevels(before)["barbarian"] == 19 && starterClassLevels(after)["barbarian"] == 20
}

func starterRageActive(s *StarterState) bool {
	_, ok := s.CustomEffects[starterRageEffectID]
	return ok
}

func starterHeavyArmor(s *StarterState) bool {
	for _, item := range s.Items {
		if item.ID == s.ArmorID && item.Details.Armor != nil && string(item.Details.Armor.Category) == "heavy" {
			return true
		}
	}
	return false
}

func starterRageBenefits(s *StarterState) bool {
	return starterRageActive(s) && !starterHeavyArmor(s)
}

func starterRageDamage(level int) int {
	switch {
	case level >= 16:
		return 4
	case level >= 9:
		return 3
	case level > 0:
		return 2
	default:
		return 0
	}
}

func starterRageAction(def StarterCustomAction, modern bool, level int, tracked bool) StarterCustomAction {
	def.DurationSeconds = 60
	def.EffectGroup = "barbarian-rage"
	def.Modifiers = []StarterItemModifier{
		{Target: string(damage.Resistance), TargetID: "bludgeoning"},
		{Target: string(damage.Resistance), TargetID: "piercing"},
		{Target: string(damage.Resistance), TargetID: "slashing"},
		{Target: string(effect.AbilityCheckBonus), TargetID: string(check.STR), Operation: "advantage"},
		{Target: string(effect.SaveBonus), TargetID: string(check.STR), Operation: "advantage"},
	}
	if modern {
		def.DurationSeconds = 600
		if tracked && level < 15 {
			def.Expiration = &StarterEffectExpiration{TurnEnds: 2}
		}
	}
	return def
}

func starterRageWeaponBonus(profile ruleset.Ref, raging bool, level int, stat check.Stat, melee bool) int {
	if !raging || stat != check.STR || profile.Edition == ruleset.DnD2014 && !melee {
		return 0
	}
	return starterRageDamage(level)
}

// The player confirms an external qualifying attack/save or spends a bonus
// action. Neither route restores the independent ten-minute time limit.
func extendStarterRage(s *StarterState) error {
	if !starterRageActive(s) || s.Turn.Mode != action.Tracked || s.Turn.TurnOwner != s.Turn.Actor {
		return fmt.Errorf("rage extension requires an active own turn")
	}
	for i := range s.Lifecycle.Active {
		e := &s.Lifecycle.Active[i]
		if e.ID != starterRageEffectID {
			continue
		}
		for j := range e.Triggers {
			if e.Triggers[j].Kind == lifecycle.TurnEnd {
				if e.Triggers[j].Remaining != 1 {
					return fmt.Errorf("rage already covers the next turn")
				}
				e.Triggers[j].Remaining = 2
				return nil
			}
		}
	}
	return fmt.Errorf("rage does not require extension")
}

func reconcileStarterRage(d Document) error {
	s := d.Starter
	if !starterRageActive(s) {
		return nil
	}
	modern := d.Profile.Edition == ruleset.DnD2024
	def := s.CustomEffects[starterRageEffectID]
	level := 0
	if d.Draft != nil {
		for _, step := range d.Draft.Progression.Steps {
			if step.ClassID == "barbarian" {
				level++
			}
		}
	}
	if starterHasCondition(s, "unconscious") || modern && (level < 15 && starterHasCondition(s, "incapacitated") || starterHeavyArmor(s)) ||
		s.Turn.Mode != action.Tracked && def.Expiration != nil && def.Expiration.TurnEnds > 0 {
		return advanceStarterEffect(s, lifecycle.ManualEnd, starterRageEffectID, 0)
	}
	return nil
}

// Retire finite 2014 resource pools when the corresponding class capstone
// grants unlimited uses. A character-level milestone alone is insufficient.
func starterUnlimitedPoolTransition(before, after ProgressionPreview, id string) bool {
	switch id {
	case "class:barbarian:rage":
		return starterRageBecomesUnlimited(before, after)
	case "class:druid:wild-shape":
		return before.Progression.Profile.Edition == ruleset.DnD2014 &&
			before.Progression.Profile == after.Progression.Profile &&
			starterClassLevels(before)["druid"] == 19 && starterClassLevels(after)["druid"] == 20
	}
	return false
}
