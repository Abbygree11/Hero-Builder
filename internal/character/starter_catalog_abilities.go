package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Catalog actions are projected from the resolved edition, progression and
// canonical pools. Only the ID and external roll facts come from the client.
// No second resource balance or mutable grant is stored.
type SheetCatalogAbility struct {
	ID        string              `json:"id"`
	PoolID    string              `json:"poolId,omitempty"`
	Remaining wireDecimal         `json:"remaining"`
	Action    StarterCustomAction `json:"action"`
	Dash      bool                `json:"dash,omitempty"`
	DieSides  int                 `json:"dieSides,omitempty"`
}

type StarterCatalogAbilityUse struct {
	ID   string
	Roll *StarterActionRollInput `json:",omitempty"`
}

func validStarterCatalogSource(id string) bool {
	raw, ok := strings.CutPrefix(id, "catalog:")
	return ok && validStarterPersonalAbilityID(raw)
}

func starterCatalogAbilities(p ProgressionPreview, pools []resource.Recoverable) []SheetCatalogAbility {
	modern := p.Progression.Profile.Edition == ruleset.DnD2024
	levels := starterClassLevels(p)
	var out []SheetCatalogAbility
	add := func(id, name, pool string, cost action.Cost, charges int, resolution *StarterActionResolution, dash bool, die int) {
		var remaining int64
		if pool != "" {
			i := slices.IndexFunc(pools, func(r resource.Recoverable) bool { return r.Pool.Definition.ID == pool })
			if i < 0 {
				return
			}
			remaining = pools[i].Pool.State.Remaining
		}
		out = append(out, SheetCatalogAbility{ID: id, PoolID: pool, Remaining: wireDecimal(remaining), Action: StarterCustomAction{ID: id, Name: name, Cost: cost, Charges: charges, Resolution: resolution}, Dash: dash, DieSides: die})
	}
	if level := levels["bard"]; level > 0 {
		die := 6
		switch {
		case level >= 15:
			die = 12
		case level >= 10:
			die = 10
		case level >= 5:
			die = 8
		}
		add("bard-inspiration", "Bardic Inspiration", "class:bard:bardic-inspiration", action.Bonus, 1, nil, false, die)
	}
	if levels["rogue"] >= 2 {
		add("rogue-dash", "Cunning Action: Dash", "", action.Bonus, 0, nil, true, 0)
		add("rogue-disengage", "Cunning Action: Disengage", "", action.Bonus, 0, nil, false, 0)
		add("rogue-hide", "Cunning Action: Hide", "", action.Bonus, 0, nil, false, 0)
	}
	if level := levels["monk"]; level >= 2 {
		pool := "class:monk:ki"
		if modern {
			pool = "class:monk:focus"
			add("monk-disengage", "Patient Defense: Disengage", "", action.Bonus, 0, nil, false, 0)
			add("monk-dash", "Step of the Wind: Dash", "", action.Bonus, 0, nil, true, 0)
		}
		var defense *StarterActionResolution
		if modern && level >= 10 {
			die := 8
			if level >= 11 {
				die = 10
			}
			if level >= 17 {
				die = 12
			}
			defense = &StarterActionResolution{Mode: "automatic", Temporary: &StarterActionAmount{Dice: &dice.Pool{Count: 2, Sides: die}}}
		}
		add("monk-patient-defense", "Patient Defense", pool, action.Bonus, 1, defense, false, 0)
		if modern {
			add("monk-wind-dash", "Step of the Wind", pool, action.Bonus, 1, nil, true, 0)
		} else {
			add("monk-wind-dash", "Step of the Wind: Dash", pool, action.Bonus, 1, nil, true, 0)
			add("monk-wind-disengage", "Step of the Wind: Disengage", pool, action.Bonus, 1, nil, false, 0)
		}
	}
	// The dragonborn resistance identifies the selected ancestry in the
	// already resolved origin; the resource proves the breath entitlement.
	for _, e := range p.Origin.Entitlements {
		if e.Grant.Kind != origin.Resistance {
			continue
		}
		typ := damage.Type(e.Grant.Target)
		if !slices.Contains([]damage.Type{damage.Acid, damage.Cold, damage.Fire, damage.Lightning, damage.Poison}, typ) {
			continue
		}
		count, sides, cost, save := 2, 6, action.Main, damage.DEX
		if modern {
			count, sides, cost = 1, 10, action.AttackPart
			for _, threshold := range []int{5, 11, 17} {
				if p.Snapshot.Level >= threshold {
					count++
				}
			}
		} else {
			for _, threshold := range []int{6, 11, 16} {
				if p.Snapshot.Level >= threshold {
					count++
				}
			}
			if typ == damage.Cold || typ == damage.Poison {
				save = damage.CON
			}
		}
		add("dragonborn-breath", "Breath Weapon", "origin:dragonborn:breath", cost, 1, &StarterActionResolution{
			Mode: "save", Ability: damage.CON, Proficiency: true, SaveStat: save, HalfOnSave: true,
			Damage: damage.Formula{{Type: typ, Dice: &dice.Pool{Count: count, Sides: sides}}},
		}, false, 0)
		break
	}
	if modern {
		add("orc-adrenaline-rush", "Adrenaline Rush", "origin:orc:adrenaline-rush", action.Bonus, 1,
			&StarterActionResolution{Mode: "automatic", Temporary: &StarterActionAmount{Flat: p.Snapshot.Proficiency}}, true, 0)
	}
	return out
}

func ApplyStarterCatalogAbility(d Document, use StarterCatalogAbilityUse, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	p := v.Build.Preview.Starter
	defs := starterCatalogAbilities(p.Preview, p.Session.Resources)
	i := slices.IndexFunc(defs, func(a SheetCatalogAbility) bool { return a.ID == use.ID })
	if i < 0 {
		return Document{}, fmt.Errorf("catalog ability not acquired")
	}
	def := defs[i]
	s := next.Starter
	if def.Action.Charges > int(def.Remaining) {
		return Document{}, fmt.Errorf("not enough catalog resource uses")
	}
	if err := executeStarterActionCore(next, "catalog:"+def.ID, def.Action, use.Roll, rng); err != nil {
		return Document{}, err
	}
	if def.Action.Charges > 0 {
		s.Remaining[def.PoolID] -= int64(def.Action.Charges)
	}
	if def.Dash && s.Movement != nil && !starterSpeedBlocked(s) {
		walking, found := starterWalkingSpeed(p.Preview)
		if found {
			speed := max(0, max(0, walking-v.Armor.SpeedPenalty)+starterMovementBonus(s))
			s.Movement.DashFeet = min(1000000, s.Movement.DashFeet+speed)
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}
