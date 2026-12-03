package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/shape"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterWildShapeUse struct {
	Operation string
	FormID    string                  `json:",omitempty"`
	ReplaceID string                  `json:",omitempty"`
	AttackID  string                  `json:",omitempty"`
	Roll      *StarterActionRollInput `json:",omitempty"`
}

type SheetWildShape struct {
	Forms          []shape.Beast `json:"forms"`
	Known          []string      `json:"known"`
	KnownLimit     int           `json:"knownLimit"`
	ReplaceAllowed bool          `json:"replaceAllowed"`
	Active         *shape.Beast  `json:"active,omitempty"`
	LegacyHP       int           `json:"legacyHp,omitempty"`
	Seconds        wireDecimal   `json:"seconds"`
	Remaining      wireDecimal   `json:"remaining"`
	Unlimited      bool          `json:"unlimited"`
}

func starterActiveBeast(profile ruleset.Ref, s *StarterState) (shape.Beast, error) {
	return shape.Lookup(profile, s.WildShape.Active)
}

func starterWildShapeForcedEnd(s *StarterState) bool {
	return s.Conditions.Status != health.ActiveLife || starterHasCondition(s, "unconscious") ||
		s.Turn.Profile.Edition == ruleset.DnD2024 && starterHasCondition(s, "incapacitated")
}

func reconcileStarterWildShape(s *StarterState) {
	if s.WildShape.Active != "" && starterWildShapeForcedEnd(s) {
		s.WildShape = s.WildShape.Revert()
	}
}

func correctStarterBeastHP(d Document, hp int64) error {
	b, err := starterActiveBeast(d.Profile, d.Starter)
	if err != nil || hp < 0 || hp > int64(b.HP) {
		return fmt.Errorf("invalid beast HP")
	}
	if hp == 0 {
		d.Starter.WildShape = d.Starter.WildShape.Revert()
	} else {
		d.Starter.WildShape.LegacyHP = int(hp)
	}
	return nil
}

func projectStarterWildShape(profile ruleset.Ref, s *StarterState, level int) (*SheetWildShape, error) {
	if level < 2 {
		return nil, nil
	}
	forms, err := shape.Catalog(profile)
	if err != nil {
		return nil, err
	}
	v := &SheetWildShape{Known: slices.Clone(s.WildShape.Known), KnownLimit: shape.KnownLimit(profile, level),
		ReplaceAllowed: s.WildShape.ReplaceAllowed, Seconds: wireDecimal(s.WildShape.Seconds), LegacyHP: s.WildShape.LegacyHP,
		Remaining: wireDecimal(s.Remaining[starterWildShapePool]), Unlimited: profile.Edition == ruleset.DnD2014 && level >= 20}
	for _, b := range forms {
		if shape.Eligible(profile, level, b) {
			v.Forms = append(v.Forms, b)
		}
		if b.ID == s.WildShape.Active {
			v.Active = &b
		}
	}
	return v, nil
}

