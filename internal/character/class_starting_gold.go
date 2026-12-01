package character

import "fmt"

// 2014 starting wealth dice and multiplier; 2024 SRD cash alternative.
func classStartingGold(id string) (dice, multiplier int, modern int64, err error) {
	switch id {
	case "fighter":
		return 5, 10, 155, nil
	case "wizard":
		return 4, 10, 55, nil
	case "barbarian":
		return 2, 10, 75, nil
	case "bard":
		return 5, 10, 90, nil
	case "cleric":
		return 5, 10, 110, nil
	case "druid":
		return 2, 10, 50, nil
	case "monk":
		return 5, 1, 50, nil
	case "paladin":
		return 5, 10, 150, nil
	case "ranger":
		return 5, 10, 150, nil
	case "rogue":
		return 4, 10, 100, nil
	case "sorcerer":
		return 3, 10, 50, nil
	case "warlock":
		return 4, 10, 100, nil
	default:
		return 0, 0, 0, fmt.Errorf("unsupported class equipment")
	}
}
