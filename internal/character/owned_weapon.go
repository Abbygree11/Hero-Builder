package character

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterItemReference(p ruleset.Ref, catalog, id string) inventory.Reference {
	return inventory.Reference{ID: id, Version: weapon.StarterVersion, SourceID: fmt.Sprintf("%s:%s:%s:%s", p.System, p.Edition, p.Version, catalog), Origin: inventory.Official}
}

// StarterWeaponTemplate materializes only the pinned base weapon definition.
// The owned-instance ID remains separate from the catalog-local ID.
func StarterWeaponTemplate(p ruleset.Ref, id string) (inventory.Template, error) {
	w, err := weapon.Lookup(p, weapon.StarterCatalogID, weapon.StarterVersion, id)
	if err != nil {
		return inventory.Template{}, err
	}
	t := inventory.Template{
		Ref:     starterItemReference(p, weapon.StarterCatalogID, id),
		Details: inventory.Details{Name: w.Name, Kind: inventory.Weapon, Damage: damage.Formula{{Type: w.DamageType, Dice: &w.Dice}}},
	}
	return t, t.Validate()
}

func StarterAmmunitionTemplate(p ruleset.Ref, id string) (inventory.Template, error) {
	if _, err := weapon.StarterCatalog(p, weapon.StarterCatalogID, weapon.StarterVersion); err != nil {
		return inventory.Template{}, err
	}
	name := ""
	switch id {
	case "arrow":
		name = "Arrow"
	case "bolt":
		name = "Crossbow Bolt"
	case "bullet":
		name = "Sling Bullet"
	default:
		return inventory.Template{}, fmt.Errorf("unknown starter ammunition")
	}
	t := inventory.Template{Ref: starterItemReference(p, "srd-ammunition", id), Details: inventory.Details{Name: name, Kind: inventory.Consumable}}
	return t, t.Validate()
}

func matchStarterItem(item inventory.Instance, t inventory.Template) bool {
	return item.Origin != nil && *item.Origin == t.Ref && !item.Customized && reflect.DeepEqual(item.Details.Clone(), t.Details.Clone())
}

func ownedStarterWeapon(p ruleset.Ref, item inventory.Instance) (weapon.Definition, error) {
	if item.Origin == nil || item.Quantity != 1 {
		return weapon.Definition{}, fmt.Errorf("held starter weapon must be an individual catalog item")
	}
	t, err := StarterWeaponTemplate(p, item.Origin.ID)
	if err != nil || !matchStarterItem(item, t) {
		return weapon.Definition{}, fmt.Errorf("weapon is not an unmodified item of the pinned profile")
	}
	return weapon.Lookup(p, weapon.StarterCatalogID, weapon.StarterVersion, item.Origin.ID)
}

func ammunitionKind(w weapon.Definition) string {
	switch w.ID {
	case "longbow", "shortbow":
		return "arrow"
	case "light-crossbow":
		return "bolt"
	case "sling":
		return "bullet"
	}
	return ""
}

// OwnedWeaponContext is the trusted caller's current equipment selection,
// not a client assertion of ownership. The existing inventory.Instance and
// Equipment types are reused. Held IDs are not yet persisted in the main store.
type OwnedWeaponContext struct {
	Items            []inventory.Instance
	Equipment        inventory.Equipment
	ItemID           string
	OtherItemID      string
	AmmunitionItemID string
	Mode             weapon.Kind
	Hands            int
	Stat             check.Stat
	Distance         int
	CloseEnemy       bool
	Advantage        bool
	Disadvantage     bool
	Eligible         bool
	LightExtra       bool
	UseNick          bool
}

type OwnedWeaponView struct {
	Preview      WeaponAttackPreview
	ItemID       string
	Cost         action.Cost
	Availability action.Availability
}

type OwnedWeaponAttackResult struct {
	Build   SavedStarterBuild
	Turn    action.State
	Items   []inventory.Instance
	Thrown  *inventory.Instance
	Outcome WeaponOutcome
}

type ownedWeaponPlan struct {
	view    OwnedWeaponView
	turn    action.State
	items   []inventory.Instance
	thrown  *inventory.Instance
}

func trainedArmor(p ProgressionPreview, category string) bool {
	return slices.ContainsFunc(p.Progression.Capabilities.Training, func(g progression.TrainingGrant) bool {
		return g.Kind == progression.ArmorTraining && g.Target == category
	})
}

