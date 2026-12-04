package character

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// This is a bounded personal recent-history window, not a shared combat log.
// The existing Store receipts remain independent of eviction.
const (
	StarterRollHistoryLimit = 50
	StarterRollHistoryBytes = 512 << 10
)

type StarterFreeRoll struct {
	MagicalDamage bool `json:",omitempty"`

	HeroicReroll *StarterHeroicRerollEvidence `json:",omitempty"`

	StudiedAttack     bool `json:",omitempty"`
	CriticalThreshold int  `json:",omitempty"`

	Reckless bool `json:",omitempty"`

	FrenzyDice        int      `json:",omitempty"`
	BrutalStrikeLevel int      `json:",omitempty"`
	BrutalStrikes     []string `json:",omitempty"`

	Request roll.Request
	Faces   roll.Faces
	Result  roll.Result

	TacticalMind *StarterTacticalMindEvidence `json:",omitempty"`

	RelentlessRageDC int64 `json:",omitempty"`

	CheckKind        check.Kind                 `json:"CheckKind,omitempty"`
	CheckID          string                     `json:"CheckID,omitempty"`
	ConcentrationDC  int64                      `json:",omitempty"`
	ActionName       string                     `json:",omitempty"`
	CatalogAbilityID string                     `json:",omitempty"`
	ActionPhase      string                     `json:",omitempty"`
	ActionOutcome    string                     `json:",omitempty"`
	SaveReroll       *StarterSaveRerollEvidence `json:",omitempty"`
}

type StarterRollEntry struct {
	Sequence   int64                      `json:"sequence"`
	Free       *StarterFreeRoll           `json:"free,omitempty"`
	Weapon     *StarterAttackRecord       `json:"weapon,omitempty"`
	DeathSave  *StarterDeathSaveRecord    `json:"deathSave,omitempty"`
	Forced     *StarterForcedCheck        `json:"forced,omitempty"`
	EffectSave *StarterEffectSaveEvidence `json:"effectSave,omitempty"`
}

