package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

// StarterCustomAction is a reusable item ability, separate from a normal
// weapon attack. External effects are confirmed at the table.
type StarterCustomAction struct {
	ID              string                   `json:"id"`
	Name            string                   `json:"name"`
	Cost            action.Cost              `json:"cost"`
	Charges         int                      `json:"charges"`
	Consume         bool                     `json:"consume"`
	DurationSeconds int64                    `json:"durationSeconds"`
	Modifiers       []StarterItemModifier    `json:"modifiers,omitempty"`
	Resolution      *StarterActionResolution `json:"resolution,omitempty"`
	Expiration      *StarterEffectExpiration `json:"expiration,omitempty"`
	EffectGroup     string                   `json:"effectGroup,omitempty"`
}

type StarterCustomActionUse struct {
	InstanceID string
	ActionID   string
	Roll       *StarterActionRollInput `json:",omitempty"`
}

// Effects hold an immutable activation snapshot so editing, removing or
// consuming the source does not silently change a running effect.
type StarterCustomEffect struct {
	Name            string                   `json:"name"`
	DurationSeconds int64                    `json:"durationSeconds"`
	Modifiers       []StarterItemModifier    `json:"modifiers"`
	Expiration      *StarterEffectExpiration `json:"expiration,omitempty"`
	Group           string                   `json:"group,omitempty"`
}

func validateStarterCustomActionDefinitions(kind inventory.Kind, charges *StarterCustomChargeRule, defs []StarterCustomAction) error {
	if len(defs) > 8 {
		return fmt.Errorf("too many custom item actions")
	}
	seen := map[string]bool{}
	for _, def := range defs {
		if !lifecycleID(def.ID) || len(def.ID) > 48 || strings.Contains(def.ID, ":") || seen[def.ID] ||
			def.Name == "" || strings.TrimSpace(def.Name) != def.Name || len(def.Name) > 128 ||
			def.Charges < 0 || def.Charges > 0 && (charges == nil || def.Charges > charges.MaxSpend) ||
			def.Consume && kind != inventory.Consumable {
			return fmt.Errorf("invalid custom item action")
		}
		seen[def.ID] = true
		switch def.Cost {
		case action.Main, action.Bonus, action.Reaction, action.Free:
		default:
			return fmt.Errorf("invalid custom item action cost")
		}
		if err := validateStarterEffectDefinition(def.DurationSeconds, def.Expiration, def.EffectGroup, def.Modifiers); err != nil {
			return fmt.Errorf("invalid custom item action duration")
		}
		if err := validateStarterActionResolution(def.Resolution); err != nil {
			return err
		}
		if err := validateStarterItemModifiers(def.Modifiers); err != nil {
			return err
		}
	}
	return nil
}

func setStarterCustomActions(s *StarterState, id string, defs []StarterCustomAction) {
	if len(defs) == 0 {
		delete(s.CustomItemActions, id)
		if len(s.CustomItemActions) == 0 {
			s.CustomItemActions = nil
		}
		return
	}
	if s.CustomItemActions == nil {
		s.CustomItemActions = make(map[string][]StarterCustomAction)
	}
	s.CustomItemActions[id] = cloneStarterActionDefinitions(defs)
}

func cloneStarterActionDefinitions(defs []StarterCustomAction) []StarterCustomAction {
	copy := slices.Clone(defs)
	for i := range copy {
		copy[i].Modifiers = cloneStarterItemModifiers(copy[i].Modifiers)
		copy[i].Resolution = cloneStarterActionResolution(copy[i].Resolution)
		copy[i].Expiration = cloneStarterExpiration(copy[i].Expiration)
	}
	return copy
}

func validateStarterCustomActions(s *StarterState) error {
	count := 0
	for _, item := range s.Items {
		defs, ok := s.CustomItemActions[item.ID]
		if !ok {
			continue
		}
		count++
		var charges *StarterCustomChargeRule
		if c, ok := s.CustomItemCharges[item.ID]; ok {
			charges = &c
		}
		if item.Origin != nil || len(defs) == 0 || validateStarterCustomActionDefinitions(item.Details.Kind, charges, defs) != nil {
			return fmt.Errorf("invalid owned custom item actions")
		}
	}
	if len(s.CustomItemActions) != count {
		return fmt.Errorf("orphan custom item actions")
	}
	return nil
}

const starterCustomEffectPrefix = "custom-effect:"

