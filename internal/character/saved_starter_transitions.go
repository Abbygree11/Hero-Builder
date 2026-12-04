package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/exhaustion"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

// WizardLevelAdditions contains new acquisitions at the actual new wizard
// level only. Earlier acquisitions and the prepared list are not editable here.
type WizardLevelAdditions struct {
	CatalogVersion string
	Cantrips       []string
	Book           []string
}

// AdvanceSavedStarterBuild is a trusted pure transition, not an API command.
// Eligibility, resize decisions and encounter coordination belong to the
// caller. Missing supported choices remain visible in the resulting preview.
func AdvanceSavedStarterBuild(saved SavedStarterBuild, level BuilderLevel, additions WizardLevelAdditions, policies StarterAdvancementPolicies) (SavedStarterBuild, error) {
	return AdvanceSavedStarterBuildWithOrigin(saved, level, additions, nil, policies)
}

// MagicInitiateReplacement is an optional exchange on the newly acquired level.
type MagicInitiateReplacement struct {
	From string
	To   string
}

// AdvanceSavedStarterBuildWithOrigin combines one actual level with an optional
// origin spell exchange. No rest or refill occurs; the original feat is retained.
func AdvanceSavedStarterBuildWithOrigin(saved SavedStarterBuild, level BuilderLevel, additions WizardLevelAdditions, replacement *MagicInitiateReplacement, policies StarterAdvancementPolicies) (SavedStarterBuild, error) {
	before, err := RestoreStarterBuild(saved)
	if err != nil {
		return SavedStarterBuild{}, err
	}
	d := saved.Draft
	step := (BuilderProgression{Steps: []BuilderLevel{level}}).selection().Steps[0]
	next, err := advanceStarterSession(builderInput(d.Base), d.Origin, d.Progression.selection(), step, before.Preview.Starter.Session, before.Conditions, policies, saved.itemSources)
	if err != nil {
		return SavedStarterBuild{}, err
	}
	d.Progression.Steps = append(slices.Clone(d.Progression.Steps), level)
	if replacement != nil {
		d.Choices.MagicInitiateChanges = append(slices.Clone(d.Choices.MagicInitiateChanges), magic.MagicInitiateChange{
			AtLevel: len(d.Progression.Steps),
			From:    replacement.From,
			To:      replacement.To,
		})
	}
	if additions.CatalogVersion != "" || len(additions.Cantrips) != 0 || len(additions.Book) != 0 {
		if level.ClassID != "wizard" {
			return SavedStarterBuild{}, fmt.Errorf("wizard acquisitions require a new wizard level")
		}
		if additions.CatalogVersion != "" {
			if before.Preview.Wizard != nil {
				return SavedStarterBuild{}, fmt.Errorf("wizard catalog is already pinned")
			}
			id, version, err := magic.ClassSpellCatalogRef(d.Progression.Profile, d.Choices.SpellPackages)
			if err != nil {
				return SavedStarterBuild{}, err
			}
			if len(d.Choices.SpellPackages) != 0 && additions.CatalogVersion != version {
				return SavedStarterBuild{}, fmt.Errorf("wizard catalog version differs from selected packages")
			}
			d.Choices.Wizard = &magic.WizardChoices{CatalogID: id, Version: additions.CatalogVersion}
		}
		after, err := PreviewBuilderDraft(d)
		if err != nil {
			return SavedStarterBuild{}, err
		}
		if after.Wizard == nil {
			return SavedStarterBuild{}, fmt.Errorf("missing wizard acquisition context")
		}
		oldLimit := 0
		if before.Preview.Wizard != nil {
			oldLimit = before.Preview.Wizard.CantripLimit
		}
		if len(additions.Cantrips) > after.Wizard.CantripLimit-oldLimit {
			return SavedStarterBuild{}, fmt.Errorf("cantrip acquisitions exceed new level allowance")
		}
		classLevel := 0
		for _, c := range next.Preview.Progression.Classes {
			if c.ClassID == "wizard" {
				classLevel = c.Level
			}
		}
		w := magic.WizardChoices{CatalogID: after.Wizard.Selection.CatalogID, Version: after.Wizard.Selection.Version}
		if d.Choices.Wizard != nil {
			w = *d.Choices.Wizard
		}
		w.Cantrips = append(slices.Clone(w.Cantrips), additions.Cantrips...)
		w.Book = slices.Clone(w.Book)
		for _, id := range additions.Book {
			w.Book = append(w.Book, magic.LearnedWizardSpell{SpellID: id, ClassLevel: classLevel})
		}
		d.Choices.Wizard = &w
	}
	return saved.capture(d, next.Session, next.Conditions)
}

type SavedStarterSecondWindResult struct {
	Build  SavedStarterBuild
	Turn   action.State
	Healed int64
}