func validateStarterRollHistory(profile ruleset.Ref, actor string, entries []StarterRollEntry) error {
	if len(entries) > StarterRollHistoryLimit {
		return fmt.Errorf("too many recent rolls")
	}
	b, err := json.Marshal(entries)
	if err != nil || len(b) > StarterRollHistoryBytes {
		return fmt.Errorf("recent roll history too large")
	}
	for i, e := range entries {
		if e.Sequence < 1 || i > 0 && (entries[i-1].Sequence == math.MaxInt64 || e.Sequence != entries[i-1].Sequence+1) {
			return fmt.Errorf("invalid roll history sequence")
		}
		count := 0
		for _, present := range []bool{e.Free != nil, e.Weapon != nil, e.DeathSave != nil, e.Forced != nil} {
			if present {
				count++
			}
		}
		if count != 1 {
			return fmt.Errorf("invalid roll history entry")
		}
		if e.EffectSave != nil && !validStarterEffectSaveEvidence(e) {
			return fmt.Errorf("invalid effect save evidence")
		}
		switch {
		case e.Free != nil:
			f := e.Free
			if f.MagicalDamage && (profile.Edition != ruleset.DnD2014 || !starterUnarmedAction(f.CatalogAbilityID) || f.ActionPhase != "attack" && f.ActionPhase != "damage") {
				return fmt.Errorf("invalid Ki-Empowered Strikes evidence")
			}
			if f.StudiedAttack && (profile.Edition != ruleset.DnD2024 || f.ActionPhase != "attack") || f.CriticalThreshold != 0 && (f.ActionPhase != "attack" || f.CriticalThreshold < 18 || f.CriticalThreshold > 20 || profile.Edition != ruleset.DnD2024 && f.CriticalThreshold != 20) {
				return fmt.Errorf("invalid fighter attack evidence")
			}
			if f.CriticalThreshold != 0 && (f.ActionOutcome == "critical") != (f.Result.Natural >= f.CriticalThreshold) {
				return fmt.Errorf("inconsistent action critical evidence")
			}
			if err := validateStarterHeroicReroll(profile, entries, i); err != nil {
				return err
			}
			if err := validateStarterTacticalMind(profile, entries, i); err != nil {
				return err
			}
			if err := validateStarterSaveReroll(profile, entries, i); err != nil {
				return err
			}
			if f.CatalogAbilityID != "" && (f.ActionName == "" || !validStarterCatalogAbilityID(f.CatalogAbilityID)) {
				return fmt.Errorf("invalid catalog action evidence")
			}
			if f.ActionPhase == "feature_movement" && (profile.Edition != ruleset.DnD2024 || f.CatalogAbilityID != "barbarian-rage" && f.CatalogAbilityID != "fighter-tactical-shift" && f.CatalogAbilityID != "fighter-remarkable-athlete") {
				return fmt.Errorf("invalid feature movement evidence")
			}
			if f.FrenzyDice != 0 && (profile.Edition != ruleset.DnD2024 || f.FrenzyDice < 2 || f.FrenzyDice > 4 || f.ActionPhase != "attack") {
				return fmt.Errorf("invalid historical Frenzy action")
			}
			if !validStarterBrutalStrikeChoices(profile, f.BrutalStrikeLevel, f.BrutalStrikes) || f.BrutalStrikeLevel > 0 && (f.ActionPhase != "attack" || f.Request.Advantage || f.Request.Disadvantage) {
				return fmt.Errorf("invalid historical Brutal Strike action")
			}
			if err := validateStarterActionRollHistory(f); err != nil {
				return err
			}
			if f.RelentlessRageDC != 0 && (!validRelentlessRageDC(f.RelentlessRageDC) || f.CheckKind != check.SavingThrow || f.CheckID != string(check.CON) || f.ConcentrationDC != 0 || f.ActionPhase != "") {
				return fmt.Errorf("invalid Relentless Rage history")
			}
			if f.ConcentrationDC != 0 && (f.ConcentrationDC < 10 || f.CheckKind != check.SavingThrow || f.CheckID != string(check.CON) || profile.Edition == ruleset.DnD2024 && f.ConcentrationDC > 30) {
				return fmt.Errorf("invalid concentration save history")
			}
			if f.Request.MinimumD20 != 0 && (f.Request.MinimumD20 != 10 || f.CheckKind != check.SkillCheck && f.CheckKind != check.AbilityCheck) {
				return fmt.Errorf("invalid historical check minimum")
			}
			if f.Request.MinimumTotal != 0 && !validStarterTotalMinimum(profile, f) {
				return fmt.Errorf("invalid historical total minimum")
			}
			if f.CheckKind != "" || f.CheckID != "" {
				if !f.Request.D20 || !validSheetCheckIdentity(f.CheckKind, f.CheckID) {
					return fmt.Errorf("invalid historical check identity")
				}
			}
			r, err := roll.Replay(f.Request, f.Faces, f.Result.Source)
			if err != nil || !reflect.DeepEqual(r, f.Result) {
				return fmt.Errorf("invalid free roll evidence")
			}
		case e.Forced != nil:
			if !validStarterForcedCheck(*e.Forced) {
				return fmt.Errorf("invalid automatic failure evidence")
			}
		case e.Weapon != nil:
			if err := validateStarterAttack(profile, actor, e.Weapon); err != nil {
				return err
			}
		case e.DeathSave != nil:
			if err := validateStarterDeathSave(&StarterState{LastDeathSave: e.DeathSave}); err != nil {
				return err
			}
		}
	}
	return nil
}

func appendStarterRoll(s *StarterState, e StarterRollEntry) error {
	e.Sequence = 1
	if n := len(s.RollHistory); n != 0 {
		previous := s.RollHistory[n-1].Sequence
		if previous == math.MaxInt64 {
			return fmt.Errorf("roll history sequence exhausted")
		}
		e.Sequence = previous + 1
	}
	h := append(slices.Clone(s.RollHistory), e)
	if len(h) > StarterRollHistoryLimit {
		h = h[len(h)-StarterRollHistoryLimit:]
	}
	for {
		b, err := json.Marshal(h)
		if err != nil {
			return err
		}
		if len(b) <= StarterRollHistoryBytes {
			if s.FeatureAttackPending != 0 && h[0].Sequence > s.FeatureAttackPending {
				return fmt.Errorf("confirm pending feature attack before evicting its history")
			}
			s.RollHistory = h
			if e.Weapon != nil || e.Free != nil && e.Free.ActionPhase == "attack" || s.ChampionCriticalPending != 0 && h[0].Sequence > s.ChampionCriticalPending {
				s.ChampionCriticalPending = 0
			}
			if starterOwnTrackedTurn(s) && (e.Weapon != nil || e.Free != nil && e.Free.ActionPhase == "attack") {
				s.FirstAttackRolled = true
			}
			return nil
		}
		if len(h) == 1 {
			return fmt.Errorf("roll history entry too large")
		}
		h = h[1:]
	}
}

