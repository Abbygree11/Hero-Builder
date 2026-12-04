package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// These definitions are independent of weapon types or spell identities.
// A target is an external tabletop fact, never another saved character.
type StarterActionResolution struct {
	Mode        string               `json:"mode"`
	Ability     damage.Stat          `json:"ability,omitempty"`
	Proficiency bool                 `json:"proficiency"`
	Flat        int                  `json:"flat"`
	SaveStat    damage.Stat          `json:"saveStat,omitempty"`
	HalfOnSave  bool                 `json:"halfOnSave"`
	Damage      damage.Formula       `json:"damage,omitempty"`
	Healing     *StarterActionAmount `json:"healing,omitempty"`
	Temporary   *StarterActionAmount `json:"temporary,omitempty"`

	// Only trusted catalog definitions may direct healing to an external target.
	externalHealing bool
}

type StarterActionAmount struct {
	Dice    *dice.Pool          `json:"dice,omitempty"`
	Flat    int                 `json:"flat"`
	Ability *damage.AbilityTerm `json:"ability,omitempty"`
	Minimum int                 `json:"minimum,omitempty"`
}

type StarterActionRollInput struct {
	StudiedAttack bool `json:",omitempty"`

	Reckless bool `json:",omitempty"`
	Frenzy   bool `json:",omitempty"`

	BrutalStrikes []string `json:",omitempty"`

	TargetAC        *int
	SaveResult      string
	SaveStat        damage.Stat `json:",omitempty"`
	Advantage       bool
	Disadvantage    bool
	AttackFaces     []int
	DamageFaces     []int
	HealingFaces    []int
	TemporaryFaces  []int
	TemporaryChoice string
}

func actionAmountFormula(a *StarterActionAmount) damage.Formula {
	return damage.Formula{{Type: damage.Force, Dice: a.Dice, Flat: a.Flat, Ability: a.Ability}}
}

func cloneStarterActionAmount(a *StarterActionAmount) *StarterActionAmount {
	if a == nil {
		return nil
	}
	c := actionAmountFormula(a).Clone()[0]
	return &StarterActionAmount{Dice: c.Dice, Flat: c.Flat, Ability: c.Ability, Minimum: a.Minimum}
}

func cloneStarterActionResolution(a *StarterActionResolution) *StarterActionResolution {
	if a == nil {
		return nil
	}
	c := *a
	c.Damage = a.Damage.Clone()
	c.Healing = cloneStarterActionAmount(a.Healing)
	c.Temporary = cloneStarterActionAmount(a.Temporary)
	return &c
}

func validStarterActionStat(s damage.Stat) bool {
	switch s {
	case damage.STR, damage.DEX, damage.CON, damage.INT, damage.WIS, damage.CHA:
		return true
	}
	return false
}

func validateStarterActionFormula(f damage.Formula) error {
	if len(f) > 8 {
		return fmt.Errorf("too many action formula rows")
	}
	if err := f.Validate(); err != nil {
		return err
	}
	for _, c := range f {
		if c.Flat < -100 || c.Flat > 100 || c.Dice == nil && c.Ability == nil && c.Flat == 0 ||
			c.Dice != nil && (c.Dice.Count > 10 || !validStarterActionDie(c.Dice.Sides)) ||
			c.Ability != nil && c.Ability.Coefficient != 1 {
			return fmt.Errorf("invalid action formula row")
		}
	}
	return nil
}

func validStarterActionDie(n int) bool {
	switch n {
	case 4, 6, 8, 10, 12, 20, 100:
		return true
	}
	return false
}

