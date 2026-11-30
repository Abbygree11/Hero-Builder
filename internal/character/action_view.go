package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

type ActionKind string

const (
	CommonAction  ActionKind = "common"
	ItemAction    ActionKind = "item"
	GrantedAction ActionKind = "grant"
	SpellAction   ActionKind = "spell"
)

// ActionKey identifies a row without concatenating potentially ambiguous IDs.
type ActionKey struct {
	Kind     ActionKind
	SourceID string
	ID       string
}

type ActionView struct {
	Key       ActionKey
	Name      string
	Cost      action.Cost
	Distance  int
	Resources []action.ResourceCost
	Available bool
	Reason    action.Block
	Damage    damage.Formula
	Item      *inventory.PreparedAction
	ItemSpec  *inventory.ActionSpec
	Spell     *action.SpellActionView
}

// ActionGrant describes an already authorized capability and resolved price.
// It is not a request from a client or a catalog of all class features.
type ActionGrant struct {
	SourceID string
	ID       string
	Name     string
	Use      action.Use
}

type ItemActionKey struct {
	ItemID   string
	AttackID string
}

// ItemActionContext describes the trusted eligibility and roll adjustments
// of one owned item action. Scores and PB are always taken from the snapshot.
type ItemActionContext struct {
	Gate         action.Gate
	Trained      bool
	Advantage    bool
	Disadvantage bool
	Bonuses      []check.Bonus
	Extra        []roll.Term
	Resources    []action.ResourceCost
}

type ActionViewContext struct {
	Turn             action.State
	Pools            []resource.Recoverable
	CommonEligible   bool
	MovementDistance int
	Items            map[ItemActionKey]ItemActionContext
	Grants           []ActionGrant
	Spells           *magic.SpellSelection
	Classes          []magic.ClassLevel
	Rounding         magic.RoundingPolicy
	SpellGates       map[string]action.Gate
}

type ActionList struct {
	Snapshot Snapshot
	Actions  []ActionView
}

func itemCost(c inventory.ActionCost) (action.Cost, error) {
	switch c {
	case inventory.Action:
		return action.Main, nil
	case inventory.AttackAction:
		return action.AttackPart, nil
	case inventory.BonusAction:
		return action.Bonus, nil
	case inventory.Reaction:
		return action.Reaction, nil
	case inventory.FreeAction:
		return action.Free, nil
	default:
		return "", fmt.Errorf("unknown item action cost")
	}
}

func validViewText(s string, max int) bool {
	return s != "" && strings.TrimSpace(s) == s && len(s) <= max
}

func viewUse(row *ActionView, ctx ActionViewContext, u action.Use) error {
	a, err := action.PreviewUse(ctx.Turn, ctx.Pools, u)
	if err != nil {
		return err
	}
	row.Cost, row.Distance = u.Cost, u.Distance
	row.Resources = slices.Clone(u.Resources)
	row.Available, row.Reason = a.Available, a.Reason
	return nil
}

