package weapon

import "github.com/Abbygree11/Hero-Builder/internal/rules/damage"

// Independent SRD 5.2.1 starter definitions.
func weapons2024() []Definition {
	return []Definition{
		definition("club", "Club", Simple, Melee, 1, 4, damage.Bludgeoning, 0, 0, 0, Slow, Light),
		definition("dagger", "Dagger", Simple, Melee, 1, 4, damage.Piercing, 0, 20, 60, Nick, Finesse, Light, Thrown),
		definition("handaxe", "Handaxe", Simple, Melee, 1, 6, damage.Slashing, 0, 20, 60, Vex, Light, Thrown),
		definition("light-hammer", "Light Hammer", Simple, Melee, 1, 4, damage.Bludgeoning, 0, 20, 60, Nick, Light, Thrown),
		definition("mace", "Mace", Simple, Melee, 1, 6, damage.Bludgeoning, 0, 0, 0, Sap),
		definition("quarterstaff", "Quarterstaff", Simple, Melee, 1, 6, damage.Bludgeoning, 8, 0, 0, Topple, Versatile),
		definition("dart", "Dart", Simple, Ranged, 1, 4, damage.Piercing, 0, 20, 60, Vex, Finesse, Thrown),
		definition("light-crossbow", "Light Crossbow", Simple, Ranged, 1, 8, damage.Piercing, 0, 80, 320, Slow, Ammunition, Loading, TwoHanded),
		definition("shortbow", "Shortbow", Simple, Ranged, 1, 6, damage.Piercing, 0, 80, 320, Vex, Ammunition, TwoHanded),
		definition("sling", "Sling", Simple, Ranged, 1, 4, damage.Bludgeoning, 0, 30, 120, Slow, Ammunition),
		definition("battleaxe", "Battleaxe", Martial, Melee, 1, 8, damage.Slashing, 10, 0, 0, Topple, Versatile),
		definition("greatsword", "Greatsword", Martial, Melee, 2, 6, damage.Slashing, 0, 0, 0, Graze, Heavy, TwoHanded),
		definition("longsword", "Longsword", Martial, Melee, 1, 8, damage.Slashing, 10, 0, 0, Sap, Versatile),
		definition("rapier", "Rapier", Martial, Melee, 1, 8, damage.Piercing, 0, 0, 0, Vex, Finesse),
		definition("scimitar", "Scimitar", Martial, Melee, 1, 6, damage.Slashing, 0, 0, 0, Nick, Finesse, Light),
		definition("shortsword", "Shortsword", Martial, Melee, 1, 6, damage.Piercing, 0, 0, 0, Vex, Finesse, Light),
		definition("trident", "Trident", Martial, Melee, 1, 8, damage.Piercing, 10, 20, 60, Topple, Thrown, Versatile),
		definition("warhammer", "Warhammer", Martial, Melee, 1, 8, damage.Bludgeoning, 10, 0, 0, Push, Versatile),
		definition("longbow", "Longbow", Martial, Ranged, 1, 8, damage.Piercing, 0, 150, 600, Slow, Ammunition, Heavy, TwoHanded),
	}
}
