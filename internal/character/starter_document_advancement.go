package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterLevelChange is a trusted level-up confirmation. Resize policies
// must be resolved from the applicable rule and actual old/new capacities.
// It is not a public DTO, and does not imply a completed rest.
type StarterLevelChange struct {
	Level             BuilderLevel
	Wizard            WizardLevelAdditions
	MagicInitiate     *MagicInitiateReplacement
	PreparedAdditions []string
	ClassMagic        *magic.ClassSpellChoices
	Policies          StarterAdvancementPolicies
}

// ApplyStarterAdvancement appends one actual level without reissuing any
// initial property. The bounded catalog must cover the acquired choices.
// Existing 2014 wizard preparation stays as-is until a confirmed long rest;
// 2024 wizard quota growth is filled by explicit additions, not replacements.
func ApplyStarterAdvancement(d Document, change StarterLevelChange) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if next.Starter.Turn.Mode != action.Untracked || next.Starter.Conditions.Status != health.ActiveLife {
		return Document{}, fmt.Errorf("advancement requires active untracked character")
	}
	before, err := RestoreStarterBuild(next.savedStarter())
	if err != nil {
		return Document{}, err
	}
	b, err := AdvanceSavedStarterBuildWithOrigin(next.savedStarter(), change.Level, change.Wizard, change.MagicInitiate, change.Policies)
	if err != nil {
		return Document{}, err
	}
	p, err := PreviewBuilderDraft(b.Draft)
	if err != nil {
		return Document{}, err
	}
	if err := applyClassMagicAdditions(&b.Draft, change.Level.ClassID, before.Preview.ClassMagic, p.ClassMagic, change.ClassMagic); err != nil {
		return Document{}, err
	}
	p, err = PreviewBuilderDraft(b.Draft)
	if err != nil {
		return Document{}, err
	}
	oldWizard := before.Preview.Wizard
	if len(change.PreparedAdditions) != 0 {
		if change.Level.ClassID != "wizard" || p.Wizard == nil || b.Draft.Choices.Wizard == nil ||
			(next.Profile.Edition == ruleset.DnD2014 && oldWizard != nil) {
			return Document{}, fmt.Errorf("preparation additions unavailable at this level")
		}
		oldLimit := 0
		if oldWizard != nil {
			oldLimit = oldWizard.PreparedLimit
		}
		if len(change.PreparedAdditions) > p.Wizard.PreparedLimit-oldLimit {
			return Document{}, fmt.Errorf("preparation additions exceed newly acquired quota")
		}
		w := *b.Draft.Choices.Wizard
		w.Prepared = append(slices.Clone(w.Prepared), change.PreparedAdditions...)
		b.Draft.Choices.Wizard = &w
		p, err = PreviewBuilderDraft(b.Draft)
		if err != nil {
			return Document{}, err
		}
	}
	r := p.Starter.Preview.Progression
	if p.MissingSkills != 0 || p.MissingTools != 0 || p.MissingExpertise != 0 || r.MissingScholar || r.Metamagic.Missing != 0 || len(r.FightingStyles.MissingLevels) != 0 || len(r.WeaponMastery.Missing) != 0 {
		return Document{}, fmt.Errorf("incomplete class feature choices")
	}
	if p.Wizard != nil {
		for _, gap := range p.Wizard.Missing {
			if gap.Kind == "prepared" && oldWizard != nil && next.Profile.Edition == ruleset.DnD2014 {
				continue
			}
			return Document{}, fmt.Errorf("incomplete wizard choices: %s", gap.Kind)
		}
	}
	replaceStarterBuild(&next, b)
	return validatedStarterCandidate(next)
}
