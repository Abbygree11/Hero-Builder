package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func projectMagicInitiate(p *StarterChoicePreview, choices *magic.MagicInitiateChoices, changes []magic.MagicInitiateChange, level int) error {
	list := ""
	for _, e := range p.Starter.Preview.Origin.Entitlements {
		if e.Grant.Kind != origin.Feat {
			continue
		}
		switch e.Grant.Target {
		case "magic-initiate-cleric":
			list = "cleric"
		case "magic-initiate-wizard":
			list = "wizard"
		}
	}
	if list == "" {
		if choices != nil || len(changes) != 0 {
			return fmt.Errorf("magic initiate not granted")
		}
		return refreshOriginSpells(p)
	}
	p.MissingMagicInitiate = choices == nil
	if choices == nil {
		if len(changes) != 0 {
			return fmt.Errorf("magic initiate changes require initial choices")
		}
		return refreshOriginSpells(p)
	}
	if p.Starter.Preview.Origin.CatalogVersion != "v2" {
		return fmt.Errorf("magic initiate requires explicitly selected origin v2")
	}
	a, err := magic.ReplayMagicInitiate(p.Starter.Preview.Progression.Profile, list, *choices, changes, level)
	if err != nil {
		return err
	}
	p.MagicInitiate = &a
	return refreshOriginSpells(p)
}

func starterMagicInitiates(p StarterChoicePreview) []magic.MagicInitiateAcquisition {
	out := slices.Clone(p.Starter.Preview.Progression.MagicInitiates)
	if p.MagicInitiate != nil {
		out = append(out, *p.MagicInitiate)
	}
	if p.HumanMagicInitiate != nil {
		out = append(out, *p.HumanMagicInitiate)
	}
	return out
}

func starterMagicInitiateForAccess(p StarterChoicePreview, accessID string) (magic.MagicInitiateAcquisition, bool) {
	for _, a := range starterMagicInitiates(p) {
		for _, access := range a.Selection.Access {
			if access.ID == accessID {
				return a, true
			}
		}
	}
	return magic.MagicInitiateAcquisition{}, false
}

func initiateModifier(p StarterChoicePreview) (int, error) {
	if p.MagicInitiate == nil {
		return 0, fmt.Errorf("missing magic initiate choice")
	}
	return initiateAbilityModifier(p, p.MagicInitiate.Ability)
}

func initiateAbilityModifier(p StarterChoicePreview, stat check.Stat) (int, error) {
	scores := p.Starter.Preview.Snapshot.Abilities.Scores
	switch stat {
	case check.INT:
		return ability.Modifier(scores.INT)
	case check.WIS:
		return ability.Modifier(scores.WIS)
	case check.CHA:
		return ability.Modifier(scores.CHA)
	default:
		return 0, fmt.Errorf("invalid magic initiate ability")
	}
}

func refreshOriginSpells(p *StarterChoicePreview) error {
	p.OriginSpells = nil
	var slots []resource.Recoverable
	for _, r := range p.Starter.Session.Resources {
		if r.Pool.Definition.Kind == resource.SpellSlot || r.Pool.Definition.Kind == resource.PactSlot {
			slots = append(slots, r)
		}
	}
	slots = appendStarterCreatedPools(slots, p.createdSlots)
	for _, a := range starterMagicInitiates(*p) {
		modifier, err := initiateAbilityModifier(*p, a.Ability)
		if err != nil {
			return err
		}
		remaining := int64(-1)
		for _, r := range p.Starter.Session.Resources {
			if r.Pool.Definition.ID == a.PoolID {
				remaining = r.Pool.State.Remaining
			}
		}
		views, err := magic.PreviewMagicInitiate(a, p.Starter.Preview.Progression.Classes, slots, modifier, remaining, true)
		if err != nil {
			return err
		}
		p.OriginSpells = append(p.OriginSpells, views...)
	}
	return nil
}

// CastSavedMagicInitiate uses the exact background acquisition and the
// current saved resources. Both free and slot casting share the action ledger
// with ordinary class spells. The result is a formula, not applied effects.
func CastSavedMagicInitiate(s SavedStarterBuild, turn action.State, accessID, poolID string, gate action.Gate, quickened ...bool) (SavedStarterCastResult, error) {
	v, err := RestoreStarterBuild(s)
	if err != nil {
		return SavedStarterCastResult{}, err
	}
	p := v.Preview
	a, ok := starterMagicInitiateForAccess(p, accessID)
	if !ok || v.Conditions.Status != health.ActiveLife {
		return SavedStarterCastResult{}, fmt.Errorf("magic initiate unavailable")
	}
	mod, err := initiateAbilityModifier(p, a.Ability)
	if err != nil {
		return SavedStarterCastResult{}, err
	}
	session := copySession(p.Starter.Session)
	next, pools, option, err := action.CastMagicInitiate(turn, a, p.Starter.Preview.Progression.Classes, appendStarterCreatedPools(session.Resources, s.createdSlots), mod, accessID, poolID, gate.Eligible, gate.ReactionConfirmed, quickened...)
	if err != nil {
		return SavedStarterCastResult{}, err
	}
	s.createdSlots = captureStarterCreatedSlots(pools)
	session.Resources = slices.DeleteFunc(pools, func(pool resource.Recoverable) bool {
		return magic.CreatedSlotLevel(pool.Pool.Definition.ID) > 0
	})
	build, err := s.capture(s.Draft, session, v.Conditions)
	if err != nil {
		return SavedStarterCastResult{}, err
	}
	return SavedStarterCastResult{Build: build, Turn: next, Option: option}, nil
}

func projectHumanMagicInitiate(p *StarterChoicePreview, choices *magic.MagicInitiateChoices, s progression.Selection) error {
	list := ""
	for _, e := range p.Starter.Preview.Origin.Entitlements {
		if e.Grant.Kind == origin.Feat && strings.HasPrefix(e.Grant.Target, "human-magic-initiate-") {
			list = strings.TrimPrefix(e.Grant.Target, "human-magic-initiate-")
		}
	}
	var exchanges []magic.MagicInitiateExchange
	for _, step := range s.Steps {
		for _, change := range step.MagicExchanges {
			if strings.HasPrefix(change.PoolID, magic.HumanMagicInitiatePrefix) {
				if list == "" || change.PoolID != magic.HumanMagicInitiatePrefix+list {
					return fmt.Errorf("human magic initiate not acquired")
				}
				exchanges = append(exchanges, change)
			}
		}
	}
	if list == "" {
		if choices != nil {
			return fmt.Errorf("human magic initiate not granted")
		}
		return nil
	}
	if choices == nil {
		if len(exchanges) != 0 {
			return fmt.Errorf("human magic initiate choice missing")
		}
		p.MissingMagicInitiate = true
		return nil
	}
	a, err := magic.ResolveHumanMagicInitiate(s.Profile, list, *choices)
	if err != nil {
		return err
	}
	for _, change := range exchanges {
		a, err = magic.ExchangeMagicInitiate(a, change.From, change.To)
		if err != nil {
			return err
		}
	}
	p.HumanMagicInitiate = &a
	return refreshOriginSpells(p)
}
