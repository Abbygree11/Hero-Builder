package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterExhaustionCheckpoint(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		p, err := PreviewBuilderDraft(d)
		if err != nil {
			t.Fatal(err)
		}
		base := p.Starter.Session.HP.Maximum
		for level := 0; level <= 5; level++ {
			conditions := Conditions{Status: health.ActiveLife, Exhaustion: level}
			session := copySession(p.Starter.Session)
			want := base
			if edition == ruleset.DnD2014 && level >= 4 {
				want = max(int64(1), base/2)
			}
			session.HP.Maximum, session.HP.Current = want, want-1
			saved, err := CaptureStarterBuild(d, session, conditions)
			if err != nil {
				t.Fatal(edition, level, err)
			}
			b, err := EncodeSavedStarterBuild(saved)
			if err != nil {
				t.Fatal(err)
			}
			restored, err := DecodeSavedStarterBuild(b)
			if err != nil {
				t.Fatal(err)
			}
			view, err := RestoreStarterBuild(restored)
			if err != nil || view.Conditions != conditions || view.Preview.Starter.Session.HP != session.HP {
				t.Fatal(edition, level, view, err)
			}
		}
		if _, err := CaptureStarterBuild(d, p.Starter.Session, Conditions{Status: health.ActiveLife, Exhaustion: 6}); err == nil {
			t.Fatal("terminal exhaustion accepted with active life")
		}
	}
}
