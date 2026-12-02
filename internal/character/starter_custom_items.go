package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
)

type StarterItemModifier struct {
	Target    string            `json:"target"`
	Amount    int               `json:"amount"`
	PerLevel  int               `json:"perLevel,omitempty"`
	Component *damage.Component `json:"component,omitempty"`
}

func applyStarterSpellItemEffects(views []magic.SpellView, bonuses effect.NumericResult, extra damage.Formula) {
	attack := int(bonuses.Total(effect.Target{Kind: effect.SpellAttack}))
	dc := int(bonuses.Total(effect.Target{Kind: effect.SpellSaveDC}))
	damage := int(bonuses.Total(effect.Target{Kind: effect.SpellDamage}))
	for i := range views {
		for j := range views[i].Modes {
			mode := &views[i].Modes[j]
			if mode.AttackBonus != nil {
				value := *mode.AttackBonus + attack
				mode.AttackBonus = &value
			}
			if mode.SaveDC != nil {
				value := *mode.SaveDC + dc
				mode.SaveDC = &value
			}
			for k := range mode.Options {
				for l := range mode.Options[k].Effects {
					f := &mode.Options[k].Effects[l]
					if f.Kind == magic.Damage {
						f.Flat += damage
						for _, row := range extra {
							formula := magic.Formula{Kind: magic.Damage, Type: string(row.Type), Flat: row.Flat}
							if row.Dice != nil {
								formula.Count, formula.Sides = row.Dice.Count, row.Dice.Sides
							}
							mode.Options[k].Effects = append(mode.Options[k].Effects, formula)
						}
						break
					}
				}
			}
		}
	}
}

type StarterCustomItemChange struct {
	InstanceID         string
	Name               string
	Description        string
	RequiresAttunement bool
	Modifiers          []StarterItemModifier
}

func validateStarterItemModifiers(rows []StarterItemModifier) error {
	if len(rows) > 16 {
		return fmt.Errorf("too many item modifiers")
	}
	for _, row := range rows {
		if c := row.Component; c != nil {
			if row.Target != string(effect.WeaponDamage) && row.Target != string(effect.SpellDamage) ||
				row.Amount != 0 || row.PerLevel != 0 || c.Dice == nil && c.Ability == nil && c.Flat == 0 ||
				c.Flat < -20 || c.Flat > 20 || c.Dice != nil && (c.Dice.Count > 10 || !slices.Contains([]int{4, 6, 8, 10, 12, 20, 100}, c.Dice.Sides)) ||
				c.Ability != nil && c.Ability.Coefficient != 1 {
				return fmt.Errorf("invalid item damage property")
			}
			if err := (damage.Formula{*c}).Validate(); err != nil {
				return err
			}
			continue
		}
		if row.Amount < -20 || row.Amount > 20 || row.PerLevel < -5 || row.PerLevel > 5 || row.Amount == 0 && row.PerLevel == 0 {
			return fmt.Errorf("invalid item modifier")
		}
		switch row.Target {
		case "str", "dex", "con", "int", "wis", "cha":
			if row.PerLevel != 0 {
				return fmt.Errorf("ability modifiers require a fixed amount")
			}
		case string(effect.MaximumHP), string(effect.ArmorClass), string(effect.WeaponAttack), string(effect.WeaponDamage),
			string(effect.SpellAttack), string(effect.SpellSaveDC), string(effect.SpellDamage):
		default:
			return fmt.Errorf("unsupported item modifier target: %q", row.Target)
		}
	}
	return nil
}

func applyStarterCustomItem(s *StarterState, c StarterCustomItemChange, newID string) error {
	if strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 128 || len(c.Description) > 4000 {
		return fmt.Errorf("invalid custom item text")
	}
	if err := validateStarterItemModifiers(c.Modifiers); err != nil {
		return err
	}
	details := inventory.Details{Name: c.Name, Kind: inventory.Accessory, Description: c.Description, RequiresAttunement: c.RequiresAttunement}
	id := c.InstanceID
	if id == "" {
		if !acquiredStarterID(newID) || slices.ContainsFunc(s.Items, func(i inventory.Instance) bool { return i.ID == newID }) {
			return fmt.Errorf("invalid custom item identity")
		}
		item, err := inventory.NewCustom(newID, details, 1)
		if err != nil {
			return err
		}
		id = newID
		s.Items = append(s.Items, item)
	} else {
		at := slices.IndexFunc(s.Items, func(i inventory.Instance) bool { return i.ID == id && i.Origin == nil })
		if at < 0 {
			return fmt.Errorf("custom item is not owned")
		}
		item, err := s.Items[at].Edit(details)
		if err != nil {
			return err
		}
		s.Items[at] = item
		if !c.RequiresAttunement {
			s.AttunedItemIDs = slices.DeleteFunc(s.AttunedItemIDs, func(bound string) bool { return bound == id })
		}
		if len(c.Modifiers) == 0 || c.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, id) {
			removeActiveStarterMagic(s, id)
		}
	}
	if s.CustomItemModifiers == nil {
		s.CustomItemModifiers = make(map[string][]StarterItemModifier)
	}
	rows := slices.Clone(c.Modifiers)
	for i := range rows {
		if rows[i].Component != nil {
			copy := (damage.Formula{*rows[i].Component}).Clone()
			rows[i].Component = &copy[0]
		}
	}
	s.CustomItemModifiers[id] = rows
	return nil
}

func starterCustomItemSource(item inventory.Instance, rows []StarterItemModifier) effect.Source {
	source := effect.Source{ID: "magic-item:" + item.ID, Name: item.Details.Name, Kind: effect.Item}
	for i, row := range rows {
		if row.Component != nil {
			continue
		}
		// Rows are independent even when they modify the same target.
		id := fmt.Sprintf("%s:%02d", row.Target, i)
		switch row.Target {
		case "str", "dex", "con", "int", "wis", "cha":
			source.Effects = append(source.Effects, effect.AbilityEffect{ID: id, Stat: effect.Stat(row.Target), Amount: row.Amount, Priority: -1})
		default:
			source.Bonuses = append(source.Bonuses, effect.NumericEffect{ID: id, Target: effect.Target{Kind: effect.TargetKind(row.Target)}, Fixed: row.Amount, PerLevel: row.PerLevel})
		}
	}
	return source
}

type starterItemDamage struct {
	Weapon damage.Formula
	Spell  damage.Formula
}

func activeStarterItemDamage(s *StarterState) starterItemDamage {
	var out starterItemDamage
	for _, id := range s.ActiveMagicItemIDs {
		for _, row := range s.CustomItemModifiers[id] {
			if row.Component == nil {
				continue
			}
			if row.Target == string(effect.WeaponDamage) {
				out.Weapon = append(out.Weapon, *row.Component)
			} else if row.Target == string(effect.SpellDamage) {
				out.Spell = append(out.Spell, *row.Component)
			}
		}
	}
	return out
}
