package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func classMagicModifiers(s ability.Scores) map[check.Stat]int {
	intel, _ := ability.Modifier(s.INT)
	wisdom, _ := ability.Modifier(s.WIS)
	charisma, _ := ability.Modifier(s.CHA)
	return map[check.Stat]int{check.INT: intel, check.WIS: wisdom, check.CHA: charisma}
}

func projectOrdinaryClassSpells(out *StarterChoicePreview, choices []magic.ClassSpellChoices, packages ...string) error {
	p := out.Starter.Preview
	a, err := magic.ResolveClassSpellChoices(p.Progression.Profile, p.Progression.Classes, p.Snapshot.Abilities.Scores, choices, packages...)
	if err != nil {
		return err
	}
	out.ClassMagic = a
	return refreshOrdinaryClassSpells(out)
}

func refreshOrdinaryClassSpells(out *StarterChoicePreview) error {
	if len(out.ClassMagic.Selection.Access) == 0 {
		return nil
	}
	p := out.Starter.Preview
	var pools []resource.Recoverable
	for _, r := range out.Starter.Session.Resources {
		if r.Pool.Definition.Kind == resource.SpellSlot || r.Pool.Definition.Kind == resource.PactSlot {
			pools = append(pools, r)
		}
	}
	pools = appendStarterCreatedPools(pools, out.createdSlots)
	var err error
	out.ClassSpellViews, err = magic.PreviewSpellListAllSlots(out.ClassMagic.Selection, p.Progression.Classes, "", pools, classMagicModifiers(p.Snapshot.Abilities.Scores))
	return err
}
