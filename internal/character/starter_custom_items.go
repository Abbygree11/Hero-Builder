package character

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterItemModifier struct {
	Target    string                `json:"target"`
	Amount    int                   `json:"amount"`
	PerLevel  int                   `json:"perLevel,omitempty"`
	Component *damage.Component     `json:"component,omitempty"`
	Condition string                `json:"condition,omitempty"`
	TargetID  string                `json:"targetId,omitempty"`
	Operation string                `json:"operation,omitempty"`
	When      *effect.FactCondition `json:"when,omitempty"`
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
	Kind               inventory.Kind
	ArmorCategory      inventory.ArmorCategory
	ArmorBase          *int
	ShieldAC           *int
	WeaponBase         string
	WeaponDamage       damage.Formula
	UseAttackAbility   bool
	WeaponAttacks      []inventory.Attack
	Charges            *StarterCustomChargeRule
	Actions            []StarterCustomAction
}

func validateStarterItemModifiers(rows []StarterItemModifier) error {
	if len(rows) > 16 {
		return fmt.Errorf("too many item modifiers")
	}
	for _, row := range rows {
		switch row.Condition {
		case "", "unarmored", "armored", "shield", "no_shield", "poisoned", "grappled", "restrained":
		default:
			return fmt.Errorf("unsupported item modifier condition: %q", row.Condition)
		}
		if err := validateStarterPropertyCondition(row.When); err != nil {
			return err
		}
		if err := validateStarterExtendedProperty(row); err != nil {
			return err
		}
		if starterExtendedProperty(row) {
			continue
		}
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

func applyStarterCustomItem(profile ruleset.Ref, s *StarterState, c StarterCustomItemChange, newID string) error {
	if strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 128 || len(c.Description) > 4000 {
		return fmt.Errorf("invalid custom item text")
	}
	if c.Charges != nil {
		if err := c.Charges.Validate(); err != nil {
			return err
		}
	}
	if err := validateStarterCustomActionDefinitions(c.Kind, c.Charges, c.Actions); err != nil {
		return err
	}
	if err := validateStarterItemModifiers(c.Modifiers); err != nil {
		return err
	}
	details, err := starterCustomItemDetails(profile, c)
	if err != nil {
		return err
	}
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
		if s.Items[at].Details.Kind != details.Kind {
			return fmt.Errorf("custom item kind cannot be changed")
		}
		item, err := s.Items[at].Edit(details)
		if err != nil {
			return err
		}
		s.Items[at] = item
		if !c.RequiresAttunement {
			s.AttunedItemIDs = slices.DeleteFunc(s.AttunedItemIDs, func(bound string) bool { return bound == id })
		}
		if !starterHasWearerModifiers(details.Kind, c.Modifiers) || c.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, id) {
			removeActiveStarterMagic(s, id)
		}
	}
	if s.CustomItemModifiers == nil {
		s.CustomItemModifiers = make(map[string][]StarterItemModifier)
	}
	s.CustomItemModifiers[id] = cloneStarterItemModifiers(c.Modifiers)
	setStarterCustomCharges(s, id, c.Charges)
	setStarterCustomActions(s, id, c.Actions)
	return nil
}

func cloneStarterItemModifiers(rows []StarterItemModifier) []StarterItemModifier {
	out := slices.Clone(rows)
	for i := range out {
		if w := out[i].When; w != nil {
			out[i].When = &effect.FactCondition{All: slices.Clone(w.All), Any: slices.Clone(w.Any), None: slices.Clone(w.None)}
		}
		if out[i].Component != nil {
			copy := (damage.Formula{*out[i].Component}).Clone()
			out[i].Component = &copy[0]
		}
	}
	return out
}

