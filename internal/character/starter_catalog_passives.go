package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Resolve passives from the acquired class level and current effective scores.
// No persistent duplicate aura or resource is introduced.
func starterPaladinAuraActive(p ProgressionPreview, s *StarterState, level int) bool {
	if starterClassLevels(p)["paladin"] < level {
		return false
	}
	if p.Progression.Profile.Edition == ruleset.DnD2024 {
		return !starterHasCondition(s, "incapacitated")
	}
	return !starterHasCondition(s, "unconscious")
}

func starterCatalogCheck(p ProgressionPreview, s *StarterState, q check.Request, r check.Result) check.Result {
	if q.Kind != check.SavingThrow {
		return starterCatalogPartialProficiency(p, q, r)
	}
	if !starterPaladinAuraActive(p, s, 6) {
		return r
	}
	mod, err := ability.Modifier(p.Snapshot.Abilities.Scores.CHA)
	if err != nil {
		return r
	}
	bonus := int64(max(1, mod))
	r.Contributions = append(r.Contributions, check.Contribution{ID: "class:paladin:aura-of-protection", Name: "Aura of Protection", Value: bonus})
	r.Total += bonus
	return r
}

func starterCatalogConditionImmune(p ProgressionPreview, s *StarterState, id string) bool {
	if id == "poisoned" && (p.Progression.Profile.Edition == ruleset.DnD2014 && starterClassLevels(p)["monk"] >= 10 || starterCatalogSubclass(p, "druid", "circle-of-the-land", 10)) {
		return true
	}
	if id == "frightened" && starterPaladinAuraActive(p, s, 10) {
		return true
	}
	if id == "charmed" && starterPaladinAuraActive(p, s, 7) && starterCatalogSubclass(p, "paladin", "devotion", 7) {
		return true
	}
	return (id == "charmed" || id == "frightened") && starterRageActive(s) && starterCatalogSubclass(p, "barbarian", "berserker", 6)
}

func starterCatalogSubclass(p ProgressionPreview, classID, subclassID string, level int) bool {
	for _, c := range p.Progression.Classes {
		if c.ClassID == classID && c.SubclassID == subclassID && c.Level >= level {
			return true
		}
	}
	return false
}

// These conditional defenses are derived from actual catalog entitlements,
// not the displayed race name or a blanket saving throw bonus.
func starterCatalogSaveAdvantages(p ProgressionPreview, s *StarterState) []string {
	out := starterConditionProtections(s, "condition_save_advantage")
	for _, e := range p.Origin.Entitlements {
		if e.Grant.Kind != origin.Feature {
			continue
		}
		id := ""
		switch e.Grant.Target {
		case "fey-ancestry-2014", "fey-ancestry-2024":
			id = "charmed"
		case "dwarven-resilience-2014", "dwarven-resilience-2024":
			id = "poisoned"
		case "halfling-brave-2014", "halfling-brave-2024":
			id = "frightened"
		}
		if id != "" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func starterCatalogCheckAdvantage(p ProgressionPreview, s *StarterState, q check.Request, initiative bool) bool {
	modern := p.Progression.Profile.Edition == ruleset.DnD2024
	barbarian := starterClassLevels(p)["barbarian"]
	champion := modern && starterCatalogSubclass(p, "fighter", "champion", 3)
	if initiative {
		return barbarian >= 7 || champion
	}
	if starterDangerSenseAdvantage(p, s, q, false) {
		return true
	}
	return champion && q.Kind == check.SkillCheck && q.Skill == check.Athletics
}

// Partial proficiency is not an extra bonus on a trained check. When more
// than one rule applies, keep only the highest rounded contribution.
func starterCatalogPartialProficiency(p ProgressionPreview, q check.Request, r check.Result) check.Result {
	if q.Kind != check.AbilityCheck && q.Kind != check.SkillCheck || q.Rank != check.None || q.ToolTrained {
		return r
	}
	for _, c := range r.Contributions {
		if c.ID == "proficiency" && c.Value != 0 {
			return r
		}
	}
	modern := p.Progression.Profile.Edition == ruleset.DnD2024
	pb := p.Snapshot.Proficiency
	id, name, value := "", "", 0
	if starterClassLevels(p)["bard"] >= 2 && (!modern || q.Kind == check.SkillCheck) {
		id, name, value = "class:bard:jack-of-all-trades", "Jack of All Trades", pb/2
	}
	if !modern && starterCatalogSubclass(p, "fighter", "champion", 7) && (r.Stat == check.STR || r.Stat == check.DEX || r.Stat == check.CON) && (pb+1)/2 > value {
		id, name, value = "subclass:champion:remarkable-athlete", "Remarkable Athlete", (pb+1)/2
	}
	if value == 0 {
		return r
	}
	r.Contributions = append(append([]check.Contribution(nil), r.Contributions...), check.Contribution{ID: id, Name: name, Value: int64(value)})
	r.Total += int64(value)
	if r.Passive != nil {
		v := *r.Passive + int64(value)
		r.Passive = &v
	}
	return r
}

// Reliable Talent is a property of the selected d20, not the modifier,
// passive score, number of dice, or an extra proficiency contribution.
func starterCatalogCheckMinimum(p ProgressionPreview, q check.Request, r check.Result, initiative bool) int {
	if initiative || q.Kind != check.SkillCheck && q.Kind != check.AbilityCheck {
		return 0
	}
	level := 11
	if p.Progression.Profile.Edition == ruleset.DnD2024 {
		level = 7
		if q.Kind != check.SkillCheck && !q.ToolTrained {
			return 0
		}
	}
	if starterClassLevels(p)["rogue"] < level {
		return 0
	}
	for _, c := range r.Contributions {
		if c.ID == "proficiency" && c.Value >= int64(p.Snapshot.Proficiency) && p.Snapshot.Proficiency > 0 {
			return 10
		}
	}
	return 0
}

// Indomitable Might replaces the final total, not the selected die. Use the
// resolved ability (including Primal Knowledge) and physical form.
func starterCatalogCheckTotalMinimum(p ProgressionPreview, s *StarterState, q check.Request, r check.Result, initiative bool) int {
	if initiative || r.Stat != check.STR || starterClassLevels(p)["barbarian"] < 18 {
		return 0
	}
	if q.Kind != check.AbilityCheck && q.Kind != check.SkillCheck && !(q.Kind == check.SavingThrow && p.Progression.Profile.Edition == ruleset.DnD2024) {
		return 0
	}
	if s.WildShape.Active != "" {
		if b, err := starterActiveBeast(p.Progression.Profile, s); err == nil {
			return b.Scores[0]
		}
	}
	return p.Snapshot.Abilities.Scores.STR
}

// In 2014 the player must confirm a visible threat; 2024 does not
// require sight or hearing. Neither version overrides incapacitation.
func starterDangerSenseAdvantage(p ProgressionPreview, s *StarterState, q check.Request, visible bool) bool {
	if q.Kind != check.SavingThrow || q.Stat != check.DEX || starterClassLevels(p)["barbarian"] < 2 || starterHasCondition(s, "incapacitated") {
		return false
	}
	switch p.Progression.Profile.Edition {
	case ruleset.DnD2024:
		return true
	case ruleset.DnD2014:
		return visible && !starterHasCondition(s, "blinded") && !starterHasCondition(s, "deafened")
	default:
		return false
	}
}
