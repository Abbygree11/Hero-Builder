package character

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterDivineSparkDice(level int) int {
	count := 1
	for _, threshold := range []int{7, 13, 18} {
		if level >= threshold {
			count++
		}
	}
	return count
}

func starterSearUndeadDice(p ProgressionPreview) int {
	mod, _ := ability.Modifier(p.Snapshot.Abilities.Scores.WIS)
	return max(1, mod)
}

// In 2024 the additional action from Action Surge cannot be a Magic action.
func starterClericMagicBlocked(turn action.State, id string) bool {
	if turn.Profile.Edition != ruleset.DnD2024 || turn.Mode != action.Tracked {
		return false
	}
	switch id {
	case "paladin-abjure-foes", "ranger-tireless", "cleric-turn-undead", "cleric-preserve-life", "cleric-divine-spark-radiant", "cleric-divine-spark-necrotic", "cleric-divine-spark-heal", "cleric-sear-undead":
		return turn.TurnOwner != turn.Actor || !turn.MainAvailable
	}
	return false
}