func starterCustomItemSource(s *StarterState, item inventory.Instance, rows []StarterItemModifier, weaponOnly bool) effect.Source {
	source := effect.Source{ID: "magic-item:" + item.ID, Name: item.Details.Name, Kind: effect.Item}
	for i, row := range rows {
		if row.Component != nil || starterNonnumericProperty(row) || !starterModifierApplies(s, row) || item.Details.Kind == inventory.Weapon && weaponOnly != starterWeaponProperty(row) {
			continue
		}
		// Rows are independent even when they modify the same target.
		id := fmt.Sprintf("%s:%02d", row.Target, i)
		switch row.Target {
		case "str", "dex", "con", "int", "wis", "cha":
			priority := -1
			switch row.Operation {
			case "minimum":
				priority = 0
			case "maximum":
				priority = 1
			}
			source.Effects = append(source.Effects, effect.AbilityEffect{ID: id, Stat: effect.Stat(row.Target), Amount: row.Amount, Priority: priority, Operation: effect.Operation(row.Operation)})
		default:
			source.Bonuses = append(source.Bonuses, effect.NumericEffect{ID: id, Target: effect.Target{Kind: effect.TargetKind(row.Target), ID: row.TargetID}, Fixed: row.Amount, PerLevel: row.PerLevel})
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
	for _, item := range s.Items {
		if !starterCustomItemActive(s, item) {
			continue
		}
		for _, row := range s.CustomItemModifiers[item.ID] {
			if row.Component == nil || !starterModifierApplies(s, row) || item.Details.Kind == inventory.Weapon && starterWeaponProperty(row) {
				continue
			}
			if row.Target == string(effect.WeaponDamage) {
				out.Weapon = append(out.Weapon, *row.Component)
			} else if row.Target == string(effect.SpellDamage) {
				out.Spell = append(out.Spell, *row.Component)
			}
		}
	}
	for _, e := range s.Lifecycle.Active {
		if def, ok := s.CustomEffects[e.ID]; ok {
			for _, row := range def.Modifiers {
				if row.Component == nil || !starterModifierApplies(s, row) {
					continue
				}
				if row.Target == string(effect.WeaponDamage) {
					out.Weapon = append(out.Weapon, *row.Component)
				} else if row.Target == string(effect.SpellDamage) {
					out.Spell = append(out.Spell, *row.Component)
				}
			}
		}
	}
	return out
}

func starterCustomItemDetails(profile ruleset.Ref, c StarterCustomItemChange) (inventory.Details, error) {
	kind := c.Kind
	if kind == "" {
		kind = inventory.Accessory
	}
	d := inventory.Details{Name: c.Name, Kind: kind, Description: c.Description, RequiresAttunement: c.RequiresAttunement}
	if kind != inventory.Armor && (c.ArmorBase != nil || c.ArmorCategory != "") || kind != inventory.Shield && c.ShieldAC != nil || kind != inventory.Weapon && (c.WeaponBase != "" || len(c.WeaponDamage) != 0 || c.UseAttackAbility || len(c.WeaponAttacks) != 0) {
		return inventory.Details{}, fmt.Errorf("defense properties on wrong item kind")
	}
	switch kind {
	case inventory.Weapon:
		template, err := StarterWeaponTemplate(profile, c.WeaponBase)
		if err != nil {
			return inventory.Details{}, err
		}
		d.Damage = template.Details.Damage.Clone()
		d.WeightMilliLB = template.Details.WeightMilliLB
		d.Tags = []string{"custom-weapon-base:" + c.WeaponBase}
		if len(c.WeaponDamage) != 0 {
			if err := validateStarterWeaponFormula(c.WeaponDamage, c.UseAttackAbility); err != nil {
				return inventory.Details{}, err
			}
			d.Damage = c.WeaponDamage.Clone()
			mode := "explicit"
			if c.UseAttackAbility {
				mode = "attack"
			}
			d.Tags = append(d.Tags, "custom-weapon-damage:"+mode)
		} else if c.UseAttackAbility {
			return inventory.Details{}, fmt.Errorf("attack ability requires an overridden formula")
		}
		if err := validateStarterWeaponAttacks(c.WeaponAttacks); err != nil {
			return inventory.Details{}, err
		}
		d.Attacks = slices.Clone(c.WeaponAttacks)
	case inventory.Armor:
		if c.ArmorBase == nil || *c.ArmorBase < 0 || *c.ArmorBase > 30 {
			return inventory.Details{}, fmt.Errorf("invalid custom base AC")
		}
		f := armor.Formula{Base: *c.ArmorBase}
		switch c.ArmorCategory {
		case inventory.LightArmor:
			f.Terms = []armor.Term{{Stat: armor.DEX}}
		case inventory.MediumArmor:
			cap := 2
			f.Terms = []armor.Term{{Stat: armor.DEX, Cap: &cap}}
		case inventory.HeavyArmor:
		default:
			return inventory.Details{}, fmt.Errorf("unsupported custom armor category")
		}
		d.Armor = &inventory.ArmorSpec{Category: c.ArmorCategory, Formula: f}
	case inventory.Shield:
		if c.ShieldAC == nil || *c.ShieldAC < 0 || *c.ShieldAC > 20 {
			return inventory.Details{}, fmt.Errorf("invalid custom shield bonus")
		}
		d.ShieldAC = c.ShieldAC
	case inventory.Accessory, inventory.Tool, inventory.Consumable, inventory.Container, inventory.Other:
	default:
		return inventory.Details{}, fmt.Errorf("unsupported custom item kind")
	}
	return d, d.Validate()
}

func validateStarterCustomItemDetails(profile ruleset.Ref, d inventory.Details) error {
	c := StarterCustomItemChange{Name: d.Name, Description: d.Description, Kind: d.Kind, RequiresAttunement: d.RequiresAttunement, ShieldAC: d.ShieldAC}
	if d.Armor != nil {
		c.ArmorBase = &d.Armor.Formula.Base
		c.ArmorCategory = d.Armor.Category
	}
	if d.Kind == inventory.Weapon {
		c.WeaponBase = starterCustomWeaponBase(d)
		if mode := starterCustomWeaponDamageMode(d); mode != "" {
			c.WeaponDamage = d.Damage
			c.UseAttackAbility = mode == "attack"
		}
		c.WeaponAttacks = d.Attacks
	}
	expected, err := starterCustomItemDetails(profile, c)
	if err != nil || !reflect.DeepEqual(expected.Clone(), d.Clone()) {
		return fmt.Errorf("invalid custom item details")
	}
	return nil
}

// Armor and shield properties follow the real equipment selection. Other
// custom items use the explicit worn/used switch; attunement alone is not use.
func starterCustomItemActive(s *StarterState, item inventory.Instance) bool {
	if item.Origin != nil || s.Conditions.Status == health.TerminalLife ||
		item.Details.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, item.ID) {
		return false
	}
	switch item.Details.Kind {
	case inventory.Armor:
		return s.ArmorID == item.ID
	case inventory.Shield:
		return s.ShieldID == item.ID
	default:
		return slices.Contains(s.ActiveMagicItemIDs, item.ID)
	}
}

// These are stable inventory facts, not guessed target conditions.
func starterItemConditionApplies(s *StarterState, condition string) bool {
	switch condition {
	case "":
		return true
	case "unarmored":
		return s.ArmorID == ""
	case "armored":
		return s.ArmorID != ""
	case "shield":
		return s.ShieldID != ""
	case "no_shield":
		return s.ShieldID == ""
	case "poisoned", "grappled", "restrained":
		return slices.Contains(s.PersonalConditions, condition)
	default:
		return false
	}
}

func starterCustomWeaponBase(d inventory.Details) string {
	for _, tag := range d.Tags {
		if id, ok := strings.CutPrefix(tag, "custom-weapon-base:"); ok {
			return id
		}
	}
	return ""
}

func starterWeaponProperty(row StarterItemModifier) bool {
	return row.Target == string(effect.WeaponAttack) || row.Target == string(effect.WeaponDamage)
}

func starterHasWearerModifiers(kind inventory.Kind, rows []StarterItemModifier) bool {
	return slices.ContainsFunc(rows, func(row StarterItemModifier) bool {
		return kind != inventory.Weapon || !starterWeaponProperty(row)
	})
}

type starterWeaponProperties struct {
	source effect.Source
	damage damage.Formula
}

// Attack and damage properties on a custom weapon belong to that instance,
// not every weapon the character owns. Using it is the activation fact.
func starterWeaponItemProperties(s *StarterState) map[string]starterWeaponProperties {
	var out map[string]starterWeaponProperties
	for _, item := range s.Items {
		if item.Origin != nil || item.Details.Kind != inventory.Weapon ||
			item.Details.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, item.ID) {
			continue
		}
		rows := s.CustomItemModifiers[item.ID]
		if !slices.ContainsFunc(rows, starterWeaponProperty) {
			continue
		}
		entry := starterWeaponProperties{source: starterCustomItemSource(s, item, rows, true)}
		for _, row := range rows {
			if row.Component != nil && row.Target == string(effect.WeaponDamage) && starterModifierApplies(s, row) {
				entry.damage = append(entry.damage, *row.Component)
			}
		}
		if out == nil {
			out = make(map[string]starterWeaponProperties)
		}
		out[item.ID] = entry
	}
	return out
}

