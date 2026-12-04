package character

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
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
	row, err := equipmentCatalogLookup(p, "srd-weapons", id)
	if err != nil {
		return inventory.Template{}, err
	}
	t.Details.WeightMilliLB, t.Details.ValueCP = row.Weight, row.CP
	t.Details = t.Details.Clone()
	return t, t.Validate()
}

func StarterAmmunitionTemplate(p ruleset.Ref, id string) (inventory.Template, error) {
	return equipmentCatalogTemplate(p, "srd-ammunition", id)
}

func matchStarterItem(item inventory.Instance, t inventory.Template) bool {
	return item.Origin != nil && *item.Origin == t.Ref && !item.Customized && reflect.DeepEqual(item.Details.Clone(), t.Details.Clone())
}

func ownedStarterWeapon(p ruleset.Ref, item inventory.Instance) (weapon.Definition, error) {
	if item.Quantity != 1 {
		return weapon.Definition{}, fmt.Errorf("held starter weapon must be an individual item")
	}
	if item.Origin == nil {
		if item.Details.Kind != inventory.Weapon || validateStarterCustomItemDetails(p, item.Details) != nil {
			return weapon.Definition{}, fmt.Errorf("invalid custom weapon")
		}
		return weapon.Lookup(p, weapon.StarterCatalogID, weapon.StarterVersion, starterCustomWeaponBase(item.Details))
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
	case "light-crossbow", "hand-crossbow", "heavy-crossbow":
		return "bolt"
	case "sling":
		return "bullet"
	case "musket", "pistol":
		return "firearm-bullet"
	}
	return ""
}

// OwnedWeaponContext is the trusted caller's current equipment selection,
// not a client assertion of ownership. The existing inventory.Instance and
// Equipment types are reused. Held IDs are not yet persisted in the main store.
type OwnedWeaponContext struct {
	recklessAdvantage  bool
	frenzyDice         int
	frenzyRequired     bool
	brutalStrikeLevel  int
	legacyFrenzyAttack bool
	retaliation        bool
	reactionAttack     bool
	monkDamageDie      string

	Items               []inventory.Instance
	Equipment           inventory.Equipment
	ItemID              string
	AttackID            string
	OtherItemID         string
	AmmunitionItemID    string
	Mode                weapon.Kind
	Hands               int
	Stat                check.Stat
	Distance            int
	CloseEnemy          bool
	Advantage           bool
	Disadvantage        bool
	Eligible            bool
	LightExtra          bool
	UseNick             bool
	SneakAttack         bool
	SneakAttackAlly     bool
	CunningStrikes      []string
	CunningPoisonKit    bool
	CunningTripEligible bool
}

