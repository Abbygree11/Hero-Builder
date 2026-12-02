package character

import (
	"slices"
	"strconv"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterArmorConsequences is derived from actually worn armor, not owned
// items. Movement in a tracked turn remains a confirmed external allowance.
type StarterArmorConsequences struct {
	Untrained           bool `json:"untrained"`
	StealthDisadvantage bool `json:"stealthDisadvantage"`
	SpellcastingBlocked bool `json:"spellcastingBlocked"`
	SpeedPenalty        int  `json:"speedPenalty"`
}

// starterACEquipment resolves shield AC eligibility without changing the actual
// training flag exposed by the character or used by other rule checks.
func starterACEquipment(p ruleset.Ref, e inventory.Equipment) inventory.Equipment {
	if p.Edition == ruleset.DnD2014 && e.ShieldID != "" {
		e.ShieldTrained = true
	}
	return e
}

func starterArmorConsequences(d Document, p ProgressionPreview) StarterArmorConsequences {
	var out StarterArmorConsequences
	for _, item := range d.Starter.Items {
		if item.ID == d.Starter.ArmorID && item.Details.Armor != nil {
			out.Untrained = !trainedArmor(p, string(item.Details.Armor.Category))
			out.StealthDisadvantage = slices.Contains(item.Details.Tags, "stealth-disadvantage")
			for _, tag := range item.Details.Tags {
				if value, ok := strings.CutPrefix(tag, "minimum-strength:"); ok {
					minimum, err := strconv.Atoi(value)
					if err == nil && p.Snapshot.Abilities.Scores.STR < minimum {
						if d.Profile.Edition != ruleset.DnD2014 || d.Draft.Origin.Selection.SpeciesID != "dwarf" {
							out.SpeedPenalty = 10
						}
					}
				}
			}
		}
	}
	if d.Starter.ShieldID != "" && d.Profile.Edition == ruleset.DnD2014 && !trainedArmor(p, "shield") {
		out.Untrained = true
	}
	out.SpellcastingBlocked = out.Untrained || starterRageActive(d.Starter)
	return out
}

func applyStarterArmorCheck(a StarterArmorConsequences, q check.Request, r check.Result, advantage, disadvantage bool) check.Result {
	adv := r.Advantage || advantage
	dis := r.Disadvantage || disadvantage || (a.Untrained && (r.Stat == check.STR || r.Stat == check.DEX)) || (a.StealthDisadvantage && q.Skill == check.Stealth && r.Stat == check.DEX)
	r.Advantage, r.Disadvantage = adv && !dis, dis && !adv
	if r.Passive != nil {
		value := 10 + r.Total
		if r.Advantage {
			value += 5
		}
		if r.Disadvantage {
			value -= 5
		}
		r.Passive = &value
	}
	return r
}
