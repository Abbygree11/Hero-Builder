// Package check calculates deterministic ability check and saving throw modifiers.
package check

import (
	"fmt"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"strings"
)

type Stat string

const (
	STR Stat = "str"
	DEX Stat = "dex"
	CON Stat = "con"
	INT Stat = "int"
	WIS Stat = "wis"
	CHA Stat = "cha"
)

type Skill string

const (
	Athletics      Skill = "athletics"
	Acrobatics     Skill = "acrobatics"
	SleightOfHand  Skill = "sleight_of_hand"
	Stealth        Skill = "stealth"
	Arcana         Skill = "arcana"
	History        Skill = "history"
	Investigation  Skill = "investigation"
	Nature         Skill = "nature"
	Religion       Skill = "religion"
	AnimalHandling Skill = "animal_handling"
	Insight        Skill = "insight"
	Medicine       Skill = "medicine"
	Perception     Skill = "perception"
	Survival       Skill = "survival"
	Deception      Skill = "deception"
	Intimidation   Skill = "intimidation"
	Performance    Skill = "performance"
	Persuasion     Skill = "persuasion"
)

func DefaultStat(s Skill) (Stat, error) {
	switch s {
	case Athletics:
		return STR, nil
	case Acrobatics, SleightOfHand, Stealth:
		return DEX, nil
	case Arcana, History, Investigation, Nature, Religion:
		return INT, nil
	case AnimalHandling, Insight, Medicine, Perception, Survival:
		return WIS, nil
	case Deception, Intimidation, Performance, Persuasion:
		return CHA, nil
	default:
		return "", fmt.Errorf("unknown skill: %q", s)
	}
}

type Kind string

const (
	SkillCheck   Kind = "skill"
	AbilityCheck Kind = "ability"
	SavingThrow  Kind = "save"
)

type Rank string

const (
	None       Rank = ""
	Half       Rank = "half"
	Proficient Rank = "proficient"
	Expertise  Rank = "expertise"
)

type Bonus struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value int    `json:"value"`
}
type Request struct {
	Kind         Kind    `json:"kind"`
	Skill        Skill   `json:"skill,omitempty"`
	Stat         Stat    `json:"stat,omitempty"`
	Rank         Rank    `json:"rank,omitempty"`
	ToolTrained  bool    `json:"toolTrained,omitempty"`
	Advantage    bool    `json:"advantage,omitempty"`
	Disadvantage bool    `json:"disadvantage,omitempty"`
	Bonuses      []Bonus `json:"bonuses,omitempty"`
}
type Contribution struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value int64  `json:"value"`
}
type Result struct {
	Stat          Stat           `json:"stat"`
	Total         int64          `json:"total"`
	Contributions []Contribution `json:"contributions"`
	Advantage     bool           `json:"advantage"`
	Disadvantage  bool           `json:"disadvantage"`
	Passive       *int64         `json:"passive,omitempty"`
}

// Calculate uses the resolved proficiency bonus and applicable bonuses supplied by the caller.
// Tool proficiency never adds a second proficiency bonus. Passive values other than
// Passive Perception are optional campaign conveniences, not mandatory 2024 scores.
func Calculate(scores ability.Scores, policy ability.ScorePolicy, pb int, q Request) (Result, error) {
	if pb < 0 || pb > 1000 || len(q.Bonuses) > 100 {
		return Result{}, fmt.Errorf("invalid proficiency bonus or bonus count")
	}
	stat := q.Stat
	switch q.Kind {
	case SkillCheck:
		d, e := DefaultStat(q.Skill)
		if e != nil {
			return Result{}, e
		}
		if stat == "" {
			stat = d
		}
	case AbilityCheck, SavingThrow:
		if q.Skill != "" || (q.Kind == SavingThrow && q.ToolTrained) {
			return Result{}, fmt.Errorf("incompatible check parameters")
		}
	default:
		return Result{}, fmt.Errorf("unknown check kind")
	}
	mods, e := scores.Modifiers(policy)
	if e != nil {
		return Result{}, e
	}
	values := map[Stat]int{STR: mods.STR, DEX: mods.DEX, CON: mods.CON, INT: mods.INT, WIS: mods.WIS, CHA: mods.CHA}
	m, ok := values[stat]
	if !ok || m < -1000000 || m > 1000000 {
		return Result{}, fmt.Errorf("invalid check stat or modifier")
	}
	p := 0
	switch q.Rank {
	case None:
	case Half:
		p = pb / 2
	case Proficient:
		p = pb
	case Expertise:
		p = 2 * pb
	default:
		return Result{}, fmt.Errorf("unknown proficiency rank")
	}
	if q.ToolTrained {
		p = max(p, pb)
	}
	adv := q.Advantage || (q.Kind == SkillCheck && q.ToolTrained && (q.Rank == Proficient || q.Rank == Expertise))
	dis := q.Disadvantage
	out := Result{Stat: stat, Total: int64(m) + int64(p), Contributions: []Contribution{{ID: "ability", Name: string(stat), Value: int64(m)}, {ID: "proficiency", Name: "Proficiency", Value: int64(p)}}, Advantage: adv && !dis, Disadvantage: dis && !adv}
	seen := map[string]bool{"ability": true, "proficiency": true}
	for _, b := range q.Bonuses {
		if b.ID == "" || strings.TrimSpace(b.ID) != b.ID || len(b.ID) > 256 || seen[b.ID] || strings.TrimSpace(b.Name) == "" || len(b.Name) > 512 || b.Value < -1000000 || b.Value > 1000000 {
			return Result{}, fmt.Errorf("invalid or duplicate check bonus: %q", b.ID)
		}
		seen[b.ID] = true
		out.Total += int64(b.Value)
		out.Contributions = append(out.Contributions, Contribution{ID: b.ID, Name: b.Name, Value: int64(b.Value)})
	}
	if q.Kind != SavingThrow {
		v := 10 + out.Total
		if out.Advantage {
			v += 5
		}
		if out.Disadvantage {
			v -= 5
		}
		out.Passive = &v
	}
	return out, nil
}
