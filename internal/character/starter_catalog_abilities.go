package character

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Catalog actions are projected from the resolved edition, progression and
// canonical pools. Only the ID and external roll facts come from the client.
// No second resource balance or mutable grant is stored.
type SheetCatalogAbility struct {
	PounceLimit int `json:"pounceLimit,omitempty"`

	MagicalDamage    bool        `json:"magicalDamage,omitempty"`
	AthleticsContest bool        `json:"athleticsContest,omitempty"`
	SkillCheck       check.Skill `json:"skillCheck,omitempty"`

	ID              string              `json:"id"`
	PoolID          string              `json:"poolId,omitempty"`
	Remaining       wireDecimal         `json:"remaining"`
	Action          StarterCustomAction `json:"action"`
	Dash            bool                `json:"dash,omitempty"`
	DieSides        int                 `json:"dieSides,omitempty"`
	DieCount        int                 `json:"dieCount,omitempty"`
	RollDie         bool                `json:"rollDie,omitempty"`
	Variable        bool                `json:"variable,omitempty"`
	UsedThisTurn    bool                `json:"usedThisTurn,omitempty"`
	Cleanse         []string            `json:"cleanse,omitempty"`
	AllocationLimit int                 `json:"allocationLimit,omitempty"`
	SlotOptions     []SheetRestoreSlot  `json:"slotOptions,omitempty"`
	SlotCreation    []SheetSlotCreation `json:"slotCreation,omitempty"`
}

type StarterCatalogAbilityUse struct {
	PounceDistance int  `json:",omitempty"`
	LegacyFrenzy   bool `json:",omitempty"`

	ID           string                  `json:"ID"`
	SlotPoolID   string                  `json:",omitempty"`
	SlotLevel    int                     `json:",omitempty"`
	Amount       int                     `json:",omitempty"`
	OtherAmount  int                     `json:",omitempty"`
	FeatureFaces []int                   `json:",omitempty"`
	Cleanse      []string                `json:",omitempty"`
	Roll         *StarterActionRollInput `json:",omitempty"`
}

func validStarterCatalogSource(id string) bool {
	raw, ok := strings.CutPrefix(id, "catalog:")
	return ok && validStarterCatalogAbilityID(raw)
}

const starterIntimidatingPresencePool = "class:barbarian:intimidating-presence"