// ApplyStarterFreeRoll records arithmetic only: it never changes health,
// actions, spell slots, inventory, or the authoritative build. A nil faces
// pointer means digital input; otherwise RNG must be absent.
func ApplyStarterFreeRoll(d Document, q roll.Request, faces *roll.Faces, rng roll.RNG) (Document, error) {
	if q.MinimumD20 != 0 || q.MinimumTotal != 0 {
		return Document{}, fmt.Errorf("free rolls cannot assert a class minimum")
	}
	return applyStarterRecordedRoll(d, q, faces, rng, "", "")
}

func applyStarterRecordedRoll(d Document, q roll.Request, faces *roll.Faces, rng roll.RNG, kind check.Kind, id string) (Document, error) {
	if (faces == nil) == (rng == nil) {
		return Document{}, fmt.Errorf("choose manual or digital dice")
	}
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	var result roll.Result
	if faces == nil {
		result, err = roll.Digital(q, rng)
	} else {
		result, err = roll.Manual(q, *faces)
	}
	if err != nil {
		return Document{}, err
	}
	record := &StarterFreeRoll{Request: q, Faces: roll.RecordedFaces(result), Result: result, CheckKind: kind, CheckID: id}
	if err := appendStarterRoll(next.Starter, StarterRollEntry{Free: record}); err != nil {
		return Document{}, err
	}
	b, err := EncodeDocument(next)
	if err != nil {
		return Document{}, err
	}
	return DecodeDocument(b)
}

type StarterForcedCheck struct {
	Kind   check.Kind `json:"kind"`
	ID     string     `json:"id"`
	Reason string     `json:"reason"`
	Sense  string     `json:"sense,omitempty"`
}

func validStarterForcedCheck(e StarterForcedCheck) bool {
	if !validSheetCheckIdentity(e.Kind, e.ID) {
		return false
	}
	switch e.Reason {
	case "paralyzed", "petrified", "stunned", "unconscious":
		return e.Kind == check.SavingThrow && (e.ID == string(check.STR) || e.ID == string(check.DEX)) && e.Sense == ""
	case "blinded", "deafened":
		return (e.Kind == check.AbilityCheck || e.Kind == check.SkillCheck) &&
			(e.Reason == "blinded" && e.Sense == "sight" || e.Reason == "deafened" && e.Sense == "hearing")
	}
	return false
}

func recordStarterForcedFailure(d Document, c StarterCheckRoll, reason string) (Document, error) {
	if c.Faces != nil {
		return Document{}, fmt.Errorf("automatic failure does not accept dice")
	}
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	e := StarterForcedCheck{Kind: c.Kind, ID: c.ID, Reason: reason, Sense: c.Sense}
	if !validStarterForcedCheck(e) {
		return Document{}, fmt.Errorf("invalid automatic failure")
	}
	if err := appendStarterRoll(next.Starter, StarterRollEntry{Forced: &e}); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

// Historical context is retained rather than recalculated at the current level.
func validStarterTotalMinimum(profile ruleset.Ref, f *StarterFreeRoll) bool {
	if f.Request.MinimumTotal < 1 || f.Request.MinimumTotal > 30 || f.ActionPhase != "" || f.ConcentrationDC != 0 {
		return false
	}
	switch f.CheckKind {
	case check.AbilityCheck:
		return f.CheckID == string(check.STR)
	case check.SavingThrow:
		return profile.Edition == ruleset.DnD2024 && f.CheckID == string(check.STR)
	case check.SkillCheck:
		if f.CheckID == string(check.Athletics) {
			return true
		}
		if profile.Edition == ruleset.DnD2024 {
			switch check.Skill(f.CheckID) {
			case check.Acrobatics, check.Intimidation, check.Perception, check.Stealth, check.Survival:
				return true // Primal Knowledge uses Strength for these skills.
			}
		}
	}
	return false
}
