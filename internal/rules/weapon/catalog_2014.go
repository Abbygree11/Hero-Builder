package weapon

import "github.com/Abbygree11/Hero-Builder/internal/rules/damage"

// Independent SRD 5.1 starter definitions.
func weapons2014() []Definition {
	return []Definition{
		definition("club", "Club", Simple, Melee, 1, 4, damage.Bludgeoning, 0, 0, 0, "", Light),
		definition("dagger", "Dagger", Simple, Melee, 1, 4, damage.Piercing, 0, 20, 60, "", Finesse, Light, Thrown),
		definition("handaxe", "Handaxe", Simple, Melee, 1, 6, damage.Slashing, 0, 20, 60, "", Light, Thrown),
		definition("light-hammer", "Light Hammer", Simple, Melee, 1, 4, damage.Bludgeoning, 0, 20, 60, "", Light, Thrown),
		definition("mace", "Mace", Simple, Melee, 1, 6, damage.Bludgeoning, 0, 0, 0, ""),
		definition("quarterstaff", "Quarterstaff", Simple, Melee, 1, 6, damage.Bludgeoning, 8, 0, 0, "", Versatile),
		definition("dart", "Dart", Simple, Ranged, 1, 4, damage.Piercing, 0, 20, 60, "", Finesse, Thrown),
		definition("light-crossbow", "Light Crossbow", Simple, Ranged, 1, 8, damage.Piercing, 0, 80, 320, "", Ammunition, Loading, TwoHanded),
		definition("shortbow", "Shortbow", Simple, Ranged, 1, 6, damage.Piercing, 0, 80, 320, "", Ammunition, TwoHanded),
		definition("sling", "Sling", Simple, Ranged, 1, 4, damage.Bludgeoning, 0, 30, 120, "", Ammunition),
		definition("battleaxe", "Battleaxe", Martial, Melee, 1, 8, damage.Slashing, 10, 0, 0, "", Versatile),
		definition("greatsword", "Greatsword", Martial, Melee, 2, 6, damage.Slashing, 0, 0, 0, "", Heavy, TwoHanded),
		definition("longsword", "Longsword", Martial, Melee, 1, 8, damage.Slashing, 10, 0, 0, "", Versatile),
		definition("rapier", "Rapier", Martial, Melee, 1, 8, damage.Piercing, 0, 0, 0, "", Finesse),
		definition("scimitar", "Scimitar", Martial, Melee, 1, 6, damage.Slashing, 0, 0, 0, "", Finesse, Light),
		definition("shortsword", "Shortsword", Martial, Melee, 1, 6, damage.Piercing, 0, 0, 0, "", Finesse, Light),
		definition("trident", "Trident", Martial, Melee, 1, 6, damage.Piercing, 8, 20, 60, "", Thrown, Versatile),
		definition("warhammer", "Warhammer", Martial, Melee, 1, 8, damage.Bludgeoning, 10, 0, 0, "", Versatile),
		definition("longbow", "Longbow", Martial, Ranged, 1, 8, damage.Piercing, 0, 150, 600, "", Ammunition, Heavy, TwoHanded),
		definition("greatclub", "Greatclub", Simple, Melee, 1, 8, damage.Bludgeoning, 0, 0, 0, "", TwoHanded),
		definition("javelin", "Javelin", Simple, Melee, 1, 6, damage.Piercing, 0, 30, 120, "", Thrown),
		definition("sickle", "Sickle", Simple, Melee, 1, 4, damage.Slashing, 0, 0, 0, "", Light),
		definition("spear", "Spear", Simple, Melee, 1, 6, damage.Piercing, 8, 20, 60, "", Thrown, Versatile),
		definition("flail", "Flail", Martial, Melee, 1, 8, damage.Bludgeoning, 0, 0, 0, ""),
		definition("glaive", "Glaive", Martial, Melee, 1, 10, damage.Slashing, 0, 0, 0, "", Heavy, Reach, TwoHanded),
		definition("greataxe", "Greataxe", Martial, Melee, 1, 12, damage.Slashing, 0, 0, 0, "", Heavy, TwoHanded),
		definition("halberd", "Halberd", Martial, Melee, 1, 10, damage.Slashing, 0, 0, 0, "", Heavy, Reach, TwoHanded),
		definition("maul", "Maul", Martial, Melee, 2, 6, damage.Bludgeoning, 0, 0, 0, "", Heavy, TwoHanded),
		definition("morningstar", "Morningstar", Martial, Melee, 1, 8, damage.Piercing, 0, 0, 0, ""),
		definition("pike", "Pike", Martial, Melee, 1, 10, damage.Piercing, 0, 0, 0, "", Heavy, Reach, TwoHanded),
		definition("war-pick", "War Pick", Martial, Melee, 1, 8, damage.Piercing, 0, 0, 0, ""),
		definition("whip", "Whip", Martial, Melee, 1, 4, damage.Slashing, 0, 0, 0, "", Finesse, Reach),
		definition("hand-crossbow", "Hand Crossbow", Martial, Ranged, 1, 6, damage.Piercing, 0, 30, 120, "", Ammunition, Light, Loading),
		definition("heavy-crossbow", "Heavy Crossbow", Martial, Ranged, 1, 10, damage.Piercing, 0, 100, 400, "", Ammunition, Heavy, Loading, TwoHanded),
	}
}