// UseSavedStarterSecondWind returns the updated checkpoint and turn together.
// The trusted caller must commit both atomically and reject stale revisions.
func UseSavedStarterSecondWind(saved SavedStarterBuild, turn action.State, face int, eligible bool) (SavedStarterSecondWindResult, error) {
	view, err := RestoreStarterBuild(saved)
	if err != nil {
		return SavedStarterSecondWindResult{}, err
	}
	d := saved.Draft
	next, err := useStarterSecondWind(builderInput(d.Base), d.Origin, d.Progression.selection(), view.Preview.Starter.Session, turn, face, eligible && view.Conditions.Status == health.ActiveLife, saved.itemSources, view.Conditions)
	if err != nil {
		return SavedStarterSecondWindResult{}, err
	}
	build, err := saved.capture(d, next.Session, view.Conditions)
	if err != nil {
		return SavedStarterSecondWindResult{}, err
	}
	return SavedStarterSecondWindResult{Build: build, Turn: next.Turn, Healed: next.Healed}, nil
}

type SavedStarterCastResult struct {
	Build  SavedStarterBuild
	Turn   action.State
	Option magic.SpellOption
}

// CastSavedStarterSpell derives spell access from the stored choices, not a
// supplied grant. It spends the actual slot and action budget together, but
// returns only a formula preview: target effects are not applied here.
func CastSavedStarterSpell(saved SavedStarterBuild, turn action.State, accessID, poolID string, gate action.Gate, quickened ...bool) (SavedStarterCastResult, error) {
	view, err := RestoreStarterBuild(saved)
	if err != nil {
		return SavedStarterCastResult{}, err
	}
	p := view.Preview
	if view.Conditions.Status != health.ActiveLife {
		return SavedStarterCastResult{}, fmt.Errorf("starter spell unavailable")
	}
	selection := p.ClassMagic.Selection
	if p.Wizard != nil && slices.ContainsFunc(p.Wizard.Selection.Access, func(a magic.SpellAccess) bool { return a.ID == accessID }) {
		selection = p.Wizard.Selection
	}
	if !slices.ContainsFunc(selection.Access, func(a magic.SpellAccess) bool { return a.ID == accessID }) {
		return SavedStarterCastResult{}, fmt.Errorf("starter spell unavailable")
	}
	mods := classMagicModifiers(p.Starter.Preview.Snapshot.Abilities.Scores)
	session := copySession(p.Starter.Session)
	var pools []resource.Recoverable
	for _, r := range session.Resources {
		if r.Pool.Definition.Kind == resource.SpellSlot || r.Pool.Definition.Kind == resource.PactSlot {
			pools = append(pools, r)
		}
	}
	pools = appendStarterCreatedPools(pools, saved.createdSlots)
	next, balances, option, err := action.Cast(turn, selection, p.Starter.Preview.Progression.Classes, "", pools, mods, accessID, poolID, gate.Eligible, gate.ReactionConfirmed, quickened...)
	if err != nil {
		return SavedStarterCastResult{}, err
	}
	updated := make(map[string]resource.Recoverable, len(balances))
	for _, r := range balances {
		updated[r.Pool.Definition.ID] = r
	}
	for i, r := range session.Resources {
		if v, ok := updated[r.Pool.Definition.ID]; ok {
			session.Resources[i] = v
		}
	}
	saved.createdSlots = captureStarterCreatedSlots(balances)
	build, err := saved.capture(saved.Draft, session, view.Conditions)
	if err != nil {
		return SavedStarterCastResult{}, err
	}
	return SavedStarterCastResult{Build: build, Turn: next, Option: option}, nil
}

// WeaponMasteryReplacement selects an acquired weapon kind in a class.
type WeaponMasteryReplacement struct {
	ClassID string
	From    string
	To      string
}

// ConfirmedStarterRest validates class-specific mastery replacements together.
// Rest eligibility, drills and protection against replay belong to the caller.
type ConfirmedStarterRest struct {
	Event                resource.Event
	Rolls                []rest.HitDieRoll
	Inputs               map[string]resource.RecoveryInput
	Allocation           map[string]int64
	Preparation          *magic.WizardPreparation
	ClassPreparation     []magic.ClassPreparation
	Mastery              *WeaponMasteryReplacement
	MasteryChanges       []WeaponMasteryReplacement
	SorcerousRestoration bool
	Ate                  bool
	Drank                bool
}

type SavedStarterRestResult struct {
	Build SavedStarterBuild
	View  rest.View
}

