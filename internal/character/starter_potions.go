package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterPotionUse struct {
	InstanceID string
	Faces      []int
}

type SheetHealingPotion struct {
	ItemID string      `json:"itemId"`
	Count  wireInt     `json:"count"`
	Flat   wireInt     `json:"flat"`
	Cost   action.Cost `json:"cost"`
}

type potionFormula struct {
	count int
	flat  int
	cost  action.Cost
}

func starterPotionFormula(p ruleset.Ref, item inventory.Instance) (potionFormula, bool) {
	if item.Origin == nil || item.Details.Kind != inventory.Consumable {
		return potionFormula{}, false
	}
	id := item.Origin.ID
	catalog, cost := "srd-magic-items", action.Main
	if p.Edition == ruleset.DnD2024 {
		cost = action.Bonus
		if id == "potion-of-healing" {
			catalog = "srd-gear"
		}
	}
	var f potionFormula
	switch id {
	case "potion-of-healing-common", "potion-of-healing":
		f = potionFormula{2, 2, cost}
	case "potion-of-healing-greater":
		f = potionFormula{4, 4, cost}
	case "potion-of-healing-superior":
		f = potionFormula{8, 8, cost}
	case "potion-of-healing-supreme":
		f = potionFormula{10, 20, cost}
	default:
		return potionFormula{}, false
	}
	t, err := starterAcquisitionTemplate(p, catalog, id)
	return f, err == nil && matchStarterItem(item, t)
}

// The player drinks their own potion. Other targets and external effects
// stay with the GM. No separate HP correction or item deletion is needed.
func drinkStarterHealingPotion(next Document, use StarterPotionUse, rng roll.RNG) (Document, error) {
	s := next.Starter
	if s.Conditions.Status != health.ActiveLife {
		return Document{}, fmt.Errorf("inactive character cannot drink potion")
	}
	at := slices.IndexFunc(s.Items, func(item inventory.Instance) bool { return item.ID == use.InstanceID })
	if at < 0 {
		return Document{}, fmt.Errorf("potion not owned")
	}
	item := s.Items[at]
	if kind, ok := starterResistancePotion(next.Profile, item); ok {
		return drinkStarterResistancePotion(next, at, kind, use)
	}
	f, ok := starterPotionFormula(next.Profile, item)
	if !ok {
		return Document{}, fmt.Errorf("unsupported healing potion")
	}
	turn, _, err := action.Apply(s.Turn, nil, action.Use{Cost: f.cost, Eligible: true})
	if err != nil {
		return Document{}, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	q := roll.Request{Terms: []roll.Term{{ID: "healing-potion", Name: item.Details.Name, Flat: int64(f.flat), Dice: &dice.Pool{Count: f.count, Sides: 4}}}}
	var result roll.Result
	if use.Faces != nil {
		result, err = roll.Manual(q, roll.Faces{Terms: map[string][]int{"healing-potion": use.Faces}})
	} else {
		result, err = roll.Digital(q, rng)
	}
	if err != nil {
		return Document{}, err
	}
	life, err := s.Conditions.Life(v.Build.Preview.Starter.Session.HP).HealLife(result.Total)
	if err != nil {
		return Document{}, err
	}
	s.CurrentHP, s.TemporaryHP = life.HP.Current, life.HP.Temporary
	s.Conditions.Status, s.Conditions.Successes, s.Conditions.Failures = life.Status, life.Successes, life.Failures
	s.Turn = turn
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
	record := &StarterFreeRoll{Request: q, Faces: roll.RecordedFaces(result), Result: result}
	if err := appendStarterRoll(s, StarterRollEntry{Free: record}); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}
