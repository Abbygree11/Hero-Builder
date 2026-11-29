// Package ability contains pure calculations for ability scores.
package ability

import "errors"

// Modifier returns the D&D 2024 ability modifier for a positive score.
// Scores above 30 are supported mathematically for homebrew; campaign
// limits are the responsibility of a separate validation layer.
func Modifier(score int) (int, error) {
	if score < 1 {
		return 0, errors.New("ability score must be positive")
	}
	return score/2 - 5, nil
}
