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

func TestStarterExhaustionTransition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := scrollWizard(t, edition)
		initial := d.Starter.CurrentHP
		changed, err := SetStarterExhaustion(d, 4)
		if err != nil {
			t.Fatal(edition, err)
		}
		want := initial
		if edition == ruleset.DnD2014 {
			want = max(int64(1), initial/2)
		}
		if changed.Starter.CurrentHP != want || d.Starter.Conditions.Exhaustion != 0 || d.Starter.CurrentHP != initial {
			t.Fatal("exhaustion clamp or atomicity")
		}
		restored, err := SetStarterExhaustion(changed, 0)
		if err != nil || restored.Starter.CurrentHP != want {
			t.Fatal("removing exhaustion must not heal", err)
		}
		dead, err := SetStarterExhaustion(changed, 6)
		if err != nil || dead.Starter.Conditions.Status != health.TerminalLife || dead.Starter.CurrentHP != 0 {
			t.Fatal("terminal exhaustion", err)
		}
		if _, err := SetStarterExhaustion(dead, 5); err == nil {
			t.Fatal("ordinary exhaustion correction revived terminal character")
		}
		if _, err := SetStarterExhaustion(d, 7); err == nil {
			t.Fatal("out of range exhaustion")
		}
	}
}
