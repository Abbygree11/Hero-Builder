package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

// StarterAdvancementPolicies is trusted input, never a public command DTO.
// Every new pool requires an explicit initial balance, including zero.
type StarterAdvancementPolicies struct {
	Resize       ResizePolicies
	NewRemaining map[string]int64
}

type StarterAdvancement struct {
	Selection  progression.Selection
	Preview    ProgressionPreview
	Session    rest.State
	Conditions Conditions
}

// AdvanceStarterSession appends exactly one actual level to the supplied history.
// It recalculates both builds and validates current balances before changing them.
// Identity, revision, level eligibility and persistence belong to the caller.
// No rest is implied, and no existing choice or condition is rewritten.
func AdvanceStarterSession(in Input, d OriginDraft, actual progression.Selection, step progression.Step, current rest.State, conditions Conditions, policies StarterAdvancementPolicies) (StarterAdvancement, error) {
	return advanceStarterSession(in, d, actual, step, current, conditions, policies, nil)
}

func advanceStarterSession(in Input, d OriginDraft, actual progression.Selection, step progression.Step, current rest.State, conditions Conditions, policies StarterAdvancementPolicies, sources []effect.Source) (StarterAdvancement, error) {
	before, err := InitialStarterSession(in, d, actual)
	if err != nil {
		return StarterAdvancement{}, err
	}
	if err := applyStarterRuntimeItemEffects(&before, sources); err != nil {
		return StarterAdvancement{}, err
	}
	if err := applyStarterExhaustion(&before, conditions); err != nil {
		return StarterAdvancement{}, err
	}
	if err := validateStarterSession(current, before.Session); err != nil {
		return StarterAdvancement{}, err
	}
	if err := conditions.Validate(current.HP); err != nil {
		return StarterAdvancement{}, err
	}
	next := actual
	next.MasteryChanges = slices.Clone(actual.MasteryChanges)
	next.Steps = slices.Clone(actual.Steps)
	next.Steps = append(next.Steps, step)
	for i := range next.Steps {
		next.Steps[i].ASI = slices.Clone(next.Steps[i].ASI)
		next.Steps[i].FeatTraining = slices.Clone(next.Steps[i].FeatTraining)
		next.Steps[i].WeaponMastery = slices.Clone(next.Steps[i].WeaponMastery)
		next.Steps[i].Metamagic = slices.Clone(next.Steps[i].Metamagic)
	}
	after, err := InitialStarterSession(in, d, next)
	if err != nil {
		return StarterAdvancement{}, err
	}
	if err := applyStarterRuntimeItemEffects(&after, sources); err != nil {
		return StarterAdvancement{}, err
	}
	if err := applyStarterExhaustion(&after, conditions); err != nil {
		return StarterAdvancement{}, err
	}
	// Seed only newly acquired pools; reconcile existing pools with their actual
	// balances. InitialStarterSession's full balances never replace existing ones.
	seed := copySession(current)
	seed.Resources = slices.DeleteFunc(seed.Resources, func(p resource.Recoverable) bool {
		return starterUnlimitedPoolTransition(before.Preview, after.Preview, p.Pool.Definition.ID)
	})
	seen := map[string]bool{}
	for _, p := range seed.HitDice {
		seen[p.Pool.Definition.ID] = true
	}
	for _, p := range seed.Resources {
		seen[p.Pool.Definition.ID] = true
	}
	used := map[string]bool{}
	initialize := func(p *resource.Pool) error {
		id := p.Definition.ID
		remaining, ok := policies.NewRemaining[id]
		if !ok {
			return fmt.Errorf("missing initial balance: %s", id)
		}
		p.State.Remaining = remaining
		if err := p.Validate(); err != nil {
			return err
		}
		used[id] = true
		return nil
	}
	for _, p := range after.Session.HitDice {
		if !seen[p.Pool.Definition.ID] {
			if err := initialize(&p.Pool); err != nil {
				return StarterAdvancement{}, err
			}
			seed.HitDice = append(seed.HitDice, p)
		}
	}
	for _, p := range after.Session.Resources {
		if !seen[p.Pool.Definition.ID] {
			if err := initialize(&p.Pool); err != nil {
				return StarterAdvancement{}, err
			}
			seed.Resources = append(seed.Resources, p)
		}
	}
	if len(used) != len(policies.NewRemaining) {
		return StarterAdvancement{}, fmt.Errorf("unexpected initial balance")
	}
	plan, err := previewReconcileSnapshot(seed, after.Preview.Snapshot, policies.Resize)
	if err != nil {
		return StarterAdvancement{}, err
	}
	// Return the catalog order even when new spell pools precede old class pools.
	balances := map[string]resource.State{}
	for _, p := range plan.View.After.HitDice {
		balances[p.Pool.Definition.ID] = p.Pool.State
	}
	for _, p := range plan.View.After.Resources {
		balances[p.Pool.Definition.ID] = p.Pool.State
	}
	result := copySession(after.Session)
	result.HP = plan.View.After.HP
	for i := range result.HitDice {
		result.HitDice[i].Pool.State = balances[result.HitDice[i].Pool.Definition.ID]
	}
	for i := range result.Resources {
		result.Resources[i].Pool.State = balances[result.Resources[i].Pool.Definition.ID]
	}
	if err := conditions.Validate(result.HP); err != nil {
		return StarterAdvancement{}, fmt.Errorf("advancement would change life state: %w", err)
	}
	if err := validateStarterSession(result, after.Session); err != nil {
		return StarterAdvancement{}, err
	}
	return StarterAdvancement{Selection: next, Preview: after.Preview, Session: result, Conditions: conditions}, nil
}
