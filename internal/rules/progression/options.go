package progression

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
)

type NextOption struct {
	ClassID               string
	ClassLevel            int
	HitDie                int
	Subclasses            []string
	RequiresASI           bool
	Improvements          [][]Increase
	Feats                 []string
	FeatIncreases         map[string][]effect.Stat
	WeaponMasteryRequired int
	WeaponMasteryOptions  []string
	Blocked               string
}

// NextOptions enumerates starter class and advancement choices at the next
// actual level. It does not choose a die roll, commit a step, or claim that
// the partial catalog covers all official options.
func NextOptions(start ability.Scores, actual Selection) ([]NextOption, error) {
	r, err := Resolve(start, actual)
	if err != nil {
		return nil, err
	}
	if len(actual.Steps) == 20 {
		return []NextOption{}, nil
	}
	defs, err := StarterClasses(actual.Profile, actual.CatalogID, actual.Version)
	if err != nil {
		return nil, err
	}
	levels := map[string]int{}
	for _, c := range r.Classes {
		levels[c.ClassID] = c.Level
	}
	stats := []effect.Stat{effect.STR, effect.DEX, effect.CON, effect.INT, effect.WIS, effect.CHA}
	out := make([]NextOption, 0, len(defs))
	for _, d := range defs {
		o := NextOption{ClassID: d.ID, ClassLevel: levels[d.ID] + 1, HitDie: d.HitDie}
		if levels[d.ID] == 0 {
			if !actual.AllowMulticlass {
				o.Blocked = "multiclass_disabled"
			} else if !qualifies(d.ID, r.Scores) {
				o.Blocked = "new_class_prerequisite"
			} else {
				for _, c := range r.Classes {
					if !qualifies(c.ClassID, r.Scores) {
						o.Blocked = "existing_class_prerequisite"
						break
					}
				}
			}
		}
		if d.ID == "fighter" {
			o.WeaponMasteryRequired = newMasteryChoices(actual.Profile, o.ClassLevel)
			if o.WeaponMasteryRequired > 0 {
				c, err := weapon.StarterCatalog(actual.Profile, weapon.StarterCatalogID, weapon.StarterVersion)
				if err != nil {
					return nil, err
				}
				for _, w := range c.Weapons {
					if w.Mastery != "" && !r.WeaponMastery.Has(w.ID) {
						o.WeaponMasteryOptions = append(o.WeaponMasteryOptions, w.ID)
					}
				}
			}
		}
		if o.ClassLevel == d.SubclassLevel {
			o.Subclasses = slices.Clone(d.Subclasses)
		}
		if slices.Contains(d.ASILevels, o.ClassLevel) {
			o.RequiresASI = true
			for i, stat := range stats {
				a := []Increase{{Stat: stat, Amount: 2}}
				if _, err := improvement(r.Scores, a, len(actual.Steps)+1); err == nil {
					o.Improvements = append(o.Improvements, a)
				}
				for _, other := range stats[i+1:] {
					a := []Increase{{Stat: stat, Amount: 1}, {Stat: other, Amount: 1}}
					if _, err := improvement(r.Scores, a, len(actual.Steps)+1); err == nil {
						o.Improvements = append(o.Improvements, a)
					}
				}
			}
			for _, feat := range availableAdvancementFeats(actual.Profile, r.Scores, r.Feats, len(actual.Steps)+1, r.Classes) {
				o.Feats = append(o.Feats, feat.ID)
				if len(feat.Increase) > 0 {
					if o.FeatIncreases == nil {
						o.FeatIncreases = map[string][]effect.Stat{}
					}
					o.FeatIncreases[feat.ID] = feat.Increase
				}
			}
			if o.Blocked == "" && len(o.Improvements) == 0 && len(o.Feats) == 0 {
				o.Blocked = "no_supported_advancement_choice"
			}
		}
		out = append(out, o)
	}
	return out, nil
}
