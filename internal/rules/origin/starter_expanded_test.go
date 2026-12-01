package origin

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestExpandedStarterOrigins(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		species string
		variant string
		version string
		speed   int
		asi     int
	}{
		{ruleset.DnD2014, "human", "", "v1", 30, 6},
		{ruleset.DnD2014, "halfling", "lightfoot-halfling", "v1", 25, 3},
		{ruleset.DnD2014, "half-orc", "", "v1", 30, 3},
		{ruleset.DnD2024, "halfling", "", "v2", 30, 0},
	} {
		p := ruleset.Ref{System: ruleset.DnD5e, Edition: tc.edition, Version: ruleset.InitialVersion}
		c, err := StarterCatalog(p, "srd-origin", tc.version)
		if err != nil {
			t.Fatal(err)
		}
		s := Selection{CatalogID: c.ID, CatalogVersion: c.Version, Profile: p, SpeciesID: tc.species, VariantID: tc.variant, BackgroundID: "acolyte", Choices: map[string]map[string][]string{}}
		if tc.edition == ruleset.DnD2014 {
			s.Choices["acolyte"] = map[string][]string{"languages": {"elvish", "gnomish"}}
			if tc.species == "human" {
				s.Choices["human"] = map[string][]string{"languages": {"dwarvish"}}
			}
		} else {
			s.BackgroundASI = []Increase{{Stat: effect.INT, Amount: 2}, {Stat: effect.WIS, Amount: 1}}
			s.Choices["acolyte"] = map[string][]string{"equipment": {"gold"}}
		}
		r, err := Resolve(c, s, 1)
		if err != nil {
			t.Fatal(tc, err)
		}
		if !slices.ContainsFunc(r.Entitlements, func(e Entitlement) bool {
			return e.Grant.Kind == Movement && e.Grant.Target == "walk" && e.Grant.Value == tc.speed
		}) {
			t.Fatal("wrong speed", tc)
		}
		total := 0
		for _, src := range r.Sources[:len(r.Sources)-1] {
			for _, e := range src.Effects {
				total += e.Amount
			}
		}
		if total != tc.asi {
			t.Fatal("wrong race increases", tc, total)
		}
		if tc.edition == ruleset.DnD2014 {
			if tc.species == "human" {
				s.Choices["human"]["languages"] = []string{"elvish"}
			} else if tc.species == "halfling" {
				s.Choices["acolyte"]["languages"] = []string{"halfling", "gnomish"}
			} else {
				s.Choices["acolyte"]["languages"] = []string{"orc", "gnomish"}
			}
			if _, err := Resolve(c, s, 1); err == nil {
				t.Fatal("duplicate language accepted", tc)
			}
		}
	}
}
