// Package proficiency calculates the standard character proficiency bonus.
package proficiency

import "fmt"

// Bonus uses total character level, including all classes. Nonstandard
// levels and manual bonus overrides belong to a separate campaign layer.
func Bonus(characterLevel int) (int, error) {
	if characterLevel < 1 || characterLevel > 20 {
		return 0, fmt.Errorf("character level must be between 1 and 20: %d", characterLevel)
	}
	return 2 + (characterLevel-1)/4, nil
}
