package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterWeaponView struct {
	Version           wireInt                  `json:"version"`
	Revision          wireDecimal              `json:"revision"`
	Profile           ruleset.Ref              `json:"profile"`
	ItemID            string                   `json:"itemId"`
	WeaponID          string                   `json:"weaponId"`
	AttackID          string                   `json:"attackId,omitempty"`
	AttackName        string                   `json:"attackName,omitempty"`
	Available         bool                     `json:"available"`
	Reason            action.Block             `json:"reason,omitempty"`
	Cost              action.Cost              `json:"cost"`
	AttackBonus       wireDecimal              `json:"attackBonus"`
	Advantage         bool                     `json:"advantage"`
	Disadvantage      bool                     `json:"disadvantage"`
	Terms             []SheetContribution      `json:"terms"`
	Damage            []wireDamageComponent    `json:"damage"`
	CriticalThreshold wireInt                  `json:"criticalThreshold"`
	Mastery           weapon.Mastery           `json:"mastery"`
	NormalDiceCount   wireInt                  `json:"normalDiceCount"`
	CriticalDiceCount wireInt                  `json:"criticalDiceCount"`
	DiceSides         wireInt                  `json:"diceSides"`
	CunningStrikes    []CunningStrikeCandidate `json:"cunningStrikes,omitempty"`
}

func ProjectStarterWeapon(d Document, revision int64, c StarterWeaponChange) (StarterWeaponView, error) {
	if revision < 1 || c.TargetID != "" || len(c.Attack.D20) != 0 || len(c.Attack.Terms) != 0 || c.Damage != nil {
		return StarterWeaponView{}, fmt.Errorf("invalid weapon preview inputs")
	}
	next, err := copyInitializedStarter(d)
	if err != nil {
		return StarterWeaponView{}, err
	}
	if next.Starter.WildShape.Active != "" {
		return StarterWeaponView{}, fmt.Errorf("use beast actions while transformed")
	}
	if pendingStarterFeatureAttack(next.Starter) {
		return StarterWeaponView{}, fmt.Errorf("confirm previous feature attack before another weapon attack")
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return StarterWeaponView{}, err
	}
	if err := validateStarterFeatureWeaponCost(v.Build.Preview.Starter.Preview, next.Starter, c); err != nil {
		return StarterWeaponView{}, err
	}
	reckless, err := starterRecklessChoice(v.Build.Preview.Starter.Preview, next.Starter, c.Reckless)
	if err != nil {
		return StarterWeaponView{}, err
	}
	frenzyDice, err := starterFrenzySelection(v.Build.Preview.Starter.Preview, next.Starter, c.Frenzy, reckless)
	if err != nil {
		return StarterWeaponView{}, err
	}
	brutalLevel, err := starterBrutalStrikeSelection(v.Build.Preview.Starter.Preview, next.Starter, reckless, c.BrutalStrikes)
	if err != nil {
		return StarterWeaponView{}, err
	}
	adv, dis := starterCustomWeaponModes(next.Starter, c.ItemID)
	ctx := OwnedWeaponContext{
		recklessAdvantage:  reckless,
		frenzyDice:         frenzyDice,
		frenzyRequired:     c.Frenzy,
		brutalStrikeLevel:  brutalLevel,
		legacyFrenzyAttack: c.LegacyFrenzyAttack,
		retaliation:        c.Retaliation,
		reactionAttack:     c.ReactionAttack,
		monkDamageDie:      c.MonkDamageDie,

		Items: next.Starter.Items, Equipment: v.Equipment,
		ItemID: c.ItemID, AttackID: c.AttackID, OtherItemID: c.OtherItemID, AmmunitionItemID: c.AmmunitionItemID,
		Mode: c.Mode, Hands: c.Hands, Stat: c.Stat, Distance: c.Distance,
		CloseEnemy: c.CloseEnemy, Advantage: c.Advantage || adv || c.StudiedAttack || starterSteadyAimReady(next.Starter), Disadvantage: c.Disadvantage || dis || starterConditionAttackDisadvantage(next.Starter),
		Eligible: c.Eligible && starterCanAct(next.Starter), LightExtra: c.LightExtra, UseNick: c.UseNick, SneakAttack: c.SneakAttack, SneakAttackAlly: c.SneakAttackAlly,
		CunningStrikes: c.CunningStrikes, CunningPoisonKit: c.CunningPoisonKit, CunningTripEligible: c.CunningTripEligible,
	}
	view, err := PreviewSavedOwnedWeaponAttack(next.savedStarter(), next.Starter.Turn, ctx, c.Choice)
	if err != nil {
		return StarterWeaponView{}, err
	}
	p := view.Preview
	normal, err := NewWeaponDamagePlan(p, false, c.Choice.ApplyStyle)
	if err != nil {
		return StarterWeaponView{}, err
	}
	critical, err := NewWeaponDamagePlan(p, true, c.Choice.ApplyStyle)
	if err != nil {
		return StarterWeaponView{}, err
	}
	mastery, err := selectedMastery(p, c.Choice)
	if err != nil {
		return StarterWeaponView{}, err
	}
	return StarterWeaponView{
		Version: 1, Revision: wireDecimal(revision), Profile: next.Profile,
		ItemID: view.ItemID, WeaponID: p.Weapon.ID, AttackID: c.AttackID, AttackName: view.AttackName, Available: view.Availability.Available,
		Reason: view.Availability.Reason, Cost: view.Cost, AttackBonus: wireDecimal(p.AttackBonus),
		Advantage: p.Roll.Advantage, Disadvantage: p.Roll.Disadvantage,
		Terms: wireSlice(p.Roll.Terms, func(t roll.Term) SheetContribution {
			return SheetContribution{ID: t.ID, Name: t.Name, Value: wireDecimal(t.Flat)}
		}),
		Damage:            wireSlice(p.Damage, func(c damage.Component) wireDamageComponent { return toWireDamageComponent(c) }),
		CriticalThreshold: wireInt(p.CriticalThreshold), Mastery: mastery,
		CunningStrikes:  p.CunningStrikes,
		NormalDiceCount: wireInt(normal.DiceCount()), CriticalDiceCount: wireInt(critical.DiceCount()), DiceSides: wireInt(normal.DiceSides()),
	}, nil
}
