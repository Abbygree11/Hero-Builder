package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// WeaponAttackRequest describes a hypothetical ordinary attack, not a
// permission to equip, spend an action, or assert facts about an encounter.
// Hands is the grip of this weapon. OtherWeapon and Shield describe occupancy
// of the other hand. An empty Stat selects the ordinary weapon ability.
type WeaponAttackRequest struct {
	recklessAdvantage bool
	martialArts       bool
	monkDamageDie     string

	WeaponID     string
	Mode         weapon.Kind
	Hands        int
	Stat         check.Stat
	Distance     int
	OtherWeapon  bool
	Shield       bool
	CloseEnemy   bool
	Advantage    bool
	Disadvantage bool
}

type WeaponDiceRule string

const (
	OrdinaryWeaponDice WeaponDiceRule = ""
	RerollLowOnce2014  WeaponDiceRule = "reroll-low-once-2014"
	MinimumThree2024   WeaponDiceRule = "minimum-three-2024"
)

type WeaponAttackPreview struct {
	Profile            ruleset.Ref
	Weapon             weapon.Definition
	Mode               weapon.Kind
	Stat               check.Stat
	TrainingSources    []string
	AbilityModifier    int
	ProficiencyBonus   int
	StyleAttackBonus   int
	StyleDamageBonus   int
	AttackBonus        int64
	CriticalThreshold  int
	SavageAttacks      bool
	BrutalCriticalDice int
	TacticalMaster     bool
	CharacterPB        int
	TwoWeaponFighting  bool
	Roll               roll.Request
	Damage             damage.Formula
	DiceRule           WeaponDiceRule
	Mastery            weapon.Mastery
	CunningStrikes     []CunningStrikeCandidate
	CunningRogueLevel  int
	CunningDexModifier int
	CunningThief       bool
}

// PreviewBuilderWeaponAttack reconstructs the numerical character from the
// pinned build. It never trusts caller-supplied scores, proficiency, styles,
// damage dice or mastery grants. It is not an owned-item attack action.
func PreviewBuilderWeaponAttack(d BuilderDraft, q WeaponAttackRequest) (WeaponAttackPreview, error) {
	p, err := PreviewBuilderDraft(d)
	if err != nil {
		return WeaponAttackPreview{}, err
	}
	return previewWeaponAttack(p.Starter.Preview, q)
}

// PreviewSavedWeaponAttack uses the restored build, including rest-time
// mastery changes. A formula preview alone does not establish eligibility.
func PreviewSavedWeaponAttack(s SavedStarterBuild, q WeaponAttackRequest) (WeaponAttackPreview, error) {
	v, err := RestoreStarterBuild(s)
	if err != nil {
		return WeaponAttackPreview{}, err
	}
	return previewWeaponAttack(v.Preview.Starter.Preview, q)
}

func weaponTraining(p ProgressionPreview, w weapon.Definition) []string {
	var sources []string
	for _, g := range p.Progression.Capabilities.Training {
		if (g.Kind == progression.WeaponGroup && g.Target == string(w.Category)) ||
			(g.Kind == progression.SpecificWeapon && g.Target == w.ID) ||
			(g.Kind == progression.WeaponProperty && string(w.Category) == "martial" && w.Has(weapon.Property(g.Target))) {
			id := "class:" + g.ClassID
			if !slices.Contains(sources, id) {
				sources = append(sources, id)
			}
		}
	}
	for _, e := range p.Origin.Entitlements {
		if e.Grant.Kind == origin.Proficiency && e.Grant.Target == w.ID && !slices.Contains(sources, e.SourceID) {
			sources = append(sources, e.SourceID)
		}
	}
	// The pinned 2014 origin catalog already grants this feature. Resolve
	// its weapon entitlement without importing it into the 2024 definition.
	if p.Progression.Profile.Edition == ruleset.DnD2014 {
		switch w.ID {
		case "battleaxe", "handaxe", "light-hammer", "warhammer":
			for _, e := range p.Origin.Entitlements {
				if e.Grant.Kind == origin.Feature && e.Grant.Target == "dwarven-combat-training-2014" && !slices.Contains(sources, e.SourceID) {
					sources = append(sources, e.SourceID)
				}
			}
		}
	}
	return sources
}

