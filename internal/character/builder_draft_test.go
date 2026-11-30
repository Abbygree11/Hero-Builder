package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func builderDraftFixture(t *testing.T, edition ruleset.EditionID) BuilderDraft {
	t.Helper()
	in, d, s := starterSessionFixture(t, edition)
	p := BuilderProgression{Profile: s.Profile, CatalogID: s.CatalogID, Version: s.Version, AllowMulticlass: s.AllowMulticlass}
	for _, v := range s.Steps {
		step := BuilderLevel{ClassID: v.ClassID, SubclassID: v.SubclassID, HPMode: v.HPMode, HPRaw: v.HPRaw, FeatID: v.FeatID}
		for _, a := range v.ASI {
			step.ASI = append(step.ASI, BuilderIncrease{Stat: a.Stat, Amount: a.Amount})
		}
		p.Steps = append(p.Steps, step)
	}
	return BuilderDraft{
		Version:     BuilderDraftVersion,
		Base:        in.Base,
		Origin:      d,
		Progression: p,
		Choices: StarterChoices{
			Skills: []check.Skill{check.Athletics, check.Perception},
			Wizard: &magic.WizardChoices{CatalogID: "srd-spells", Version: "v1", Cantrips: []string{"fire-bolt"}, Book: []magic.LearnedWizardSpell{{SpellID: "shield", ClassLevel: 1}}, Prepared: []string{"shield"}},
		},
	}
}

func TestBuilderDraftRoundTrip(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		b, err := EncodeBuilderDraft(d)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeBuilderDraft(b)
		if err != nil || !reflect.DeepEqual(d, decoded) {
			t.Fatal(decoded, err)
		}
		a, err := PreviewBuilderDraft(d)
		if err != nil {
			t.Fatal(err)
		}
		r, err := PreviewBuilderDraft(decoded)
		if err != nil || !reflect.DeepEqual(a, r) || r.MissingSkills != 0 || r.Wizard == nil || len(r.Wizard.Missing) == 0 || len(r.Spells) != 2 {
			t.Fatal(r, err)
		}
		snapshot := r.Starter.Preview.Snapshot
		if snapshot.Level != 5 || len(snapshot.Checks) != 30 || snapshot.Checks[12].Total != 3 || snapshot.Checks[5].Total != int64(r.Starter.Session.ConstitutionModifier)+3 {
			t.Fatal(snapshot)
		}
		r.Starter.Session.HP.Current = 0
		again, err := PreviewBuilderDraft(decoded)
		if err != nil || !reflect.DeepEqual(a, again) {
			t.Fatal("preview not repeatable", err)
		}
		after, err := EncodeBuilderDraft(decoded)
		if err != nil || !bytes.Equal(b, after) {
			t.Fatal("preview changed choices", err)
		}
	}
}

func TestBuilderDraftRejectsUntrustedFieldsAndVersions(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	b, err := EncodeBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{`"version":1`, `"version":2`},
		{`"version":1`, `"version":1,"session":{}`},
		{`"version":1`, `"version":1,"snapshot":{}`},
		{`"version":1`, `"version":1,"version":1`},
		{`"classId":"fighter"`, `"classId":"unknown"`},
		{`"hpRaw":0`, `"hpRaw":null`},
		{`"hpRaw":0,`, ""},
		{`"allowMulticlass":true`, `"allowMulticlass":false`},
		{`"prepared":["shield"]`, `"prepared":["fire-bolt"]`},
		{`"catalogId":"srd-progression"`, `"catalogId":"unknown"`},
		{`"catalogId":"srd-spells"`, `"catalogId":"unknown"`},
	} {
		if !bytes.Contains(b, []byte(pair[0])) {
			t.Fatal("missing fixture field", pair)
		}
		if r, err := DecodeBuilderDraft(bytes.Replace(b, []byte(pair[0]), []byte(pair[1]), 1)); err == nil || !reflect.DeepEqual(r, BuilderDraft{}) {
			t.Fatal("invalid draft accepted", pair)
		}
	}
	for _, invalid := range [][]byte{nil, {0xff}, make([]byte, MaxBuilderDraftBytes+1), append(bytes.Clone(b), []byte(" {}")...)} {
		if _, err := DecodeBuilderDraft(invalid); err == nil {
			t.Fatal("invalid bytes accepted")
		}
	}
	d.Progression.Profile.Edition = ruleset.DnD2014
	if _, err := EncodeBuilderDraft(d); err == nil {
		t.Fatal("mixed editions accepted")
	}
	d = builderDraftFixture(t, ruleset.DnD2024)
	d.Base.INT = 0
	if _, err := EncodeBuilderDraft(d); err == nil {
		t.Fatal("invalid original score accepted")
	}
}

func TestBuilderDraftMissingChoicesRemainVisible(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	d.Choices = StarterChoices{}
	b, err := EncodeBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeBuilderDraft(b)
	if err != nil {
		t.Fatal(err)
	}
	r, err := PreviewBuilderDraft(decoded)
	if err != nil || r.MissingSkills != 2 || r.Wizard == nil || len(r.Wizard.Missing) != 3 {
		t.Fatal(r, err)
	}
}
