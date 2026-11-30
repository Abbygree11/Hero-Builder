package inventory

import "fmt"

// MaxAttackText bounds each text field in bytes, not characters.
const MaxAttackText = 65536

func (a Attack) validateText() error {
	if len(a.Description) > MaxAttackText || len(a.Notes) > MaxAttackText {
		return fmt.Errorf("attack %s: text too long", a.ID)
	}
	if a.InheritDescription && a.Description != "" {
		return fmt.Errorf("attack %s: inherited description cannot contain an override", a.ID)
	}
	return nil
}

// AttackText is the resolved display text. Notes are always attack-local.
type AttackText struct {
	Description string `json:"description"`
	Notes       string `json:"notes"`
	Inherited   bool   `json:"inherited"`
}

// AttackText resolves the optional item description independently of damage.
func (d Details) AttackText(id string) (AttackText, error) {
	if err := d.Validate(); err != nil {
		return AttackText{}, err
	}
	for _, a := range d.Attacks {
		if a.ID == id {
			desc := a.Description
			if a.InheritDescription {
				desc = d.Description
			}
			return AttackText{Description: desc, Notes: a.Notes, Inherited: a.InheritDescription}, nil
		}
	}
	return AttackText{}, fmt.Errorf("unknown attack: %q", id)
}
