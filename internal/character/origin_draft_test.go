package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func starterDraft(edition ruleset.EditionID) OriginDraft {
	s := origin.Selection{
		CatalogID: "srd-origin", CatalogVersion: "v1",
		Profile:   ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion},
		SpeciesID: "dwarf", BackgroundID: "acolyte",
	}
	if edition == ruleset.DnD2014 {
		s.VariantID = "hill-dwarf"
		s.Choices = map[string]map[string][]string{
			"dwarf":   {"artisan-tool": {"mason"}},
			"acolyte": {"languages": {"elvish", "gnomish"}},
		}
	} else {
		s.BackgroundASI = []origin.Increase{{Stat: effect.INT, Amount: 2}, {Stat: effect.WIS, Amount: 1}}
		s.Choices = map[string]map[string][]string{"acolyte": {"equipment": {"gold"}}}
	}
	return OriginDraft{Version: OriginDraftVersion, Selection: s}
}

func TestOriginDraftRoundTrip(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := starterDraft(edition)
		b, err := EncodeOriginDraft(d)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeOriginDraft(b)
		if err != nil || !reflect.DeepEqual(d, decoded) {
			t.Fatal(decoded, err)
		}
		c, err := decoded.catalog()
		if err != nil || c.License != "CC-BY-4.0" {
			t.Fatal(c, err)
		}
		// The catalog is reconstructed from trusted versioned definitions.
		r, err := origin.Resolve(c, decoded.Selection, 3)
		if err != nil {
			t.Fatal(err)
		}
		wantSpeed, wantSense := 25, 60
		if edition == ruleset.DnD2024 {
			wantSpeed, wantSense = 30, 120
		}
		seen := map[origin.GrantKind]int{}
		for _, e := range r.Entitlements {
			seen[e.Grant.Kind] += e.Grant.Value
		}
		if seen[origin.Movement] != wantSpeed || seen[origin.Sense] != wantSense {
			t.Fatal(r)
		}
		c.Definitions[0].Grants[1].Value = 999
		fresh, err := decoded.catalog()
		if err != nil || fresh.Definitions[0].Grants[1].Value != wantSpeed {
			t.Fatal("catalog mutation escaped", fresh, err)
		}
	}
}

func TestStarterOriginPreview(t *testing.T) {
	in := fixture(t)
	in.Checks = append(in.Checks,
		check.Request{Kind: check.SkillCheck, Skill: check.Insight},
		check.Request{Kind: check.SkillCheck, Skill: check.Arcana},
	)
	state, bindings := lifecycleFixture()
	for _, tc := range []struct {
		edition ruleset.EditionID
		hp      int64
		con     int
		intel   int
	}{
		{ruleset.DnD2014, 28, 18, 16},
		{ruleset.DnD2024, 26, 16, 18},
	} {
		d := starterDraft(tc.edition)
		a, err := PreviewOriginDraft(d, in, state, bindings)
		if err != nil || a.Snapshot.HP.Maximum != tc.hp || a.Snapshot.Abilities.Scores.CON != tc.con ||
			a.Snapshot.Abilities.Scores.INT != tc.intel || a.Snapshot.Checks[3].Total != 3 {
			t.Fatal(tc, a, err)
		}
		b, err := PreviewOriginDraft(d, in, state, bindings)
		if err != nil || !reflect.DeepEqual(a, b) {
			t.Fatal("preview not repeatable", err)
		}
	}
	d := starterDraft(ruleset.DnD2024)
	d.Selection.BackgroundID = "sage"
	d.Selection.BackgroundASI = []origin.Increase{{Stat: effect.CON, Amount: 2}, {Stat: effect.WIS, Amount: 1}}
	d.Selection.Choices = map[string]map[string][]string{"sage": {"equipment": {"package"}}}
	sage, err := PreviewOriginDraft(d, in, state, bindings)
	if err != nil || sage.Snapshot.HP.Maximum != 28 || sage.Snapshot.Checks[3].Total != 1 || sage.Snapshot.Checks[4].Total != 6 {
		t.Fatal("old background grants retained", sage, err)
	}
	if in.Base.CON != 14 || in.Checks[3].Rank != check.None {
		t.Fatal("input mutated")
	}
}

func TestOriginDraftRejectsInvalidBytes(t *testing.T) {
	b, err := EncodeOriginDraft(starterDraft(ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{`"version":1`, `"version":2`},
		{`"catalogVersion":"v1"`, `"catalogVersion":"latest"`},
		{`"variantId":""`, `"variantId":"hill-dwarf"`},
		{`"speciesId":"dwarf"`, `"speciesId":"unknown"`},
		{`"speciesId":"dwarf"`, `"speciesId":"dwarf","speciesId":"dwarf"`},
		{`"variantId":"",`, ""},
		{`"variantId":""`, `"variantId":null`},
		{`"backgroundId":"acolyte"`, `"backgroundId":"acolyte","bonuses":[]`},
		{`"equipment":["gold"]`, `"equipment":["package","gold"]`},
		{`"amount":2`, `"amount":3`},
	} {
		if !bytes.Contains(b, []byte(pair[0])) {
			t.Fatal("missing fixture field", pair[0])
		}
		if d, err := DecodeOriginDraft(bytes.Replace(b, []byte(pair[0]), []byte(pair[1]), 1)); err == nil || !reflect.DeepEqual(d, OriginDraft{}) {
			t.Fatal("invalid draft accepted", pair)
		}
	}
	if _, err := DecodeOriginDraft(append(bytes.Clone(b), []byte(" {}")...)); err == nil {
		t.Fatal("trailing bytes accepted")
	}
	d := starterDraft(ruleset.DnD2014)
	d.Selection.Choices["acolyte"]["languages"] = []string{"elvish", "elvish"}
	if _, err := EncodeOriginDraft(d); err == nil {
		t.Fatal("duplicate language")
	}
	d = starterDraft(ruleset.DnD2014)
	d.Selection.VariantID = ""
	if _, err := EncodeOriginDraft(d); err == nil {
		t.Fatal("missing variant")
	}
	d = starterDraft(ruleset.DnD2024)
	d.Selection.Profile = ruleset.DevelopmentRef()
	if _, err := PreviewOriginDraft(d, fixture(t), lifecycle.State{}, nil); err == nil {
		t.Fatal("development profile interpreted as real edition")
	}
}
