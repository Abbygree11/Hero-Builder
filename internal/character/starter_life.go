package character

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterLifeChange is a trusted confirmed outcome or roll, not a public
// DTO. Empty damage type means already mitigated; typed input applies supported defenses.
// Exactly one payload is accepted. Temporary points never add together.
type StarterLifeChange struct {
	Damage    *StarterDamage
	Healing   *int64
	Temporary *StarterTemporary
	DeathSave *StarterDeathSave
	Stabilize bool
}

type StarterDamage struct {
	RelentlessRage *StarterRelentlessRage `json:",omitempty"`

	Amount                 int64
	Critical               bool
	UseRelentlessEndurance bool               `json:"UseRelentlessEndurance,omitempty"`
	UseUncannyDodge        bool               `json:",omitempty"`
	DexSaveHalf            string             `json:",omitempty"`
	MonkDefense            string             `json:",omitempty"`
	MonkDefenseFaces       []int              `json:",omitempty"`
	MonkReturn             *StarterMonkReturn `json:",omitempty"`

	Type                       damage.Type `json:"Type,omitempty"`
	MagicMissile               bool        `json:"MagicMissile,omitempty"`
	ConcentrationFaces         []int       `json:",omitempty"`
	ConcentrationAdvantage     bool        `json:",omitempty"`
	ConcentrationDisadvantage  bool        `json:",omitempty"`
	ConcentrationRerollFeature string      `json:",omitempty"`
	ConcentrationRerollFaces   []int       `json:",omitempty"`
}

type StarterTemporary struct {
	Amount int64
	Choice health.TemporaryChoice
}

type StarterDeathSave struct {
	Request roll.Request
	Faces   roll.Faces
}

// StarterDeathSaveRecord is historical evidence only. It never grants a
// new roll or modifies current HP during restoration.
type StarterDeathSaveRecord struct {
	Input     StarterDeathSave
	Result    roll.Result
	DefyDeath bool `json:",omitempty"`
}

func validateStarterDeathSave(s *StarterState) error {
	if s.DeathSaveTurn < 0 || s.DeathSaveTurn > s.Turn.Sequence ||
		(s.DeathSaveTurn != 0 && (s.Turn.Mode != action.Tracked || s.LastDeathSave == nil)) {
		return fmt.Errorf("invalid death save turn marker")
	}
	if s.LastDeathSave == nil {
		return nil
	}
	record := s.LastDeathSave
	if record.DefyDeath && !record.Input.Request.Advantage {
		return fmt.Errorf("invalid Defy Death evidence")
	}
	if !record.Input.Request.D20 || record.Input.Request.MinimumD20 != 0 || record.Input.Request.MinimumTotal != 0 {
		return fmt.Errorf("death save requires a d20")
	}
	r, err := roll.Replay(record.Input.Request, record.Input.Faces, record.Result.Source)
	if err != nil || !reflect.DeepEqual(r, record.Result) {
		return fmt.Errorf("invalid stored death save roll")
	}
	return nil
}

func ApplyStarterLife(d Document, c StarterLifeChange) (Document, error) {
	return applyStarterLife(d, c, nil)
}

func ApplyStarterDamage(d Document, c StarterLifeChange, rng roll.RNG) (Document, error) {
	if c.Damage == nil {
		return Document{}, fmt.Errorf("damage required")
	}
	return applyStarterLife(d, c, rng)
}

func ApplyStarterDigitalDeathSave(d Document, c StarterLifeChange, rng roll.RNG) (Document, error) {
	if rng == nil || c.DeathSave == nil || len(c.DeathSave.Faces.D20) != 0 || len(c.DeathSave.Faces.Terms) != 0 {
		return Document{}, fmt.Errorf("digital death save requires RNG and no manual faces")
	}
	return applyStarterLife(d, c, rng)
}

