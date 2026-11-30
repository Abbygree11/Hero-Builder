package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSavedStarterBuildRoundTrip(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		p, err := PreviewBuilderDraft(d)
		if err != nil {
			t.Fatal(err)
		}
		s := copySession(p.Starter.Session)
		s.HP.Current -= 7
		s.HP.Temporary = 9007199254740993
		s.HitDice[0].Pool.State.Remaining = 1
		for i := range s.Resources {
			s.Resources[i].Pool.State.Remaining = 0
		}
		c := Conditions{Status: health.ActiveLife}
		saved, err := CaptureStarterBuild(d, s, c)
		if err != nil {
			t.Fatal(err)
		}
		b, err := EncodeSavedStarterBuild(saved)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(b, []byte(`"temporaryHp":"9007199254740993"`)) {
			t.Fatal("lost int64 precision")
		}
		decoded, err := DecodeSavedStarterBuild(b)
		if err != nil || !reflect.DeepEqual(saved, decoded) {
			t.Fatal(decoded, err)
		}
		view, err := RestoreStarterBuild(decoded)
		if err != nil || !reflect.DeepEqual(view.Preview.Starter.Session, s) || view.Conditions != c {
			t.Fatal(view, err)
		}
		if len(view.Preview.Spells) != 2 || len(view.Preview.Spells[1].Modes) != 1 || len(view.Preview.Spells[1].Modes[0].Options) != 1 || view.Preview.Spells[1].Modes[0].Options[0].Remaining != 0 {
			t.Fatal("exhausted spell pool not projected", view.Preview.Spells)
		}
		view.Preview.Starter.Session.HitDice[0].Pool.State.Remaining = 4
		view.Preview.Starter.Session.HP.Current = 0
		d.Progression.Steps[0].ClassID = "unknown"
		again, err := RestoreStarterBuild(saved)
		if err != nil || !reflect.DeepEqual(again.Preview.Starter.Session, s) {
			t.Fatal("restore or capture aliased input", again, err)
		}
	}
}

func TestSavedStarterBuildRejectsInvalidState(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	p, err := PreviewBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"missing", "extra", "wrong key", "negative", "overfull", "hp", "temporary", "life", "exhaustion", "version"} {
		t.Run(name, func(t *testing.T) {
			s, err := CaptureStarterBuild(d, p.Starter.Session, Conditions{Status: health.ActiveLife})
			if err != nil {
				t.Fatal(err)
			}
			id := progression.SecondWindPoolID
			switch name {
			case "missing":
				delete(s.Remaining, id)
			case "extra":
				s.Remaining["unknown"] = 0
			case "wrong key":
				delete(s.Remaining, id)
				s.Remaining["unknown"] = 0
			case "negative":
				s.Remaining[id] = -1
			case "overfull":
				s.Remaining[id] = 100
			case "hp":
				s.CurrentHP = p.Starter.Session.HP.Maximum + 1
			case "temporary":
				s.Temporary = -1
			case "life":
				s.Conditions.Status = health.UnstableLife
			case "exhaustion":
				s.Conditions.Exhaustion = 1
			case "version":
				s.Version++
			}
			if v, err := RestoreStarterBuild(s); err == nil || !reflect.DeepEqual(v, SavedStarterView{}) {
				t.Fatal("invalid state accepted", v, err)
			}
			if _, err := EncodeSavedStarterBuild(s); err == nil {
				t.Fatal("invalid state encoded")
			}
		})
	}
	forged := copySession(p.Starter.Session)
	forged.HitDice[0].Sides = 12
	if _, err := CaptureStarterBuild(d, forged, Conditions{Status: health.ActiveLife}); err == nil {
		t.Fatal("forged metadata accepted")
	}
	forged = copySession(p.Starter.Session)
	forged.HP.Maximum++
	if _, err := CaptureStarterBuild(d, forged, Conditions{Status: health.ActiveLife}); err == nil {
		t.Fatal("forged maximum accepted")
	}
}

func TestSavedStarterBuildStrictCodec(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	p, err := PreviewBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := CaptureStarterBuild(d, p.Starter.Session, Conditions{Status: health.ActiveLife})
	if err != nil {
		t.Fatal(err)
	}
	b, err := EncodeSavedStarterBuild(saved)
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{`"version":1`, `"version":2`},
		{`"version":1`, `"version":1,"version":1`},
		{`"version":1`, `"version":1,"maximumHp":99`},
		{`"temporaryHp":"0"`, `"temporaryHp":0`},
		{`"temporaryHp":"0"`, `"temporaryHp":"00"`},
		{`"temporaryHp":"0",`, ""},
		{`"temporaryHp":"0"`, `"temporaryHp":null`},
		{`"status":"active"`, `"status":"terminal"`},
		{`"remaining":{`, `"remaining":{"unknown":"0",`},
	} {
		if !bytes.Contains(b, []byte(pair[0])) {
			t.Fatal("missing fixture", pair)
		}
		r, err := DecodeSavedStarterBuild(bytes.Replace(b, []byte(pair[0]), []byte(pair[1]), 1))
		if err == nil || !reflect.DeepEqual(r, SavedStarterBuild{}) {
			t.Fatal("invalid JSON accepted", pair, err)
		}
	}
	for _, bad := range [][]byte{nil, {0xff}, make([]byte, MaxSavedStarterBuildBytes+1), append(bytes.Clone(b), []byte(" {}")...)} {
		if _, err := DecodeSavedStarterBuild(bad); err == nil {
			t.Fatal("invalid bytes accepted")
		}
	}
}

func TestSavedStarterBuildAfterAdvancement(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	d.Progression.Steps = d.Progression.Steps[:4]
	d.Choices.Wizard = nil
	p, err := PreviewBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	s := copySession(p.Starter.Session)
	s.HP.Current = 0
	s.HP.Temporary = 2
	s.Resources[0].Pool.State.Remaining = 0
	c := Conditions{Status: health.UnstableLife, Successes: 1, Failures: 2}
	saved, err := CaptureStarterBuild(d, s, c)
	if err != nil {
		t.Fatal(err)
	}
	v, err := RestoreStarterBuild(saved)
	if err != nil {
		t.Fatal(err)
	}
	mode := health.ClampCurrent
	step := progression.Step{ClassID: "fighter", HPMode: health.Fixed}
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent}}}
	advanced, err := AdvanceStarterSession(builderInput(d.Base), d.Origin, d.Progression.selection(), step, v.Preview.Starter.Session, v.Conditions, policies)
	if err != nil {
		t.Fatal(err)
	}
	d.Progression.Steps = append(d.Progression.Steps, BuilderLevel{ClassID: "fighter", HPMode: health.Fixed})
	next, err := CaptureStarterBuild(d, advanced.Session, advanced.Conditions)
	if err != nil {
		t.Fatal(err)
	}
	b, err := EncodeSavedStarterBuild(next)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSavedStarterBuild(b)
	if err != nil {
		t.Fatal(err)
	}
	view, err := RestoreStarterBuild(decoded)
	if err != nil || !reflect.DeepEqual(view.Preview.Starter.Session, advanced.Session) || view.Conditions != c || view.Preview.Starter.Session.HP.Current != 0 || view.Preview.Starter.Session.HP.Temporary != 2 || view.Preview.Starter.Session.Resources[0].Pool.State.Remaining != 0 || len(saved.Draft.Progression.Steps) != 4 {
		t.Fatal(view, err)
	}
}
