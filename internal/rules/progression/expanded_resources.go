package progression

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Class-specific counters can be edited in the existing resource controls.
// Their action/effect transitions are not yet automated. No finite counter
// is substituted for unlimited 2014 capstone Rage or Wild Shape.
func expandedClassPools(r Result, c magic.ClassLevel) []resource.Recoverable {
	modern := r.Profile.Edition == ruleset.DnD2024
	var out []resource.Recoverable
	add := func(id, name string, capacity int64, short int) {
		rules := []resource.RecoveryRule{{Event: resource.LongRest, Mode: resource.FullRecovery}}
		if short == -1 {
			rules = append(rules, resource.RecoveryRule{Event: resource.ShortRest, Mode: resource.FullRecovery})
		} else if short > 0 {
			rules = append(rules, resource.RecoveryRule{Event: resource.ShortRest, Mode: resource.FixedRecovery, Amount: int64(short)})
		}
		out = append(out, resource.Recoverable{
			Pool: resource.Pool{
				Definition: resource.Definition{ID: "class:" + c.ClassID + ":" + id, SourceID: c.ClassID, Name: name, Kind: resource.ClassFeature},
				State:      resource.State{Capacity: capacity, Remaining: capacity},
			},
			Rules: rules,
		})
	}
	switch c.ClassID {
	case "barbarian":
		if modern {
			n := int64(2)
			switch {
			case c.Level >= 17:
				n = 6
			case c.Level >= 12:
				n = 5
			case c.Level >= 6:
				n = 4
			case c.Level >= 3:
				n = 3
			}
			add("rage", "Rage", n, 1)
			if c.Level >= 15 {
				add("persistent-rage", "Persistent Rage", 1, 0)
			}
			if c.Level >= 14 && c.SubclassID == "berserker" {
				add("intimidating-presence", "Intimidating Presence", 1, 0)
			}
		} else if c.Level < 20 {
			n := int64(2)
			switch {
			case c.Level >= 17:
				n = 6
			case c.Level >= 12:
				n = 5
			case c.Level >= 6:
				n = 4
			case c.Level >= 3:
				n = 3
			}
			add("rage", "Rage", n, 0)
		}
	case "bard":
		mod, _ := ability.Modifier(r.Scores.CHA)
		short := 0
		if c.Level >= 5 {
			short = -1
		}
		add("bardic-inspiration", "Bardic Inspiration", int64(max(1, mod)), short)
	case "cleric":
		if c.Level >= 2 {
			n, short := int64(1), -1
			if c.Level >= 18 {
				n = 3
			} else if c.Level >= 6 {
				n = 2
			}
			if modern {
				n++
				short = 1
			}
			add("channel-divinity", "Channel Divinity", n, short)
		}
	case "druid":
		if modern && c.Level >= 2 {
			n := int64(2)
			if c.Level >= 17 {
				n = 4
			} else if c.Level >= 6 {
				n = 3
			}
			add("wild-shape", "Wild Shape", n, 1)
			if c.Level >= 5 {
				add("wild-resurgence", "Wild Resurgence", 1, 0)
			}
		} else if !modern && c.Level >= 2 && c.Level < 20 {
			add("wild-shape", "Wild Shape", 2, -1)
		}
	case "monk":
		if c.Level >= 2 {
			id, name := "ki", "Ki"
			if modern {
				id, name = "focus", "Focus Points"
			}
			add(id, name, int64(c.Level), -1)
			if modern {
				add("uncanny-metabolism", "Uncanny Metabolism", 1, 0)
			}
		}
		if c.Level >= 6 && c.SubclassID == "open-hand" {
			capacity := 1
			if modern {
				mod, _ := ability.Modifier(r.Scores.WIS)
				capacity = max(1, mod)
			}
			add("wholeness-of-body", "Wholeness of Body", int64(capacity), 0)
		}
	case "rogue":
		if c.Level >= 20 {
			add("stroke-of-luck", "Stroke of Luck", 1, -1)
		}
	case "ranger":
		if modern && c.Level >= 10 {
			mod, _ := ability.Modifier(r.Scores.WIS)
			add("tireless", "Tireless", int64(max(1, mod)), 0)
		}
	case "paladin":
		if !modern && c.Level >= 14 {
			mod, _ := ability.Modifier(r.Scores.CHA)
			add("cleansing-touch", "Cleansing Touch", int64(max(1, mod)), 0)
		}
		if !modern {
			mod, _ := ability.Modifier(r.Scores.CHA)
			add("divine-sense", "Divine Sense", int64(max(1, 1+mod)), 0)
		}
		add("lay-on-hands", "Lay on Hands", int64(5*c.Level), 0)
		if c.Level >= 3 {
			n, short := int64(1), -1
			if modern {
				n, short = 2, 1
				if c.Level >= 11 {
					n = 3
				}
			}
			add("channel-divinity", "Channel Divinity", n, short)
		}
	case "warlock":
		if c.Level >= 6 && c.SubclassID == "fiend" {
			capacity, short := 1, -1
			if modern {
				mod, _ := ability.Modifier(r.Scores.CHA)
				capacity, short = max(1, mod), 0
			}
			add("dark-luck", "Dark One’s Own Luck", int64(capacity), short)
		}
		if modern && c.Level >= 2 {
			add("pact-recovery", "Magical Cunning", 1, 0)
		} else if !modern && c.Level >= 20 {
			add("pact-recovery", "Eldritch Master", 1, 0)
		}
	case "sorcerer":
		if c.Level >= 2 {
			short := 0
			if !modern && c.Level >= 20 {
				short = 4
			}
			add("sorcery-points", "Sorcery Points", int64(c.Level), short)
		}
		if modern {
			add("innate-sorcery", "Innate Sorcery", 2, 0)
			if c.Level >= 5 {
				add("sorcerous-restoration", "Sorcerous Restoration", 1, 0)
			}
		}
	}
	return out
}
