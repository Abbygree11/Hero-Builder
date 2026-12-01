package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

// A confirmed correction changes only an existing balance, never capacity.
func ApplyStarterResourceCorrection(d Document, poolID string, remaining int64) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if _, ok := next.Starter.Remaining[poolID]; !ok || remaining < 0 {
		return Document{}, fmt.Errorf("unknown resource or invalid balance")
	}
	next.Starter.Remaining[poolID] = remaining
	return validatedStarterCandidate(next)
}

// Initiative is a personal Dexterity check with a distinct journal identity.
// No initiative order, encounter state or automatic turn starts are stored.
const starterInitiativeKind check.Kind = "initiative"

func validSheetCheckIdentity(kind check.Kind, id string) bool {
	if kind == starterInitiativeKind {
		return id == "initiative"
	}
	for _, q := range builderInput(ability.Scores{}).Checks {
		if q.Kind == kind && (q.Skill != "" && string(q.Skill) == id || q.Skill == "" && string(q.Stat) == id) {
			return true
		}
	}
	return false
}

// A check selects a calculated sheet row and explicit situational modifiers.
type StarterCheckRoll struct {
	Kind         check.Kind
	ID           string
	Advantage    bool
	Disadvantage bool
	Flat         int64
	Faces        *roll.Faces
}

func ApplyStarterCheckRoll(d Document, c StarterCheckRoll, rng roll.RNG) (Document, error) {
	v, err := ProjectStarterDocument(d)
	if err != nil {
		return Document{}, err
	}
	requests := builderInput(d.Draft.Base).Checks
	results := v.Build.Preview.Starter.Preview.Snapshot.Checks
	if len(requests) != len(results) {
		return Document{}, fmt.Errorf("check layout mismatch")
	}
	for i, request := range requests {
		id := string(request.Stat)
		if request.Skill != "" {
			id = string(request.Skill)
		}
		initiative := c.Kind == starterInitiativeKind && c.ID == "initiative" && request.Kind == check.AbilityCheck && request.Stat == check.DEX
		if !initiative && (request.Kind != c.Kind || id != c.ID) {
			continue
		}
		var terms []roll.Term
		if c.Flat != 0 {
			terms = []roll.Term{{ID: "situational-modifier", Name: "Situational modifier", Flat: c.Flat}}
		}
		q, err := roll.FromCheck(results[i], terms)
		if err != nil {
			return Document{}, err
		}
		q.Advantage = q.Advantage || c.Advantage
		q.Disadvantage = q.Disadvantage || c.Disadvantage
		if c.Faces != nil {
			rng = nil
		}
		return applyStarterRecordedRoll(d, q, c.Faces, rng, c.Kind, c.ID)
	}
	return Document{}, fmt.Errorf("unknown sheet check")
}
