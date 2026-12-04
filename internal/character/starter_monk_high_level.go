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

// Dodge is a personal saving-throw benefit; visibility and attacks by
// other creatures remain external. Its duration follows the chosen clock.
func starterMonkPatientDefenseAction(def StarterCustomAction, tracked bool) StarterCustomAction {
	def.EffectGroup = "monk-patient-defense"
	def.Modifiers = []StarterItemModifier{{Target: "save_bonus", TargetID: "dex", Operation: "advantage"}}
	if tracked {
		def.Expiration = &StarterEffectExpiration{TurnStarts: 1}
	} else {
		def.DurationSeconds = 6
	}
	return def
}

func reconcileStarterMonkDefense(d Document) error {
	s := d.Starter
	if starterMonkDefenseActive(s, "monk-superior-defense") && starterHasCondition(s, "incapacitated") {
		return advanceStarterEffect(s, lifecycle.ManualEnd, starterMonkDefenseEffectID("monk-superior-defense"), 0)
	}
	if starterMonkDefenseActive(s, "monk-patient-defense") {
		blocked := !starterCanAct(s) || starterSpeedBlocked(s)
		if !blocked {
			p, err := PreviewBuilderDraft(*d.Draft)
			if err != nil {
				return err
			}
			if walking, ok := starterWalkingSpeed(p.Starter.Preview); ok {
				blocked = starterExhaustedSpeed(d, walking+starterMovementBonus(d)) == 0
			}
		}
		if blocked {
			return advanceStarterEffect(s, lifecycle.ManualEnd, starterMonkDefenseEffectID("monk-patient-defense"), 0)
		}
	}
	return nil
}
