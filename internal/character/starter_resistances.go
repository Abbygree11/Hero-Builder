package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

var resistanceVariantTypes = []damage.Type{damage.Acid, damage.Cold, damage.Fire, damage.Force, damage.Lightning, damage.Necrotic, damage.Poison, damage.Psychic, damage.Radiant, damage.Thunder}

func resistanceVariant(id, prefix string) (damage.Type, bool) {
	raw, ok := strings.CutPrefix(id, prefix)
	kind := damage.Type(raw)
	return kind, ok && slices.Contains(resistanceVariantTypes, kind)
}

func starterPotionCost(p ruleset.Ref) action.Cost {
	if p.Edition == ruleset.DnD2024 {
		return action.Bonus
	}
	return action.Main
}

type SheetResistancePotion struct {
	ItemID string      `json:"itemId"`
	Type   damage.Type `json:"type"`
	Cost   action.Cost `json:"cost"`
}

func starterResistancePotion(p ruleset.Ref, item inventory.Instance) (damage.Type, bool) {
	if item.Origin == nil || item.Details.Kind != inventory.Consumable {
		return "", false
	}
	kind, ok := resistanceVariant(item.Origin.ID, "potion-of-resistance-")
	if !ok {
		return "", false
	}
	t, err := starterAcquisitionTemplate(p, "srd-magic-items", item.Origin.ID)
	return kind, err == nil && matchStarterItem(item, t)
}

const resistanceEffectPrefix = "magic:potion-of-resistance:"

func starterResistanceEffect(p ruleset.Ref, e lifecycle.Effect) (damage.Type, bool) {
	kind, ok := resistanceVariant(e.ID, resistanceEffectPrefix)
	if !ok || e.SourceID != "srd-magic-items:potion-of-resistance-"+string(kind) || len(e.Triggers) != 1 {
		return "", false
	}
	t := e.Triggers[0]
	if t.Kind != lifecycle.GameSeconds || t.Key != "" || t.Remaining < 1 || t.Remaining > 3600 {
		return "", false
	}
	_, err := starterAcquisitionTemplate(p, "srd-magic-items", "potion-of-resistance-"+string(kind))
	return kind, err == nil
}

func drinkStarterResistancePotion(next Document, at int, kind damage.Type, use StarterPotionUse) (Document, error) {
	if use.Faces != nil {
		return Document{}, fmt.Errorf("resistance potion requires no dice")
	}
	s := next.Starter
	item := s.Items[at]
	turn, _, err := action.Apply(s.Turn, nil, action.Use{Cost: starterPotionCost(next.Profile), Eligible: true})
	if err != nil {
		return Document{}, err
	}
	id := resistanceEffectPrefix + string(kind)
	e := lifecycle.Effect{ID: id, SourceID: "srd-magic-items:potion-of-resistance-" + string(kind), Triggers: []lifecycle.Trigger{{Kind: lifecycle.GameSeconds, Remaining: 3600}}}
	// A repeated same-type effect replaces its timer; different typed
	// resistances can coexist and never halve the same damage twice.
	s.Lifecycle.Active = slices.DeleteFunc(s.Lifecycle.Active, func(old lifecycle.Effect) bool { return old.ID == id })
	s.Lifecycle.Active = append(s.Lifecycle.Active, e)
	if item.Quantity == 1 {
		s.Items = slices.Delete(s.Items, at, at+1)
		removeStarterContainerLinks(s, item.ID)
		if len(s.Items) == 0 {
			s.Items = nil
		}
	} else {
		s.Items[at], err = item.WithQuantity(item.Quantity - 1)
		if err != nil {
			return Document{}, err
		}
	}
	s.Turn = turn
	return validatedStarterCandidate(next)
}

func starterDamageResistances(p ruleset.Ref, s *StarterState, calc ProgressionPreview) ([]damage.Type, bool) {
	var out []damage.Type
	add := func(kind damage.Type) {
		if !slices.Contains(out, kind) {
			out = append(out, kind)
		}
	}
	for _, e := range calc.Origin.Entitlements {
		if e.Grant.Kind == origin.Resistance {
			add(damage.Type(e.Grant.Target))
		}
	}
	immune := starterSelfSpellActive(s, "shield") || starterSelfSpellActive(s, "stds-deflect")
	for _, item := range s.Items {
		if !slices.Contains(s.ActiveMagicItemIDs, item.ID) {
			continue
		}
		id := starterPassiveMagicID(p, item)
		if kind, ok := resistanceVariant(id, "ring-of-resistance-"); ok {
			add(kind)
		}
		if id == "brooch-of-shielding" {
			add(damage.Force)
			immune = true
		}
	}
	for _, e := range s.Lifecycle.Active {
		if kind, ok := starterResistanceEffect(p, e); ok {
			add(kind)
		}
	}
	if starterHasCondition(s, "petrified") {
		for _, kind := range []damage.Type{"acid", "bludgeoning", "cold", "fire", "force", "lightning", "necrotic", "piercing", "poison", "psychic", "radiant", "slashing", "thunder"} {
			add(kind)
		}
	}
	for _, kind := range starterCustomDefenseTypes(s, damage.Resistance) {
		add(kind)
	}
	slices.Sort(out)
	return out, immune
}

func starterDamageImmunities(s *StarterState, calc ProgressionPreview) []damage.Type {
	out := starterCustomDefenseTypes(s, damage.Immunity)
	if calc.Progression.Profile.Edition == ruleset.DnD2014 && (starterClassLevels(calc)["monk"] >= 10 || starterCatalogSubclass(calc, "druid", "circle-of-the-land", 10)) && !slices.Contains(out, damage.Poison) {
		out = append(out, damage.Poison)
	}
	for _, entry := range []struct {
		id   string
		kind damage.Type
	}{
		{"stds-form-of-fire", damage.Fire},
		{"stds-form-of-ice", damage.Cold},
	} {
		if starterSelfSpellActive(s, entry.id) && !slices.Contains(out, entry.kind) {
			out = append(out, entry.kind)
		}
	}
	slices.Sort(out)
	return out
}

func starterDamageAfterDefenses(p ruleset.Ref, s *StarterState, calc ProgressionPreview, input StarterDamage) (int64, error) {
	if input.Type == "" {
		if input.MagicMissile {
			return 0, fmt.Errorf("Magic Missile requires force damage type")
		}
		return input.Amount, nil
	}
	if input.MagicMissile && input.Type != damage.Force {
		return 0, fmt.Errorf("Magic Missile requires force damage type")
	}
	kinds, immune := starterDamageResistances(p, s, calc)
	var defenses []damage.Defense
	for _, kind := range kinds {
		defenses = append(defenses, damage.Defense{Type: kind, Kind: damage.Resistance})
	}
	for _, kind := range []damage.DefenseKind{damage.Immunity, damage.Vulnerability} {
		types := starterCustomDefenseTypes(s, kind)
		if kind == damage.Immunity {
			types = starterDamageImmunities(s, calc)
		}
		for _, typ := range types {
			defenses = append(defenses, damage.Defense{Type: typ, Kind: kind})
		}
	}
	if immune && input.MagicMissile {
		defenses = append(defenses, damage.Defense{Type: damage.Force, Kind: damage.Immunity})
	}
	result, err := damage.Mitigate(p, input.Type, input.Amount, defenses)
	return result.After, err
}
