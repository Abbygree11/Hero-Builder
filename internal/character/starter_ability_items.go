package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterAbilityItemStat(id string) effect.Stat {
	switch id {
	case "gauntlets-of-ogre-power":
		return effect.STR
	case "headband-of-intellect":
		return effect.INT
	default:
		return ""
	}
}

func starterAbilityItemSources(p ruleset.Ref, s *StarterState) []effect.Source {
	var sources []effect.Source
	for _, item := range s.Items {
		if !slices.Contains(s.ActiveMagicItemIDs, item.ID) || !slices.Contains(s.AttunedItemIDs, item.ID) {
			continue
		}
		stat := starterAbilityItemStat(starterPassiveMagicID(p, item))
		if stat != "" {
			sources = append(sources, effect.Source{
				ID: "magic-item:" + item.ID, Name: item.Details.Name, Kind: effect.Item,
				Effects: []effect.AbilityEffect{{ID: "ability-minimum", Stat: stat, Operation: effect.Minimum, Amount: 19}},
			})
		}
	}
	return sources
}

// Apply runtime equipment after the constructor has resolved all permanent
// choices and prepared-spell quotas. These item modifiers change neither
// Constitution nor a pool's capacity.
func applyStarterAbilityItems(snap *Snapshot, sources []effect.Source) error {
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
			r.Contributions = append(r.Contributions, check.Contribution{ID: change.SourceID, Name: change.SourceName, Value: delta})
			r.Total += delta
			if r.Passive != nil {
				value := *r.Passive + delta
				r.Passive = &value
			}
		}
	}
	snap.Abilities.Scores = resolved.Scores
	return nil
}