func validateStarterActionResolution(a *StarterActionResolution) error {
	if a == nil {
		return nil
	}
	if a.Flat < -100 || a.Flat > 100 || a.Ability != "" && !validStarterActionStat(a.Ability) {
		return fmt.Errorf("invalid action roll modifier")
	}
	switch a.Mode {
	case "automatic":
		if a.Ability != "" || a.Proficiency || a.Flat != 0 || a.SaveStat != "" || a.HalfOnSave {
			return fmt.Errorf("automatic action has a roll gate")
		}
	case "attack":
		if a.SaveStat != "" || a.HalfOnSave || a.Healing != nil || a.Temporary != nil {
			return fmt.Errorf("invalid attack action definition")
		}
	case "save":
		if !validStarterActionStat(a.SaveStat) || a.Healing != nil || a.Temporary != nil {
			return fmt.Errorf("invalid save action definition")
		}
	default:
		return fmt.Errorf("unknown custom action resolution mode")
	}
	if len(a.Damage) > 0 {
		if err := validateStarterActionFormula(a.Damage); err != nil {
			return err
		}
	}
	for _, amount := range []*StarterActionAmount{a.Healing, a.Temporary} {
		if amount != nil {
			if amount.Minimum < 0 || amount.Minimum > 100 {
				return fmt.Errorf("invalid action amount minimum")
			}
			if err := validateStarterActionFormula(actionAmountFormula(amount)); err != nil {
				return err
			}
		}
	}
	if a.Mode == "automatic" && len(a.Damage) == 0 && a.Healing == nil && a.Temporary == nil {
		return fmt.Errorf("empty action resolution")
	}
	return nil
}

func starterActionRoll(s *StarterState, name, phase, outcome string, q roll.Request, manual []int, rng roll.RNG) (roll.Result, error) {
	var result roll.Result
	var err error
	if manual == nil && !q.D20 {
		hasDice := false
		for _, t := range q.Terms {
			hasDice = hasDice || t.Dice != nil
		}
		if !hasDice {
			manual = []int{}
		}
	}
	if manual == nil {
		result, err = roll.Digital(q, rng)
	} else {
		faces := roll.Faces{}
		if q.D20 {
			faces.D20 = manual
		} else {
			faces.Terms = make(map[string][]int)
			offset := 0
			for _, t := range q.Terms {
				if t.Dice == nil {
					continue
				}
				end := offset + t.Dice.Count
				if end > len(manual) {
					return roll.Result{}, fmt.Errorf("missing manual dice")
				}
				faces.Terms[t.ID] = manual[offset:end]
				offset = end
			}
			if offset != len(manual) {
				return roll.Result{}, fmt.Errorf("unexpected manual dice")
			}
		}
		result, err = roll.Manual(q, faces)
	}
	if err != nil {
		return roll.Result{}, err
	}
	err = appendStarterRoll(s, StarterRollEntry{Free: &StarterFreeRoll{Request: q, Faces: roll.RecordedFaces(result), Result: result,
		ActionName: name, ActionPhase: phase, ActionOutcome: outcome}})
	return result, err
}

func starterActionTerms(f damage.Formula, scores *ability.Scores, critical bool, label string) (roll.Request, error) {
	resolved, err := f.Resolve(scores, ability.Standard)
	if err != nil {
		return roll.Request{}, err
	}
	q := roll.Request{}
	for i, c := range resolved {
		if critical && c.Dice != nil {
			c.Dice.Count *= 2
		}
		name := label
		if label == "" {
			name = string(c.Type)
		}
		q.Terms = append(q.Terms, roll.Term{ID: fmt.Sprintf("action-row-%d", i), Name: name, Flat: int64(c.Flat), Dice: c.Dice})
	}
	return q, nil
}