func starterCustomWeaponDamageMode(d inventory.Details) string {
	for _, tag := range d.Tags {
		if mode, ok := strings.CutPrefix(tag, "custom-weapon-damage:"); ok {
			return mode
		}
	}
	return ""
}

// The first component supplies the primary weapon dice. Further independent
// components may use any supported damage type, dice or fixed/ability terms.
func validateStarterWeaponFormula(f damage.Formula, useAttackAbility bool) error {
	if len(f) == 0 || len(f) > 8 || f[0].Dice == nil || useAttackAbility && f[0].Ability != nil {
		return fmt.Errorf("invalid custom weapon primary damage")
	}
	if err := f.Validate(); err != nil {
		return err
	}
	for i, row := range f {
		if row.Flat < -100 || row.Flat > 100 || row.Dice != nil &&
			(row.Dice.Count > 10 || !slices.Contains([]int{4, 6, 8, 10, 12, 20, 100}, row.Dice.Sides)) ||
			row.Ability != nil && row.Ability.Coefficient != 1 ||
			i > 0 && row.Dice == nil && row.Ability == nil && row.Flat == 0 {
			return fmt.Errorf("invalid custom weapon damage row")
		}
	}
	return nil
}

// Named variants share the ordinary weapon attack budget, range, grip,
// training and mastery. More general action specs are a separate feature.
func validateStarterWeaponAttacks(attacks []inventory.Attack) error {
	if len(attacks) > 8 {
		return fmt.Errorf("too many custom weapon attacks")
	}
	for _, a := range attacks {
		if !lifecycleID(a.ID) || strings.TrimSpace(a.Name) != a.Name || a.Name == "" || len(a.Name) > 128 ||
			a.Spec != nil || a.Description != "" || a.Notes != "" || a.InheritDescription {
			return fmt.Errorf("unsupported custom weapon attack definition")
		}
		switch a.Mode {
		case inventory.InheritDamage:
			if len(a.Damage) != 0 {
				return fmt.Errorf("inherited attack contains a formula override")
			}
		case inventory.OverrideDamage:
			if err := validateStarterWeaponFormula(a.Damage, false); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported custom weapon attack mode")
		}
	}
	return nil
}
