package character

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

const MaxPersonalTextBytes = 8 << 10

// PersonalDetails stores literal user-authored text, not rule definitions or markup.
type PersonalDetails struct {
	Biography  string `json:"biography"`
	Appearance string `json:"appearance"`
	Notes      string `json:"notes"`
}

func validatePersonalDetails(p *PersonalDetails) error {
	if p == nil {
		return nil
	}
	if len(p.Biography)+len(p.Appearance)+len(p.Notes) > MaxPersonalTextBytes {
		return fmt.Errorf("personal text too large")
	}
	for _, value := range []string{p.Biography, p.Appearance, p.Notes} {
		if !utf8.ValidString(value) {
			return fmt.Errorf("invalid personal text")
		}
		for _, r := range value {
			if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
				return fmt.Errorf("invalid personal text control character")
			}
		}
	}
	return nil
}

func ApplyStarterPersonalDetails(d Document, field, text string) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	var p PersonalDetails
	if next.Starter.Personal != nil {
		p = *next.Starter.Personal
	}
	switch field {
	case "biography":
		p.Biography = text
	case "appearance":
		p.Appearance = text
	case "notes":
		p.Notes = text
	default:
		return Document{}, fmt.Errorf("unknown personal text field")
	}
	if err := validatePersonalDetails(&p); err != nil {
		return Document{}, err
	}
	if p == (PersonalDetails{}) {
		next.Starter.Personal = nil
	} else {
		next.Starter.Personal = &p
	}
	return validatedStarterCandidate(next)
}
