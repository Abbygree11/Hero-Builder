package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

// Personal definitions are explicitly user-authored, not a grant from a
// class catalog. Capacity is derived from permanent character level and PB;
// spent uses survive edits and advancement. No fake inventory is involved.
type StarterPersonalAbilityGroup struct {
	Name           string                `json:"name"`
	Base           int                   `json:"base"`
	PerLevel       int                   `json:"perLevel"`
	LevelClassID   string                `json:"levelClassId,omitempty"`
	PerProficiency int                   `json:"perProficiency"`
	Recovery       string                `json:"recovery"`
	Spent          int                   `json:"spent"`
	Actions        []StarterCustomAction `json:"actions"`
}

type StarterPersonalAbilityChange struct {
	ID     string                       `json:"ID"`
	Save   *StarterPersonalAbilityGroup `json:",omitempty"`
	Remove bool                         `json:"Remove"`
	Use    *StarterPersonalAbilityUse   `json:",omitempty"`
}

type StarterPersonalAbilityUse struct {
	ActionID string                  `json:"ActionID"`
	Roll     *StarterActionRollInput `json:",omitempty"`
}

type SheetPersonalAbilityGroup struct {
	ID string `json:"id"`

	StarterPersonalAbilityGroup

	Capacity  int `json:"capacity"`
	Remaining int `json:"remaining"`
}

func validStarterPersonalAbilityID(id string) bool {
	return lifecycleID(id) && len(id) <= 48 && !strings.Contains(id, ":")
}

func validStarterActionSource(id string) bool {
	if acquiredStarterID(id) {
		return true
	}
	raw, ok := strings.CutPrefix(id, "personal:")
	return ok && validStarterPersonalAbilityID(raw)
}

func starterClassLevels(p ProgressionPreview) map[string]int {
	out := make(map[string]int, len(p.Progression.Classes))
	for _, c := range p.Progression.Classes {
		out[c.ClassID] = c.Level
	}
	return out
}

func (g StarterPersonalAbilityGroup) capacity(level, proficiency int, classes map[string]int) int {
	if g.LevelClassID != "" {
		level = classes[g.LevelClassID]
	}
	return g.Base + g.PerLevel*level + g.PerProficiency*proficiency
}

func (g StarterPersonalAbilityGroup) maximumCapacity() int {
	return g.Base + g.PerLevel*20 + g.PerProficiency*6
}

func (g StarterPersonalAbilityGroup) validate(level, proficiency int, classes map[string]int) error {
	if g.Name == "" || strings.TrimSpace(g.Name) != g.Name || len(g.Name) > 128 ||
		g.Base < 0 || g.Base > 100 || g.PerLevel < 0 || g.PerLevel > 5 || g.PerProficiency < 0 || g.PerProficiency > 5 ||
		g.LevelClassID != "" && classes[g.LevelClassID] < 1 || g.maximumCapacity() > 100 || g.capacity(level, proficiency, classes) > 100 || g.Spent < 0 || g.Spent > 100 || len(g.Actions) == 0 {
		return fmt.Errorf("invalid personal ability definition")
	}
	switch g.Recovery {
	case "short_rest", "long_rest", "none":
	default:
		return fmt.Errorf("invalid personal recovery")
	}
	// The same action validation forbids consumption on this source type.
	return validateStarterCustomActionDefinitions(inventory.Other, &StarterCustomChargeRule{MaxSpend: g.maximumCapacity()}, g.Actions)
}

func validateStarterPersonalAbilities(s *StarterState, level, proficiency int, classes map[string]int) error {
	if len(s.PersonalAbilities) > 24 {
		return fmt.Errorf("too many personal ability groups")
	}
	for id, g := range s.PersonalAbilities {
		if !validStarterPersonalAbilityID(id) || g.validate(level, proficiency, classes) != nil {
			return fmt.Errorf("invalid personal ability group")
		}
	}
	return nil
}

func sheetPersonalAbilities(s *StarterState, level, proficiency int, classes map[string]int) []SheetPersonalAbilityGroup {
	var ids []string
	for id := range s.PersonalAbilities {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var out []SheetPersonalAbilityGroup
	for _, id := range ids {
		g := s.PersonalAbilities[id]
		capacity := g.capacity(level, proficiency, classes)
		out = append(out, SheetPersonalAbilityGroup{ID: id, StarterPersonalAbilityGroup: g, Capacity: capacity, Remaining: max(0, capacity-g.Spent)})
	}
	return out
}

func recoverStarterPersonalAbilities(s *StarterState, long bool) {
	for id, g := range s.PersonalAbilities {
		if g.Recovery == "short_rest" || long && g.Recovery == "long_rest" {
			g.Spent = 0
			s.PersonalAbilities[id] = g
		}
	}
}

func ApplyStarterPersonalAbility(d Document, c StarterPersonalAbilityChange, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	count := 0
	for _, present := range []bool{c.Save != nil, c.Remove, c.Use != nil} {
		if present {
			count++
		}
	}
	if count != 1 || !validStarterPersonalAbilityID(c.ID) {
		return Document{}, fmt.Errorf("invalid personal ability command")
	}
	g, exists := s.PersonalAbilities[c.ID]
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	snap := v.Build.Preview.Starter.Preview.Snapshot
	classes := starterClassLevels(v.Build.Preview.Starter.Preview)
	if c.Use != nil {
		if !exists || !starterCanAct(s) {
			return Document{}, action.BlockIneligible
		}
		i := slices.IndexFunc(g.Actions, func(a StarterCustomAction) bool { return a.ID == c.Use.ActionID })
		if i < 0 {
			return Document{}, fmt.Errorf("unknown personal ability")
		}
		def := g.Actions[i]
		if def.Charges > max(0, g.capacity(snap.Level, snap.Proficiency, classes)-g.Spent) {
			return Document{}, fmt.Errorf("not enough personal ability uses")
		}
		if err := executeStarterActionCore(next, "personal:"+c.ID, def, c.Use.Roll, rng); err != nil {
			return Document{}, err
		}
		g.Spent += def.Charges
		s.PersonalAbilities[c.ID] = g
	} else {
		if s.Turn.Mode != action.Untracked || s.Conditions.Status != health.ActiveLife {
			return Document{}, fmt.Errorf("personal definition change requires active untracked character")
		}
		if c.Remove {
			if !exists {
				return Document{}, fmt.Errorf("unknown personal ability group")
			}
			delete(s.PersonalAbilities, c.ID)
			if len(s.PersonalAbilities) == 0 {
				s.PersonalAbilities = nil
			}
		} else {
			def := *c.Save
			if def.Spent != 0 {
				return Document{}, fmt.Errorf("cannot set spent balance")
			}
			def.Spent = g.Spent
			if err := def.validate(snap.Level, snap.Proficiency, classes); err != nil {
				return Document{}, err
			}
			if s.PersonalAbilities == nil {
				s.PersonalAbilities = make(map[string]StarterPersonalAbilityGroup)
			}
			def.Actions = cloneStarterActionDefinitions(def.Actions)
			s.PersonalAbilities[c.ID] = def
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}
