package character

import (
	"fmt"
	"reflect"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterWeaponChange selects owned items by ID, never by client-supplied
// item details. All dice are confirmed before execution; no RNG inside Store.
type StarterWeaponChange struct {
	ItemID           string
	OtherItemID      string
	AmmunitionItemID string
	TargetID         string
	Target           WeaponTarget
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
	Choice           WeaponResolutionChoice
	Attack           roll.Faces
	Damage           *WeaponDamageFaces
}

// StarterAttackEvidence contains the historical numerical inputs to a roll.
// These are not a current character snapshot or source of future bonuses.
type StarterAttackEvidence struct {
	WeaponID          string
	Roll              roll.Request
	Damage            damage.Formula
	DiceRule          WeaponDiceRule
	CriticalThreshold int
	Mastery           weapon.Mastery
	TacticalMaster    bool
	AbilityModifier   int
	CharacterPB       int
}

// StarterAttackRecord is the most recent committed weapon roll. Earlier
// results remain in operation receipts. Target consequences are advisory:
// this aggregate never writes a different creature's HP or position.
type StarterAttackRecord struct {
	Version      int
	TurnSequence int64
	Input        StarterWeaponChange
	Evidence     StarterAttackEvidence
	Outcome      WeaponOutcome
	Thrown       bool
}

// starterWeaponTarget treats an omitted target as unknown AC, not AC zero.
// A supplied AC can be used without any persistent target identifier.
func starterWeaponTarget(c StarterWeaponChange) WeaponTarget {
	if c.TargetID == "" && c.Target == (WeaponTarget{}) {
		return WeaponTarget{UnknownAC: true}
	}
	return c.Target
}

func validStarterTarget(actor, target string) bool {
	return target == "" || (lifecycleID(target) && target != actor)
}

func validateStarterAttack(profile ruleset.Ref, actor string, r *StarterAttackRecord) error {
	if r == nil {
		return nil
	}
	if r.Version != 1 || r.TurnSequence < 1 || !lifecycleID(r.Input.ItemID) || !validStarterTarget(actor, r.Input.TargetID) || !r.Input.Eligible {
		return fmt.Errorf("invalid stored attack identity")
	}
	e := r.Evidence
	w, err := weapon.Lookup(profile, weapon.StarterCatalogID, weapon.StarterVersion, e.WeaponID)
	if err != nil {
		return err
	}
	if !e.Roll.D20 || e.AbilityModifier < -5 || e.AbilityModifier > 10 || e.CharacterPB < 2 || e.CharacterPB > 6 ||
		(e.Mastery != "" && e.Mastery != w.Mastery) || r.Thrown != (w.Has(weapon.Thrown) && r.Input.Mode == weapon.Ranged) {
		return fmt.Errorf("invalid historical attack evidence")
	}
	p := WeaponAttackPreview{Profile: profile, Weapon: w, Roll: e.Roll, Damage: e.Damage, DiceRule: e.DiceRule, CriticalThreshold: e.CriticalThreshold, Mastery: e.Mastery, TacticalMaster: e.TacticalMaster, AbilityModifier: e.AbilityModifier, CharacterPB: e.CharacterPB}
	resolved, err := resolveWeaponOutcome(p, starterWeaponTarget(r.Input), r.Input.Choice, WeaponResolutionDice{Attack: &r.Input.Attack, Damage: r.Input.Damage})
	if err != nil || !reflect.DeepEqual(resolved, r.Outcome) {
		return fmt.Errorf("inconsistent historical attack outcome")
	}
	return nil
}

// ApplyStarterWeaponAttack commits only this actor's action, owned ammunition
// and thrown weapon removal, and records the resolved roll. External targets
// and placement/recovery are manually adjudicated at the table.
func ApplyStarterWeaponAttack(d Document, c StarterWeaponChange) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if !validStarterTarget(next.ID, c.TargetID) {
		return Document{}, fmt.Errorf("invalid external target identity")
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	ctx := OwnedWeaponContext{
		Items: s.Items, Equipment: v.Equipment,
		ItemID: c.ItemID, OtherItemID: c.OtherItemID, AmmunitionItemID: c.AmmunitionItemID,
		Mode: c.Mode, Hands: c.Hands, Stat: c.Stat, Distance: c.Distance,
		CloseEnemy: c.CloseEnemy, Advantage: c.Advantage, Disadvantage: c.Disadvantage,
		Eligible: c.Eligible, LightExtra: c.LightExtra, UseNick: c.UseNick,
	}
	plan, err := prepareOwnedWeapon(next.savedStarter(), s.Turn, ctx, c.Choice)
	if err != nil {
		return Document{}, err
	}
	if !plan.view.Availability.Available {
		return Document{}, plan.view.Availability.Reason
	}
	p := plan.view.Preview
	out, err := resolveWeaponOutcome(p, starterWeaponTarget(c), c.Choice, WeaponResolutionDice{Attack: &c.Attack, Damage: c.Damage})
	if err != nil {
		return Document{}, err
	}
	s.Turn, s.Items = plan.turn, plan.items
	if len(s.Items) == 0 {
		s.Items = nil
	}
	if plan.thrown != nil && s.FocusItemID == plan.thrown.ID {
		s.FocusItemID = ""
	}
	s.LastWeaponAttack = &StarterAttackRecord{
		Version: 1, TurnSequence: s.Turn.Sequence, Input: c, Outcome: out, Thrown: plan.thrown != nil,
		Evidence: StarterAttackEvidence{
			WeaponID: p.Weapon.ID, Roll: p.Roll, Damage: p.Damage, DiceRule: p.DiceRule,
			CriticalThreshold: p.CriticalThreshold, Mastery: p.Mastery, TacticalMaster: p.TacticalMaster,
			AbilityModifier: p.AbilityModifier, CharacterPB: p.CharacterPB,
		},
	}
	b, err := EncodeDocument(next)
	if err != nil {
		return Document{}, err
	}
	return DecodeDocument(b)
}
