package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

func starterMonkDefenseEffectID(id string) string {
	return starterCustomEffectPrefix + "catalog:" + id + ":" + id
}

func starterMonkDefenseActive(s *StarterState, id string) bool {
	_, ok := s.CustomEffects[starterMonkDefenseEffectID(id)]
	return ok
}

func starterMonkDefenseAction(def StarterCustomAction) StarterCustomAction {
	def.DurationSeconds = 60
	def.EffectGroup = "monk-defense"
	for _, id := range []string{"acid", "bludgeoning", "cold", "fire", "lightning", "necrotic", "piercing", "poison", "psychic", "radiant", "slashing", "thunder"} {
		def.Modifiers = append(def.Modifiers, StarterItemModifier{Target: string(damage.Resistance), TargetID: id})
	}
	return def
}

func reconcileStarterMonkDefense(d Document) error {
	s := d.Starter
	if starterMonkDefenseActive(s, "monk-superior-defense") && starterHasCondition(s, "incapacitated") {
		return advanceStarterEffect(s, lifecycle.ManualEnd, starterMonkDefenseEffectID("monk-superior-defense"), 0)
	}
	return nil
}
