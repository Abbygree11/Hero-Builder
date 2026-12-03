package character

import (
	"fmt"
	"slices"
	"strings"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type ProgressionPreview struct {
	Progression     progression.Result
	Origin          origin.Result
	OriginResources []resource.Recoverable
	Snapshot        Snapshot
}

// PreviewProgression projects a starter origin and ordered class choices
// from original scores. This bounded constructor preview does not accept
// other ability effects: their precedence and permanent prerequisites need
// an explicit policy before they can be composed safely.
func PreviewProgression(in Input, d OriginDraft, selection progression.Selection) (ProgressionPreview, error) {
	return previewProgression(in, d, selection, false)
}

func previewProgression(in Input, d OriginDraft, selection progression.Selection, initialPools bool) (ProgressionPreview, error) {
	if len(in.History) != 0 || in.Policy != ability.Standard || d.Selection.Profile != selection.Profile {
		return ProgressionPreview{}, fmt.Errorf("invalid constructor progression input")
	}
	for _, s := range in.Sources {
		if len(s.Effects) != 0 || s.Kind == effect.Class || s.Kind == effect.Subclass || s.Kind == effect.Feat ||
			s.Kind == effect.Species || s.Kind == effect.Background || strings.HasPrefix(s.ID, "progression:") || strings.HasPrefix(s.ID, "origin:") {
			return ProgressionPreview{}, fmt.Errorf("unsupported or already materialized progression source")
		}
	}
	catalog, err := d.catalog()
	if err != nil {
		return ProgressionPreview{}, err
	}
	initial, err := origin.Resolve(catalog, d.Selection, 1)
	if err != nil {
		return ProgressionPreview{}, err
	}
	start, err := effect.ResolveAbilities(in.Base, in.Policy, initial.Sources, nil)
	if err != nil {
		return ProgressionPreview{}, err
	}
	p, err := progression.Resolve(start.Scores, selection)
	if err != nil {
		return ProgressionPreview{}, err
	}
	currentOrigin, err := origin.Resolve(catalog, d.Selection, len(selection.Steps))
	if err != nil {
		return ProgressionPreview{}, err
	}
	for _, e := range currentOrigin.Entitlements {
		if e.Grant.Kind == origin.Feat && strings.HasPrefix(e.Grant.Target, "human-magic-initiate-") {
			id := strings.TrimPrefix(e.Grant.Target, "human-")
			if slices.Contains(p.Feats, id) || slices.ContainsFunc(currentOrigin.Entitlements, func(other origin.Entitlement) bool { return other.Grant.Kind == origin.Feat && other.Grant.Target == id }) {
				return ProgressionPreview{}, fmt.Errorf("magic initiate list already acquired")
			}
		}
		if e.Grant.Kind == origin.Feat && e.Grant.Target != "skilled" && slices.Contains(p.Feats, e.Grant.Target) {
			return ProgressionPreview{}, fmt.Errorf("nonrepeatable feat already acquired through origin")
		}
	}
	originPools, err := starterOriginPools(currentOrigin, len(selection.Steps))
	if err != nil {
		return ProgressionPreview{}, err
	}
	next := in
	next.History = p.History
	next.ACBases = append(slices.Clone(in.ACBases), starterCatalogACBases(p)...)
	if next.Equipment.ArmorID == "" && next.SelectedAC == "equipment:unarmored" {
		next.SelectedAC, err = starterBestUnarmoredBase(p.Scores, next.Equipment.ShieldID != "", next.ACBases)
		if err != nil {
			return ProgressionPreview{}, err
		}
	}
	next.ACBonuses = slices.Clone(in.ACBonuses)
	for _, bonus := range next.ACBonuses {
		if bonus.ID == "progression:fighting-style:defense" {
			return ProgressionPreview{}, fmt.Errorf("fighting style bonus already materialized")
		}
	}
	if p.FightingStyles.Has("defense") && defenseArmorEligible(next, p.Profile) {
		next.ACBonuses = append(next.ACBonuses, armor.Bonus{ID: "progression:fighting-style:defense", Value: 1, Requirement: armor.WearingArmor})
	}
	next.Checks = slices.Clone(in.Checks)
	for i := range next.Checks {
		q := &next.Checks[i]
		if q.Kind == check.SavingThrow && slices.Contains(p.Capabilities.SavingThrows, q.Stat) && (q.Rank == check.None || q.Rank == check.Half) {
			q.Rank = check.Proficient
		}
	}
	if initialPools {
		if len(in.BaseCapacities) != 0 {
			return ProgressionPreview{}, fmt.Errorf("starter session requires unmaterialized pools")
		}
		next.BaseCapacities = map[string]int64{}
		for _, pool := range p.Capabilities.InitialResources {
			next.BaseCapacities[pool.Pool.Definition.ID] = pool.Pool.State.Capacity
		}
		for _, pool := range originPools {
			next.BaseCapacities[pool.Pool.Definition.ID] = pool.Pool.State.Capacity
		}
		for _, pool := range p.Capabilities.InitialHitDice {
			next.BaseCapacities[pool.Pool.Definition.ID] = pool.Pool.State.Capacity
		}
	}
	next.Sources = append(append([]effect.Source(nil), in.Sources...), p.Sources...)
	combined, err := CalculateWithOrigin(next, lifecycle.State{}, nil, catalog, d.Selection)
	if err != nil {
		return ProgressionPreview{}, err
	}
	if combined.Snapshot.Abilities.Scores != p.Scores {
		return ProgressionPreview{}, fmt.Errorf("progression score projection differs")
	}
	return ProgressionPreview{Progression: p, Origin: combined.Origin, OriginResources: originPools, Snapshot: combined.Snapshot}, nil
}

// Equipment.CalculateAC independently validates ownership, armor formula and
// selection. For 2024 the style requires a recognized armor category; a
// custom category needs an explicit future policy, not an automatic bonus.
func defenseArmorEligible(in Input, profile ruleset.Ref) bool {
	if in.Equipment.ArmorID == "" {
		return false
	}
	if profile.Edition == ruleset.DnD2014 {
		return true
	}
	for _, i := range in.Items {
		if i.ID == in.Equipment.ArmorID && i.Details.Armor != nil {
			switch i.Details.Armor.Category {
			case "light", "medium", "heavy":
				return true
			}
		}
	}
	return false
}
