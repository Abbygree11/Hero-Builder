package character

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterLanguagesAndCodec(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	p, err := PreviewBuilderDraft(d)
	if err != nil || p.MissingLanguages != 2 || !reflect.DeepEqual(p.Languages, []string{"common"}) {
		t.Fatal(p, err)
	}
	d.Choices.Languages = []string{"dwarvish", "common-sign-language"}
	p, err = PreviewBuilderDraft(d)
	if err != nil || p.MissingLanguages != 0 || !reflect.DeepEqual(p.Languages, []string{"common", "dwarvish", "common-sign-language"}) {
		t.Fatal(p, err)
	}
	b, err := EncodeBuilderDraft(d)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeBuilderDraft(b)
	if err != nil || !reflect.DeepEqual(decoded, d) {
		t.Fatal(decoded, err)
	}
	for _, picks := range [][]string{{"ru"}, {"common"}, {"orc", "orc"}, {"abyssal"}, {"orc", "giant", "elvish"}} {
		d.Choices.Languages = picks
		if _, err := PreviewBuilderDraft(d); err == nil {
			t.Fatal("invalid languages accepted", picks)
		}
	}
	d = builderDraftFixture(t, ruleset.DnD2014)
	p, err = PreviewBuilderDraft(d)
	if err != nil || p.MissingLanguages != 0 || len(p.Languages) != 4 || !slices.Contains(p.Languages, "dwarvish") {
		t.Fatal(p, err)
	}
	d.Choices.Languages = []string{"orc"}
	if _, err := PreviewBuilderDraft(d); err == nil {
		t.Fatal("extra 2024 choice accepted")
	}
}

func TestOverlappingStarterSkillsByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := builderDraftFixture(t, edition)
		d.Choices.Skills = []check.Skill{check.Insight, check.Athletics}
		p, err := PreviewBuilderDraft(d)
		if err != nil || p.MissingSkills != 1 || !reflect.DeepEqual(p.SkillOverlaps, []check.Skill{check.Insight}) || !reflect.DeepEqual(p.ClassSkills, []check.Skill{check.Athletics}) {
			t.Fatal(p, err)
		}
		d.Choices.SkillReplacements = map[check.Skill]check.Skill{check.Insight: check.Arcana}
		p, err = PreviewBuilderDraft(d)
		if edition == ruleset.DnD2024 {
			if err == nil {
				t.Fatal("2014 replacement accepted in 2024")
			}
			d.Choices.SkillReplacements = nil
			d.Choices.Skills[0] = check.Perception
			p, err = PreviewBuilderDraft(d)
			if err != nil || p.MissingSkills != 0 {
				t.Fatal(p, err)
			}
			continue
		}
		if err != nil || p.MissingSkills != 0 || !slices.Contains(p.ClassSkills, check.Arcana) || p.Starter.Preview.Snapshot.Checks[16].Total != 6 {
			t.Fatal(p, err)
		}
		for _, replacement := range []check.Skill{check.Religion, check.Athletics, check.Insight, "unknown"} {
			d.Choices.SkillReplacements[check.Insight] = replacement
			if _, err := PreviewBuilderDraft(d); err == nil {
				t.Fatal("invalid replacement accepted", replacement)
			}
		}
	}
}