// CompleteSavedStarterRest selects the edition's existing recovery policy.
// No lifecycle or turn ledger is present in this intermediate checkpoint.
func CompleteSavedStarterRest(saved SavedStarterBuild, completed ConfirmedStarterRest) (SavedStarterRestResult, error) {
	view, err := RestoreStarterBuild(saved)
	if err != nil {
		return SavedStarterRestResult{}, err
	}
	if view.Conditions.Status == health.TerminalLife {
		return SavedStarterRestResult{}, fmt.Errorf("rest unavailable in terminal state")
	}
	d := saved.Draft
	if completed.Preparation != nil {
		if completed.Event != resource.LongRest || d.Choices.Wizard == nil || view.Preview.Wizard == nil {
			return SavedStarterRestResult{}, fmt.Errorf("ordinary wizard preparation requires a long rest and a stored spellbook")
		}
		p := view.Preview.Starter.Preview
		choices, err := magic.PrepareWizardAfterLongRest(d.Progression.Profile, p.Progression.Classes, p.Progression.Scores.INT, *d.Choices.Wizard, *completed.Preparation)
		if err != nil {
			return SavedStarterRestResult{}, err
		}
		d.Choices.Wizard = &choices
	}
	if len(completed.ClassPreparation) != 0 {
		if completed.Event != resource.LongRest {
			return SavedStarterRestResult{}, fmt.Errorf("class spell preparation requires long rest")
		}
		p := view.Preview.Starter.Preview
		d.Choices.ClassSpells, err = magic.PrepareClassesAfterLongRest(d.Progression.Profile, p.Progression.Classes, p.Progression.Scores, d.Choices.ClassSpells, completed.ClassPreparation, d.Choices.SpellPackages...)
		if err != nil {
			return SavedStarterRestResult{}, err
		}
	}
	if completed.Mastery != nil || len(completed.MasteryChanges) != 0 {
		if completed.Event != resource.LongRest || completed.Mastery != nil && len(completed.MasteryChanges) != 0 {
			return SavedStarterRestResult{}, fmt.Errorf("invalid weapon mastery rest choices")
		}
		replacements := completed.MasteryChanges
		if completed.Mastery != nil {
			replacements = []WeaponMasteryReplacement{*completed.Mastery}
		}
		changes := make([]progression.MasteryChange, 0, len(replacements))
		for _, change := range replacements {
			changes = append(changes, progression.MasteryChange{
				AfterLevel: len(d.Progression.Steps),
				ClassID:    change.ClassID,
				From:       change.From,
				To:         change.To,
			})
		}
		changes, err = progression.ValidateMasteryRestChanges(view.Preview.Starter.Preview.Progression, changes)
		if err != nil {
			return SavedStarterRestResult{}, err
		}
		d.Progression.MasteryChanges = append(slices.Clone(d.Progression.MasteryChanges), changes...)
		if _, err := PreviewBuilderDraft(d); err != nil {
			return SavedStarterRestResult{}, err
		}
	}
	policy, err := rest.PolicyForProfile(d.Progression.Profile)
	if err != nil {
		return SavedStarterRestResult{}, err
	}
	current := view.Preview.Starter.Session
	plan, err := rest.PreviewWithPolicy(current, policy, completed.Event, completed.Rolls, completed.Inputs, completed.Allocation)
	if err != nil {
		return SavedStarterRestResult{}, err
	}
	next, err := plan.ConfirmWithPolicy(current, policy)
	if err != nil {
		return SavedStarterRestResult{}, err
	}
	if completed.SorcerousRestoration {
		if err := applyStarterSorcerousRestoration(view.Preview.Starter.Preview, completed.Event, &next, &plan.View); err != nil {
			return SavedStarterRestResult{}, err
		}
	}
	conditions := view.Conditions
	if completed.Event != resource.LongRest && (completed.Ate || completed.Drank) {
		return SavedStarterRestResult{}, fmt.Errorf("food and drink confirmation requires a long rest")
	}
	if completed.Event == resource.LongRest && conditions.Exhaustion > 0 {
		ep, err := exhaustion.PolicyForProfile(d.Progression.Profile)
		if err != nil {
			return SavedStarterRestResult{}, err
		}
		x, err := exhaustion.AfterLongRest(ep, conditions.Exhaustion, completed.Ate, completed.Drank)
		if err != nil {
			return SavedStarterRestResult{}, err
		}
		if x.Level != conditions.Exhaustion {
			conditions.Exhaustion = x.Level
			p, err := PreviewBuilderDraft(d)
			if err != nil {
				return SavedStarterRestResult{}, err
			}
			if err := applyStarterRuntimeItemEffects(&p.Starter, saved.itemSources); err != nil {
				return SavedStarterRestResult{}, err
			}
			if err := applyStarterExhaustion(&p.Starter, conditions); err != nil {
				return SavedStarterRestResult{}, err
			}
			next.HP.Maximum = p.Starter.Session.HP.Maximum
			next.HP.Current = next.HP.Maximum
			plan.View.AfterHP = next.HP
		}
	}
	if next.HP.Current > 0 {
		conditions.Status = health.ActiveLife
		conditions.Successes, conditions.Failures = 0, 0
	}
	if completed.Event == resource.LongRest {
		saved.createdSlots = nil
	}
	build, err := saved.capture(d, next, conditions)
	if err != nil {
		return SavedStarterRestResult{}, err
	}
	return SavedStarterRestResult{Build: build, View: plan.View}, nil
}