// BuildActionViews recalculates the numerical snapshot and reads the same
// pure transitions used for spending. It returns a read model only, not a
// permission token. All context grants and gates must be trusted.
func BuildActionViews(in Input, state lifecycle.State, bindings []EffectBinding, ctx ActionViewContext) (ActionList, error) {
	snapshot, err := CalculateWithLifecycle(in, state, bindings)
	if err != nil {
		return ActionList{}, err
	}
	// Validate the full resource set even if every action is blocked.
	if _, err := action.PreviewUse(ctx.Turn, ctx.Pools, action.Use{Cost: action.Free}); err != nil {
		return ActionList{}, err
	}
	if len(ctx.Grants) > 1000 || ctx.MovementDistance < 0 || ctx.MovementDistance > 1000000 {
		return ActionList{}, fmt.Errorf("invalid action view context")
	}
	// Nonmagical capacity comes from the same character calculation. Magic
	// pools are derived and validated by the pinned class layout below.
	seenPools := map[string]bool{}
	for _, p := range ctx.Pools {
		id := p.Pool.Definition.ID
		capacity, exists := snapshot.Capacities[id]
		isMagic := p.Pool.Definition.Kind == resource.SpellSlot || p.Pool.Definition.Kind == resource.PactSlot
		if (!exists && !isMagic) || (exists && capacity != p.Pool.State.Capacity) {
			return ActionList{}, fmt.Errorf("resource capacity differs from snapshot")
		}
		seenPools[id] = true
	}
	for id := range snapshot.Capacities {
		if !seenPools[id] {
			return ActionList{}, fmt.Errorf("missing character resource")
		}
	}
	out := ActionList{Snapshot: snapshot}
	row := ActionView{Key: ActionKey{Kind: CommonAction, ID: "attack"}, Name: "Attack"}
	if err := viewUse(&row, ctx, action.Use{Cost: action.BeginAttack, Eligible: ctx.CommonEligible}); err != nil {
		return ActionList{}, err
	}
	out.Actions = append(out.Actions, row)
	if ctx.MovementDistance > 0 {
		row = ActionView{Key: ActionKey{Kind: CommonAction, ID: "move"}, Name: "Move"}
		if err := viewUse(&row, ctx, action.Use{Cost: action.Move, Distance: ctx.MovementDistance, Eligible: ctx.CommonEligible}); err != nil {
			return ActionList{}, err
		}
		out.Actions = append(out.Actions, row)
	}
	formulas := make(map[ItemActionKey]damage.Formula, len(snapshot.Attacks))
	for _, a := range snapshot.Attacks {
		formulas[ItemActionKey{ItemID: a.ItemID, AttackID: a.AttackID}] = a.Formula
	}
	known := map[ItemActionKey]bool{}
	for _, item := range in.Items {
		for _, a := range item.Details.Attacks {
			key := ItemActionKey{ItemID: item.ID, AttackID: a.ID}
			known[key] = true
			row = ActionView{
				Key: ActionKey{Kind: ItemAction, SourceID: item.ID, ID: a.ID}, Name: a.Name,
				Damage: formulas[key].Clone(),
			}
			if a.Spec == nil {
				if _, present := ctx.Items[key]; present {
					return ActionList{}, fmt.Errorf("context for unspecified item action")
				}
				row.Reason = action.BlockUnspecified
				out.Actions = append(out.Actions, row)
				continue
			}
			// Details.Clone owns a deep copy of the range and requirements.
			for _, copy := range item.Details.Clone().Attacks {
				if copy.ID == a.ID {
					row.ItemSpec = copy.Spec
					break
				}
			}
			cost, err := itemCost(a.Spec.Cost)
			if err != nil {
				return ActionList{}, err
			}
			g, present := ctx.Items[key]
			if present {
				prepared, err := item.PrepareAction(a.ID, inventory.ActionContext{
					Scores: snapshot.Abilities.Scores, Policy: in.Policy, Proficiency: snapshot.Proficiency,
					Trained: g.Trained, Advantage: g.Advantage, Disadvantage: g.Disadvantage, Bonuses: g.Bonuses, Extra: g.Extra,
				})
				if err != nil {
					return ActionList{}, err
				}
				row.Item = &prepared
			}
			if err := viewUse(&row, ctx, action.Use{Cost: cost, Eligible: g.Gate.Eligible, ReactionConfirmed: g.Gate.ReactionConfirmed, Resources: g.Resources}); err != nil {
				return ActionList{}, err
			}
			out.Actions = append(out.Actions, row)
		}
	}
	for key := range ctx.Items {
		if !known[key] {
			return ActionList{}, fmt.Errorf("unknown item action context")
		}
	}
	seen := map[ActionKey]bool{}
	for _, g := range ctx.Grants {
		key := ActionKey{Kind: GrantedAction, SourceID: g.SourceID, ID: g.ID}
		if !validViewText(g.ID, 256) || !validViewText(g.SourceID, 256) || !validViewText(g.Name, 512) || seen[key] {
			return ActionList{}, fmt.Errorf("invalid or duplicate granted action")
		}
		seen[key] = true
		row = ActionView{Key: key, Name: g.Name}
		if err := viewUse(&row, ctx, g.Use); err != nil {
			return ActionList{}, err
		}
		out.Actions = append(out.Actions, row)
	}
	magicPools := make([]resource.Recoverable, 0)
	for _, p := range ctx.Pools {
		if p.Pool.Definition.Kind == resource.SpellSlot || p.Pool.Definition.Kind == resource.PactSlot {
			magicPools = append(magicPools, p)
		}
	}
	if ctx.Spells == nil {
		if len(magicPools) != 0 || len(ctx.Classes) != 0 || len(ctx.SpellGates) != 0 || ctx.Rounding != "" {
			return ActionList{}, fmt.Errorf("missing spell selection")
		}
		return out, nil
	}
	// Prevent an unrelated class layout from changing PB, slot access or
	// cantrip scaling relative to the character's actual level history.
	counts := map[string]int{}
	for _, h := range in.History {
		counts[h.ClassID]++
	}
	for _, c := range ctx.Classes {
		if counts[c.ClassID] != c.Level || c.Level == 0 {
			return ActionList{}, fmt.Errorf("class layout differs from history")
		}
		delete(counts, c.ClassID)
	}
	if len(counts) != 0 {
		return ActionList{}, fmt.Errorf("missing class levels")
	}
	m, err := snapshot.Abilities.Scores.Modifiers(in.Policy)
	if err != nil {
		return ActionList{}, err
	}
	mods := map[check.Stat]int{check.STR: m.STR, check.DEX: m.DEX, check.CON: m.CON, check.INT: m.INT, check.WIS: m.WIS, check.CHA: m.CHA}
	spells, err := action.PreviewSpells(ctx.Turn, *ctx.Spells, ctx.Classes, ctx.Rounding, magicPools, mods, ctx.SpellGates)
	if err != nil {
		return ActionList{}, err
	}
	for _, v := range spells {
		spell := v
		row = ActionView{
			Key: ActionKey{Kind: SpellAction, SourceID: ctx.Spells.CatalogID, ID: v.Definition.ID},
			Name: v.Definition.Name, Cost: v.Cost, Spell: &spell,
		}
		for _, mode := range v.Modes {
			for _, choice := range mode.Choices {
				row.Available = row.Available || choice.Availability.Available
			}
		}
		// Detailed reasons are per source and pool, not guessed from one.
		out.Actions = append(out.Actions, row)
	}
	return out, nil
}