func prepareOwnedWeapon(s SavedStarterBuild, turn action.State, c OwnedWeaponContext, choice WeaponResolutionChoice) (ownedWeaponPlan, error) {
	view, err := RestoreStarterBuild(s)
	if err != nil {
		return ownedWeaponPlan{}, err
	}
	p := view.Preview.Starter.Preview
	if turn.Profile != p.Progression.Profile {
		return ownedWeaponPlan{}, fmt.Errorf("weapon profile differs from turn")
	}
	if err := turn.Validate(); err != nil {
		return ownedWeaponPlan{}, err
	}
	if turn.Mode == action.Tracked && turn.TurnOwner == turn.Actor && turn.AttacksPerAction != p.Progression.AttacksPerAction {
		return ownedWeaponPlan{}, fmt.Errorf("attack allowance differs from build")
	}
	if len(c.Items) > 10000 {
		return ownedWeaponPlan{}, fmt.Errorf("too many owned items")
	}
	items := make([]inventory.Instance, 0, len(c.Items))
	byID := map[string]int{}
	for _, item := range c.Items {
		if _, ok := byID[item.ID]; ok {
			return ownedWeaponPlan{}, fmt.Errorf("duplicate owned item")
		}
		cloned, err := item.WithQuantity(item.Quantity)
		if err != nil {
			return ownedWeaponPlan{}, err
		}
		byID[item.ID] = len(items)
		items = append(items, cloned)
	}
	at, ok := byID[c.ItemID]
	if !ok {
		return ownedWeaponPlan{}, fmt.Errorf("held weapon not owned")
	}
	w, err := ownedStarterWeapon(p.Progression.Profile, items[at])
	if err != nil {
		return ownedWeaponPlan{}, err
	}
	if c.OtherItemID != "" {
		other, exists := byID[c.OtherItemID]
		if !exists || c.ItemID == c.OtherItemID {
			return ownedWeaponPlan{}, fmt.Errorf("other held weapon not owned or not distinct")
		}
		if _, err := ownedStarterWeapon(p.Progression.Profile, items[other]); err != nil {
			return ownedWeaponPlan{}, err
		}
	}
	dis := c.Disadvantage
	if c.Equipment.ArmorID != "" {
		i, exists := byID[c.Equipment.ArmorID]
		if !exists || items[i].Details.Kind != inventory.Armor || items[i].Details.Armor == nil {
			return ownedWeaponPlan{}, fmt.Errorf("equipped armor not owned")
		}
		category := items[i].Details.Armor.Category
		if category == inventory.CustomArmor {
			return ownedWeaponPlan{}, fmt.Errorf("custom armor training requires a separate rule")
		}
		dis = dis || !trainedArmor(p, string(category))
	}
	if c.Equipment.ShieldID != "" {
		i, exists := byID[c.Equipment.ShieldID]
		if !exists || items[i].Details.Kind != inventory.Shield || items[i].Details.ShieldAC == nil {
			return ownedWeaponPlan{}, fmt.Errorf("equipped shield not owned")
		}
		// 2024 shield training affects its AC benefit, unlike the 2014
		// armor-proficiency penalty. Never trust a client-supplied rank.
		if p.Progression.Profile.Edition == ruleset.DnD2014 {
			dis = dis || !trainedArmor(p, "shield")
		}
	}
	q := WeaponAttackRequest{WeaponID: w.ID, Mode: c.Mode, Hands: c.Hands, Stat: c.Stat, Distance: c.Distance,
		OtherWeapon: c.OtherItemID != "", Shield: c.Equipment.ShieldID != "", CloseEnemy: c.CloseEnemy, Advantage: c.Advantage, Disadvantage: dis}
	preview, err := previewWeaponAttack(p, q)
	if err != nil {
		return ownedWeaponPlan{}, err
	}
	m, err := selectedMastery(preview, choice)
	if err != nil {
		return ownedWeaponPlan{}, err
	}
	if _, err := NewWeaponDamagePlan(preview, false, choice.ApplyStyle); err != nil {
		return ownedWeaponPlan{}, err
	}
	if c.UseNick && (!c.LightExtra || m != weapon.Nick) {
		return ownedWeaponPlan{}, fmt.Errorf("Nick extra attack requires active Nick mastery")
	}
	if c.LightExtra && !preview.TwoWeaponFighting && preview.AbilityModifier > 0 {
		preview.Damage[0].Flat -= preview.AbilityModifier
	}
	cost := action.AttackPart
	if c.LightExtra {
		cost = action.Bonus
		if c.UseNick {
			cost = action.Free
		}
	} else if turn.MainAvailable {
		cost = action.BeginAttack
	}
	result := ownedWeaponPlan{view: OwnedWeaponView{Preview: preview, ItemID: c.ItemID, Cost: cost}}
	thrown := w.Has(weapon.Thrown) && c.Mode == weapon.Ranged
	record := action.WeaponAttackRecord{ItemID: c.ItemID, OtherItemID: c.OtherItemID, Light: w.Has(weapon.Light), MeleeWeapon: w.Kind == weapon.Melee, Loading: w.Has(weapon.Loading), Thrown: thrown, Extra: c.LightExtra, Nick: c.UseNick}
	next, _, err := action.ApplyWeaponAttack(turn, view.Preview.Starter.Session.Resources, action.WeaponAttackUse{Record: record, Eligible: c.Eligible && view.Conditions.Status == health.ActiveLife})
	if err != nil {
		if block, ok := err.(action.Block); ok {
			result.view.Availability.Reason = block
			return result, nil
		}
		return ownedWeaponPlan{}, err
	}
	ammo := ammunitionKind(w)
	if w.Has(weapon.Ammunition) {
		if ammo == "" {
			return ownedWeaponPlan{}, fmt.Errorf("unsupported ammunition definition")
		}
		i, exists := byID[c.AmmunitionItemID]
		if !exists {
			result.view.Availability.Reason = action.BlockAmmunition
			return result, nil
		}
		t, err := StarterAmmunitionTemplate(p.Progression.Profile, ammo)
		if err != nil || !matchStarterItem(items[i], t) {
			return ownedWeaponPlan{}, fmt.Errorf("incompatible ammunition or profile")
		}
		if items[i].Quantity == 1 {
			items = slices.Delete(items, i, i+1)
		} else {
			items[i], err = items[i].WithQuantity(items[i].Quantity - 1)
			if err != nil {
				return ownedWeaponPlan{}, err
			}
		}
	} else if c.AmmunitionItemID != "" {
		return ownedWeaponPlan{}, fmt.Errorf("unexpected ammunition")
	}
	if thrown {
		item := items[at]
		result.thrown = &item
		items = slices.Delete(items, at, at+1)
	}
	result.turn, result.items = next, items
	result.view.Availability.Available = true
	return result, nil
}

