package magic

import "github.com/Abbygree11/Hero-Builder/internal/rules/check"

// Reviewed directly against the pinned STDS English rules and higher-level
// text. Numeric entries are previews only; external targets, repeat damage,
// movement, conditions and conditional healing remain manual. Never infer
// a spell attack or a saving throw from Open5e's unreviewed boolean flags.
func applySTDSEffects(d *SpellDefinition) {
	switch d.ID {
	case "stds-black-ice":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "cold", Sides: 6, Dice: Quantity{Base: 1, At5: 1, At11: 1, At17: 1}, RuleRef: "stds-target-manual"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-ghost-touch":
		d.Attack = true
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 8, Dice: Quantity{Base: 1, At5: 1, At11: 1, At17: 1}, RuleRef: "stds-target-manual"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-poison-fang":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "poison", Sides: 12, Dice: Quantity{Base: 1, At5: 1, At11: 1, At17: 1}, RuleRef: "stds-target-manual"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-thunder-burst":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "thunder", Sides: 8, Dice: Quantity{Base: 1, At5: 1, At11: 1, At17: 1}, RuleRef: "stds-target-manual"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-arctic-breath":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "cold", Sides: 8, Dice: Quantity{Base: 2, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-cone-of-flame":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "fire", Sides: 6, Dice: Quantity{Base: 3, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-earth-rumble":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 6, Dice: Quantity{Base: 2, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-eldritch-rift":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 4, Dice: Quantity{Base: 3, PerSlot: 2}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-minor-drain":
		d.Attack = true
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 6, Dice: Quantity{Base: 3, PerSlot: 1}, RuleRef: "stds-target-manual"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-cold-snap":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "cold", Sides: 8, Dice: Quantity{Base: 3, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-psychic-skewer":
		d.Save = check.INT
		d.Effects = []Effect{{Kind: Damage, Type: "psychic", Sides: 8, Dice: Quantity{Base: 3, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-stream-of-flame":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "fire", Sides: 8, Dice: Quantity{Base: 4, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-fireblast":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "fire", Sides: 6, Dice: Quantity{Base: 7, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-lightning-beam":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "lightning", Sides: 12, Dice: Quantity{Base: 4, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-riptide":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 8, Dice: Quantity{Base: 4, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-sonic-rift":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "thunder", Sides: 8, Dice: Quantity{Base: 4, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-corrosive-burst":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "acid", Sides: 4, Dice: Quantity{Base: 8, PerSlot: 2}, RuleRef: "stds-initial-half"}, {Kind: Damage, Type: "acid", Sides: 4, Dice: Quantity{Base: 4}, RuleRef: "stds-periodic"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-rot":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 8, Dice: Quantity{Base: 9, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-synaptic-spear":
		d.Save = check.INT
		d.Effects = []Effect{{Kind: Damage, Type: "psychic", Sides: 8, Dice: Quantity{Base: 6, PerSlot: 1}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-drink-life":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 8, Dice: Quantity{Base: 6, PerSlot: 1}, RuleRef: "stds-periodic-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-mass-freeze":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "cold", Sides: 8, Dice: Quantity{Base: 4}, RuleRef: "stds-initial-half"}, {Kind: Damage, Type: "cold", Sides: 8, Dice: Quantity{Base: 1}, RuleRef: "stds-periodic"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-necromantic-storm":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 8, Dice: Quantity{Base: 6}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-necrotic-sphere":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 8, Dice: Quantity{Base: 8}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-wound":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 6, Dice: Quantity{Base: 14}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-death-ray":
		d.Attack = true
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 10, Dice: Quantity{Base: 8, PerSlot: 2}, Flat: 30, RuleRef: "stds-half-on-miss"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-rain-of-fire":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "fire", Sides: 6, Dice: Quantity{Base: 8}, RuleRef: "stds-periodic-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-withering-field":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "necrotic", Sides: 8, Dice: Quantity{Base: 12}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-synaptic-shockwave":
		d.Save = check.INT
		d.Effects = []Effect{{Kind: Damage, Type: "psychic", Sides: 8, Dice: Quantity{Base: 10}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-stinging-insects":
		d.Save = check.CON
		scale := Quantity{Base: 1, At5: 1, At11: 1, At17: 1}
		d.Effects = []Effect{{Kind: Damage, Type: "piercing", Sides: 4, Dice: scale}, {Kind: Damage, Type: "poison", Sides: 4, Dice: scale}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-caustic-quarrel":
		d.Attack = true
		d.Effects = []Effect{{Kind: Damage, Type: "acid", Sides: 4, Dice: Quantity{Base: 6, PerSlot: 1}, RuleRef: "stds-initial-hit"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-touch-of-filth":
		d.Attack = true
		d.Effects = []Effect{{Kind: Damage, Type: "poison", Sides: 6, Dice: Quantity{Base: 1, PerSlot: 1}, RuleRef: "stds-per-hit"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-dust-cyclone":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 12, Dice: Quantity{Base: 1}, RuleRef: "stds-periodic-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-enkindle":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "fire", Sides: 4, Dice: Quantity{Base: 2, PerSlot: 1}, RuleRef: "stds-periodic-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-lunar-beam":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "radiant", Sides: 10, Dice: Quantity{Base: 2, PerSlot: 1}, RuleRef: "stds-periodic-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-phantasmal-horror":
		d.Save = check.WIS
		d.Effects = []Effect{{Kind: Damage, Type: "psychic", Sides: 10, Dice: Quantity{Base: 4, PerSlot: 1}, RuleRef: "stds-periodic"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-incinerate":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "fire", Sides: 6, Dice: Quantity{Base: 10}, RuleRef: "stds-periodic-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-impaling-spires":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "piercing", Sides: 10, Dice: Quantity{Base: 5}, RuleRef: "half-on-success"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-great-wave":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 10, Dice: Quantity{Base: 6}, RuleRef: "stds-initial-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-shatter-mind":
		d.Save = check.INT
		d.Effects = []Effect{{Kind: Damage, Type: "psychic", Sides: 6, Dice: Quantity{Base: 4}, RuleRef: "stds-damage-unconditional"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-twister":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 6, Dice: Quantity{Base: 10}, RuleRef: "stds-periodic"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-water-wall":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 6, Dice: Quantity{Base: 2}, RuleRef: "stds-periodic-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-hailstorm":
		d.Save = check.DEX
		scale := Quantity{Base: 5, PerSlot: 1}
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 4, Dice: scale, RuleRef: "stds-periodic-half"}, {Kind: Damage, Type: "cold", Sides: 4, Dice: scale, RuleRef: "stds-periodic-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-wellspring":
		d.Effects = []Effect{{Kind: Healing, Sides: 4, Dice: Quantity{Base: 2, PerSlot: 1}, RuleRef: "stds-pool-healing"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-phantasmal-nightmares":
		d.Save = check.WIS
		d.Effects = []Effect{{Kind: Damage, Type: "psychic", Sides: 10, Dice: Quantity{Base: 6}, RuleRef: "stds-periodic"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-glacial-orbs":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "cold", Sides: 8, Dice: Quantity{Base: 3}, RuleRef: "stds-use-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-whirlpool":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 8, Dice: Quantity{Base: 5, PerSlot: 1}, RuleRef: "stds-periodic"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-form-of-fire":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "fire", Sides: 6, Dice: Quantity{Base: 6}, RuleRef: "stds-repeat-action-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-form-of-ice":
		d.Save = check.CON
		d.Effects = []Effect{{Kind: Damage, Type: "cold", Sides: 8, Dice: Quantity{Base: 4}, RuleRef: "stds-repeat-action-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-form-of-stone":
		d.Save = check.DEX
		d.Effects = []Effect{{Kind: Damage, Type: "piercing", Sides: 8, Dice: Quantity{Base: 4}, RuleRef: "stds-repeat-action-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-form-of-water":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 6, Dice: Quantity{Base: 5}, RuleRef: "stds-repeat-action-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-form-of-wind":
		d.Save = check.STR
		d.Effects = []Effect{{Kind: Damage, Type: "bludgeoning", Sides: 8, Dice: Quantity{Base: 4}, RuleRef: "stds-repeat-action-half"}, {Kind: ManualEffect, RuleRef: "stds-target-manual"}}
	case "stds-animal-transformation":
		d.Save = check.CHA
	case "stds-command-beast":
		d.Save = check.WIS
	case "stds-false-foes":
		d.Save = check.INT
	case "stds-wall-of-dust":
		d.Save = check.STR
	case "stds-expose-weakness":
		d.Save = check.CHA
	case "stds-expulsion":
		d.Save = check.CHA
	case "stds-injunction":
		d.Save = check.WIS
	case "stds-psychokinesis":
		d.Save = check.STR
	case "stds-seal-away":
		d.Save = check.WIS
	case "stds-mind-link":
		d.Save = check.WIS
	case "stds-soul-transfer":
		d.Save = check.CHA
	case "stds-scintillant-blast":
		d.Save = check.DEX
	case "stds-divine-temple":
		d.Save = check.CHA
	case "stds-sky-omen":
		d.Save = check.WIS
	case "stds-aura-of-truth":
		d.Save = check.CHA
	case "stds-unbridled-fury":
		d.Save = check.WIS
	case "stds-muddy-servant":
		d.Save = check.STR
	case "stds-burst-of-flame":
		d.Save = check.CON
	case "stds-befriend-beast":
		d.Save = check.WIS
	case "stds-dazzle":
		d.Save = check.CON
	case "stds-fearsome-visage":
		d.Save = check.WIS
	case "stds-magic-net":
		d.Save = check.DEX
	case "stds-captivate":
		d.Save = check.WIS
	case "stds-bewilder":
		d.Save = check.WIS
	case "stds-earth-leash":
		d.Save = check.STR
	case "stds-petrify":
		d.Save = check.CON
	case "stds-curse-of-weakness":
		d.Save = check.CON
	case "stds-lashing-vine":
		d.Save = check.DEX
	case "stds-irradiate":
		d.Save = check.CON
	case "stds-phantasm":
		d.Save = check.WIS
	case "stds-confinement":
		d.Save = check.CHA
	}
}
