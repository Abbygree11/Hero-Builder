package magic

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// WizardPreparation is a requested ordinary prepared list and trusted
// confirmed study time. It is not proof of rest or spellbook availability.
type WizardPreparation struct {
	Prepared     []string
	StudyMinutes int
}

// PrepareWizardAfterLongRest validates only the ordinary wizard list after
// a trusted completed long rest. It cannot change acquisitions or catalog.
// Explicit replacement requires the full ordinary preparation quota; an
// incomplete checkpoint may retain its previous list by omitting the change.
func PrepareWizardAfterLongRest(profile ruleset.Ref, classes []ClassLevel, intelligence int, previous WizardChoices, change WizardPreparation) (WizardChoices, error) {
	before, err := ResolveWizardChoices(profile, classes, intelligence, previous)
	if err != nil {
		return WizardChoices{}, err
	}
	if len(change.Prepared) != before.PreparedLimit || change.StudyMinutes < 0 {
		return WizardChoices{}, fmt.Errorf("invalid ordinary preparation quota or study time")
	}
	next := previous
	next.Cantrips = slices.Clone(previous.Cantrips)
	next.Book = slices.Clone(previous.Book)
	next.Prepared = slices.Clone(change.Prepared)
	if _, err := ResolveWizardChoices(profile, classes, intelligence, next); err != nil {
		return WizardChoices{}, err
	}
	oldIDs := slices.Clone(previous.Prepared)
	newIDs := slices.Clone(next.Prepared)
	slices.Sort(oldIDs)
	slices.Sort(newIDs)
	switch profile.Edition {
	case ruleset.DnD2014:
		if !slices.Equal(oldIDs, newIDs) {
			catalog, err := StarterSpellCatalog(profile, previous.CatalogID, previous.Version)
			if err != nil {
				return WizardChoices{}, err
			}
			minutes := 0
			for _, id := range next.Prepared {
				spell, err := catalog.lookup(id)
				if err != nil {
					return WizardChoices{}, err
				}
				minutes += spell.Level
			}
			if change.StudyMinutes < minutes {
				return WizardChoices{}, fmt.Errorf("wizard preparation requires at least %d study minutes", minutes)
			}
		}
	case ruleset.DnD2024:
		if change.StudyMinutes != 0 {
			return WizardChoices{}, fmt.Errorf("unexpected 2014 study time for 2024 preparation")
		}
	default:
		return WizardChoices{}, ruleset.ErrUnavailable
	}
	// Reordering an identical set is not a new game choice.
	if slices.Equal(oldIDs, newIDs) {
		next.Prepared = slices.Clone(previous.Prepared)
	}
	return next, nil
}
