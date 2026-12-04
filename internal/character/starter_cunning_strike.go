package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// CunningStrikeCandidate is advice for resolving the external target at the
// table. It never asserts that another creature failed a save or moved.
type CunningStrikeCandidate struct {
	ID              string     `json:"id"`
	DiceCost        int        `json:"diceCost"`
	SaveStat        check.Stat `json:"saveStat,omitempty"`
	SaveDC          int        `json:"saveDc,omitempty"`
	Condition       string     `json:"condition,omitempty"`
	DurationSeconds int        `json:"durationSeconds,omitempty"`
	RepeatEndTurn   bool       `json:"repeatEndTurn,omitempty"`
	EndOnDamage     bool       `json:"endOnDamage,omitempty"`
	EndNextTurn     bool       `json:"endNextTurn,omitempty"`
	HalfSpeed       bool       `json:"halfSpeed,omitempty"`
	NoOpportunity   bool       `json:"noOpportunity,omitempty"`
	NextTurnChoice  bool       `json:"nextTurnChoice,omitempty"`
}

func starterCunningStrikeCandidates(profile ruleset.Ref, level, pb, dex int, ids []string, selected, kit, trip bool, thief ...bool) ([]CunningStrikeCandidate, error) {
	if len(ids) == 0 {
		if kit || trip {
			return nil, fmt.Errorf("unexpected cunning strike confirmation")
		}
		return nil, nil
	}
	limit := 1
	if level >= 11 {
		limit = 2
	}
	if profile.Edition != ruleset.DnD2024 || !selected || level < 5 || level > 20 || pb < 2 || pb > 6 || dex < -5 || dex > 10 || len(ids) > limit {
		return nil, fmt.Errorf("cunning strike unavailable")
	}
	if kit != slices.Contains(ids, "poison") || trip != slices.Contains(ids, "trip") {
		return nil, fmt.Errorf("confirm kit or target size for selected cunning strike")
	}
	seen := map[string]bool{}
	cost := 0
	out := make([]CunningStrikeCandidate, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			return nil, fmt.Errorf("duplicate cunning strike")
		}
		seen[id] = true
		c := CunningStrikeCandidate{ID: id, DiceCost: 1}
		switch id {
		case "poison":
			c.SaveStat, c.Condition, c.DurationSeconds, c.RepeatEndTurn = check.CON, "poisoned", 60, true
		case "trip":
			c.SaveStat, c.Condition = check.DEX, "prone"
		case "stealth-attack":
			if level < 9 || len(thief) != 1 || !thief[0] {
				return nil, fmt.Errorf("Stealth Attack requires a level 9 Thief")
			}
		case "withdraw":
			c.HalfSpeed, c.NoOpportunity = true, true
		case "daze", "knock-out", "obscure":
			if level < 14 {
				return nil, fmt.Errorf("devious strikes unavailable")
			}
			switch id {
			case "daze":
				c.DiceCost, c.SaveStat, c.NextTurnChoice = 2, check.CON, true
			case "knock-out":
				c.DiceCost, c.SaveStat, c.Condition, c.DurationSeconds, c.RepeatEndTurn, c.EndOnDamage = 6, check.CON, "unconscious", 60, true, true
			case "obscure":
				c.DiceCost, c.SaveStat, c.Condition, c.EndNextTurn = 3, check.DEX, "blinded", true
			}
		default:
			return nil, fmt.Errorf("unknown cunning strike")
		}
		if c.SaveStat != "" {
			c.SaveDC = 8 + pb + dex
		}
		cost += c.DiceCost
		out = append(out, c)
	}
	if cost > (level+1)/2 {
		return nil, fmt.Errorf("cunning strike exceeds sneak attack dice")
	}
	return out, nil
}

// Pay from the separate Sneak Attack component before critical doubling.
// Removing every Sneak Attack die is valid; the base weapon remains intact.
func applyStarterCunningStrikes(p ProgressionPreview, preview *WeaponAttackPreview, c OwnedWeaponContext) error {
	if len(c.CunningStrikes) == 0 && !c.CunningPoisonKit && !c.CunningTripEligible {
		return nil
	}
	mods, err := p.Snapshot.Abilities.Scores.Modifiers(ability.Standard)
	if err != nil {
		return err
	}
	level := starterClassLevels(p)["rogue"]
	rows, err := starterCunningStrikeCandidates(p.Progression.Profile, level, p.Snapshot.Proficiency, mods.DEX, c.CunningStrikes, c.SneakAttack, c.CunningPoisonKit, c.CunningTripEligible, starterCatalogSubclass(p, "rogue", "thief", 9))
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	last := len(preview.Damage) - 1
	if last < 1 || preview.Damage[last].Dice == nil || preview.Damage[last].Dice.Sides != 6 || preview.Damage[last].Dice.Count != (level+1)/2 {
		return fmt.Errorf("missing sneak attack damage component")
	}
	remaining := preview.Damage[last].Dice.Count
	for _, row := range rows {
		remaining -= row.DiceCost
	}
	if remaining == 0 {
		preview.Damage = preview.Damage[:last]
	} else {
		dice := *preview.Damage[last].Dice
		dice.Count = remaining
		preview.Damage[last].Dice = &dice
	}
	preview.CunningStrikes, preview.CunningRogueLevel, preview.CunningDexModifier = rows, level, mods.DEX
	preview.CunningThief = starterCatalogSubclass(p, "rogue", "thief", 9)
	return nil
}