func ApplyStarterWildShape(d Document, use StarterWildShapeUse, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	level := starterClassLevels(v.Build.Preview.Starter.Preview)["druid"]
	if level < 2 || !starterCanAct(s) {
		return Document{}, action.BlockIneligible
	}
	modern := next.Profile.Edition == ruleset.DnD2024
	if (use.Operation != "attack" && use.Operation != "use_action" && use.AttackID != "") || use.Operation != "attack" && use.Roll != nil || use.Operation != "learn" && use.ReplaceID != "" {
		return Document{}, fmt.Errorf("unexpected form use fields")
	}
	switch use.Operation {
	case "learn":
		if s.Turn.Mode != action.Untracked {
			return Document{}, fmt.Errorf("learn forms outside tracked combat")
		}
		s.WildShape, err = s.WildShape.Learn(next.Profile, level, use.FormID, use.ReplaceID)
	case "enter":
		cost := action.Main
		if modern {
			cost = action.Bonus
		}
		unlimited := !modern && level >= 20
		if !unlimited && s.Remaining[starterWildShapePool] < 1 {
			return Document{}, fmt.Errorf("no Wild Shape uses")
		}
		state, temporary, e := s.WildShape.Enter(next.Profile, level, use.FormID)
		if e != nil {
			return Document{}, e
		}
		s.Turn, _, err = action.Apply(s.Turn, nil, action.Use{Cost: cost, Eligible: true})
		if err != nil {
			return Document{}, err
		}
		s.WildShape = state
		if !unlimited {
			s.Remaining[starterWildShapePool]--
		}
		if int64(temporary) > s.TemporaryHP {
			if starterSelfSpellActive(s, "false-life") {
				if e := advanceStarterEffect(s, lifecycle.ManualEnd, starterFalseLifeID, 0); e != nil {
					return Document{}, e
				}
			}
			s.TemporaryHP = int64(temporary)
		}
	case "revert":
		if s.WildShape.Active == "" || use.FormID != "" {
			return Document{}, fmt.Errorf("no active form to revert")
		}
		s.Turn, _, err = action.Apply(s.Turn, nil, action.Use{Cost: action.Bonus, Eligible: true})
		s.WildShape = s.WildShape.Revert()
	case "use_action":
		if use.FormID != "" || s.WildShape.Active == "" {
			return Document{}, fmt.Errorf("active form required")
		}
		b, e := starterActiveBeast(next.Profile, s)
		if e != nil {
			return Document{}, e
		}
		i := slices.IndexFunc(b.Actions, func(a shape.Action) bool { return a.ID == use.AttackID })
		if i < 0 {
			return Document{}, fmt.Errorf("unknown beast action")
		}
		var cost action.Cost
		switch b.Actions[i].Timing {
		case "ACTION":
			cost = action.Main
		case "BONUS_ACTION":
			cost = action.Bonus
		case "REACTION":
			cost = action.Reaction
		default:
			return Document{}, fmt.Errorf("unsupported beast action timing")
		}
		// The player confirms external prerequisites and limited-use availability.
		// No target state or multiattack sequence is created.
		s.Turn, _, err = action.Apply(s.Turn, nil, action.Use{Cost: cost, Eligible: true, ReactionConfirmed: cost == action.Reaction})
	case "attack":
		if use.FormID != "" || s.WildShape.Active == "" {
			return Document{}, fmt.Errorf("active form required")
		}
		b, e := starterActiveBeast(next.Profile, s)
		if e != nil {
			return Document{}, e
		}
		i := slices.IndexFunc(b.Actions, func(a shape.Action) bool { return a.ID == use.AttackID })
		if i < 0 || b.Actions[i].Timing != "ACTION" || b.Actions[i].AttackBonus == nil || b.Actions[i].Damage == nil {
			return Document{}, fmt.Errorf("manual beast action")
		}
		a := b.Actions[i]
		c := damage.Component{Type: damage.Type(a.Damage.Type), Flat: a.Damage.Flat}
		if a.Damage.Count > 0 {
			c.Dice = &dice.Pool{Count: a.Damage.Count, Sides: a.Damage.Sides}
		}
		def := StarterCustomAction{ID: a.ID, Name: b.Name + ": " + a.Name, Cost: action.Main,
			Resolution: &StarterActionResolution{Mode: "attack", Flat: *a.AttackBonus, Damage: damage.Formula{c}}}
		if err := validateStarterActionResolution(def.Resolution); err != nil {
			return Document{}, err
		}
		s.Turn, _, err = action.Apply(s.Turn, nil, action.Use{Cost: action.Main, Eligible: true})
		if err == nil {
			err = resolveStarterCustomAction(next, def, use.Roll, rng)
		}
	default:
		return Document{}, fmt.Errorf("unknown Wild Shape operation")
	}
	if err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

// Keep mental abilities and personal proficiency. Beast skill/save
// proficiency is used when it gives a better result with the effective stat.
func starterWildShapeCheck(profile ruleset.Ref, s *StarterState, q check.Request, r check.Result) check.Result {
	if s.WildShape.Active == "" {
		return r
	}
	b, err := starterActiveBeast(profile, s)
	if err != nil {
		return r
	}
	idx := slices.Index([]check.Stat{check.STR, check.DEX, check.CON, check.INT, check.WIS, check.CHA}, r.Stat)
	if idx < 0 {
		return r
	}
	beastMod, _ := ability.Modifier(b.Scores[idx])
	r.Contributions = slices.Clone(r.Contributions)
	abilityMod, proficiency := int64(0), int64(0)
	for i, c := range r.Contributions {
		if c.ID == "ability" {
			abilityMod = c.Value
			if idx < 3 {
				abilityMod = int64(beastMod)
				r.Total += abilityMod - c.Value
				r.Contributions[i].Value = abilityMod
			}
		}
		if c.ID == "proficiency" {
			proficiency = c.Value
		}
	}
	var raw int
	var ok bool
	if q.Kind == check.SkillCheck {
		raw, ok = b.Skills[string(q.Skill)]
	} else if q.Kind == check.SavingThrow {
		raw, ok = b.Saves[string(r.Stat)]
	}
	if ok {
		// Beast skill totals are printed using their default stat, even
		// when this particular check uses an alternate ability.
		printedMod := beastMod
		if q.Kind == check.SkillCheck {
			if stat, err := check.DefaultStat(q.Skill); err == nil {
				if at := slices.Index([]check.Stat{check.STR, check.DEX, check.CON, check.INT, check.WIS, check.CHA}, stat); at >= 0 {
					printedMod, _ = ability.Modifier(b.Scores[at])
				}
			}
		}
		bonus := int64(raw - printedMod)
		if bonus > proficiency {
			delta := bonus - proficiency
			r.Total += delta
			r.Contributions = append(r.Contributions, check.Contribution{ID: "class:druid:wild-shape:proficiency", Name: "Wild Shape", Value: delta})
		}
	}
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

func starterWildShapeCatalogBlocked(s *StarterState, id string) bool {
	return s.WildShape.Active != "" && (id == "unarmed-str" || strings.HasPrefix(id, "monk-unarmed-") || strings.HasPrefix(id, "monk-bonus-") || strings.HasPrefix(id, "monk-flurry"))
}