func validateStarterCustomEffects(s *StarterState) error {
	count := 0
	groups := map[string]bool{}
	for _, e := range s.Lifecycle.Active {
		def, ok := s.CustomEffects[e.ID]
		if !ok {
			continue
		}
		count++
		raw, prefix := strings.CutPrefix(e.ID, starterCustomEffectPrefix)
		itemID, actionID, split := strings.Cut(raw, ":")
		if split && (itemID == "acquired" || itemID == "personal" || itemID == "catalog") {
			hexID, rest, ok := strings.Cut(actionID, ":")
			itemID, actionID, split = itemID+":"+hexID, rest, ok
		}
		if !prefix || !split || !(validStarterActionSource(itemID) || validStarterCatalogSource(itemID)) || !lifecycleID(actionID) || len(actionID) > 48 || strings.Contains(actionID, ":") || e.SourceID != e.ID ||
			def.Name == "" || strings.TrimSpace(def.Name) != def.Name || len(def.Name) > 128 ||
			len(def.Modifiers) == 0 || validateStarterEffectDefinition(def.DurationSeconds, def.Expiration, def.Group, def.Modifiers) != nil ||
			!validStarterEffectTriggers(s, e, def) || def.Group != "" && groups[def.Group] ||
			validateStarterItemModifiers(def.Modifiers) != nil {
			return fmt.Errorf("invalid active custom item effect")
		}
		if def.Group != "" {
			groups[def.Group] = true
		}
	}
	if len(s.CustomEffects) != count || count > 0 && s.Conditions.Status == health.TerminalLife {
		return fmt.Errorf("orphan custom item effect")
	}
	return nil
}

func useStarterCustomAction(next Document, use StarterCustomActionUse, rng roll.RNG) (Document, error) {
	s := next.Starter
	if !starterCanAct(s) {
		return Document{}, action.BlockIneligible
	}
	at := slices.IndexFunc(s.Items, func(item inventory.Instance) bool { return item.ID == use.InstanceID && item.Origin == nil })
	if at < 0 {
		return Document{}, fmt.Errorf("custom item not owned")
	}
	item := s.Items[at]
	if item.Details.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, item.ID) {
		return Document{}, fmt.Errorf("custom item is not attuned")
	}
	defs := s.CustomItemActions[item.ID]
	i := slices.IndexFunc(defs, func(a StarterCustomAction) bool { return a.ID == use.ActionID })
	if i < 0 {
		return Document{}, fmt.Errorf("unknown custom item action")
	}
	def := defs[i]
	if def.Charges > s.ItemCharges[item.ID] {
		return Document{}, fmt.Errorf("not enough item charges")
	}
	if err := executeStarterActionCore(next, item.ID, def, use.Roll, rng); err != nil {
		return Document{}, err
	}
	if def.Charges > 0 {
		s.ItemCharges[item.ID] -= def.Charges
	}
	if def.Consume {
		s.Items = slices.Delete(s.Items, at, at+1)
		delete(s.CustomItemModifiers, item.ID)
		setStarterCustomActions(s, item.ID, nil)
		deleteStarterItemCharges(s, item.ID)
		removeStarterContainerLinks(s, item.ID)
		removeActiveStarterMagic(s, item.ID)
		s.AttunedItemIDs = slices.DeleteFunc(s.AttunedItemIDs, func(id string) bool { return id == item.ID })
		if len(s.AttunedItemIDs) == 0 {
			s.AttunedItemIDs = nil
		}
		if len(s.Items) == 0 {
			s.Items = nil
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func EndStarterCustomEffect(d Document, id string) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if _, ok := next.Starter.CustomEffects[id]; !ok {
		return Document{}, fmt.Errorf("unknown active custom item effect")
	}
	if err := advanceStarterEffect(next.Starter, lifecycle.ManualEnd, id, 0); err != nil {
		return Document{}, err
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

// All owned ability sources share the same action budget, roll resolution
// and lifecycle. Callers verify ownership and balances before this step.
func executeStarterActionCore(d Document, source string, def StarterCustomAction, input *StarterActionRollInput, rng roll.RNG) error {
	s := d.Starter
	if !starterCanAct(s) {
		return action.BlockIneligible
	}
	turn := s.Turn
	cost := def.Cost
	var err error
	if cost == action.AttackPart {
		if turn.Mode == action.Untracked {
			cost = action.Free
		} else if turn.CanBeginMain() {
			turn, _, err = action.Apply(turn, nil, action.Use{Cost: action.BeginAttack, Eligible: true})
			if err != nil {
				return err
			}
		}
	}
	turn, _, err = action.Apply(turn, nil, action.Use{Cost: cost, Eligible: true, ReactionConfirmed: cost == action.Reaction})
	if err != nil {
		return err
	}
	if def.Resolution != nil && def.Resolution.Mode == "attack" {
		if err := endStarterTranquility(s); err != nil {
			return err
		}
	}
	if err := resolveStarterCustomActionContext(d, def, input, rng, strings.HasPrefix(source, "catalog:") && starterUnarmedAction(strings.TrimPrefix(source, "catalog:"))); err != nil {
		return err
	}
	if def.Resolution != nil && def.Resolution.Mode == "attack" {
		consumeStarterSteadyAim(s)
	}
	if len(def.Modifiers) > 0 {
		if err := startStarterCustomEffect(d, source, def); err != nil {
			return err
		}
	}
	s.Turn = turn
	return nil
}
