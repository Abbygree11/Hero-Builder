package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/exhaustion"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Resolve on the actual edition, never store a second editable copy of penalties.
func starterExhaustion(profile ruleset.Ref, c Conditions) (exhaustion.Result, error) {
	policy, err := exhaustion.PolicyForProfile(profile)
	if err != nil {
		return exhaustion.Result{}, err
	}
	return exhaustion.Resolve(policy, c.Exhaustion)
}

// Apply once to a freshly reconstructed session, after equipment modifiers.
// The unconditioned level history and item sources remain authoritative.
func applyStarterExhaustion(s *StarterSession, c Conditions) error {
	if c.Exhaustion == 0 {
		return nil
	}
	x, err := starterExhaustion(s.Preview.Progression.Profile, c)
	if err != nil {
		return err
	}
	if x.Impact.Terminal && c.Status != health.TerminalLife {
		return fmt.Errorf("terminal exhaustion requires terminal life state")
	}
	if x.Impact.HalveMaximumHP {
		hp := max(int64(1), s.Session.HP.Maximum/2)
		s.Session.HP.Maximum = hp
		s.Session.HP.Current = min(s.Session.HP.Current, hp)
		s.Preview.Snapshot.HP.Maximum = hp
	}
	return nil
}

func starterExhaustionCheckDisadvantage(x exhaustion.Result, kind check.Kind) bool {
	if kind == check.SavingThrow {
		return x.Impact.SaveDisadvantage
	}
	return x.Impact.CheckDisadvantage
}

func appendStarterExhaustionTerm(terms []roll.Term, x exhaustion.Result) []roll.Term {
	if x.Impact.D20Penalty == 0 {
		return terms
	}
	return append(terms, roll.Term{ID: "exhaustion", Name: "Exhaustion", Flat: x.Impact.D20Penalty})
}

// SetStarterExhaustion records a player-confirmed change. Reducing the
// penalty does not heal, and reaching six uses the shared terminal cleanup.
func SetStarterExhaustion(d Document, level int) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if err := changeStarterExhaustion(next, level); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

// Internal transition for rule-driven changes on an isolated candidate.
func changeStarterExhaustion(next Document, level int) error {
	s := next.Starter
	if level < 0 || level > 6 || level == s.Conditions.Exhaustion || s.Conditions.Status == health.TerminalLife {
		return fmt.Errorf("invalid exhaustion change")
	}
	s.Conditions.Exhaustion = level
	if level == 6 {
		s.CurrentHP, s.TemporaryHP = 0, 0
		s.Conditions.Status = health.TerminalLife
		s.Conditions.Successes, s.Conditions.Failures = 0, 0
		reconcileStarterWildShape(s)
		if err := reconcileStarterConcentration(s); err != nil {
			return err
		}
		if err := cleanupStarterTerminalLife(s); err != nil {
			return err
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return err
	}
	return nil
}
