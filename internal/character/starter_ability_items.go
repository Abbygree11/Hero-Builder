package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type starterItemEffectDefinition struct {
	Abilities     []effect.AbilityEffect
	Bonuses       []effect.NumericEffect
	UnarmoredOnly bool
}

var starterItemEffectDefinitions = map[string]starterItemEffectDefinition{
	"gauntlets-of-ogre-power": {Abilities: []effect.AbilityEffect{{ID: "ability-minimum", Stat: effect.STR, Operation: effect.Minimum, Amount: 19}}},
	"headband-of-intellect":   {Abilities: []effect.AbilityEffect{{ID: "ability-minimum", Stat: effect.INT, Operation: effect.Minimum, Amount: 19}}},
	"ring-of-protection":      {Bonuses: []effect.NumericEffect{{ID: "ac", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 1}}},
	"cloak-of-protection":     {Bonuses: []effect.NumericEffect{{ID: "ac", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 1}}},
	"bracers-of-defense":      {Bonuses: []effect.NumericEffect{{ID: "ac", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 2}}, UnarmoredOnly: true},
}

func starterItemSources(p ruleset.Ref, s *StarterState) []effect.Source {
	var sources []effect.Source
	for _, item := range s.Items {
		if !slices.Contains(s.ActiveMagicItemIDs, item.ID) || item.Details.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, item.ID) {
			continue
		}
		if item.Origin == nil {
			sources = append(sources, starterCustomItemSource(item, s.CustomItemModifiers[item.ID]))
			continue
		}
		def, ok := starterItemEffectDefinitions[starterPassiveMagicID(p, item)]
		if !ok || def.UnarmoredOnly && (s.ArmorID != "" || s.ShieldID != "") {
			continue
		}
		sources = append(sources, effect.Source{ID: "magic-item:" + item.ID, Name: item.Details.Name, Kind: effect.Item, Effects: def.Abilities, Bonuses: def.Bonuses})
	}
	return sources
}

// Apply runtime equipment after the constructor has resolved all permanent
// choices and prepared-spell quotas. These item modifiers change neither
// Constitution nor a pool's capacity.
func applyStarterItemEffects(snap *Snapshot, sources []effect.Source) error {
	if len(sources) == 0 {
		return nil
	}
	resolved, err := effect.ResolveAbilities(snap.Abilities.Scores, ability.Standard, sources, nil)
	if err != nil {
		return err
	}
	for _, change := range resolved.Changes {
		if change.Before == change.After {
			continue
		}
		before, err := ability.Modifier(change.Before)
		if err != nil {
			return err
		}
		after, err := ability.Modifier(change.After)
		if err != nil {
			return err
		}
		delta := int64(after - before)
		snap.Abilities.Changes = append(snap.Abilities.Changes, change)
		if delta == 0 {
			continue
		}
		for i := range snap.Checks {
			r := &snap.Checks[i]
			if r.Stat != check.Stat(change.Stat) {
				continue
			}
			// Check and roll contributions require unique source IDs.
			at := slices.IndexFunc(r.Contributions, func(c check.Contribution) bool { return c.ID == change.SourceID })
			if at < 0 {
				r.Contributions = append(r.Contributions, check.Contribution{ID: change.SourceID, Name: change.SourceName, Value: delta})
			} else {
				r.Contributions[at].Value += delta
			}
			r.Total += delta
			if r.Passive != nil {
				value := *r.Passive + delta
				r.Passive = &value
			}
		}
	}
	snap.Abilities.Scores = resolved.Scores
	numeric, err := effect.ResolveNumeric(snap.Level, sources, nil)
	if err != nil {
		return err
	}
	snap.Numeric.Contributions = append(snap.Numeric.Contributions, numeric.Contributions...)
	return nil
}
