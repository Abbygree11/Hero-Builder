package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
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

func starterPrimalKnowledgeAvailable(p ProgressionPreview, s *StarterState, q check.Request) bool {
	return p.Progression.Profile.Edition == ruleset.DnD2024 && starterClassLevels(p)["barbarian"] >= 3 &&
		starterRageBenefits(s) && q.Kind == check.SkillCheck &&
		slices.Contains([]check.Skill{check.Acrobatics, check.Intimidation, check.Perception, check.Stealth, check.Survival}, q.Skill)
}

// Re-resolve the chosen check rather than adding a second ability modifier.
// Runtime item/spell terms are applied by the normal caller afterwards.
func starterPrimalKnowledgeCheck(snap Snapshot, q check.Request, original check.Result) (check.Result, error) {
	q.Stat = check.STR
	q.ToolTrained = false
	for _, c := range original.Contributions {
		if c.ID != "proficiency" {
			continue
		}
		switch {
		case c.Value == 2*int64(snap.Proficiency):
			q.Rank = check.Expertise
		case c.Value == int64(snap.Proficiency):
			q.Rank = check.Proficient
		case c.Value > 0:
			q.Rank = check.Half
		default:
			q.Rank = check.None
		}
	}
	q.Bonuses = slices.Clone(q.Bonuses)
	for _, c := range snap.Numeric.Contributions {
		if !strings.HasPrefix(c.SourceID, "magic-item:") && matches(q, q.Stat, c.Target) {
			q.Bonuses = append(q.Bonuses, check.Bonus{ID: bonusID(c), Name: c.SourceName, Value: int(c.Value)})
		}
	}
	return check.Calculate(snap.Abilities.Scores, ability.Standard, snap.Proficiency, q)
}

// In 2024 the existing conditions actually end on entry into Rage.
// The 2014 rule suspends them, so its stored conditions are retained.
func starterMindlessRageEndConditions(p ProgressionPreview, s *StarterState) error {
	if p.Progression.Profile.Edition != ruleset.DnD2024 || !starterCatalogSubclass(p, "barbarian", "berserker", 6) {
		return nil
	}
	for _, id := range []string{"charmed", "frightened"} {
		if !slices.Contains(s.PersonalConditions, id) {
			continue
		}
		s.PersonalConditions = slices.DeleteFunc(s.PersonalConditions, func(c string) bool { return c == id })
		if starterHasLifecycleTrigger(s, lifecycle.ConditionEnded, id) {
			if err := advanceStarterEffect(s, lifecycle.ConditionEnded, id, 0); err != nil {
				return err
			}
		}
	}
	return nil
}

// Brutal Critical is a 2014 passive and does not require active Rage.
// A thrown weapon is a ranged attack even when its catalog kind is melee.
func starterBrutalCriticalDice(profile ruleset.Ref, level int, mode weapon.Kind) int {
	if profile.Edition != ruleset.DnD2014 || mode != weapon.Melee {
		return 0
	}
	switch {
	case level >= 17:
		return 3
	case level >= 13:
		return 2
	case level >= 9:
		return 1
	default:
		return 0
	}
}

// Instinctive Pounce is movement inside the Rage bonus action, not a
// grant that can be banked or spent later. The table confirms the route.
func starterInstinctivePounceLimit(d Document, v StarterDocumentView) int {
	if d.Profile.Edition != ruleset.DnD2024 || starterClassLevels(v.Build.Preview.Starter.Preview)["barbarian"] < 7 ||
		starterRageActive(d.Starter) || starterHeavyArmor(d.Starter) {
		return 0
	}
	return starterHalfSpeedMovement(d, v)
}

// Movement granted inside another action never increases the turn budget.
func starterHalfSpeedMovement(d Document, v StarterDocumentView) int {
	if starterSpeedBlocked(d.Starter) || !starterCanAct(d.Starter) {
		return 0
	}
	walking, ok := starterWalkingSpeed(v.Build.Preview.Starter.Preview)
	if !ok {
		return 0
	}
	speed := max(0, max(0, walking-v.Armor.SpeedPenalty)+starterMovementBonus(d))
	return min(1000000, starterExhaustedSpeed(d, speed)) / 2
}

// In tracked 2014 play the player confirms hostile attack or damage since
// the previous turn. Persistent Rage removes this gate at class level 15.
func starterLegacyRageNeedsActivity(d Document) bool {
	if d.Profile.Edition != ruleset.DnD2014 || !starterRageActive(d.Starter) || d.Draft == nil {
		return false
	}
	level := 0
	for _, step := range d.Draft.Progression.Steps {
		if step.ClassID == "barbarian" {
			level++
		}
	}
	return level < 15
}

// The external trigger (damage from this creature) is confirmed by the
// caller. Eligibility and personal action cost remain server-authoritative.
func starterRetaliationAcquired(p ProgressionPreview) bool {
	level := 14
	if p.Progression.Profile.Edition == ruleset.DnD2024 {
		level = 10
	}
	return starterCatalogSubclass(p, "barbarian", "berserker", level)
}

func starterRetaliationAvailable(p ProgressionPreview, s *StarterState) bool {
	return starterRetaliationAcquired(p) && starterCanAct(s) &&
		(s.Turn.Mode == action.Untracked || s.Turn.ReactionAvailable)
}

// Explicitly finish turns with active Rage before replacing their budget;
// otherwise a 2024 turn-end trigger could be skipped indefinitely.
func starterRageRequiresTurnEnd(d Document) bool {
	if starterLegacyRageNeedsActivity(d) {
		return true
	}
	def, ok := d.Starter.CustomEffects[starterRageEffectID]
	return ok && def.Expiration != nil && def.Expiration.TurnEnds > 0
}