func validateStarterActionRollHistory(f *StarterFreeRoll) error {
	if f.Reckless && (f.ActionPhase != "attack" || f.ActionName == "") {
		return fmt.Errorf("invalid Reckless Attack evidence")
	}
	if f.ActionName == "" {
		if f.ActionPhase != "" || f.ActionOutcome != "" {
			return fmt.Errorf("orphan action evidence")
		}
		return nil
	}
	if strings.TrimSpace(f.ActionName) != f.ActionName || len(f.ActionName) > 128 ||
		f.CheckKind != "" || f.CheckID != "" || f.ConcentrationDC != 0 {
		return fmt.Errorf("invalid custom action history")
	}
	switch f.ActionPhase {
	case "attack":
		if !f.Request.D20 || f.ActionOutcome != "hit" && f.ActionOutcome != "miss" && f.ActionOutcome != "critical" && f.ActionOutcome != "unresolved" {
			return fmt.Errorf("invalid action attack evidence")
		}
	case "save":
		if f.Request.D20 || f.ActionOutcome != "success" && f.ActionOutcome != "failure" && f.ActionOutcome != "unresolved" {
			return fmt.Errorf("invalid action save evidence")
		}
	case "defense":
		if f.Request.D20 || f.ActionOutcome != "" || len(f.Request.Terms) != 1 || f.Request.Terms[0].ID != "feature-reduction" || f.Request.Terms[0].Dice != nil && (f.Request.Terms[0].Dice.Count != 1 || f.Request.Terms[0].Dice.Sides != 10) {
			return fmt.Errorf("invalid defensive reduction evidence")
		}
	case "feature_die":
		count := 1
		if f.CatalogAbilityID == "feat-boon-fate" {
			count = 2
		}
		if f.Request.D20 || f.ActionOutcome != "" || len(f.Request.Terms) != 1 || f.Request.Terms[0].ID != "feature-die" || f.Request.Terms[0].Dice == nil || f.Request.Terms[0].Dice.Count != count || !validStarterActionDie(f.Request.Terms[0].Dice.Sides) || f.Request.Terms[0].Flat != 0 {
			return fmt.Errorf("invalid feature die evidence")
		}
	case "feature_movement":
		if f.Request.D20 || f.ActionOutcome != "" || len(f.Request.Terms) != 1 || f.Request.Terms[0].ID != "feature-movement" || f.Request.Terms[0].Dice != nil || f.Request.Terms[0].Flat < 1 || f.Request.Terms[0].Flat > 500000 {
			return fmt.Errorf("invalid movement evidence")
		}
	case "feature_amount":
		if f.Request.D20 || f.ActionOutcome != "" || len(f.Request.Terms) != 1 || f.Request.Terms[0].ID != "feature-amount" || f.Request.Terms[0].Dice != nil || f.Request.Terms[0].Flat < 1 || f.Request.Terms[0].Flat > 100 {
			return fmt.Errorf("invalid feature amount evidence")
		}
	case "damage", "healing", "temporary":
		if f.ActionPhase == "damage" {
			for _, term := range f.Request.Terms {
				if err := (damage.Formula{{Type: damage.Type(term.Name), Flat: int(term.Flat), Dice: term.Dice}}).Validate(); err != nil {
					return fmt.Errorf("invalid action damage evidence")
				}
			}
		}
		if f.Request.D20 || f.ActionOutcome != "" && !(f.ActionPhase == "damage" && f.ActionOutcome == "half") {
			return fmt.Errorf("invalid action amount evidence")
		}
	default:
		return fmt.Errorf("unknown action history phase")
	}
	return nil
}

// Resolve from pre-use effective scores; all changes are to the independent
// candidate. No action, charge, consumption or history is committed on error.
func resolveStarterCustomAction(d Document, def StarterCustomAction, input *StarterActionRollInput, rng roll.RNG) error {
	return resolveStarterCustomActionContext(d, def, input, rng, false)
}