func applyStarterLife(d Document, c StarterLifeChange, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	count := 0
	for _, present := range []bool{c.Damage != nil, c.Healing != nil, c.Temporary != nil, c.DeathSave != nil, c.Stabilize} {
		if present {
			count++
		}
	}
	if count != 1 {
		return Document{}, fmt.Errorf("exactly one life change required")
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	life := s.Conditions.Life(v.Build.Preview.Starter.Session.HP)
	switch {
	case c.Damage != nil:
		if c.Damage.ConcentrationRerollFeature == "" && c.Damage.ConcentrationRerollFaces != nil {
			return Document{}, fmt.Errorf("concentration reroll dice require a feature")
		}
		input, turn, e := starterClassDamageReduction(next.Profile, s, v.Build.Preview.Starter.Preview, *c.Damage)
		if e != nil {
			return Document{}, e
		}
		s.Turn = turn
		input, e = applyStarterMonkDefense(next.Profile, s, v.Build.Preview.Starter.Preview, input, rng)
		if e != nil {
			return Document{}, e
		}
		if e := applyStarterMonkReturn(next, v.Build.Preview.Starter.Preview, *c.Damage, input.Amount, rng); e != nil {
			return Document{}, e
		}
		amount, e := starterDamageAfterDefenses(next.Profile, s, v.Build.Preview.Starter.Preview, input)
		if e != nil {
			return Document{}, e
		}
		concentrationDamage := amount
		if next.Profile.Edition == ruleset.DnD2014 && s.WildShape.Active != "" {
			absorbed := min(amount, life.HP.Temporary)
			life.HP.Temporary -= absorbed
			amount -= absorbed
			s.WildShape, amount, e = s.WildShape.LegacyDamage(amount)
			if e != nil {
				return Document{}, e
			}
		}
		r, e := life.DamageLife(amount, c.Damage.Critical, health.DeathSavesAtZero)
		if e != nil {
			return Document{}, e
		}
		if attempt := c.Damage.RelentlessRage; attempt != nil {
			level := starterClassLevels(v.Build.Preview.Starter.Preview)["barbarian"]
			if !starterRelentlessRageEligible(level, s, life, r.Life) {
				return Document{}, fmt.Errorf("Relentless Rage unavailable for this damage")
			}
			if attempt.RerollFeature == "" && attempt.RerollFaces != nil {
				return Document{}, fmt.Errorf("Relentless Rage reroll dice require a feature")
			}
			dc := starterRelentlessRageDC(s)
			if dc > 1<<62 {
				return Document{}, fmt.Errorf("Relentless Rage DC overflow")
			}
			save := StarterCheckRoll{Kind: check.SavingThrow, ID: string(check.CON), Advantage: attempt.Advantage, Disadvantage: attempt.Disadvantage}
			if attempt.Faces != nil {
				save.Faces = &roll.Faces{D20: attempt.Faces}
			}
			next, err = ApplyStarterCheckRoll(next, save, rng)
			if err != nil {
				return Document{}, err
			}
			s = next.Starter
			entry := s.RollHistory[len(s.RollHistory)-1]
			if entry.Free == nil {
				return Document{}, fmt.Errorf("Relentless Rage requires a Constitution saving throw")
			}
			entry.Free.RelentlessRageDC = dc
			result := entry.Free.Result.Total
			if result < dc && attempt.RerollFeature != "" {
				use := StarterSaveReroll{Sequence: entry.Sequence, Feature: attempt.RerollFeature, Faces: attempt.RerollFaces}
				if err := rerollStarterSave(next.Profile, s, v.Build.Preview.Starter.Preview, entry, use, rng); err != nil {
					return Document{}, err
				}
				result = s.RollHistory[len(s.RollHistory)-1].Free.Result.Total
			}
			s.RelentlessRageDC = dc + 5
			if result >= dc {
				r.Life.HP.Current = starterRelentlessRageHP(next.Profile, level, r.Life.HP.Maximum)
				r.Life.Status = health.ActiveLife
			}
		}
		if c.Damage.UseRelentlessEndurance && !(c.Damage.RelentlessRage != nil && r.Life.Status == health.ActiveLife) {
			// Optional, only on an otherwise nonfatal transition from
			// positive HP to zero. Never negate instant death or spend a
			// resource on damage fully absorbed by temporary HP.
			poolID := RelentlessEndurancePoolID
			if next.Profile.Edition == "2024" {
				poolID = OrcEndurancePoolID
			}
			if life.Status != health.ActiveLife || r.Life.Status != health.UnstableLife || r.Life.HP.Current != 0 || s.Remaining[poolID] != 1 {
				return Document{}, fmt.Errorf("Relentless Endurance unavailable for this damage")
			}
			r.Life.HP.Current = 1
			r.Life.Status = health.ActiveLife
			s.Remaining[poolID] = 0
		}
		life = r.Life
		if concentrationDamage > 0 && life.Status == health.ActiveLife && starterConcentration(s) >= 0 {
			dc := max(10, concentrationDamage/2)
			if next.Profile.Edition == ruleset.DnD2024 {
				dc = min(30, dc)
			}
			save := StarterCheckRoll{Kind: check.SavingThrow, ID: string(check.CON), Advantage: c.Damage.ConcentrationAdvantage || (d.Profile.Edition == ruleset.DnD2024 && starterExtendedConcentration(s)), Disadvantage: c.Damage.ConcentrationDisadvantage}
			if c.Damage.ConcentrationFaces != nil {
				save.Faces = &roll.Faces{D20: c.Damage.ConcentrationFaces}
			}
			next, err = ApplyStarterCheckRoll(next, save, rng)
			if err != nil {
				return Document{}, err
			}
			s = next.Starter
			entry := s.RollHistory[len(s.RollHistory)-1]
			entry.Free.ConcentrationDC = dc
			result := entry.Free.Result.Total
			if result < dc && c.Damage.ConcentrationRerollFeature != "" {
				use := StarterSaveReroll{Sequence: entry.Sequence, Feature: c.Damage.ConcentrationRerollFeature, Faces: c.Damage.ConcentrationRerollFaces}
				if err := rerollStarterSave(next.Profile, s, v.Build.Preview.Starter.Preview, entry, use, rng); err != nil {
					return Document{}, err
				}
				result = s.RollHistory[len(s.RollHistory)-1].Free.Result.Total
			}
			if result < dc {
				if err := endStarterConcentration(s); err != nil {
					return Document{}, err
				}
			}
		}
	case c.Healing != nil:
		if next.Profile.Edition == ruleset.DnD2014 && s.WildShape.Active != "" {
			if *c.Healing < 0 {
				return Document{}, fmt.Errorf("negative healing")
			}
			b, e := starterActiveBeast(next.Profile, s)
			if e != nil {
				return Document{}, e
			}
			s.WildShape.LegacyHP = int(min(int64(b.HP), int64(s.WildShape.LegacyHP)+min(*c.Healing, int64(b.HP))))
		} else {
			life, err = life.HealLife(*c.Healing)
		}
	case c.Temporary != nil:
		if life.Status == health.TerminalLife {
			return Document{}, fmt.Errorf("temporary HP unavailable in terminal state")
		}
		life.HP, err = life.HP.GrantTemporary(c.Temporary.Amount, c.Temporary.Choice)
	case c.Stabilize:
		life, err = life.Stabilize()
	case c.DeathSave != nil:
		if !c.DeathSave.Request.D20 {
			return Document{}, fmt.Errorf("death save requires a d20")
		}
		if s.Turn.Mode == action.Tracked {
			if s.Turn.Sequence == 0 || s.Turn.TurnOwner != next.ID || s.DeathSaveTurn == s.Turn.Sequence {
				return Document{}, fmt.Errorf("death save unavailable on this turn")
			}
			s.DeathSaveTurn = s.Turn.Sequence
		}
		input := *c.DeathSave
		if input.Request.MinimumD20 != 0 || input.Request.MinimumTotal != 0 {
			return Document{}, fmt.Errorf("death save cannot assert a minimum")
		}
		defyDeath := starterChampionDefyDeath(v.Build.Preview.Starter.Preview)
		if defyDeath {
			input.Request.Advantage = true
		}
		x, err := starterExhaustion(next.Profile, s.Conditions)
		if err != nil {
			return Document{}, err
		}
		input.Request.Disadvantage = input.Request.Disadvantage || x.Impact.SaveDisadvantage
		input.Request.Terms = appendStarterExhaustionTerm(slices.Clone(input.Request.Terms), x)
		for _, item := range s.Items {
			if !slices.Contains(s.ActiveMagicItemIDs, item.ID) {
				continue
			}
			switch starterPassiveMagicID(next.Profile, item) {
			case "cloak-of-protection", "ring-of-protection", "stone-of-good-luck-luckstone":
				input.Request.Terms = append(input.Request.Terms, roll.Term{ID: "magic-item:" + item.ID, Name: item.Details.Name, Flat: 1})
			}
		}
		var r roll.Result
		var e error
		if rng != nil {
			r, e = roll.Digital(input.Request, rng)
			input.Faces = roll.RecordedFaces(r)
		} else {
			r, e = roll.Manual(input.Request, input.Faces)
		}
		if e != nil {
			return Document{}, e
		}
		life, err = life.ResolveDeathSave(starterDeathSaveEffectiveNatural(r.Natural, defyDeath), r.Total)
		s.LastDeathSave = &StarterDeathSaveRecord{Input: input, Result: r, DefyDeath: defyDeath}
	}
	if err != nil {
		return Document{}, err
	}
	if starterSelfSpellActive(s, "false-life") && (life.HP.Temporary == 0 || c.Temporary != nil && c.Temporary.Choice == health.ReplaceTemporary) {
		if err := advanceStarterEffect(s, lifecycle.ManualEnd, starterFalseLifeID, 0); err != nil {
			return Document{}, err
		}
	}
	s.CurrentHP, s.TemporaryHP = life.HP.Current, life.HP.Temporary
	s.Conditions.Status, s.Conditions.Successes, s.Conditions.Failures = life.Status, life.Successes, life.Failures
	reconcileStarterWildShape(s)
	if err := reconcileStarterRage(next); err != nil {
		return Document{}, err
	}
	if err := reconcileStarterMonkDefense(next); err != nil {
		return Document{}, err
	}
	if err := reconcileStarterConcentration(s); err != nil {
		return Document{}, err
	}
	reconcileStarterMovement(next)
	if life.Status == health.TerminalLife {
		if err := cleanupStarterTerminalLife(s); err != nil {
			return Document{}, err
		}
	}
	if err := reconcileStarterLegacyFrenzy(next); err != nil {
		return Document{}, err
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	reconcileStarterMovement(next)
	if c.DeathSave != nil {
		if err := appendStarterRoll(s, StarterRollEntry{DeathSave: s.LastDeathSave}); err != nil {
			return Document{}, err
		}
	}
	// Return an independent candidate even when the caller supplied slices/maps.
	b, err := EncodeDocument(next)
	if err != nil {
		return Document{}, err
	}
	return DecodeDocument(b)
}

// Shared death cleanup for damage, death saves, and terminal exhaustion.
func cleanupStarterTerminalLife(s *StarterState) error {
	if err := endStarterTranquility(s); err != nil {
		return err
	}
	if starterQuiveringPalmActive(s) {
		if err := advanceStarterEffect(s, lifecycle.ManualEnd, starterQuiveringPalmID, 0); err != nil {
			return err
		}
	}
	s.AttunedItemIDs = nil
	s.ActiveMagicItemIDs = nil
	s.Incapacitated = false
	s.PersonalConditions = nil
	for _, e := range s.Lifecycle.Active {
		if _, ok := s.CustomEffects[e.ID]; ok || e.ID == starterInnateSorceryEffectID {
			if err := advanceStarterEffect(s, lifecycle.ManualEnd, e.ID, 0); err != nil {
				return err
			}
		}
	}
	return nil
}