type OwnedWeaponView struct {
	Preview      WeaponAttackPreview
	ItemID       string
	AttackName   string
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
	frenzyDice int
	view       OwnedWeaponView
	turn       action.State
	items      []inventory.Instance
	thrown     *inventory.Instance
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
	var selected *inventory.Attack
	if c.AttackID != "" {
		if items[at].Origin != nil {
			return ownedWeaponPlan{}, fmt.Errorf("named attack requires a custom weapon")
		}
		for i := range items[at].Details.Attacks {
			if items[at].Details.Attacks[i].ID == c.AttackID {
				selected = &items[at].Details.Attacks[i]
				break
			}
		}
		if selected == nil {
			return ownedWeaponPlan{}, fmt.Errorf("unknown custom weapon attack")
		}
	}
	martialArts := starterMonkWeapon(p, w, c.Equipment.ArmorID, c.Equipment.ShieldID)
	if c.OtherItemID != "" {
		other, exists := byID[c.OtherItemID]
		if !exists || c.ItemID == c.OtherItemID {
			return ownedWeaponPlan{}, fmt.Errorf("other held weapon not owned or not distinct")
		}
		otherWeapon, err := ownedStarterWeapon(p.Progression.Profile, items[other])
		if err != nil {
			return ownedWeaponPlan{}, err
		}
		martialArts = martialArts && starterMonkWeapon(p, otherWeapon, c.Equipment.ArmorID, c.Equipment.ShieldID)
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
	x, err := starterExhaustion(p.Progression.Profile, s.Conditions)
	if err != nil {
		return ownedWeaponPlan{}, err
	}
	dis = dis || x.Impact.AttackDisadvantage
	q := WeaponAttackRequest{WeaponID: w.ID, Mode: c.Mode, Hands: c.Hands, Stat: c.Stat, Distance: c.Distance,
		OtherWeapon: c.OtherItemID != "", Shield: c.Equipment.ShieldID != "", CloseEnemy: c.CloseEnemy, Advantage: c.Advantage, Disadvantage: dis, recklessAdvantage: c.recklessAdvantage, martialArts: martialArts, monkDamageDie: c.monkDamageDie}
	if local, ok := s.weaponProperties[c.ItemID]; ok {
		numeric, err := effect.ResolveNumeric(p.Snapshot.Level, []effect.Source{local.source}, nil)
		if err != nil {
			return ownedWeaponPlan{}, err
		}
		p.Snapshot.Numeric.Contributions = append(p.Snapshot.Numeric.Contributions, numeric.Contributions...)
		if len(local.damage) != 0 {
			resolved, err := local.damage.Resolve(&p.Snapshot.Abilities.Scores, ability.Standard)
			if err != nil {
				return ownedWeaponPlan{}, err
			}
			p.Snapshot.itemDamage.Weapon = append(p.Snapshot.itemDamage.Weapon, resolved...)
		}
	}
	if c.monkDamageDie != "" && items[at].Origin == nil && (selected != nil && selected.Mode == inventory.OverrideDamage || starterCustomWeaponDamageMode(items[at].Details) != "") {
		return ownedWeaponPlan{}, fmt.Errorf("explicit custom weapon damage does not support Martial Arts die substitution")
	}
	preview, err := previewWeaponAttack(p, q)
	if err != nil {
		return ownedWeaponPlan{}, err
	}
	preview.Roll.Terms = appendStarterExhaustionTerm(preview.Roll.Terms, x)
	preview.AttackBonus += x.Impact.D20Penalty
	damageAbility := preview.AbilityModifier
	if items[at].Origin == nil {
		details := items[at].Details
		mode := starterCustomWeaponDamageMode(details)
		formula := details.Damage
		if selected != nil && selected.Mode == inventory.OverrideDamage {
			mode, formula = "explicit", selected.Damage
		}
		if mode != "" {
			resolved, err := formula.Resolve(&p.Snapshot.Abilities.Scores, ability.Standard)
			if err != nil {
				return ownedWeaponPlan{}, err
			}
			damageAbility = resolved[0].Flat - formula[0].Flat
			if mode == "attack" {
				damageAbility = preview.AbilityModifier
				resolved[0].Flat += damageAbility
			}
			resolved[0].Flat += preview.StyleDamageBonus + int(p.Snapshot.Numeric.Total(effect.Target{Kind: effect.WeaponDamage}))
			preview.Damage = append(resolved, preview.Damage[1:]...)
		}
	}
	preview.Damage[0].Flat += starterRageWeaponBonus(p.Progression.Profile, s.raging, starterClassLevels(p)["barbarian"], preview.Stat, preview.Mode == weapon.Melee)
	if err := applyStarterBrutalStrikeRoll(&preview.Roll, preview.Stat, c.brutalStrikeLevel); err != nil {
		return ownedWeaponPlan{}, err
	}
	if err := addStarterSneakAttack(p, turn, &preview, c.SneakAttack, c.SneakAttackAlly); err != nil {
		return ownedWeaponPlan{}, err
	}
	if err := applyStarterCunningStrikes(p, &preview, c); err != nil {
		return ownedWeaponPlan{}, err
	}
	preview.Damage = appendStarterBrutalStrikeDamage(preview.Damage, c.brutalStrikeLevel)
	if c.frenzyRequired && preview.Stat != check.STR {
		return ownedWeaponPlan{}, fmt.Errorf("Frenzy requires a Strength attack")
	}
	frenzyDice := 0
	if preview.Stat == check.STR && c.frenzyDice > 0 {
		frenzyDice = c.frenzyDice
		preview.Damage = appendStarterFrenzyDamage(preview.Damage, frenzyDice)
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
	if c.LightExtra && !preview.TwoWeaponFighting && damageAbility > 0 {
		preview.Damage[0].Flat -= damageAbility
	}
	cost := action.AttackPart
	if c.reactionAttack {
		if c.retaliation || c.legacyFrenzyAttack || c.LightExtra || c.UseNick {
			return ownedWeaponPlan{}, fmt.Errorf("incompatible reaction attack")
		}
		cost = action.Reaction
	} else if c.retaliation {
		if c.legacyFrenzyAttack || c.Mode != weapon.Melee || c.Distance > 5 || c.LightExtra || c.UseNick {
			return ownedWeaponPlan{}, fmt.Errorf("Retaliation requires a separate close melee attack")
		}
		cost = action.Reaction
	} else if c.legacyFrenzyAttack {
		if p.Progression.Profile.Edition != ruleset.DnD2014 || c.Mode != weapon.Melee || c.LightExtra || c.UseNick {
			return ownedWeaponPlan{}, fmt.Errorf("Frenzy requires a separate melee attack")
		}
		cost = action.Bonus
	} else if turn.Mode == action.Untracked && !c.LightExtra {
		cost = action.Free
	} else if c.LightExtra {
		cost = action.Bonus
		if c.UseNick {
			cost = action.Free
		}
	} else if turn.CanBeginMain() {
		cost = action.BeginAttack
	}
	result := ownedWeaponPlan{frenzyDice: frenzyDice, view: OwnedWeaponView{Preview: preview, ItemID: c.ItemID, Cost: cost}}
	if selected != nil {
		result.view.AttackName = selected.Name
	}
	thrown := w.Has(weapon.Thrown) && c.Mode == weapon.Ranged
	record := action.WeaponAttackRecord{ItemID: c.ItemID, OtherItemID: c.OtherItemID, Light: w.Has(weapon.Light), MeleeWeapon: w.Kind == weapon.Melee, Loading: w.Has(weapon.Loading), Thrown: thrown, Extra: c.LightExtra, Nick: c.UseNick}
	var next action.State
	if c.legacyFrenzyAttack || c.retaliation || c.reactionAttack {
		next, _, err = action.Apply(turn, nil, action.Use{Cost: cost, Eligible: c.Eligible && view.Conditions.Status == health.ActiveLife, ReactionConfirmed: c.retaliation || c.reactionAttack})
		if err == nil && next.Mode == action.Tracked && (c.reactionAttack || c.retaliation) {
			next.ReactionWeaponAttack = true
		}
	} else {
		next, _, err = action.ApplyWeaponAttack(turn, view.Preview.Starter.Session.Resources, action.WeaponAttackUse{Record: record, Eligible: c.Eligible && view.Conditions.Status == health.ActiveLife})
	}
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
	p.turn, err = finishStarterSneakAttack(p.turn, c.SneakAttack, outcome)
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
