package progression

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// SRD 5.1 and SRD 5.2.1, CC BY 4.0, https://www.dndbeyond.com/srd.
// Generic advancement is executable; specialized class choices and effects
// outside the existing fighter/wizard subset remain explicit manual work.
func expandedClasses(profile ruleset.Ref) []Definition {
	modern := profile.Edition == ruleset.DnD2024
	sub := func(old, current string) string {
		if modern {
			return current
		}
		return old
	}
	at := func(old int) int {
		if modern {
			return 3
		}
		return old
	}
	return []Definition{
		{ID: "barbarian", HitDie: 12, SubclassLevel: at(3), Subclasses: []string{sub("berserker", "berserker")}, ASILevels: []int{4, 8, 12, 16, 19}},
		{ID: "bard", HitDie: 8, SubclassLevel: at(3), Subclasses: []string{sub("lore", "lore")}, ASILevels: []int{4, 8, 12, 16, 19}},
		{ID: "cleric", HitDie: 8, SubclassLevel: at(1), Subclasses: []string{sub("life-domain", "life-domain")}, ASILevels: []int{4, 8, 12, 16, 19}},
		{ID: "druid", HitDie: 8, SubclassLevel: at(2), Subclasses: []string{sub("circle-of-the-land", "circle-of-the-land")}, ASILevels: []int{4, 8, 12, 16, 19}},
		{ID: "monk", HitDie: 8, SubclassLevel: at(3), Subclasses: []string{sub("open-hand", "open-hand")}, ASILevels: []int{4, 8, 12, 16, 19}},
		{ID: "paladin", HitDie: 10, SubclassLevel: at(3), Subclasses: []string{sub("devotion", "devotion")}, ASILevels: []int{4, 8, 12, 16, 19}},
		{ID: "ranger", HitDie: 10, SubclassLevel: at(3), Subclasses: []string{sub("hunter", "hunter")}, ASILevels: []int{4, 8, 12, 16, 19}},
		{ID: "rogue", HitDie: 8, SubclassLevel: at(3), Subclasses: []string{sub("thief", "thief")}, ASILevels: []int{4, 8, 10, 12, 16, 19}},
		{ID: "sorcerer", HitDie: 6, SubclassLevel: at(1), Subclasses: []string{sub("draconic-bloodline", "draconic-sorcery")}, ASILevels: []int{4, 8, 12, 16, 19}},
		{ID: "warlock", HitDie: 8, SubclassLevel: at(1), Subclasses: []string{sub("fiend", "fiend")}, ASILevels: []int{4, 8, 12, 16, 19}},
	}
}

func expandedQualifies(id string, s ability.Scores) bool {
	switch id {
	case "barbarian":
		return s.STR >= 13
	case "bard":
		return s.CHA >= 13
	case "cleric":
		return s.WIS >= 13
	case "druid":
		return s.WIS >= 13
	case "monk":
		return s.DEX >= 13 && s.WIS >= 13
	case "paladin":
		return s.STR >= 13 && s.CHA >= 13
	case "ranger":
		return s.DEX >= 13 && s.WIS >= 13
	case "rogue":
		return s.DEX >= 13
	case "sorcerer":
		return s.CHA >= 13
	case "warlock":
		return s.CHA >= 13
	}
	return false
}

func initialSavingThrows(id string) []check.Stat {
	switch id {
	case "fighter":
		return []check.Stat{check.STR, check.CON}
	case "wizard":
		return []check.Stat{check.INT, check.WIS}
	case "barbarian":
		return []check.Stat{check.STR, check.CON}
	case "bard":
		return []check.Stat{check.DEX, check.CHA}
	case "cleric":
		return []check.Stat{check.WIS, check.CHA}
	case "druid":
		return []check.Stat{check.INT, check.WIS}
	case "monk":
		return []check.Stat{check.STR, check.DEX}
	case "paladin":
		return []check.Stat{check.WIS, check.CHA}
	case "ranger":
		return []check.Stat{check.STR, check.DEX}
	case "rogue":
		return []check.Stat{check.DEX, check.INT}
	case "sorcerer":
		return []check.Stat{check.CON, check.CHA}
	case "warlock":
		return []check.Stat{check.WIS, check.CHA}
	}
	return nil
}

func expandedSkillOptions(profile ruleset.Ref, id string) []check.Skill {
	switch id {
	case "barbarian":
		return []check.Skill{check.AnimalHandling, check.Athletics, check.Intimidation, check.Nature, check.Perception, check.Survival}
	case "bard":
		return []check.Skill{check.Acrobatics, check.AnimalHandling, check.Arcana, check.Athletics, check.Deception, check.History, check.Insight, check.Intimidation, check.Investigation, check.Medicine, check.Nature, check.Perception, check.Performance, check.Persuasion, check.Religion, check.SleightOfHand, check.Stealth, check.Survival}
	case "cleric":
		return []check.Skill{check.History, check.Insight, check.Medicine, check.Persuasion, check.Religion}
	case "druid":
		return []check.Skill{check.AnimalHandling, check.Arcana, check.Insight, check.Medicine, check.Nature, check.Perception, check.Religion, check.Survival}
	case "monk":
		return []check.Skill{check.Acrobatics, check.Athletics, check.History, check.Insight, check.Religion, check.Stealth}
	case "paladin":
		return []check.Skill{check.Athletics, check.Insight, check.Intimidation, check.Medicine, check.Persuasion, check.Religion}
	case "ranger":
		return []check.Skill{check.AnimalHandling, check.Athletics, check.Insight, check.Investigation, check.Nature, check.Perception, check.Stealth, check.Survival}
	case "rogue":
		if profile.Edition == ruleset.DnD2024 {
			return []check.Skill{check.Acrobatics, check.Athletics, check.Deception, check.Insight, check.Intimidation, check.Investigation, check.Perception, check.Persuasion, check.SleightOfHand, check.Stealth}
		}
		return []check.Skill{check.Acrobatics, check.Athletics, check.Deception, check.Insight, check.Intimidation, check.Investigation, check.Perception, check.Performance, check.Persuasion, check.SleightOfHand, check.Stealth}
	case "sorcerer":
		return []check.Skill{check.Arcana, check.Deception, check.Insight, check.Intimidation, check.Persuasion, check.Religion}
	case "warlock":
		return []check.Skill{check.Arcana, check.Deception, check.History, check.Intimidation, check.Investigation, check.Nature, check.Religion}
	}
	return nil
}

func initialSkillCount(id string) int {
	switch id {
	case "bard", "ranger":
		return 3
	case "rogue":
		return 4
	}
	return 2
}

// ManualClass reports a class whose foundational calculations work but whose
// dedicated spell acquisition, class choice and action automation is incomplete.
func ManualClass(id string) bool { return id != "fighter" && id != "wizard" }
