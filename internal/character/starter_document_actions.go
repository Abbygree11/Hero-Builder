package character

import (
	"fmt"
	"math"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func copyInitializedStarter(d Document) (Document, error) {
	if d.Schema != BuilderDocumentSchema || d.Starter == nil {
		return Document{}, fmt.Errorf("initialized starter document required")
	}
	b, err := EncodeDocument(d)
	if err != nil {
		return Document{}, err
	}
	return DecodeDocument(b)
}

// ApplyStarterManualHP and ApplyStarterSecondWind return verified candidates
// for the same aggregate. The service must persist them with a receipt.
func ApplyStarterManualHP(d Document, value int64) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	if next.Profile.Edition == ruleset.DnD2014 && next.Starter.WildShape.Active != "" {
		if err := correctStarterBeastHP(next, value); err != nil {
			return Document{}, err
		}
		return validatedStarterCandidate(next)
	}
	life, err := manualLifeHP(next.Starter.Conditions.Life(v.Build.Preview.Starter.Session.HP), value)
	if err != nil {
		return Document{}, err
	}
	next.Starter.CurrentHP = life.HP.Current
	next.Starter.Conditions.Status = life.Status
	next.Starter.Conditions.Successes = life.Successes
	next.Starter.Conditions.Failures = life.Failures
	reconcileStarterWildShape(next.Starter)
	if err := reconcileStarterConcentration(next.Starter); err != nil {
		return Document{}, err
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func starterTacticalShiftLimit(d Document, v StarterDocumentView) int {
	if d.Profile.Edition != ruleset.DnD2024 || starterClassLevels(v.Build.Preview.Starter.Preview)["fighter"] < 5 {
		return 0
	}
	return starterHalfSpeedMovement(d, v)
}

func ApplyStarterSecondWind(d Document, face int, eligible bool) (Document, error) {
	return ApplyStarterSecondWindWithShift(d, face, eligible, 0)
}

func ApplyStarterSecondWindWithShift(d Document, face int, eligible bool, distance int) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if distance < 0 {
		return Document{}, fmt.Errorf("invalid Tactical Shift distance")
	}
	if distance > 0 {
		v, err := ProjectStarterDocument(next)
		if err != nil {
			return Document{}, err
		}
		if distance > starterTacticalShiftLimit(next, v) {
			return Document{}, fmt.Errorf("Tactical Shift unavailable or distance exceeds half speed")
		}
	}
	r, err := UseSavedStarterSecondWind(next.savedStarter(), next.Starter.Turn, face, eligible && starterCanAct(next.Starter))
	if err != nil {
		return Document{}, err
	}
	next.Starter.CurrentHP = r.Build.CurrentHP
	next.Starter.TemporaryHP = r.Build.Temporary
	next.Starter.Remaining = r.Build.Remaining
	next.Starter.Conditions = r.Build.Conditions
	next.Starter.Turn = r.Turn
	if distance > 0 {
		q := roll.Request{Terms: []roll.Term{{ID: "feature-movement", Name: "Tactical Shift", Flat: int64(distance)}}}
		if _, err := starterActionRoll(next.Starter, "Tactical Shift", "feature_movement", "", q, []int{}, nil); err != nil {
			return Document{}, err
		}
		next.Starter.RollHistory[len(next.Starter.RollHistory)-1].Free.CatalogAbilityID = "fighter-tactical-shift"
	}
	if err := next.Validate(); err != nil {
		return Document{}, err
	}
	return next, nil
}

// ApplyStarterTracking is an explicit mode transition, not a way to reset
// a tracked encounter's turn budget. Encounter eligibility is trusted.
func ApplyStarterTracking(d Document, mode action.Mode) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if next.Starter.Turn.Mode == mode {
		return Document{}, fmt.Errorf("tracking mode unchanged")
	}
	// Keep journal evidence, but an unresolved roll from another tracking
	// epoch must not become eligible in a new turn with the same sequence.
	if starterMonkDefenseActive(next.Starter, "monk-patient-defense") {
		if err := advanceStarterEffect(next.Starter, lifecycle.ManualEnd, starterMonkDefenseEffectID("monk-patient-defense"), 0); err != nil {
			return Document{}, err
		}
	}
	next.Starter.LastWeaponAttack = nil
	next.Starter.LegacyFrenzyStart = 0
	next.Starter.Turn, err = action.NewState(next.Profile, mode, next.ID)
	next.Starter.Movement = nil
	next.Starter.DeathSaveTurn = 0
	next.Starter.RecklessAttackActive = false
	next.Starter.FirstAttackRolled = false
	next.Starter.ChampionCriticalPending = 0
	next.Starter.FrenzyReady = false
	next.Starter.FeatureAttackPending = 0
	next.Starter.BrutalStrikeUsed = false
	if err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func validatedStarterCandidate(d Document) (Document, error) {
	if err := reconcileStarterRage(d); err != nil {
		return Document{}, err
	}
	if err := reconcileStarterMonkDefense(d); err != nil {
		return Document{}, err
	}
	if err := reconcileStarterLegacyFrenzy(d); err != nil {
		return Document{}, err
	}
	reconcileStarterMovement(d)
	if err := d.Validate(); err != nil {
		return Document{}, err
	}
	return d, nil
}

// StartStarterTurn uses a trusted encounter controller's ordered actor
// events. Movement is the confirmed allowance before exhaustion (including
// other adjustments); the ledger applies exhaustion exactly once.
// Attack count comes from the actual progression.
func StartStarterTurn(d Document, sequence int64, owner string, movement int) (Document, error) {
	if movement < 0 || movement > 1000000 {
		return Document{}, fmt.Errorf("invalid movement allowance")
	}
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if starterOwnTrackedTurn(next.Starter) && starterRageRequiresTurnEnd(next) {
		return Document{}, fmt.Errorf("end the current Rage turn before starting another turn")
	}
	var allowance action.Allowance
	next.Starter.Movement = nil
	if owner == next.ID {
		v, err := ProjectStarterDocument(next)
		if err != nil {
			return Document{}, err
		}
		if next.Starter.Conditions.Status != health.ActiveLife && movement != 0 {
			return Document{}, fmt.Errorf("inactive character cannot move")
		}
		allowance = action.Allowance{AttacksPerAction: v.Build.Preview.Starter.Preview.Progression.AttacksPerAction, Movement: movement}
		base := movement - starterMovementBonus(next)
		allowance.Movement = starterExhaustedSpeed(next, movement)
		if starterSpeedBlocked(next.Starter) {
			walking, _ := starterWalkingSpeed(v.Build.Preview.Starter.Preview)
			base, allowance.Movement = max(0, walking-v.Armor.SpeedPenalty), 0
		}
		next.Starter.Movement = &StarterMovement{Base: base}
	} else if movement != 0 {
		return Document{}, fmt.Errorf("movement on another actor's turn")
	}
	next.Starter.Turn, err = action.StartTurn(next.Starter.Turn, sequence, owner, allowance)
	if err != nil {
		return Document{}, err
	}
	next.Starter.FirstAttackRolled = false
	next.Starter.ChampionCriticalPending = 0
	next.Starter.FrenzyReady = false
	next.Starter.FeatureAttackPending = 0
	next.Starter.BrutalStrikeUsed = false
	if owner == next.ID {
		next.Starter.RecklessAttackActive = false
	}
	if owner == next.ID && starterHasLifecycleTrigger(next.Starter, lifecycle.TurnStart, owner) {
		if err := advanceStarterEffect(next.Starter, lifecycle.TurnStart, owner, 1); err != nil {
			return Document{}, err
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	next, err = validatedStarterCandidate(next)
	if err != nil || owner != next.ID {
		return next, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	if starterHeroicWarrior(v.Build.Preview.Starter.Preview) {
		next.Starter.HeroicInspiration = true
	}
	return applyStarterChampionRally(next)
}

// EndStarterOwnTurn leaves the personal tracker active between own turns.
func EndStarterOwnTurn(d Document) (Document, error) {
	return EndStarterOwnTurnWithRestoration(d, "")
}

// EndStarterOwnTurnWithRestoration resolves the optional condition removal in
// the same atomic transition as ending the actor's own turn.
func EndStarterOwnTurnWithRestoration(d Document, cleanse string) (Document, error) {
	return EndStarterOwnTurnWithContext(d, cleanse, false)
}

// The player supplies the external qualifying fact instead of a target registry.
func EndStarterOwnTurnWithContext(d Document, cleanse string, rageActivity bool) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	needsActivity := starterLegacyRageNeedsActivity(next)
	if rageActivity && !needsActivity {
		return Document{}, fmt.Errorf("unexpected legacy Rage activity confirmation")
	}
	next.Starter.Turn, err = action.EndOwnTurn(next.Starter.Turn)
	next.Starter.FirstAttackRolled = false
	next.Starter.ChampionCriticalPending = 0
	next.Starter.FrenzyReady = false
	next.Starter.FeatureAttackPending = 0
	next.Starter.BrutalStrikeUsed = false
	next.Starter.Movement = nil
	if err != nil {
		return Document{}, err
	}
	if needsActivity && !rageActivity {
		if err := advanceStarterEffect(next.Starter, lifecycle.ManualEnd, starterRageEffectID, 0); err != nil {
			return Document{}, err
		}
	}
	if cleanse != "" {
		p, err := PreviewBuilderDraft(*next.Draft)
		if err != nil {
			return Document{}, err
		}
		if err := starterMonkSelfRestoration(p.Starter.Preview, next.Starter, cleanse); err != nil {
			return Document{}, err
		}
	}
	if starterHasLifecycleTrigger(next.Starter, lifecycle.TurnEnd, next.ID) {
		if err := advanceStarterEffect(next.Starter, lifecycle.TurnEnd, next.ID, 1); err != nil {
			return Document{}, err
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

// StarterManualSpend records an externally adjudicated expenditure, not
// a spell cast, item attack, or grant of an extra action or resource.
type StarterManualSpend struct {
	Cost      action.Cost
	Distance  int
	Confirmed bool
}

// ApplyStarterManualSpend reuses the ordinary budget checks. An attack part
// starts an Attack action when the main action is still available, exactly
// as the owned weapon path does. No weapon, ammo or spell ledger is inferred.
func ApplyStarterManualSpend(d Document, c StarterManualSpend) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	if !c.Confirmed || s.Turn.Mode != action.Tracked || s.Conditions.Status != health.ActiveLife || starterHasCondition(s, "incapacitated") && c.Cost != action.Move {
		return Document{}, action.BlockIneligible
	}
	switch c.Cost {
	case action.Main, action.Bonus, action.Reaction, action.BeginAttack, action.AttackPart, action.Move:
	default:
		return Document{}, fmt.Errorf("unsupported manual action cost")
	}
	if (c.Cost == action.Move) != (c.Distance > 0) || c.Distance < 0 {
		return Document{}, fmt.Errorf("invalid manual movement")
	}
	if c.Cost == action.Move && starterSpeedBlocked(s) {
		return Document{}, action.BlockMovement
	}
	if c.Cost == action.AttackPart && s.Turn.CanBeginMain() {
		s.Turn, _, err = action.Apply(s.Turn, nil, action.Use{Cost: action.BeginAttack, Eligible: true})
		if err != nil {
			return Document{}, err
		}
	}
	s.Turn, _, err = action.Apply(s.Turn, nil, action.Use{
		Cost: c.Cost, Distance: c.Distance, Eligible: true, ReactionConfirmed: c.Cost == action.Reaction,
	})
	if err != nil {
		return Document{}, err
	}
	if c.Cost == action.Move && s.Movement != nil {
		s.Movement.Spent += c.Distance
	}
	return validatedStarterCandidate(next)
}

// AdvanceStarterTime accepts explicit game seconds, not wall-clock time.
// No round-to-seconds conversion or implicit turn scheduling is performed.
func AdvanceStarterTime(d Document, sequence, seconds int64) (Document, error) {
	return advanceStarterCounter(d, sequence, lifecycle.GameSeconds, seconds)
}

// Rounds are explicitly confirmed by the player, never inferred from turns.
func AdvanceStarterRounds(d Document, sequence, rounds int64) (Document, error) {
	return advanceStarterCounter(d, sequence, lifecycle.Rounds, rounds)
}

func advanceStarterCounter(d Document, sequence int64, kind lifecycle.Kind, amount int64) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	r, err := lifecycle.Advance(next.Starter.Lifecycle, lifecycle.Event{Sequence: sequence, Kind: kind, Amount: amount})
	if err != nil {
		return Document{}, err
	}
	applyStarterLifecycleResult(next.Starter, r)
	if kind == lifecycle.GameSeconds {
		next.Starter.WildShape, err = next.Starter.WildShape.Advance(amount)
		if err != nil {
			return Document{}, err
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func replaceStarterBuild(d *Document, b SavedStarterBuild) {
	d.Draft = &b.Draft
	d.Starter.CurrentHP = b.CurrentHP
	d.Starter.TemporaryHP = b.Temporary
	d.Starter.Remaining = b.Remaining
	d.Starter.CreatedSpellSlots = b.createdSlots
	d.Starter.Conditions = b.Conditions
}

// ApplyStarterRest is an owner/controller-confirmed completed rest outside
// tracked combat. The minimum elapsed time is checked and applied together
// with recovery and choices. It is not a wall-clock scheduler or eligibility
// proof (sleep, interruption, daily long-rest limit, etc.).
func ApplyStarterRest(d Document, completed ConfirmedStarterRest, sequence, seconds int64) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if next.Starter.Turn.Mode != action.Untracked || next.Starter.Conditions.Status != health.ActiveLife {
		return Document{}, fmt.Errorf("rest requires active untracked character")
	}
	next.Starter.ChampionCriticalPending = 0
	minimum := int64(3600)
	kind := lifecycle.ShortRest
	switch completed.Event {
	case resource.ShortRest:
	case resource.LongRest:
		minimum, kind = 28800, lifecycle.LongRest
	default:
		return Document{}, fmt.Errorf("unsupported completed rest")
	}
	if seconds < minimum || sequence == math.MaxInt64 {
		return Document{}, fmt.Errorf("invalid rest duration or sequence")
	}
	if next.Profile.Edition == ruleset.DnD2014 && next.Starter.WildShape.Active != "" {
		return Document{}, fmt.Errorf("revert before spending or recovering original hit dice")
	}
	elapsed, err := lifecycle.Advance(next.Starter.Lifecycle, lifecycle.Event{Sequence: sequence, Kind: lifecycle.GameSeconds, Amount: seconds})
	if err != nil {
		return Document{}, err
	}
	// A frenzy expires during the elapsed time, before rest recovery.
	legacyFrenzy := next.Starter.LegacyFrenzyActive
	if legacyFrenzy {
		applyStarterLifecycleResult(next.Starter, elapsed)
		if err := reconcileStarterLegacyFrenzy(next); err != nil {
			return Document{}, err
		}
		if next.Starter.Conditions.Status != health.ActiveLife {
			return Document{}, fmt.Errorf("terminal exhaustion prevents rest")
		}
	}
	r, err := CompleteSavedStarterRest(next.savedStarter(), completed)
	if err != nil {
		return Document{}, err
	}
	ended, err := lifecycle.Advance(elapsed.State, lifecycle.Event{Sequence: sequence + 1, Kind: kind})
	if err != nil {
		return Document{}, err
	}
	replaceStarterBuild(&next, r.Build)
	next.Starter.RelentlessRageDC = 0
	if !legacyFrenzy {
		applyStarterLifecycleResult(next.Starter, elapsed)
	}
	applyStarterLifecycleResult(next.Starter, ended)
	if completed.Event == resource.LongRest && next.Profile.Edition == ruleset.DnD2014 {
		p, err := ProjectStarterDocument(next)
		if err != nil {
			return Document{}, err
		}
		if starterCatalogSubclass(p.Build.Preview.Starter.Preview, "monk", "open-hand", 11) {
			startStarterTranquility(next.Starter)
		}
	}
	next.Starter.WildShape, err = next.Starter.WildShape.Advance(seconds)
	if err != nil {
		return Document{}, err
	}
	if completed.Event == resource.LongRest && next.Profile.Edition == ruleset.DnD2024 {
		for _, step := range next.Draft.Progression.Steps {
			if step.ClassID == "druid" {
				next.Starter.WildShape.ReplaceAllowed = true
			}
		}
		if len(next.Starter.WildShape.Known) == 0 {
			next.Starter.WildShape.ReplaceAllowed = false
		}
	}
	recoverStarterCustomRestCharges(next.Starter, completed.Event == resource.LongRest)
	recoverStarterPersonalAbilities(next.Starter, completed.Event == resource.LongRest)
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

// ApplyStarterStonecunning persists use, bonus budget and timed sense together.
func ApplyStarterStonecunning(d Document, eligible bool) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if next.Profile.Edition != ruleset.DnD2024 {
		return Document{}, ruleset.ErrUnavailable
	}
	r, err := UseSavedStonecunning(next.savedStarter(), next.Starter.Turn, next.Starter.Lifecycle, eligible && starterCanAct(next.Starter))
	if err != nil {
		return Document{}, err
	}
	replaceStarterBuild(&next, r.Build)
	next.Starter.Turn, next.Starter.Lifecycle = r.Turn, r.Lifecycle
	return validatedStarterCandidate(next)
}

// ApplyStarterCast persists the acquired spell's action and resource cost.
// The trusted gate establishes components, targets and reaction eligibility.
func ApplyStarterCast(d Document, accessID, poolID string, gate action.Gate) (Document, error) {
	return ApplyStarterTargetedCast(d, accessID, poolID, gate, false)
}

func ApplyStarterTargetedCast(d Document, accessID, poolID string, gate action.Gate, self bool) (Document, error) {
	return ApplyStarterSpellCast(d, accessID, poolID, gate, self, StarterSpellUse{}, roll.RandomFace)
}

func ApplyStarterSpellCast(d Document, accessID, poolID string, gate action.Gate, self bool, use StarterSpellUse, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	if !starterCanAct(next.Starter) {
		return Document{}, action.BlockIneligible
	}
	if v.Armor.SpellcastingBlocked || next.Starter.WildShape.Active != "" && starterClassLevels(v.Build.Preview.Starter.Preview)["druid"] < 18 {
		return Document{}, fmt.Errorf("spellcasting blocked by armor, rage or wild shape")
	}
	spell, err := starterSpellDefinition(next, accessID, v)
	if err != nil {
		return Document{}, err
	}
	level := spell.Level
	for _, group := range [][]magic.SpellView{v.Build.Preview.Spells, v.Build.Preview.ClassSpellViews, v.Build.Preview.OriginSpells} {
		for _, entry := range group {
			for _, mode := range entry.Modes {
				if mode.AccessID == accessID {
					for _, option := range mode.Options {
						if option.PoolID == poolID {
							level = max(level, option.Level)
						}
					}
				}
			}
		}
	}
	metamagic, err := starterMetamagicRecord(next, v.Build.Preview.Starter.Preview, spell, level, use)
	if err != nil {
		return Document{}, err
	}
	var r SavedStarterCastResult
	switch {
	case strings.HasPrefix(accessID, "wizard:"), strings.HasPrefix(accessID, "class:"):
		r, err = CastSavedStarterSpell(next.savedStarter(), next.Starter.Turn, accessID, poolID, gate, use.hasMetamagic("quickened"))
	case strings.HasPrefix(accessID, "origin:magic-initiate:"), strings.HasPrefix(accessID, "feat:magic-initiate-"), strings.HasPrefix(accessID, magic.HumanMagicInitiatePrefix):
		r, err = CastSavedMagicInitiate(next.savedStarter(), next.Starter.Turn, accessID, poolID, gate, use.hasMetamagic("quickened"))
	default:
		return Document{}, fmt.Errorf("unsupported spell access source")
	}
	if err != nil {
		return Document{}, err
	}
	replaceStarterBuild(&next, r.Build)
	next.Starter.Turn = r.Turn
	level = max(spell.Level, r.Option.Level)
	if metamagic != nil {
		next.Starter.Remaining[starterSorceryPointPool] -= metamagic.Cost
		if metamagic.FreeChoice != "" && next.Starter.Turn.Mode == action.Tracked {
			next.Starter.Turn.FreeMetamagicUsed = true
		}
		next.Starter.LastMetamagic = metamagic
		level = metamagic.EffectiveLevel
	}
	if err := finishStarterSpellCast(next, spell, level, self, use, rng); err != nil {
		return Document{}, err
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}