// PreviewSavedOwnedWeaponAttack uses the same candidate transition as execution
// without spending or mutating inventory, pools, turn or RNG.
func PreviewSavedOwnedWeaponAttack(s SavedStarterBuild, turn action.State, c OwnedWeaponContext, choice WeaponResolutionChoice) (OwnedWeaponView, error) {
	p, err := prepareOwnedWeapon(s, turn, c, choice)
	if err != nil {
		return OwnedWeaponView{}, err
	}
	return p.view, nil
}

// ExecuteSavedOwnedWeaponAttack returns a single candidate for the existing
// item/turn/build state. Ammo is consumed even on a miss. Thrown weapons
// leave carried inventory and are returned for encounter placement/recovery.
// The caller must commit the candidate atomically with the target effects.
func ExecuteSavedOwnedWeaponAttack(s SavedStarterBuild, turn action.State, c OwnedWeaponContext, target WeaponTarget, choice WeaponResolutionChoice, dice WeaponResolutionDice) (OwnedWeaponAttackResult, error) {
	p, err := prepareOwnedWeapon(s, turn, c, choice)
	if err != nil {
		return OwnedWeaponAttackResult{}, err
	}
	if !p.view.Availability.Available {
		return OwnedWeaponAttackResult{}, p.view.Availability.Reason
	}
	outcome, err := resolveWeaponOutcome(p.view.Preview, target, choice, dice)
	if err != nil {
		return OwnedWeaponAttackResult{}, err
	}
	b, err := EncodeSavedStarterBuild(s)
	if err != nil {
		return OwnedWeaponAttackResult{}, err
	}
	build, err := DecodeSavedStarterBuild(b)
	if err != nil {
		return OwnedWeaponAttackResult{}, err
	}
	return OwnedWeaponAttackResult{Build: build, Turn: p.turn, Items: p.items, Thrown: p.thrown, Outcome: outcome}, nil
}
