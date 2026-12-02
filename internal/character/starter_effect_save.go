package character

import (
	"fmt"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

// A confirmed repeat save belongs to the immutable active effect, not its
// editable source. The player confirms when the tabletop rules permit it.
type StarterEffectSave struct {
	Stat             check.Stat `json:"stat"`
	DC               int        `json:"dc"`
	AgainstCondition string     `json:"againstCondition,omitempty"`
}

type StarterEffectSaveUse struct {
	EffectID     string
	Advantage    bool
	Disadvantage bool
	Flat         int64
	Faces        *roll.Faces
}

type StarterEffectSaveEvidence struct {
	EffectID string            `json:"effectId"`
	Name     string            `json:"name"`
	Rule     StarterEffectSave `json:"rule"`
	Success  bool              `json:"success"`
}

func validStarterEffectSave(s StarterEffectSave) bool {
	return starterPropertyStat(string(s.Stat)) && s.DC >= 1 && s.DC <= 100 &&
		(s.AgainstCondition == "" || validStarterPersonalCondition(s.AgainstCondition) || s.AgainstCondition == "incapacitated")
}

func validStarterEffectSaveEvidence(e StarterRollEntry) bool {
	v := e.EffectSave
	if v == nil || !strings.HasPrefix(v.EffectID, starterCustomEffectPrefix) || !lifecycleID(v.EffectID) ||
		v.Name == "" || strings.TrimSpace(v.Name) != v.Name || len(v.Name) > 128 || !validStarterEffectSave(v.Rule) {
		return false
	}
	if e.Forced != nil {
		return e.Forced.Kind == check.SavingThrow && e.Forced.ID == string(v.Rule.Stat) && !v.Success
	}
	return e.Free != nil && e.Free.CheckKind == check.SavingThrow && e.Free.CheckID == string(v.Rule.Stat) &&
		e.Free.ConcentrationDC == 0 && v.Success == (e.Free.Result.Total >= int64(v.Rule.DC))
}

func ApplyStarterEffectSave(d Document, use StarterEffectSaveUse, rng roll.RNG) (Document, error) {
	if d.Starter == nil || d.Starter.Conditions.Status == health.TerminalLife || use.Flat < -roll.MaxFlat || use.Flat > roll.MaxFlat {
		return Document{}, fmt.Errorf("invalid effect save input")
	}
	def, ok := d.Starter.CustomEffects[use.EffectID]
	if !ok || def.Expiration == nil || def.Expiration.Save == nil {
		return Document{}, fmt.Errorf("effect does not support a repeat save")
	}
	rule := *def.Expiration.Save
	next, err := ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: string(rule.Stat), AgainstCondition: rule.AgainstCondition,
		Advantage: use.Advantage, Disadvantage: use.Disadvantage, Flat: use.Flat, Faces: use.Faces}, rng)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	entry := &s.RollHistory[len(s.RollHistory)-1]
	success := entry.Free != nil && entry.Free.Result.Total >= int64(rule.DC)
	entry.EffectSave = &StarterEffectSaveEvidence{EffectID: use.EffectID, Name: def.Name, Rule: rule, Success: success}
	if success {
		if err := advanceStarterEffect(s, lifecycle.ManualEnd, use.EffectID, 0); err != nil {
			return Document{}, err
		}
		if err := clampStarterItemHealth(next); err != nil {
			return Document{}, err
		}
	}
	return validatedStarterCandidate(next)
}
