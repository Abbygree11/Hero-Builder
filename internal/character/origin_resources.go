package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/proficiency"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const StonecunningPoolID = "origin:dwarf:stonecunning"
const MagicInitiatePoolID = magic.MagicInitiatePoolID
const RelentlessEndurancePoolID = "origin:half-orc:relentless-endurance"
const OrcEndurancePoolID = "origin:orc:relentless-endurance"

func starterOriginPools(o origin.Result, level int) ([]resource.Recoverable, error) {
	if o.Profile.Edition != ruleset.DnD2014 && (o.Profile.Edition != ruleset.DnD2024 || o.CatalogVersion != "v2") {
		return nil, nil
	}
	pb, err := proficiency.Bonus(level)
	if err != nil {
		return nil, err
	}
	var out []resource.Recoverable
	add := func(id, source, name string, capacity int64, short ...bool) {
		out = append(out, resource.Recoverable{
			Pool: resource.Pool{
				Definition: resource.Definition{ID: id, SourceID: source, Name: name, Kind: resource.Custom},
				State:      resource.State{Capacity: capacity, Remaining: capacity},
			},
			Rules: []resource.RecoveryRule{{Event: resource.LongRest, Mode: resource.FullRecovery}},
		})
		if len(short) != 0 && short[0] {
			out[len(out)-1].Rules = append(out[len(out)-1].Rules, resource.RecoveryRule{Event: resource.ShortRest, Mode: resource.FullRecovery})
		}
	}
	for _, e := range o.Entitlements {
		switch {
		case e.Grant.Kind == origin.Feature && e.Grant.Target == "breath-weapon-2014":
			add("origin:dragonborn:breath", e.SourceID, "Breath Weapon", 1, true)
		case e.Grant.Kind == origin.Feature && e.Grant.Target == "breath-weapon-2024":
			add("origin:dragonborn:breath", e.SourceID, "Breath Weapon", int64(pb))
		case e.Grant.Kind == origin.Feature && e.Grant.Target == "adrenaline-rush":
			add("origin:orc:adrenaline-rush", e.SourceID, "Adrenaline Rush", int64(pb), true)
		case e.Grant.Kind == origin.Feature && e.Grant.Target == "draconic-flight":
			add("origin:dragonborn:draconic-flight", e.SourceID, "Draconic Flight", 1)
		case e.Grant.Kind == origin.Feature && e.Grant.Target == "large-form":
			add("origin:goliath:large-form", e.SourceID, "Large Form", 1)
		case e.Grant.Kind == origin.Feature && strings.HasPrefix(e.Grant.Target, "giant-boon-"):
			add("origin:goliath:"+e.Grant.Target, e.SourceID, "Giant Ancestry", int64(pb))
		case e.Grant.Kind == origin.Feature && e.Grant.Target == "forest-gnome-magic":
			add("origin:gnome:speak-with-animals", e.SourceID, "Speak with Animals", int64(pb))
		case o.Profile.Edition == ruleset.DnD2014 && e.Grant.Kind == origin.Feature && e.Grant.Target == "relentless-endurance-2014":
			add(RelentlessEndurancePoolID, e.SourceID, "Relentless Endurance", 1)
		case o.Profile.Edition == ruleset.DnD2024 && e.Grant.Kind == origin.Feature && e.Grant.Target == "relentless-endurance-2024":
			add(OrcEndurancePoolID, e.SourceID, "Relentless Endurance", 1)
		case o.Profile.Edition == ruleset.DnD2024 && e.Grant.Kind == origin.Resource && e.Grant.Target == "stonecunning-2024":
			add(StonecunningPoolID, e.SourceID, "Stonecunning", int64(pb))
		case o.Profile.Edition == ruleset.DnD2024 && e.Grant.Kind == origin.Feat && strings.HasPrefix(e.Grant.Target, "human-magic-initiate-"):
			add("origin:"+e.Grant.Target, e.SourceID, "Magic Initiate ("+strings.TrimPrefix(e.Grant.Target, "human-magic-initiate-")+")", 1)
		case o.Profile.Edition == ruleset.DnD2024 && e.Grant.Kind == origin.Feat && (e.Grant.Target == "magic-initiate-cleric" || e.Grant.Target == "magic-initiate-wizard"):
			add(MagicInitiatePoolID, e.SourceID, "Magic Initiate", 1)
		}
	}
	return out, nil
}