func previewWeaponAttack(p ProgressionPreview, q WeaponAttackRequest) (WeaponAttackPreview, error) {
	profile := p.Progression.Profile
	w, err := weapon.Lookup(profile, weapon.StarterCatalogID, weapon.StarterVersion, q.WeaponID)
	if err != nil {
		return WeaponAttackPreview{}, err
	}
	if q.Hands != 1 && q.Hands != 2 || q.Distance < 0 ||
		(q.Shield && q.OtherWeapon) || (q.Hands == 2 && (q.Shield || q.OtherWeapon)) ||
		(w.Has(weapon.TwoHanded) && q.Hands != 2) ||
		(q.Hands == 2 && !w.Has(weapon.TwoHanded) && !w.Has(weapon.Versatile)) {
		return WeaponAttackPreview{}, fmt.Errorf("invalid weapon grip or context")
	}
	if w.Has(weapon.Ammunition) && q.Hands == 1 && (q.Shield || q.OtherWeapon) {
		return WeaponAttackPreview{}, fmt.Errorf("ammunition weapon requires a free loading hand")
	}
	thrown := w.Kind == weapon.Melee && q.Mode == weapon.Ranged
	if q.Mode != w.Kind && (!thrown || !w.Has(weapon.Thrown)) ||
		(thrown && q.Hands != 1) {
		return WeaponAttackPreview{}, fmt.Errorf("unsupported weapon attack mode")
	}
	dis := q.Disadvantage
	switch q.Mode {
	case weapon.Melee:
		reach := 5
		if w.Has(weapon.Reach) {
			reach = 10
		}
		if q.Distance > reach {
			return WeaponAttackPreview{}, fmt.Errorf("target outside melee reach")
		}
	case weapon.Ranged:
		if q.Distance > w.LongRange {
			return WeaponAttackPreview{}, fmt.Errorf("target outside weapon range")
		}
		dis = dis || q.Distance > w.NormalRange || q.CloseEnemy
	default:
		return WeaponAttackPreview{}, fmt.Errorf("invalid attack mode")
	}
	stat := check.STR
	if w.Kind == weapon.Ranged {
		stat = check.DEX
	}
	if q.Stat != "" {
		if q.Stat != stat && ((!w.Has(weapon.Finesse) && !q.martialArts) || q.Stat != check.STR && q.Stat != check.DEX) {
			return WeaponAttackPreview{}, fmt.Errorf("unsupported attack ability")
		}
		stat = q.Stat
	}
	scores := p.Snapshot.Abilities.Scores
	mods, err := scores.Modifiers(ability.Standard)
	if err != nil {
		return WeaponAttackPreview{}, err
	}
	mod := mods.STR
	if stat == check.DEX {
		mod = mods.DEX
	}
	if w.Has(weapon.Heavy) {
		switch profile.Edition {
		case ruleset.DnD2014:
			for _, e := range p.Origin.Entitlements {
				if e.Grant.Kind == origin.Size && (e.Grant.Target == "small" || e.Grant.Target == "tiny") {
					dis = true
				}
			}
		case ruleset.DnD2024:
			dis = dis || (w.Kind == weapon.Melee && scores.STR < 13) || (w.Kind == weapon.Ranged && scores.DEX < 13)
		default:
			return WeaponAttackPreview{}, ruleset.ErrUnavailable
		}
	}
	out := WeaponAttackPreview{Profile: profile, Weapon: w, Mode: q.Mode, Stat: stat, AbilityModifier: mod, TrainingSources: weaponTraining(p, w)}
	rank := check.None
	if len(out.TrainingSources) > 0 {
		rank = check.Proficient
		out.ProficiencyBonus = p.Snapshot.Proficiency
	}
	styles := p.Progression.FightingStyles
	out.CriticalThreshold = 20
	out.SavageAttacks = profile.Edition == ruleset.DnD2014 && q.Mode == weapon.Melee && slices.ContainsFunc(p.Origin.Entitlements, func(e origin.Entitlement) bool {
		return e.Grant.Kind == origin.Feature && e.Grant.Target == "savage-attacks-2014"
	})
	out.BrutalCriticalDice = starterBrutalCriticalDice(profile, starterClassLevels(p)["barbarian"], q.Mode)
	out.CharacterPB = p.Snapshot.Proficiency
	out.TwoWeaponFighting = styles.Has("two-weapon-fighting")
	for _, class := range p.Progression.Classes {
		if class.ClassID != "fighter" {
			continue
		}
		out.TacticalMaster = profile.Edition == ruleset.DnD2024 && class.Level >= 9
		if class.SubclassID == "champion" && class.Level >= 3 {
			out.CriticalThreshold = 19
			if class.Level >= 15 {
				out.CriticalThreshold = 18
			}
		}
	}
	if styles.Has("archery") && w.Kind == weapon.Ranged {
		out.StyleAttackBonus = 2
	}
	if styles.Has("dueling") && w.Kind == weapon.Melee && q.Hands == 1 && !q.OtherWeapon {
		out.StyleDamageBonus = 2
	}
	var bonuses []check.Bonus
	if out.StyleAttackBonus != 0 {
		bonuses = []check.Bonus{{ID: "fighting-style:archery", Name: "Archery", Value: out.StyleAttackBonus}}
	}
	for _, row := range p.Snapshot.Numeric.Contributions {
		if row.Target.Kind == effect.WeaponAttack && row.Value != 0 {
			bonuses = append(bonuses, check.Bonus{ID: bonusID(row), Name: row.SourceName, Value: int(row.Value)})
		}
	}
	r, err := check.Calculate(scores, ability.Standard, p.Snapshot.Proficiency, check.Request{
		Kind: check.AbilityCheck, Stat: stat, Rank: rank, Bonuses: bonuses, Advantage: q.Advantage || q.recklessAdvantage && starterRecklessAttackEligible(profile.Edition, stat, q.Mode == weapon.Melee), Disadvantage: dis,
	})
	if err != nil {
		return WeaponAttackPreview{}, err
	}
	out.AttackBonus = r.Total
	out.Roll, err = roll.FromCheck(r, nil)
	if err != nil {
		return WeaponAttackPreview{}, err
	}
	dice := w.Dice
	if q.Mode == weapon.Melee && q.Hands == 2 && w.Has(weapon.Versatile) {
		dice.Sides = w.VersatileSides
	}
	if q.monkDamageDie != "" && (!q.martialArts || dice.Count != 1 || q.monkDamageDie != "native" && q.monkDamageDie != "martial") {
		return WeaponAttackPreview{}, fmt.Errorf("invalid Martial Arts damage die choice")
	}
	if q.martialArts && dice.Count == 1 {
		martialDie := starterMartialArtsDie(profile.Edition == ruleset.DnD2024, starterClassLevels(p)["monk"])
		switch q.monkDamageDie {
		case "native":
		case "martial":
			dice.Sides = martialDie
		default:
			dice.Sides = max(dice.Sides, martialDie)
		}
	}
	out.Damage = damage.Formula{{Type: w.DamageType, Dice: &dice, Flat: mod + out.StyleDamageBonus + int(p.Snapshot.Numeric.Total(effect.Target{Kind: effect.WeaponDamage}))}}
	out.Damage = append(out.Damage, p.Snapshot.itemDamage.Weapon...)
	if err := out.Damage.Validate(); err != nil {
		return WeaponAttackPreview{}, err
	}
	if q.Mode == weapon.Melee && q.Hands == 2 && styles.Has("great-weapon-fighting") {
		if profile.Edition == ruleset.DnD2014 {
			out.DiceRule = RerollLowOnce2014
		} else {
			out.DiceRule = MinimumThree2024
		}
	}
	out.Mastery, err = p.Progression.ActiveWeaponMastery(w.ID)
	if err != nil {
		return WeaponAttackPreview{}, err
	}
	return out, nil
}
