package inventory

import (
	"fmt"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"slices"
)

type ArmorCategory string

const (
	LightArmor  ArmorCategory = "light"
	MediumArmor ArmorCategory = "medium"
	HeavyArmor  ArmorCategory = "heavy"
	CustomArmor ArmorCategory = "custom"
)

type ArmorSpec struct {
	Category ArmorCategory `json:"category"`
	Formula  armor.Formula `json:"formula"`
}

func (a ArmorSpec) Validate() error {
	switch a.Category {
	case LightArmor, MediumArmor, HeavyArmor, CustomArmor:
	default:
		return fmt.Errorf("invalid armor category")
	}
	return a.Formula.Validate()
}
func (d Details) validateDefense() error {
	if d.Armor != nil {
		if d.Kind != Armor {
			return fmt.Errorf("armor formula on non-armor item")
		}
		if err := d.Armor.Validate(); err != nil {
			return err
		}
	}
	if d.ShieldAC != nil && (d.Kind != Shield || *d.ShieldAC < 0 || *d.ShieldAC > 1000) {
		return fmt.Errorf("invalid shield AC")
	}
	return nil
}
func (d Details) cloneDefense() Details {
	if d.Armor != nil {
		a := *d.Armor
		a.Formula.Terms = slices.Clone(a.Formula.Terms)
		for i := range a.Formula.Terms {
			if a.Formula.Terms[i].Cap != nil {
				n := *a.Formula.Terms[i].Cap
				a.Formula.Terms[i].Cap = &n
			}
		}
		if len(a.Formula.Terms) == 0 {
			a.Formula.Terms = nil
		}
		d.Armor = &a
	}
	if d.ShieldAC != nil {
		n := *d.ShieldAC
		d.ShieldAC = &n
	}
	return d
}

// Equipment selects one worn armor and one wielded shield from owned items.
// Training and extra available sources are resolved by the caller.
type Equipment struct {
	ArmorID       string `json:"armorId,omitempty"`
	ShieldID      string `json:"shieldId,omitempty"`
	ShieldTrained bool   `json:"shieldTrained"`
}

func (e Equipment) CalculateAC(items []Instance, scores ability.Scores, policy ability.ScorePolicy, alternatives []armor.Base, selected string, bonuses []armor.Bonus) (armor.Result, error) {
	owned := map[string]Instance{}
	for _, i := range items {
		if err := i.Validate(); err != nil {
			return armor.Result{}, err
		}
		if _, ok := owned[i.ID]; ok {
			return armor.Result{}, fmt.Errorf("duplicate item ID")
		}
		owned[i.ID] = i
	}
	c := armor.Context{WearingArmor: e.ArmorID != "", ShieldTrained: e.ShieldTrained}
	bases := slices.Clone(alternatives)
	if e.ArmorID != "" {
		i, ok := owned[e.ArmorID]
		if !ok || i.Details.Kind != Armor || i.Details.Armor == nil {
			return armor.Result{}, fmt.Errorf("equipped armor missing or has no formula")
		}
		bases = append(bases, armor.Base{ID: "equipment:armor", Formula: i.Details.Armor.Formula, Requirement: armor.WearingArmor})
	} else {
		bases = append(bases, armor.Base{ID: "equipment:unarmored", Formula: armor.Unarmored(), Requirement: armor.NoArmor})
	}
	if e.ShieldID != "" {
		i, ok := owned[e.ShieldID]
		if !ok || i.Details.Kind != Shield || i.Details.ShieldAC == nil {
			return armor.Result{}, fmt.Errorf("equipped shield missing or has no bonus")
		}
		c.ShieldBonus = i.Details.ShieldAC
	}
	return armor.Calculate(scores, policy, c, bases, selected, bonuses)
}
