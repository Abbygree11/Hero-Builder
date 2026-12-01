package character

import (
	"fmt"
)

func copyInitializedStarter(d Document) (Document, error) {
	if d.Schema != BuilderDocumentSchema || d.Starter == nil {
		return Document{}, fmt.Errorf("initialized starter document required")
	}
	b, err := EncodeDocument(d)
	if err != nil {
		return Document{}, err
	}
	return DecodeDocument(b)
}

// ApplyStarterManualHP and ApplyStarterSecondWind return verified candidates
// for the same aggregate. The service must persist them with a receipt.
func ApplyStarterManualHP(d Document, value int64) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	life, err := manualLifeHP(next.Starter.Conditions.Life(v.Build.Preview.Starter.Session.HP), value)
	if err != nil {
		return Document{}, err
	}
	next.Starter.CurrentHP = life.HP.Current
	next.Starter.Conditions.Status = life.Status
	next.Starter.Conditions.Successes = life.Successes
	next.Starter.Conditions.Failures = life.Failures
	if err := next.Validate(); err != nil {
		return Document{}, err
	}
	return next, nil
}

func ApplyStarterSecondWind(d Document, face int, eligible bool) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	r, err := UseSavedStarterSecondWind(next.savedStarter(), next.Starter.Turn, face, eligible)
	if err != nil {
		return Document{}, err
	}
	next.Starter.CurrentHP = r.Build.CurrentHP
	next.Starter.TemporaryHP = r.Build.Temporary
	next.Starter.Remaining = r.Build.Remaining
	next.Starter.Conditions = r.Build.Conditions
	next.Starter.Turn = r.Turn
	if err := next.Validate(); err != nil {
		return Document{}, err
	}
	return next, nil
}
