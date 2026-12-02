package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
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
		return nil
	}
	p.MissingMagicInitiate = choices == nil
	if choices == nil {
		if len(changes) != 0 {
			return fmt.Errorf("magic initiate changes require initial choices")
		}
		return nil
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

func initiateModifier(p StarterChoicePreview) (int, error) {
	if p.MagicInitiate == nil {
		return 0, fmt.Errorf("missing magic initiate choice")
	}
	scores := p.Starter.Preview.Snapshot.Abilities.Scores
	switch p.MagicInitiate.Ability {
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
	if p.MagicInitiate == nil {
		return nil
	}
	modifier, err := initiateModifier(*p)
	if err != nil {
		return err
	}
	remaining := int64(-1)
	var slots []resource.Recoverable
	for _, r := range p.Starter.Session.Resources {
		if r.Pool.Definition.Kind == resource.SpellSlot || r.Pool.Definition.Kind == resource.PactSlot {
			slots = append(slots, r)
		}
		if r.Pool.Definition.ID == MagicInitiatePoolID {
			remaining = r.Pool.State.Remaining
		}
	}
	slots = appendStarterCreatedPools(slots, p.createdSlots)
	p.OriginSpells, err = magic.PreviewMagicInitiate(*p.MagicInitiate, p.Starter.Preview.Progression.Classes, slots, modifier, remaining, true)
	return err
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
	if p.MagicInitiate == nil || v.Conditions.Status != health.ActiveLife {
		return SavedStarterCastResult{}, fmt.Errorf("magic initiate unavailable")
	}
	mod, err := initiateModifier(p)
	if err != nil {
		return SavedStarterCastResult{}, err
	}
	session := copySession(p.Starter.Session)
	next, pools, option, err := action.CastMagicInitiate(turn, *p.MagicInitiate, p.Starter.Preview.Progression.Classes, appendStarterCreatedPools(session.Resources, s.createdSlots), mod, accessID, poolID, gate.Eligible, gate.ReactionConfirmed, quickened...)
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
