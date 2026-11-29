package ability

import "fmt"

// ScorePolicy controls the accepted range, not character creation limits.
type ScorePolicy uint8

const (
	Standard ScorePolicy = iota
	Homebrew
)

// Scores stores all six effective ability scores.
type Scores struct {
	STR int `json:"str"`
	DEX int `json:"dex"`
	CON int `json:"con"`
	INT int `json:"int"`
	WIS int `json:"wis"`
	CHA int `json:"cha"`
}

// Modifiers stores derived modifiers, not additional ability scores.
type Modifiers struct {
	STR int `json:"str"`
	DEX int `json:"dex"`
	CON int `json:"con"`
	INT int `json:"int"`
	WIS int `json:"wis"`
	CHA int `json:"cha"`
}

// Validate checks the general score range, not class or campaign prerequisites.
func (s Scores) Validate(policy ScorePolicy) error {
	if policy != Standard && policy != Homebrew {
		return fmt.Errorf("unknown score policy: %d", policy)
	}
	for _, field := range []struct {
		name  string
		value int
	}{
		{"str", s.STR}, {"dex", s.DEX}, {"con", s.CON},
		{"int", s.INT}, {"wis", s.WIS}, {"cha", s.CHA},
	} {
		if field.value < 1 || (policy == Standard && field.value > 30) {
			return fmt.Errorf("invalid %s ability score: %d", field.name, field.value)
		}
	}
	return nil
}

// Modifiers calculates all six modifiers after validating the entire input.
func (s Scores) Modifiers(policy ScorePolicy) (Modifiers, error) {
	if err := s.Validate(policy); err != nil {
		return Modifiers{}, err
	}
	// Validation guarantees Modifier cannot return an error here.
	str, _ := Modifier(s.STR)
	dex, _ := Modifier(s.DEX)
	con, _ := Modifier(s.CON)
	intel, _ := Modifier(s.INT)
	wis, _ := Modifier(s.WIS)
	cha, _ := Modifier(s.CHA)
	return Modifiers{str, dex, con, intel, wis, cha}, nil
}