func resolveStarterCustomActionContext(d Document, def StarterCustomAction, input *StarterActionRollInput, rng roll.RNG, legacyMelee bool) error {
	a := def.Resolution
	if a == nil {
		if input != nil {
			return fmt.Errorf("unexpected action roll input")
		}
		return nil
	}
	if input == nil {
		input = &StarterActionRollInput{}
	}
	if a.Mode != "attack" && (input.TargetAC != nil || input.Advantage || input.Disadvantage || input.AttackFaces != nil || input.Reckless || input.Frenzy || input.StudiedAttack || len(input.BrutalStrikes) != 0) ||
		a.Mode != "save" && input.SaveResult != "" ||
		len(a.Damage) == 0 && input.DamageFaces != nil || a.Healing == nil && input.HealingFaces != nil ||
		a.Temporary == nil && (input.TemporaryFaces != nil || input.TemporaryChoice != "") {
		return fmt.Errorf("unexpected action resolution input")
	}
	if input.SaveStat != "" && (!starterMonkManeuver(def.ID) || a.Mode != "save" || input.SaveStat != damage.STR && input.SaveStat != damage.DEX) {
		return fmt.Errorf("unexpected external save ability")
	}
	if input.TemporaryChoice != "" && input.TemporaryChoice != "keep" && input.TemporaryChoice != "replace" {
		return fmt.Errorf("invalid temporary HP choice")
	}
	v, err := ProjectStarterDocument(d)
	if err != nil {
		return err
	}
	s := d.Starter
	snap := v.Build.Preview.Starter.Preview.Snapshot
	scores := snap.Abilities.Scores
	bonus := a.Flat
	if a.Ability != "" {
		f, err := (damage.Formula{{Type: damage.Force, Ability: &damage.AbilityTerm{Stat: a.Ability, Coefficient: 1}}}).Resolve(&scores, ability.Standard)
		if err != nil {
			return err
		}
		bonus += f[0].Flat
	}
	if a.Proficiency {
		bonus += snap.Proficiency
	}
	formula := a.Damage
	doDamage, critical, half := true, false, false
	pendingFrenzy := int64(0)
	if a.Mode == "attack" {
		if pendingStarterFeatureAttack(s) {
			return fmt.Errorf("confirm previous feature attack before another attack")
		}
		if input.TargetAC != nil && (*input.TargetAC < 0 || *input.TargetAC > 100) {
			return fmt.Errorf("invalid external target AC")
		}
		if input.StudiedAttack && !starterStudiedAttacksAcquired(v.Build.Preview.Starter.Preview) {
			return fmt.Errorf("Studied Attacks not acquired")
		}
		criticalThreshold := starterUnarmedCriticalThreshold(v.Build.Preview.Starter.Preview, legacyMelee)
		reckless, err := starterRecklessChoice(v.Build.Preview.Starter.Preview, s, input.Reckless)
		if err != nil {
			return err
		}
		frenzy, err := starterFrenzySelection(v.Build.Preview.Starter.Preview, s, input.Frenzy, reckless)
		if err != nil {
			return err
		}
		if a.Ability != damage.STR || len(formula) == 0 {
			if input.Frenzy {
				return fmt.Errorf("Frenzy requires a Strength damage attack")
			}
			frenzy = 0
		}
		q := roll.Request{D20: true, Advantage: input.Advantage || input.StudiedAttack || starterSteadyAimReady(s) || reckless && starterRecklessAttackEligible(d.Profile.Edition, check.Stat(a.Ability), legacyMelee), Disadvantage: input.Disadvantage || starterConditionAttackDisadvantage(s), Terms: []roll.Term{{ID: "action-bonus", Name: def.Name, Flat: int64(bonus)}}}
		x, err := starterExhaustion(d.Profile, s.Conditions)
		if err != nil {
			return err
		}
		q.Disadvantage = q.Disadvantage || x.Impact.AttackDisadvantage
		q.Terms = appendStarterExhaustionTerm(q.Terms, x)
		brutalLevel, err := starterBrutalStrikeSelection(v.Build.Preview.Starter.Preview, s, reckless, input.BrutalStrikes)
		if err != nil {
			return err
		}
		if brutalLevel != 0 && len(formula) == 0 {
			return fmt.Errorf("Brutal Strike requires a damage attack")
		}
		if err := applyStarterBrutalStrikeRoll(&q, check.Stat(a.Ability), brutalLevel); err != nil {
			return err
		}
		var result roll.Result
		if input.AttackFaces == nil {
			result, err = roll.Digital(q, rng)
		} else {
			result, err = roll.Manual(q, roll.Faces{D20: input.AttackFaces})
		}
		if err != nil {
			return err
		}
		outcome := "unresolved"
		switch {
		case result.Natural == 1:
			outcome, doDamage = "miss", false
		case result.Natural >= criticalThreshold:
			outcome, critical = "critical", true
		case input.TargetAC != nil:
			doDamage = result.Total >= int64(*input.TargetAC)
			outcome = "miss"
			if doDamage {
				outcome = "hit"
			}
		}
		if err := appendStarterRoll(s, StarterRollEntry{Free: &StarterFreeRoll{Request: q, Faces: roll.RecordedFaces(result), Result: result, ActionName: def.Name, ActionPhase: "attack", ActionOutcome: outcome, Reckless: input.Reckless, StudiedAttack: input.StudiedAttack, CriticalThreshold: criticalThreshold, FrenzyDice: frenzy, BrutalStrikeLevel: brutalLevel, BrutalStrikes: slices.Clone(input.BrutalStrikes)}}); err != nil {
			return err
		}
		if critical && starterRemarkableAthleteModern(v.Build.Preview.Starter.Preview) {
			s.ChampionCriticalPending = s.RollHistory[len(s.RollHistory)-1].Sequence
		}
		if brutalLevel > 0 {
			if s.Turn.Mode == action.Tracked {
				s.BrutalStrikeUsed = true
			}
			if doDamage {
				formula = appendStarterBrutalStrikeDamage(formula, brutalLevel)
				if outcome == "unresolved" {
					pendingFrenzy = s.RollHistory[len(s.RollHistory)-1].Sequence
				}
			}
		}
		if frenzy > 0 && doDamage {
			formula = appendStarterFrenzyDamage(formula, frenzy)
			if outcome == "unresolved" {
				pendingFrenzy = s.RollHistory[len(s.RollHistory)-1].Sequence
			} else {
				s.FrenzyReady = false
			}
		}
	} else if a.Mode == "save" {
		outcome := input.SaveResult
		if outcome == "" {
			outcome = "unresolved"
		}
		if outcome != "unresolved" && outcome != "success" && outcome != "failure" {
			return fmt.Errorf("invalid external save result")
		}
		half = outcome == "success" && a.HalfOnSave
		doDamage = outcome != "success" || half
		if def.ID == "monk-palm-end" && d.Profile.Edition == ruleset.DnD2014 {
			doDamage = outcome == "success" // failure reduces the external target to zero HP
		}
		stat := a.SaveStat
		if input.SaveStat != "" {
			stat = input.SaveStat
		}
		q := roll.Request{Terms: []roll.Term{{ID: "action-save-dc", Name: string(stat), Flat: int64(8 + bonus)}}}
		if _, err := starterActionRoll(s, def.Name, "save", outcome, q, []int{}, nil); err != nil {
			return err
		}
	}
	if len(formula) > 0 && doDamage {
		q, err := starterActionTerms(formula, &scores, critical, "")
		if err != nil {
			return err
		}
		outcome := ""
		if half {
			outcome = "half"
		}
		if _, err := starterActionRoll(s, def.Name, "damage", outcome, q, input.DamageFaces, rng); err != nil {
			return err
		}
		if pendingFrenzy != 0 {
			s.FeatureAttackPending = pendingFrenzy
		}
	} else if !doDamage && input.DamageFaces != nil {
		return fmt.Errorf("damage dice not applicable on this outcome")
	}
	for _, entry := range []struct {
		phase string
		def   *StarterActionAmount
		faces []int
	}{{"healing", a.Healing, input.HealingFaces}, {"temporary", a.Temporary, input.TemporaryFaces}} {
		if entry.def == nil {
			continue
		}
		q, err := starterActionTerms(actionAmountFormula(entry.def), &scores, false, def.Name)
		if err != nil {
			return err
		}
		result, err := starterActionRoll(s, def.Name, entry.phase, "", q, entry.faces, rng)
		if err != nil {
			return err
		}
		n := max(int64(entry.def.Minimum), result.Total)
		if entry.phase == "healing" {
			if a.externalHealing {
				continue
			}
			hp := v.Build.Preview.Starter.Session.HP
			hp.Current, hp.Temporary = s.CurrentHP, s.TemporaryHP
			life, err := s.Conditions.Life(hp).HealLife(n)
			if err != nil {
				return err
			}
			s.CurrentHP, s.TemporaryHP = life.HP.Current, life.HP.Temporary
			s.Conditions.Status, s.Conditions.Successes, s.Conditions.Failures = life.Status, life.Successes, life.Failures
		} else if s.TemporaryHP == 0 || input.TemporaryChoice == "replace" || input.TemporaryChoice == "" && n > s.TemporaryHP {
			if n > health.MaxInput {
				return fmt.Errorf("temporary HP out of range")
			}
			if starterSelfSpellActive(s, "false-life") {
				if err := advanceStarterEffect(s, lifecycle.ManualEnd, starterFalseLifeID, 0); err != nil {
					return err
				}
			}
			s.TemporaryHP = n
		}
	}
	return nil
}

// Derive typed totals from replayable roll evidence, retaining the raw dice
// in history. Same-type rows sum before clamping and the save reduction.
func starterActionDamageTotals(r roll.Result, half bool) map[damage.Type]int64 {
	out := make(map[damage.Type]int64)
	for _, term := range r.Terms {
		out[damage.Type(term.Name)] += term.Value
	}
	for kind, total := range out {
		total = max(0, total)
		if half {
			total /= 2
		}
		out[kind] = total
	}
	return out
}
