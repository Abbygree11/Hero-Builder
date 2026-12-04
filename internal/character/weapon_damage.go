package character

import (
	"fmt"
	"slices"
	"sort"

	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// The weapon's base dice use the existing style policy. Additional item
// damage uses the typed roll plan without modifying the base weapon dice.
type StarterWeaponDamagePlan struct {
	count int
	sides int
	flat  int
	kind  damage.Type
	rule  WeaponDiceRule
	extra *damage.RollPlan
}

type WeaponDamageFaces struct {
	Initial []int
	Rerolls []int
	Extra   []int `json:",omitempty"`
}

type WeaponDamageResult struct {
	Initial   []int
	Rerolls   []int
	Effective []int
	Flat      int
	Type      damage.Type
	Total     int64
	Extra     []int                 `json:",omitempty"`
	ByType    map[damage.Type]int64 `json:",omitempty"`
}

type DamageWeight struct {
	Total  int64
	Weight uint64
}

type WeaponDamageDistribution struct {
	Denominator uint64
	Outcomes    []DamageWeight
}

// NewWeaponDamagePlan uses the same policy for manual, digital and exact
// probability calculations. Applying the optional style means applying it
// to all eligible base weapon dice; declining it means ordinary dice.
// Critical hits double the dice, not the flat modifier.
func NewWeaponDamagePlan(p WeaponAttackPreview, critical, applyStyle bool) (StarterWeaponDamagePlan, error) {
	if _, err := ruleset.Resolve(p.Profile); err != nil {
		return StarterWeaponDamagePlan{}, err
	}
	if p.Profile.Edition != ruleset.DnD2014 && p.Profile.Edition != ruleset.DnD2024 {
		return StarterWeaponDamagePlan{}, ruleset.ErrUnavailable
	}
	if err := p.Damage.Validate(); err != nil {
		return StarterWeaponDamagePlan{}, err
	}
	if p.Damage[0].Dice == nil || p.Damage[0].Ability != nil {
		return StarterWeaponDamagePlan{}, fmt.Errorf("expected resolved starter weapon damage")
	}
	c := p.Damage[0]
	if c.Dice.Count > 10 || !slices.Contains([]int{4, 6, 8, 10, 12, 20, 100}, c.Dice.Sides) {
		return StarterWeaponDamagePlan{}, fmt.Errorf("unsupported starter weapon dice")
	}
	switch p.DiceRule {
	case OrdinaryWeaponDice:
		if applyStyle {
			return StarterWeaponDamagePlan{}, fmt.Errorf("weapon dice style not available")
		}
	case RerollLowOnce2014:
		if p.Profile.Edition != ruleset.DnD2014 {
			return StarterWeaponDamagePlan{}, fmt.Errorf("weapon dice policy differs from profile")
		}
	case MinimumThree2024:
		if p.Profile.Edition != ruleset.DnD2024 {
			return StarterWeaponDamagePlan{}, fmt.Errorf("weapon dice policy differs from profile")
		}
	default:
		return StarterWeaponDamagePlan{}, fmt.Errorf("unknown weapon dice policy")
	}
	out := StarterWeaponDamagePlan{count: c.Dice.Count, sides: c.Dice.Sides, flat: c.Flat, kind: c.Type}
	if p.SavageAttacks && (p.Profile.Edition != ruleset.DnD2014 || p.Mode != "melee" || p.Weapon.Kind != "melee") {
		return StarterWeaponDamagePlan{}, fmt.Errorf("invalid Savage Attacks context")
	}
	if p.BrutalCriticalDice < 0 || p.BrutalCriticalDice > 3 || p.BrutalCriticalDice > 0 && (p.Profile.Edition != ruleset.DnD2014 || p.Mode != "melee" || p.Weapon.Kind != "melee") {
		return StarterWeaponDamagePlan{}, fmt.Errorf("invalid Brutal Critical context")
	}
	if critical {
		out.count = out.count*2 + p.BrutalCriticalDice
		if p.SavageAttacks {
			out.count++
		}
	}
	if applyStyle {
		out.rule = p.DiceRule
	}
	if len(p.Damage) > 1 {
		plan, err := damage.NewRollPlan(p.Damage[1:], critical)
		if err != nil {
			return StarterWeaponDamagePlan{}, err
		}
		out.extra = &plan
	}
	return out, nil
}

func (p StarterWeaponDamagePlan) valid() bool {
	return p.count >= 1 && p.count <= 24 && slices.Contains([]int{4, 6, 8, 10, 12, 20, 100}, p.sides)
}

func (p StarterWeaponDamagePlan) DiceCount() int { return p.count }
func (p StarterWeaponDamagePlan) DiceSides() int { return p.sides }

func (p StarterWeaponDamagePlan) Manual(f WeaponDamageFaces) (WeaponDamageResult, error) {
	if !p.valid() || len(f.Initial) != p.count {
		return WeaponDamageResult{}, fmt.Errorf("invalid weapon damage dice")
	}
	out := WeaponDamageResult{Initial: slices.Clone(f.Initial), Rerolls: slices.Clone(f.Rerolls), Effective: slices.Clone(f.Initial), Flat: p.flat, Type: p.kind}
	used := 0
	total := int64(p.flat)
	for i, v := range f.Initial {
		if v < 1 || v > p.sides {
			return WeaponDamageResult{}, fmt.Errorf("invalid weapon damage face")
		}
		if v <= 2 {
			switch p.rule {
			case RerollLowOnce2014:
				if used >= len(f.Rerolls) || f.Rerolls[used] < 1 || f.Rerolls[used] > p.sides {
					return WeaponDamageResult{}, fmt.Errorf("missing or invalid weapon reroll")
				}
				v = f.Rerolls[used]
				used++
			case MinimumThree2024:
				v = 3
			}
		}
		out.Effective[i] = v
		total += int64(v)
	}
	if used != len(f.Rerolls) {
		return WeaponDamageResult{}, fmt.Errorf("unexpected weapon rerolls")
	}
	out.Total = max(int64(0), total)
	if p.extra != nil {
		var faces roll.Faces
		rest := f.Extra
		for _, term := range p.extra.Request().Terms {
			if term.Dice == nil {
				continue
			}
			n := term.Dice.Count
			if n > len(rest) {
				return WeaponDamageResult{}, fmt.Errorf("missing additional damage dice")
			}
			if faces.Terms == nil {
				faces.Terms = make(map[string][]int)
			}
			faces.Terms[term.ID] = rest[:n]
			rest = rest[n:]
		}
		if len(rest) != 0 {
			return WeaponDamageResult{}, fmt.Errorf("unexpected additional damage dice")
		}
		r, err := p.extra.Manual(faces)
		if err != nil {
			return WeaponDamageResult{}, err
		}
		out.Extra = slices.Clone(f.Extra)
		out.ByType = r.ByType
		out.ByType[p.kind] += total
		out.Total = 0
		for kind, amount := range out.ByType {
			out.ByType[kind] = max(0, amount)
			out.Total += out.ByType[kind]
		}
	} else if len(f.Extra) != 0 {
		return WeaponDamageResult{}, fmt.Errorf("unexpected additional damage dice")
	}
	return out, nil
}

func (p StarterWeaponDamagePlan) Digital(rng roll.RNG) (WeaponDamageResult, error) {
	if !p.valid() || rng == nil {
		return WeaponDamageResult{}, fmt.Errorf("invalid weapon damage plan or RNG")
	}
	var f WeaponDamageFaces
	draw := func() (int, error) {
		v, err := rng(p.sides)
		if err != nil {
			return 0, err
		}
		if v < 1 || v > p.sides {
			return 0, fmt.Errorf("invalid weapon damage RNG face")
		}
		return v, nil
	}
	for i := 0; i < p.count; i++ {
		v, err := draw()
		if err != nil {
			return WeaponDamageResult{}, err
		}
		f.Initial = append(f.Initial, v)
	}
	if p.rule == RerollLowOnce2014 {
		for _, v := range f.Initial {
			if v <= 2 {
				r, err := draw()
				if err != nil {
					return WeaponDamageResult{}, err
				}
				f.Rerolls = append(f.Rerolls, r)
			}
		}
	}
	if p.extra != nil {
		r, err := p.extra.Digital(rng)
		if err != nil {
			return WeaponDamageResult{}, err
		}
		for _, term := range r.Roll.Terms {
			f.Extra = append(f.Extra, term.Faces...)
		}
	}
	return p.Manual(f)
}

// Distribution convolves exact integer face weights, then applies the same
// zero floor as Manual. At most eight d12s (including critical dice) keep
// the denominator within uint64 even for the reroll policy.
func (p StarterWeaponDamagePlan) Distribution() (WeaponDamageDistribution, error) {
	if !p.valid() || p.extra != nil || p.count > 8 || p.sides > 12 {
		return WeaponDamageDistribution{}, fmt.Errorf("invalid weapon damage plan")
	}
	faces := map[int]uint64{}
	den := uint64(p.sides)
	if p.rule == RerollLowOnce2014 {
		den *= uint64(p.sides)
	}
	for v := 1; v <= p.sides; v++ {
		switch {
		case p.rule == RerollLowOnce2014:
			faces[v] = 2
			if v > 2 {
				faces[v] += uint64(p.sides)
			}
		case p.rule == MinimumThree2024:
			faces[max(3, v)]++
		default:
			faces[v]++
		}
	}
	sums := map[int]uint64{p.flat: 1}
	denominator := uint64(1)
	for i := 0; i < p.count; i++ {
		next := map[int]uint64{}
		for s, w := range sums {
			for face, n := range faces {
				next[s+face] += w * n
			}
		}
		sums = next
		denominator *= den
	}
	floored := map[int64]uint64{}
	for s, w := range sums {
		floored[max(int64(0), int64(s))] += w
	}
	out := WeaponDamageDistribution{Denominator: denominator}
	for s, w := range floored {
		out.Outcomes = append(out.Outcomes, DamageWeight{Total: s, Weight: w})
	}
	sort.Slice(out.Outcomes, func(i, j int) bool { return out.Outcomes[i].Total < out.Outcomes[j].Total })
	return out, nil
}