const StonecunningEffectID = "origin:dwarf:stonecunning:active"

// SavedStonecunningResult is one candidate for the existing build, action
// budget and lifecycle state. The caller must commit them together.
type SavedStonecunningResult struct {
	Build     SavedStarterBuild
	Turn      action.State
	Lifecycle lifecycle.State
}

// UseSavedStonecunning spends one use and a bonus action. Reuse refreshes the
// same effect rather than granting stacked senses. The clock is explicit game
// time; no wall clock, terrain position or permanent tremorsense is inferred.
func UseSavedStonecunning(s SavedStarterBuild, turn action.State, clock lifecycle.State, eligible bool) (SavedStonecunningResult, error) {
	view, err := RestoreStarterBuild(s)
	if err != nil {
		return SavedStonecunningResult{}, err
	}
	if turn.Profile != s.Draft.Progression.Profile || turn.Profile.Edition != ruleset.DnD2024 {
		return SavedStonecunningResult{}, fmt.Errorf("stonecunning profile mismatch")
	}
	if err := clock.Validate(); err != nil {
		return SavedStonecunningResult{}, err
	}
	session := copySession(view.Preview.Starter.Session)
	source := ""
	for _, p := range session.Resources {
		if p.Pool.Definition.ID == StonecunningPoolID {
			source = p.Pool.Definition.SourceID
		}
	}
	if source == "" {
		return SavedStonecunningResult{}, fmt.Errorf("stonecunning unavailable")
	}
	next, pools, err := action.Apply(turn, session.Resources, action.Use{
		Cost:      action.Bonus,
		Eligible:  eligible && view.Conditions.Status == health.ActiveLife,
		Resources: []action.ResourceCost{{PoolID: StonecunningPoolID, Amount: 1}},
	})
	if err != nil {
		return SavedStonecunningResult{}, err
	}
	e := lifecycle.Effect{ID: StonecunningEffectID, SourceID: source, Triggers: []lifecycle.Trigger{{Kind: lifecycle.GameSeconds, Remaining: 600}}}
	active := slices.Clone(clock.Active)
	found := false
	for i := range active {
		active[i].Triggers = slices.Clone(active[i].Triggers)
		if active[i].ID == e.ID {
			if active[i].SourceID != source || !validStonecunningEffect(active[i]) {
				return SavedStonecunningResult{}, fmt.Errorf("invalid existing stonecunning effect")
			}
			active[i], found = e, true
		}
	}
	if !found {
		active = append(active, e)
	}
	clock.Active = active
	if err := clock.Validate(); err != nil {
		return SavedStonecunningResult{}, err
	}
	session.Resources = pools
	build, err := s.capture(s.Draft, session, view.Conditions)
	if err != nil {
		return SavedStonecunningResult{}, err
	}
	return SavedStonecunningResult{Build: build, Turn: next, Lifecycle: clock}, nil
}

func validStonecunningEffect(e lifecycle.Effect) bool {
	return len(e.Triggers) == 1 && e.Triggers[0].Kind == lifecycle.GameSeconds && e.Triggers[0].Key == "" && e.Triggers[0].Remaining > 0 && e.Triggers[0].Remaining <= 600
}

// StonecunningRange derives a conditional sense from the active lifecycle
// instance and trusted terrain context. Stone contact is required; ordinary
// line of sight and perception of a particular target are not implied.
func StonecunningRange(s SavedStarterBuild, clock lifecycle.State, onStone bool) (int, error) {
	view, err := RestoreStarterBuild(s)
	if err != nil {
		return 0, err
	}
	if err := clock.Validate(); err != nil {
		return 0, err
	}
	for _, e := range clock.Active {
		if e.ID != StonecunningEffectID {
			continue
		}
		for _, p := range view.Preview.Starter.Session.Resources {
			if p.Pool.Definition.ID == StonecunningPoolID && p.Pool.Definition.SourceID == e.SourceID && validStonecunningEffect(e) {
				if onStone && view.Conditions.Status == health.ActiveLife {
					return 60, nil
				}
				return 0, nil
			}
		}
		return 0, fmt.Errorf("unavailable stonecunning effect")
	}
	return 0, nil
}
