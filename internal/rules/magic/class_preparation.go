package magic

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type ClassPreparation struct {
	ClassID      string
	Spells       []string
	StudyMinutes int
}

// DailyPreparationReplacements returns -1 for a freely replaceable prepared
// list, one for a single daily replacement, and zero when this class's list
// only changes at level-up. It does not grant bonus subclass spells.
func DailyPreparationReplacements(profile ruleset.Ref, classID string) int {
	switch classID {
	case "cleric", "druid":
		return -1
	case "paladin":
		if profile.Edition == ruleset.DnD2014 {
			return -1
		}
		return 1
	case "ranger":
		if profile.Edition == ruleset.DnD2024 {
			return 1
		}
	}
	return 0
}

func PrepareClassesAfterLongRest(profile ruleset.Ref, classes []ClassLevel, scores ability.Scores, previous []ClassSpellChoices, changes []ClassPreparation, packages ...string) ([]ClassSpellChoices, error) {
	before, err := ResolveClassSpellChoices(profile, classes, scores, previous, packages...)
	if err != nil {
		return nil, err
	}
	next := slices.Clone(previous)
	catalog, err := StarterSpellCatalog(profile, before.Selection.CatalogID, before.Selection.Version)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, change := range changes {
		limit, ok := before.Limits[change.ClassID]
		maxChanges := DailyPreparationReplacements(profile, change.ClassID)
		if !ok || maxChanges == 0 || seen[change.ClassID] || len(change.Spells) != limit.Spells || change.StudyMinutes < 0 {
			return nil, fmt.Errorf("invalid daily class spell preparation")
		}
		seen[change.ClassID] = true
		i := slices.IndexFunc(next, func(c ClassSpellChoices) bool { return c.ClassID == change.ClassID })
		if i < 0 {
			return nil, fmt.Errorf("missing stored class spell choices")
		}
		old := next[i]
		added, removed, minutes := 0, 0, 0
		for _, id := range change.Spells {
			def, err := catalog.lookup(id)
			if err != nil {
				return nil, err
			}
			minutes += def.Level
			if !slices.Contains(old.Spells, id) {
				added++
			}
		}
		for _, id := range old.Spells {
			if !slices.Contains(change.Spells, id) {
				removed++
			}
		}
		if maxChanges > 0 && (added > maxChanges || removed > maxChanges) {
			return nil, fmt.Errorf("daily replacement exceeds class allowance")
		}
		if profile.Edition == ruleset.DnD2014 {
			if (added > 0 || removed > 0) && change.StudyMinutes < minutes {
				return nil, fmt.Errorf("insufficient preparation time")
			}
		} else if change.StudyMinutes != 0 {
			return nil, fmt.Errorf("unexpected 2014 study time")
		}
		if added != 0 || removed != 0 {
			next[i].Spells = slices.Clone(change.Spells)
		}
	}
	if _, err := ResolveClassSpellChoices(profile, classes, scores, next, packages...); err != nil {
		return nil, err
	}
	return next, nil
}