func starterCatalogAbilities(p ProgressionPreview, pools []resource.Recoverable) []SheetCatalogAbility {
	modern := p.Progression.Profile.Edition == ruleset.DnD2024
	levels := starterClassLevels(p)
	subclasses := map[string]string{}
	for _, c := range p.Progression.Classes {
		subclasses[c.ClassID] = c.SubclassID
	}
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
	if !modern && starterCatalogSubclass(p, "barbarian", "berserker", 10) {
		add("barbarian-intimidating-presence", "Intimidating Presence", "", action.Main, 0,
			&StarterActionResolution{Mode: "save", Ability: damage.CHA, Proficiency: true, SaveStat: damage.WIS}, false, 0)
		add("barbarian-intimidating-extend", "Intimidating Presence: Extend", "", action.Main, 0, nil, false, 0)
	}
	if modern && starterCatalogSubclass(p, "barbarian", "berserker", 14) {
		add("barbarian-intimidating-presence-2024", "Intimidating Presence", starterIntimidatingPresencePool, action.Bonus, 1,
			&StarterActionResolution{Mode: "save", Ability: damage.STR, Proficiency: true, SaveStat: damage.WIS}, false, 0)
		if state, ok := starterMagicPoolState(pools, starterIntimidatingPresencePool); ok && state.Remaining == 0 {
			add("barbarian-intimidating-restore", "Restore Intimidating Presence", "class:barbarian:rage", action.Free, 1, nil, false, 0)
		}
	}
	if starterRetaliationAcquired(p) {
		add("barbarian-retaliation", "Retaliation: manual attack", "", action.Reaction, 0, nil, false, 0)
		add("barbarian-retaliation-unarmed", "Retaliation: Unarmed Strike", "", action.Reaction, 0, starterUnarmedResolution(damage.STR, 0), false, 0)
	}
	if levels["bard"] >= 6 && !modern || levels["bard"] >= 7 && modern {
		cost := action.Main
		if modern {
			cost = action.Reaction
		}
		add("bard-countercharm", "Countercharm", "", cost, 0, nil, false, 0)
	}
	if !modern && levels["ranger"] >= 14 {
		add("ranger-vanish", "Vanish", "", action.Bonus, 0, nil, false, 0)
	}
	if starterCatalogSubclass(p, "warlock", "fiend", 6) {
		before := len(out)
		add("warlock-dark-luck", "Dark One’s Own Luck", "class:warlock:dark-luck", action.Free, 1, nil, false, 10)
		if len(out) > before {
			out[len(out)-1].RollDie = true
		}
	}
	if !modern && levels["paladin"] >= 14 {
		add("paladin-cleansing-touch", "Cleansing Touch", "class:paladin:cleansing-touch", action.Main, 1, nil, false, 0)
	}
	if modern && slices.Contains(p.Progression.Feats, "boon-of-fate") {
		before := len(out)
		add("feat-boon-fate", "Improve Fate", progression.BoonFatePoolID, action.Free, 1, nil, false, 4)
		if len(out) > before {
			out[len(out)-1].RollDie = true
			out[len(out)-1].DieCount = 2
		}
	}
	if modern && slices.Contains(p.Progression.Feats, "boon-of-the-night-spirit") {
		add("feat-boon-night", "Merge with Shadows", "", action.Bonus, 0, nil, false, 0)
	}
	if modern && slices.Contains(p.Progression.Feats, "boon-of-dimensional-travel") {
		add("feat-boon-travel", "Blink Steps", "", action.Free, 0, nil, false, 0)
	}
	if !modern && slices.Contains(p.Progression.Feats, "grappler") && p.Snapshot.Abilities.Scores.STR >= 13 {
		add("feat-grappler-pin", "Grappler: Pin", "", action.Main, 0, nil, false, 0)
	}
	if level := levels["barbarian"]; level > 0 {
		pool, charges := "class:barbarian:rage", 1
		if !modern && level >= 20 {
			pool, charges = "", 0
		}
		add("barbarian-rage", "Rage", pool, action.Bonus, charges, nil, false, 0)
		if !modern {
			add("barbarian-rage-end", "End Rage", "", action.Bonus, 0, nil, false, 0)
		}
		if !modern && starterCatalogSubclass(p, "barbarian", "berserker", 3) {
			add("barbarian-frenzy-unarmed", "Frenzy: Unarmed Strike", "", action.Bonus, 0, starterUnarmedResolution(damage.STR, 0), false, 0)
		}
		if modern && level < 15 {
			add("barbarian-rage-maintain", "Extend Rage", "", action.Bonus, 0, nil, false, 0)
			add("barbarian-rage-confirm", "Extend Rage: qualifying event", "", action.Free, 0, nil, false, 0)
		}
	}
	if modern && levels["sorcerer"] >= 1 {
		add("sorcerer-innate", "Innate Sorcery", starterInnateSorceryPool, action.Bonus, 1, nil, false, 0)
		if uses, ok := starterMagicPoolState(pools, starterInnateSorceryPool); ok && uses.Remaining == 0 && levels["sorcerer"] >= 7 {
			add("sorcerer-incarnate", "Sorcery Incarnate", starterSorceryPointPool, action.Bonus, 2, nil, false, 0)
		}
	}
	if levels["fighter"] >= 2 {
		add("fighter-action-surge", "Action Surge", "class:fighter:action-surge", action.Free, 1, nil, false, 0)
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
		add("bard-inspiration", "Bardic Inspiration", starterBardInspirationPool, action.Bonus, 1, nil, false, die)
		if options := starterBardInspirationSlots(p, pools, level); len(options) > 0 {
			add("bard-slot-to-inspiration", "Font of Inspiration", "", action.Free, 0, nil, false, 0)
			out[len(out)-1].SlotOptions = options
		}
		if level >= 3 && subclasses["bard"] == "lore" {
			before := len(out)
			add("bard-cutting-words", "Cutting Words", "class:bard:bardic-inspiration", action.Reaction, 1, nil, false, die)
			if len(out) > before {
				out[len(out)-1].RollDie = true
			}
		}
	}
	if levels["rogue"] >= 2 {
		add("rogue-main-dash", "Dash", "", action.Main, 0, nil, true, 0)
		add("rogue-dash", "Cunning Action: Dash", "", action.Bonus, 0, nil, true, 0)
		add("rogue-disengage", "Cunning Action: Disengage", "", action.Bonus, 0, nil, false, 0)
		add("rogue-hide", "Cunning Action: Hide", "", action.Bonus, 0, nil, false, 0)
	}
	if modern && levels["rogue"] >= 3 {
		add("rogue-steady-aim", "Steady Aim", "", action.Bonus, 0, nil, false, 0)
		add("rogue-steady-aim-external", "Steady Aim: resolve external attack", "", action.Free, 0, nil, false, 0)
	}
	if levels["rogue"] >= 20 {
		add("rogue-stroke-of-luck", "Stroke of Luck", "class:rogue:stroke-of-luck", action.Free, 1, nil, false, 0)
		if !modern {
			add("rogue-stroke-hit", "Stroke of Luck: confirmed hit", "class:rogue:stroke-of-luck", action.Free, 1, nil, false, 0)
		}
	}
	if levels["rogue"] >= 3 && subclasses["rogue"] == "thief" {
		add("rogue-fast-hands", "Fast Hands", "", action.Bonus, 0, nil, false, 0)
		add("rogue-fast-hands-sleight", "Fast Hands: Sleight of Hand", "", action.Bonus, 0, nil, false, 0)
		out[len(out)-1].SkillCheck = check.SleightOfHand
	}
	if modern && levels["ranger"] >= 10 {
		add("ranger-tireless", "Tireless", "class:ranger:tireless", action.Main, 1,
			&StarterActionResolution{Mode: "automatic", Temporary: &StarterActionAmount{Dice: &dice.Pool{Count: 1, Sides: 8}, Ability: &damage.AbilityTerm{Stat: damage.WIS, Coefficient: 1}, Minimum: 1}}, false, 0)
	}
	// Empowered Strikes is an optional damage type, not an extra action.
	addUnarmed := func(id, name string, cost action.Cost, stat damage.Stat, die int) {
		add(id, name, "", cost, 0, starterUnarmedResolution(stat, die), false, 0)
		if modern && levels["monk"] >= 6 {
			res := starterUnarmedResolution(stat, die)
			res.Damage[0].Type = damage.Force
			add(id+"-force", name+": Force", "", cost, 0, res, false, 0)
		}
	}
	addUnarmed("unarmed-str", "Unarmed Strike", action.AttackPart, damage.STR, 0)
	if level := levels["monk"]; level > 0 {
		die := starterMartialArtsDie(modern, level)
		for _, stat := range []damage.Stat{damage.STR, damage.DEX} {
			addUnarmed("monk-unarmed-"+string(stat), "Martial Arts: Unarmed Strike", action.AttackPart, stat, die)
			addUnarmed("monk-bonus-"+string(stat), "Martial Arts: Bonus Strike", action.Bonus, stat, die)
		}
	}
	if levels["monk"] > 0 {
		for _, maneuver := range []string{"grapple", "shove"} {
			if !modern {
				add("monk-maneuver-attack-"+maneuver+"-str", "Monk: "+maneuver, "", action.AttackPart, 0, nil, false, 0)
				out[len(out)-1].AthleticsContest = true
				continue
			}
			for _, stat := range []damage.Stat{damage.STR, damage.DEX} {
				res := &StarterActionResolution{Mode: "save", Ability: stat, Proficiency: true, SaveStat: damage.STR}
				add("monk-maneuver-attack-"+maneuver+"-"+string(stat), "Monk: "+maneuver, "", action.AttackPart, 0, res, false, 0)
				add("monk-maneuver-bonus-"+maneuver+"-"+string(stat), "Monk: "+maneuver, "", action.Bonus, 0, res, false, 0)
				if levels["monk"] >= 2 {
					add("monk-maneuver-flurry-"+maneuver+"-"+string(stat), "Monk: "+maneuver, "", action.Free, 0, res, false, 0)
				}
			}
		}
	}
	if level := levels["monk"]; level >= 2 {
		pool := "class:monk:ki"
		if modern {
			pool = "class:monk:focus"
			add("monk-disengage", "Patient Defense: Disengage", "", action.Bonus, 0, nil, false, 0)
			add("monk-dash", "Step of the Wind: Dash", "", action.Bonus, 0, nil, true, 0)
		}
		if level >= 3 && subclasses["monk"] == "open-hand" {
			add("monk-open-hand-topple", "Open Hand Technique: Topple", "", action.Free, 0,
				&StarterActionResolution{Mode: "save", Ability: damage.WIS, Proficiency: true, SaveStat: damage.DEX}, false, 0)
			add("monk-open-hand-push", "Open Hand Technique: Push", "", action.Free, 0,
				&StarterActionResolution{Mode: "save", Ability: damage.WIS, Proficiency: true, SaveStat: damage.STR}, false, 0)
			add("monk-open-hand-addle", "Open Hand Technique: Addle", "", action.Free, 0, nil, false, 0)
			if level >= 17 {
				cost, sides, kind := 3, 10, damage.Necrotic
				if modern {
					cost, sides, kind = 4, 12, damage.Force
				}
				add("monk-palm-mark", "Quivering Palm: Mark", pool, action.Free, cost, nil, false, 0)
				resolution := &StarterActionResolution{Mode: "save", Ability: damage.WIS, Proficiency: true, SaveStat: damage.CON, HalfOnSave: modern, Damage: damage.Formula{{Type: kind, Dice: &dice.Pool{Count: 10, Sides: sides}}}}
				add("monk-palm-end", "Quivering Palm: End vibrations", "", action.Main, 0, resolution, false, 0)
				if modern {
					add("monk-palm-attack", "Quivering Palm: Replace attack", "", action.AttackPart, 0, resolution, false, 0)
				}
				add("monk-palm-dismiss", "Quivering Palm: Dismiss harmlessly", "", action.Free, 0, nil, false, 0)
			}
		}
		if !modern && level >= 11 && subclasses["monk"] == "open-hand" {
			add("monk-tranquility-end", "Tranquility: End protection", "", action.Free, 0, nil, false, 0)
		}
		if modern && level >= 11 && subclasses["monk"] == "open-hand" {
			add("monk-fleet-step", "Fleet Step: Dash", "", action.Free, 0, nil, true, 0)
			add("monk-fleet-step-focus", "Fleet Step: Step of the Wind", pool, action.Free, 1, nil, true, 0)
		}
		if level >= 18 {
			if modern {
				add("monk-superior-defense", "Superior Defense", pool, action.Free, 3, nil, false, 0)
			} else {
				add("monk-empty-body", "Empty Body", pool, action.Main, 4, nil, false, 0)
				add("monk-astral-projection", "Empty Body: Astral Projection", pool, action.Free, 8, nil, false, 0)
			}
		}
		if level >= 5 {
			add("monk-stunning-strike", "Stunning Strike", pool, action.Free, 1,
				&StarterActionResolution{Mode: "save", Ability: damage.WIS, Proficiency: true, SaveStat: damage.CON}, false, 0)
		}
		add("monk-flurry", "Flurry of Blows", pool, action.Bonus, 1, nil, false, 0)
		add("monk-flurry-end", "End Flurry of Blows", "", action.Free, 0, nil, false, 0)
		for _, stat := range []damage.Stat{damage.STR, damage.DEX} {
			addUnarmed("monk-flurry-"+string(stat), "Flurry of Blows: Strike", action.Free, stat, starterMartialArtsDie(modern, level))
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
	if !modern && levels["monk"] >= 7 {
		for _, id := range []string{"charmed", "frightened"} {
			add("monk-stillness-"+id, "Stillness of Mind", "", action.Main, 0, nil, false, 0)
		}
	}
	if level := levels["monk"]; level >= 6 && subclasses["monk"] == "open-hand" {
		cost := action.Main
		healing := &StarterActionAmount{Flat: 3 * level}
		if modern {
			cost = action.Bonus
			die := 8
			if level >= 11 {
				die = 10
			}
			if level >= 17 {
				die = 12
			}
			healing = &StarterActionAmount{Dice: &dice.Pool{Count: 1, Sides: die}, Ability: &damage.AbilityTerm{Stat: damage.WIS, Coefficient: 1}, Minimum: 1}
		}
		add("monk-wholeness", "Wholeness of Body", "class:monk:wholeness-of-body", cost, 1, &StarterActionResolution{Mode: "automatic", Healing: healing}, false, 0)
	}
	if sorcererLevel := levels["sorcerer"]; sorcererLevel >= 2 {
		var creation []SheetSlotCreation
		points, _ := starterMagicPoolState(pools, starterSorceryPointPool)
		for level := 1; level <= 5; level++ {
			if cost := magic.SorcerySlotCost(p.Progression.Profile, sorcererLevel, level); cost > 0 && cost <= points.Remaining {
				creation = append(creation, SheetSlotCreation{Level: level, Cost: wireDecimal(cost)})
			}
		}
		if len(creation) > 0 {
			add("sorcerer-create-slot", "Create Spell Slot", starterSorceryPointPool, action.Bonus, 0, nil, false, 0)
			out[len(out)-1].SlotCreation = creation
		}
		options := starterSorcerySourceSlots(p, pools)
		if len(options) > 0 {
			cost := action.Bonus
			if modern {
				cost = action.Free
			}
			add("sorcerer-slot-to-points", "Convert Slot to Sorcery Points", "", cost, 0, nil, false, 0)
			out[len(out)-1].SlotOptions = options
		}
	}
	if modern && levels["druid"] >= 5 {
		if shape, ok := starterMagicPoolState(pools, starterWildShapePool); ok {
			if shape.Remaining == 0 {
				if options := starterAvailableConversionSlots(p, pools); len(options) > 0 {
					add("druid-slot-to-shape", "Wild Resurgence: Wild Shape", "", action.Free, 0, nil, false, 0)
					out[len(out)-1].SlotOptions = options
				}
			} else if starterDruidRecoverySlot(p, pools) != "" {
				if limit, ok := starterMagicPoolState(pools, starterWildResurgencePool); ok && limit.Remaining > 0 {
					add("druid-shape-to-slot", "Wild Resurgence: Spell Slot", starterWildResurgencePool, action.Free, 1, nil, false, 0)
				}
			}
		}
	}
	warlockLevel := levels["warlock"]
	if subclasses["warlock"] == "fiend" && ((!modern && warlockLevel >= 1) || (modern && warlockLevel >= 3)) {
		add("warlock-dark-blessing", "Dark One's Blessing", "", action.Free, 0,
			&StarterActionResolution{Mode: "automatic", Temporary: &StarterActionAmount{Flat: warlockLevel, Ability: &damage.AbilityTerm{Stat: damage.CHA, Coefficient: 1}, Minimum: 1}}, false, 0)
	}
	if modern && warlockLevel >= 2 || !modern && warlockLevel >= 20 {
		if _, amount := starterPactRecovery(p, pools, warlockLevel); amount > 0 {
			id, name := "warlock-eldritch-master", "Eldritch Master"
			if modern {
				id, name = "warlock-magical-cunning", "Magical Cunning"
			}
			add(id, name, starterPactRecoveryPool, action.Free, 1, nil, false, 0)
		}
	}
	if level := levels["cleric"]; level >= 2 {
		add("cleric-turn-undead", "Turn Undead", "class:cleric:channel-divinity", action.Main, 1, nil, false, 0)
		if modern {
			count := starterDivineSparkDice(level)
			for _, typ := range []damage.Type{damage.Radiant, damage.Necrotic} {
				add("cleric-divine-spark-"+string(typ), "Divine Spark", "class:cleric:channel-divinity", action.Main, 1,
					&StarterActionResolution{Mode: "save", Ability: damage.WIS, Proficiency: true, SaveStat: damage.CON, HalfOnSave: true,
						Damage: damage.Formula{{Type: typ, Dice: &dice.Pool{Count: count, Sides: 8}, Ability: &damage.AbilityTerm{Stat: damage.WIS, Coefficient: 1}}}}, false, 0)
			}
			add("cleric-divine-spark-heal", "Divine Spark", "class:cleric:channel-divinity", action.Main, 1,
				&StarterActionResolution{Mode: "automatic", Healing: &StarterActionAmount{Dice: &dice.Pool{Count: count, Sides: 8}, Ability: &damage.AbilityTerm{Stat: damage.WIS, Coefficient: 1}}, externalHealing: true}, false, 0)
			if level >= 5 {
				count := starterSearUndeadDice(p)
				add("cleric-sear-undead", "Sear Undead", "class:cleric:channel-divinity", action.Main, 1,
					&StarterActionResolution{Mode: "save", Ability: damage.WIS, Proficiency: true, SaveStat: damage.WIS,
						Damage: damage.Formula{{Type: damage.Radiant, Dice: &dice.Pool{Count: count, Sides: 8}}}}, false, 0)
			}
		}
		if subclasses["cleric"] == "life-domain" && (!modern || level >= 3) {
			before := len(out)
			add("cleric-preserve-life", "Preserve Life", "class:cleric:channel-divinity", action.Main, 1, nil, false, 0)
			if len(out) > before {
				out[len(out)-1].AllocationLimit = 5 * level
			}
		}
	}
	if level := levels["paladin"]; level > 0 {
		if !modern {
			add("paladin-divine-sense-2014", "Divine Sense", "class:paladin:divine-sense", action.Main, 1, nil, false, 0)
		} else if level >= 3 {
			add("paladin-divine-sense-2024", "Divine Sense", "class:paladin:channel-divinity", action.Bonus, 1, nil, false, 0)
		}
		if !modern && starterCatalogSubclass(p, "paladin", "devotion", 3) {
			add("paladin-turn-unholy", "Turn the Unholy", "class:paladin:channel-divinity", action.Main, 1,
				&StarterActionResolution{Mode: "save", Ability: damage.CHA, Proficiency: true, SaveStat: damage.WIS}, false, 0)
		}
		if modern && level >= 9 {
			add("paladin-abjure-foes", "Abjure Foes", "class:paladin:channel-divinity", action.Main, 1,
				&StarterActionResolution{Mode: "save", Ability: damage.CHA, Proficiency: true, SaveStat: damage.WIS}, false, 0)
		}
		cost := action.Main
		if modern {
			cost = action.Bonus
		}
		for _, target := range []string{"self", "other"} {
			before := len(out)
			add("paladin-lay-on-hands-"+target, "Lay on Hands", "class:paladin:lay-on-hands", cost, 1, nil, false, 0)
			if len(out) > before {
				out[len(out)-1].Variable = true
				out[len(out)-1].Cleanse = starterLayOnHandsOptions(modern, level)
			}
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
		for _, row := range []struct {
			id, name, pool string
			cost           action.Cost
			damageType     damage.Type
			sides          int
		}{
			{"goliath-cloud", "Cloud’s Jaunt", "origin:goliath:giant-boon-cloud", action.Bonus, "", 0},
			{"goliath-fire", "Fire’s Burn", "origin:goliath:giant-boon-fire", action.Free, damage.Fire, 10},
			{"goliath-frost", "Frost’s Chill", "origin:goliath:giant-boon-frost", action.Free, damage.Cold, 6},
			{"goliath-hill", "Hill’s Tumble", "origin:goliath:giant-boon-hill", action.Free, "", 0},
			{"goliath-stone", "Stone’s Endurance", "origin:goliath:giant-boon-stone", action.Reaction, "", 12},
			{"goliath-storm", "Storm’s Thunder", "origin:goliath:giant-boon-storm", action.Reaction, damage.Thunder, 8},
			{"goliath-large", "Large Form", "origin:goliath:large-form", action.Bonus, "", 0},
			{"dragonborn-flight", "Draconic Flight", "origin:dragonborn:draconic-flight", action.Bonus, "", 0},
		} {
			var resolution *StarterActionResolution
			if row.damageType != "" {
				resolution = &StarterActionResolution{Mode: "automatic", Damage: damage.Formula{{Type: row.damageType, Dice: &dice.Pool{Count: 1, Sides: row.sides}}}}
			}
			before := len(out)
			die := 0
			if row.id == "goliath-stone" {
				die = row.sides
			}
			add(row.id, row.name, row.pool, row.cost, 1, resolution, false, die)
			if len(out) == before {
				continue
			}
			a := &out[len(out)-1]
			if row.id == "goliath-stone" {
				a.RollDie = true
			}
			if row.id == "goliath-large" {
				a.Action.DurationSeconds = 600
				a.Action.EffectGroup = "goliath-large"
				a.Action.Modifiers = []StarterItemModifier{
					{Target: "walking_speed", Amount: 10},
					{Target: string(effect.AbilityCheckBonus), TargetID: string(check.STR), Operation: "advantage"},
				}
			}
		}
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
	defs := starterCatalogAbilities(p.Preview, appendStarterCreatedPools(p.Session.Resources, next.Starter.CreatedSpellSlots))
	i := slices.IndexFunc(defs, func(a SheetCatalogAbility) bool { return a.ID == use.ID })
	if i < 0 {
		return Document{}, fmt.Errorf("catalog ability not acquired")
	}
	def := defs[i]
	s := next.Starter
	if use.LegacyFrenzy && (def.ID != "barbarian-rage" || d.Profile.Edition != ruleset.DnD2014 || !starterCatalogSubclass(p.Preview, "barbarian", "berserker", 3)) {
		return Document{}, fmt.Errorf("legacy Frenzy unavailable")
	}
	if def.ID == "barbarian-rage-end" && !starterRageActive(s) {
		return Document{}, fmt.Errorf("rage is not active")
	}
	if def.ID == "barbarian-frenzy-unarmed" && !starterLegacyFrenzyAvailable(s) {
		return Document{}, fmt.Errorf("legacy Frenzy attack unavailable")
	}
	if use.PounceDistance < 0 || use.PounceDistance > 0 && (def.ID != "barbarian-rage" || use.PounceDistance > starterInstinctivePounceLimit(next, v)) {
		return Document{}, fmt.Errorf("Instinctive Pounce unavailable or distance exceeds half speed")
	}
	if starterWildShapeCatalogBlocked(s, def.ID) {
		return Document{}, fmt.Errorf("use beast actions while transformed")
	}
	slotIndex := slices.IndexFunc(def.SlotOptions, func(slot SheetRestoreSlot) bool { return slot.PoolID == use.SlotPoolID })
	usesSlot := def.ID == "sorcerer-slot-to-points" || def.ID == "druid-slot-to-shape" || def.ID == "bard-slot-to-inspiration"
	if usesSlot && slotIndex < 0 || !usesSlot && use.SlotPoolID != "" {
		return Document{}, fmt.Errorf("invalid slot conversion source")
	}
	if def.ID == "druid-slot-to-shape" && starterWildResurgenceBlocked(s.Turn) {
		return Document{}, fmt.Errorf("wild resurgence unavailable this turn")
	}
	if def.ID == "sorcerer-create-slot" {
		index := slices.IndexFunc(def.SlotCreation, func(slot SheetSlotCreation) bool { return slot.Level == use.SlotLevel })
		if index < 0 || s.CreatedSpellSlots[use.SlotLevel] == math.MaxInt64 {
			return Document{}, fmt.Errorf("spell slot creation unavailable")
		}
		def.Action.Charges = int(def.SlotCreation[index].Cost)
	} else if use.SlotLevel != 0 {
		return Document{}, fmt.Errorf("unexpected slot creation level")
	}
	if starterClericMagicBlocked(s.Turn, def.ID) {
		return Document{}, fmt.Errorf("Magic action unavailable")
	}
	if starterRogueActionBlocked(s, def.ID) {
		return Document{}, fmt.Errorf("rogue action unavailable")
	}
	if starterMonkActionBlocked(p.Preview, s, def.ID) {
		return Document{}, fmt.Errorf("monk action unavailable")
	}
	starterAdjustUnarmed(p.Preview, s, &def)
	if def.ID == "dragonborn-breath" && def.Action.Cost == action.AttackPart && s.Movement != nil && s.Movement.AttackReplacementUsed {
		return Document{}, fmt.Errorf("attack replacement already used this turn")
	}
	if def.AllocationLimit > 0 {
		if len(use.Cleanse) != 0 || use.Roll != nil || starterPreserveLifeAllocation(p.Session.HP.Current, p.Session.HP.Maximum, def.AllocationLimit, use.Amount, use.OtherAmount) != nil {
			return Document{}, fmt.Errorf("invalid Preserve Life allocation")
		}
		if use.Amount > 0 {
			def.Action.Resolution = &StarterActionResolution{Mode: "automatic", Healing: &StarterActionAmount{Flat: use.Amount}}
		}
	} else if use.OtherAmount != 0 {
		return Document{}, fmt.Errorf("unexpected external allocation")
	} else if def.Variable {
		if use.Amount < 0 || use.Amount > 100 || use.Amount == 0 && len(use.Cleanse) == 0 {
			return Document{}, fmt.Errorf("invalid healing pool amount")
		}
		if err := validateStarterLayOnHands(def, use, d.Profile.Edition == ruleset.DnD2024, s.PersonalConditions); err != nil {
			return Document{}, err
		}
		def.Action.Charges = use.Amount + 5*len(use.Cleanse)
		if def.ID == "paladin-lay-on-hands-self" && use.Amount > 0 {
			def.Action.Resolution = &StarterActionResolution{Mode: "automatic", Healing: &StarterActionAmount{Flat: use.Amount}}
		}
	} else if use.Amount != 0 || len(use.Cleanse) != 0 {
		return Document{}, fmt.Errorf("unexpected variable amount or condition")
	}
	if !def.RollDie && use.FeatureFaces != nil {
		return Document{}, fmt.Errorf("unexpected feature dice")
	}
	if def.Action.Charges > int(def.Remaining) {
		return Document{}, fmt.Errorf("not enough catalog resource uses")
	}
	beforeSequence := int64(0)
	if len(s.RollHistory) > 0 {
		beforeSequence = s.RollHistory[len(s.RollHistory)-1].Sequence
	}
	stillness, stillnessUsed := strings.CutPrefix(def.ID, "monk-stillness-")
	if stillnessUsed && !slices.Contains(s.PersonalConditions, stillness) {
		return Document{}, fmt.Errorf("condition not active")
	}
	if starterInnateSorceryAction(def.ID) && starterInnateSorceryActive(s) {
		return Document{}, fmt.Errorf("innate sorcery already active")
	}
	if def.ID == "barbarian-rage" {
		modern := d.Profile.Edition == ruleset.DnD2024
		if starterRageActive(s) || modern && starterHeavyArmor(s) {
			return Document{}, fmt.Errorf("rage unavailable")
		}
		def.Action = starterRageAction(def.Action, modern, starterClassLevels(p.Preview)["barbarian"], s.Turn.Mode == action.Tracked)
		if !modern && starterCatalogSubclass(p.Preview, "barbarian", "berserker", 6) {
			def.Action.Modifiers = append(def.Action.Modifiers,
				StarterItemModifier{Target: "condition_immunity", TargetID: "charmed"},
				StarterItemModifier{Target: "condition_immunity", TargetID: "frightened"})
		}
		if err := endStarterConcentration(s); err != nil {
			return Document{}, err
		}
	}
	if def.ID == "barbarian-rage-maintain" || def.ID == "barbarian-rage-confirm" {
		if err := extendStarterRage(s); err != nil {
			return Document{}, err
		}
	}
	if (def.ID == "monk-palm-end" || def.ID == "monk-palm-attack") && (use.Roll == nil || use.Roll.SaveResult != "success" && use.Roll.SaveResult != "failure") {
		return Document{}, fmt.Errorf("confirm the external Constitution save")
	}
	if starterMonkManeuver(def.ID) {
		if d.Profile.Edition == ruleset.DnD2024 && (use.Roll == nil || use.Roll.SaveResult != "success" && use.Roll.SaveResult != "failure" || use.Roll.SaveStat != damage.STR && use.Roll.SaveStat != damage.DEX) {
			return Document{}, fmt.Errorf("confirm target's chosen Strength or Dexterity save")
		}
		if err := endStarterTranquility(s); err != nil {
			return Document{}, err
		}
		s.Turn.MonkOpenHandReady, s.Turn.MonkPalmReady = false, false
	}
	if def.ID == "monk-patient-defense" {
		def.Action = starterMonkPatientDefenseAction(def.Action, s.Turn.Mode == action.Tracked)
	}
	if def.ID == "monk-empty-body" || def.ID == "monk-superior-defense" {
		def.Action = starterMonkDefenseAction(def.Action)
	}
	if def.AthleticsContest || def.SkillCheck != "" {
		input := use.Roll
		if input == nil {
			input = &StarterActionRollInput{}
		}
		if input.TargetAC != nil || input.SaveResult != "" || input.SaveStat != "" || input.Reckless || input.Frenzy || input.StudiedAttack || len(input.BrutalStrikes) != 0 || input.DamageFaces != nil || input.HealingFaces != nil || input.TemporaryFaces != nil || input.TemporaryChoice != "" {
			return Document{}, fmt.Errorf("invalid feature skill check inputs")
		}
		if err := executeStarterActionCore(next, "catalog:"+def.ID, def.Action, nil, rng); err != nil {
			return Document{}, err
		}
		skill := def.SkillCheck
		if def.AthleticsContest {
			skill = check.Athletics
		}
		c := StarterCheckRoll{Kind: check.SkillCheck, ID: string(skill), Advantage: input.Advantage, Disadvantage: input.Disadvantage}
		if input.AttackFaces != nil {
			c.Faces = &roll.Faces{D20: input.AttackFaces}
		}
		next, err = ApplyStarterCheckRoll(next, c, rng)
		if err != nil {
			return Document{}, err
		}
		s = next.Starter
	} else if err := executeStarterActionCore(next, "catalog:"+def.ID, def.Action, use.Roll, rng); err != nil {
		return Document{}, err
	}
	if d.Profile.Edition == ruleset.DnD2014 && starterOwnTrackedTurn(s) && starterClassLevels(p.Preview)["monk"] > 0 && def.Action.Cost == action.AttackPart && starterUnarmedAction(def.ID) {
		s.Turn.MonkMartialAttackUsed = true
	}
	if (starterOwnTrackedTurn(s) || s.Turn.Mode == action.Untracked) && starterCatalogSubclass(p.Preview, "monk", "open-hand", 3) && starterUnarmedAction(def.ID) {
		hit := false
		for _, entry := range s.RollHistory {
			if entry.Sequence > beforeSequence && entry.Free != nil && entry.Free.ActionPhase == "attack" {
				hit = entry.Free.ActionOutcome != "miss"
			}
		}
		s.Turn.MonkOpenHandReady = hit && starterFlurryStrike(def.ID)
		s.Turn.MonkPalmReady = starterOwnTrackedTurn(s) && hit && starterClassLevels(p.Preview)["monk"] >= 17
	}
	if strings.HasPrefix(def.ID, "monk-open-hand-") {
		s.Turn.MonkOpenHandReady = false
	}
	switch def.ID {
	case "monk-tranquility-end":
		if err := endStarterTranquility(s); err != nil {
			return Document{}, err
		}
	case "monk-palm-mark":
		s.Turn.MonkPalmReady = false
		starterMarkQuiveringPalm(s, starterClassLevels(p.Preview)["monk"])
	case "monk-palm-end", "monk-palm-attack", "monk-palm-dismiss":
		if err := advanceStarterEffect(s, lifecycle.ManualEnd, starterQuiveringPalmID, 0); err != nil {
			return Document{}, err
		}
	}
	if def.ID == "barbarian-rage-end" {
		if err := advanceStarterEffect(s, lifecycle.ManualEnd, starterRageEffectID, 0); err != nil {
			return Document{}, err
		}
	}
	if next.Profile.Edition == ruleset.DnD2024 && s.Turn.Mode == action.Tracked && s.Turn.TurnOwner == s.Turn.Actor {
		switch def.ID {
		case "monk-dash", "monk-wind-dash", "monk-fleet-step", "monk-fleet-step-focus":
			s.Turn.MonkStepUsed = true
		case "monk-superior-defense":
			s.Turn.MonkSuperiorDefenseUsed = true
		}
	}
	if def.ID == "monk-stunning-strike" && next.Profile.Edition == ruleset.DnD2024 && s.Turn.Mode == action.Tracked && s.Turn.TurnOwner != "" {
		s.Turn.StunningStrikeUsed = true
	}
	if def.ID == "barbarian-rage" {
		if use.LegacyFrenzy {
			s.LegacyFrenzyActive, s.LegacyFrenzyStart = true, s.Turn.Sequence
		}
		if err := starterMindlessRageEndConditions(p.Preview, s); err != nil {
			return Document{}, err
		}
		if use.PounceDistance > 0 {
			q := roll.Request{Terms: []roll.Term{{ID: "feature-movement", Name: "Instinctive Pounce", Flat: int64(use.PounceDistance)}}}
			if _, err := starterActionRoll(s, def.Action.Name, "feature_movement", "", q, []int{}, nil); err != nil {
				return Document{}, err
			}
		}
	}
	if stillnessUsed {
		s.PersonalConditions = slices.DeleteFunc(s.PersonalConditions, func(c string) bool { return c == stillness })
		if starterHasLifecycleTrigger(s, lifecycle.ConditionEnded, stillness) {
			if err := advanceStarterEffect(s, lifecycle.ConditionEnded, stillness, 0); err != nil {
				return Document{}, err
			}
		}
	}
	switch def.ID {
	case "barbarian-intimidating-restore":
		s.Remaining[starterIntimidatingPresencePool] = 1
	case "sorcerer-innate", "sorcerer-incarnate":
		startStarterInnateSorcery(s)
	case "sorcerer-slot-to-points":
		slot := def.SlotOptions[slotIndex]
		points, _ := starterMagicPoolState(p.Session.Resources, starterSorceryPointPool)
		starterSpendConversionSlot(s, slot.PoolID)
		s.Remaining[starterSorceryPointPool] = min(points.Capacity, points.Remaining+int64(slot.Level))
	case "bard-slot-to-inspiration":
		starterSpendConversionSlot(s, def.SlotOptions[slotIndex].PoolID)
		s.Remaining[starterBardInspirationPool]++
	case "druid-slot-to-shape":
		starterSpendConversionSlot(s, def.SlotOptions[slotIndex].PoolID)
		s.Remaining[starterWildShapePool] = 1
		if s.Turn.Mode == action.Tracked {
			s.Turn.WildResurgenceUsed = true
		}
	case "druid-shape-to-slot":
		s.Remaining[starterWildShapePool]--
		s.Remaining[starterDruidRecoverySlot(p.Preview, p.Session.Resources)]++
	case "sorcerer-create-slot":
		if s.CreatedSpellSlots == nil {
			s.CreatedSpellSlots = make(map[int]int64)
		}
		s.CreatedSpellSlots[use.SlotLevel]++
	case "warlock-magical-cunning", "warlock-eldritch-master":
		pool, amount := starterPactRecovery(p.Preview, p.Session.Resources, starterClassLevels(p.Preview)["warlock"])
		s.Remaining[pool] += amount
	}
	if def.ID == "monk-flurry-end" {
		s.Turn.FlurryRemaining = 0
		s.Turn.MonkOpenHandReady = false
	}
	if def.ID == "monk-flurry" {
		s.Turn.MonkOpenHandReady = false
		s.Turn, err = action.GrantFlurry(s.Turn, starterFlurryCount(d.Profile.Edition == ruleset.DnD2024, starterClassLevels(p.Preview)["monk"]))
		if err != nil {
			return Document{}, err
		}
	}
	if starterFlurryStrike(def.ID) || starterMonkManeuverFlurry(def.ID) {
		s.Turn, err = action.SpendFlurryStrike(s.Turn)
		if err != nil {
			return Document{}, err
		}
	}
	if def.ID == "fighter-action-surge" && s.Turn.Mode == action.Tracked {
		s.Turn, err = action.GrantActionSurge(s.Turn)
		if err != nil {
			return Document{}, err
		}
	}
	if def.RollDie {
		q := roll.Request{Terms: []roll.Term{{ID: "feature-die", Name: def.Action.Name, Dice: &dice.Pool{Count: max(1, def.DieCount), Sides: def.DieSides}}}}
		if _, err := starterActionRoll(s, def.Action.Name, "feature_die", "", q, use.FeatureFaces, rng); err != nil {
			return Document{}, err
		}
	}
	if def.AllocationLimit > 0 && use.OtherAmount > 0 {
		q := roll.Request{Terms: []roll.Term{{ID: "feature-amount", Name: def.Action.Name, Flat: int64(use.OtherAmount)}}}
		if _, err := starterActionRoll(s, def.Action.Name, "feature_amount", "", q, []int{}, nil); err != nil {
			return Document{}, err
		}
	}
	if def.Variable && def.ID == "paladin-lay-on-hands-other" && use.Amount > 0 {
		q := roll.Request{Terms: []roll.Term{{ID: "feature-amount", Name: def.Action.Name, Flat: int64(use.Amount)}}}
		if _, err := starterActionRoll(s, def.Action.Name, "feature_amount", "", q, []int{}, nil); err != nil {
			return Document{}, err
		}
	}
	for i := range s.RollHistory {
		if s.RollHistory[i].Sequence > beforeSequence && s.RollHistory[i].Free != nil && s.RollHistory[i].Free.ActionPhase != "" {
			s.RollHistory[i].Free.CatalogAbilityID = def.ID
			s.RollHistory[i].Free.MagicalDamage = def.MagicalDamage && (s.RollHistory[i].Free.ActionPhase == "attack" || s.RollHistory[i].Free.ActionPhase == "damage")
		}
	}
	if def.Action.Charges > 0 {
		s.Remaining[def.PoolID] -= int64(def.Action.Charges)
	}
	if def.ID == "paladin-lay-on-hands-self" {
		for _, id := range use.Cleanse {
			if id == "disease" {
				continue // 2014 disease is a confirmed external fact, not a stored condition.
			}
			s.PersonalConditions = slices.DeleteFunc(s.PersonalConditions, func(c string) bool { return c == id })
			if starterHasLifecycleTrigger(s, lifecycle.ConditionEnded, id) {
				if err := advanceStarterEffect(s, lifecycle.ConditionEnded, id, 0); err != nil {
					return Document{}, err
				}
			}
		}
	}
	if def.ID == "dragonborn-breath" && def.Action.Cost == action.AttackPart && s.Movement != nil {
		s.Movement.AttackReplacementUsed = true
	}
	switch def.ID {
	case "rogue-steady-aim":
		s.Movement.SteadyAimLocked, s.Movement.SteadyAimReady = true, true
	case "rogue-steady-aim-external":
		s.Movement.SteadyAimReady = false
	case "rogue-stroke-of-luck", "rogue-stroke-hit":
		// The player confirms a qualifying failed external test. Keep the
		// original roll immutable; this records the replacement face.
		value := int64(20)
		if def.ID == "rogue-stroke-hit" {
			value = 1 // a hit confirmation, not a natural 20 or critical hit
		}
		q := roll.Request{Terms: []roll.Term{{ID: "feature-amount", Name: def.Action.Name, Flat: value}}}
		if _, err := starterActionRoll(s, def.Action.Name, "feature_amount", "", q, []int{}, nil); err != nil {
			return Document{}, err
		}
		s.RollHistory[len(s.RollHistory)-1].Free.CatalogAbilityID = def.ID
	}
	if def.Dash && s.Movement != nil && !starterSpeedBlocked(s) {
		walking, found := starterWalkingSpeed(p.Preview)
		if found {
			s.Movement.DashBase = max(0, walking-v.Armor.SpeedPenalty)
			s.Movement.DashCount++
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

// The 2014 alternative cures a disease or neutralizes a poison rather than
// simultaneously healing HP. In 2024 condition removal may accompany healing.
func starterLayOnHandsOptions(modern bool, level int) []string {
	out := []string{"poisoned"}
	if !modern {
		return append(out, "disease")
	}
	if level >= 14 {
		out = append(out, "blinded", "charmed", "deafened", "frightened", "paralyzed", "stunned")
	}
	return out
}

func validateStarterLayOnHands(def SheetCatalogAbility, use StarterCatalogAbilityUse, modern bool, active []string) error {
	if len(use.Cleanse) > len(def.Cleanse) || !modern && use.Amount > 0 && len(use.Cleanse) > 0 {
		return fmt.Errorf("invalid lay on hands combination")
	}
	seen := map[string]bool{}
	for _, id := range use.Cleanse {
		if seen[id] || !slices.Contains(def.Cleanse, id) {
			return fmt.Errorf("invalid lay on hands condition")
		}
		seen[id] = true
		if def.ID == "paladin-lay-on-hands-self" && id != "disease" && !slices.Contains(active, id) {
			return fmt.Errorf("condition is not active")
		}
	}
	return nil
}

func validStarterCatalogAbilityID(id string) bool {
	if starterMonkManeuver(id) {
		return true
	}
	switch id {
	case "unarmed-str", "monk-unarmed-str", "monk-unarmed-dex", "monk-bonus-str", "monk-bonus-dex", "monk-flurry", "monk-flurry-end", "monk-flurry-str", "monk-flurry-dex",
		"unarmed-str-force", "monk-unarmed-str-force", "monk-unarmed-dex-force", "monk-bonus-str-force", "monk-bonus-dex-force", "monk-flurry-str-force", "monk-flurry-dex-force",
		"fighter-action-surge", "fighter-tactical-shift", "fighter-remarkable-athlete", "barbarian-rage", "barbarian-rage-end", "barbarian-frenzy-unarmed", "barbarian-rage-maintain", "barbarian-rage-confirm", "bard-inspiration", "bard-cutting-words", "bard-slot-to-inspiration", "rogue-main-dash", "rogue-steady-aim", "rogue-steady-aim-external", "rogue-stroke-of-luck", "rogue-stroke-hit", "rogue-fast-hands-sleight", "rogue-dash", "rogue-disengage", "rogue-hide", "monk-disengage", "monk-dash",
		"monk-patient-defense", "monk-wind-dash", "monk-wind-disengage", "monk-wholeness", "paladin-lay-on-hands-self",
		"monk-fleet-step", "monk-fleet-step-focus", "monk-superior-defense", "monk-empty-body", "monk-astral-projection",
		"monk-open-hand-topple", "monk-open-hand-push", "monk-open-hand-addle", "monk-palm-mark", "monk-palm-end", "monk-palm-attack", "monk-palm-dismiss", "monk-tranquility-end",
		"paladin-lay-on-hands-other", "dragonborn-breath", "orc-adrenaline-rush", "monk-deflect", "monk-return-missile", "monk-redirect-attack", "monk-slow-fall", "monk-uncanny-metabolism", "cleric-preserve-life", "cleric-turn-undead", "cleric-divine-spark-radiant", "cleric-divine-spark-necrotic", "cleric-divine-spark-heal", "cleric-sear-undead", "sorcerer-innate", "sorcerer-incarnate", "sorcerer-slot-to-points", "sorcerer-create-slot", "druid-slot-to-shape", "druid-shape-to-slot", "warlock-magical-cunning", "warlock-eldritch-master", "warlock-dark-blessing", "monk-stillness-charmed", "monk-stillness-frightened", "rogue-fast-hands", "ranger-tireless", "paladin-divine-sense-2014", "paladin-divine-sense-2024", "feat-grappler-pin", "feat-boon-fate", "feat-boon-night", "feat-boon-travel",
		"barbarian-intimidating-presence", "barbarian-intimidating-extend", "barbarian-intimidating-presence-2024", "barbarian-intimidating-restore", "paladin-turn-unholy", "paladin-abjure-foes",
		"monk-stunning-strike", "barbarian-retaliation", "barbarian-retaliation-unarmed", "bard-countercharm", "ranger-vanish", "warlock-dark-luck", "paladin-cleansing-touch", "goliath-cloud", "goliath-fire", "goliath-frost", "goliath-hill", "goliath-stone", "goliath-storm", "goliath-large", "dragonborn-flight":
		return true
	}
	return false
}
