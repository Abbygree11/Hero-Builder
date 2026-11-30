package character

import (
	"errors"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestDocumentLegacyRuleset(t *testing.T) {
	d := Document{Schema: SchemaVersion, Rules: RulesVersion}
	want := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.Legacy, Version: ruleset.LegacyVersion}
	if got, err := d.LegacyRuleset(); err != nil || got != want {
		t.Fatalf("legacy classification: %v, %v", got, err)
	}
	for _, d := range []Document{
		{Schema: SchemaVersion + 1, Rules: RulesVersion},
		{Schema: SchemaVersion, Rules: "2024"},
		{Schema: SchemaVersion, Rules: "2014"},
		{},
	} {
		if got, err := d.LegacyRuleset(); !errors.Is(err, ruleset.ErrUnknownProfile) || got != (ruleset.Ref{}) {
			t.Errorf("unexpected classification: %v, %v", got, err)
		}
	}
}
