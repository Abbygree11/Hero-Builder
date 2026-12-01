package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMagicInitiateOriginChoiceAndCasting(t *testing.T) {
	s := originV2Fixture(t)
	s.Draft.Choices.MagicInitiate = &magic.MagicInitiateChoices{Ability: check.WIS, Cantrips: []string{"sacred-flame", "guidance"}, Spell: "cure-wounds"}
	v, err := RestoreStarterBuild(s)
	if err != nil || v.Preview.MissingMagicInitiate || len(v.Preview.OriginSpells) != 3 || v.Preview.MagicInitiate.List != "cleric" {
		t.Fatal(v, err)
	}
	p := s.Draft.Progression.Profile
	turn, err := action.NewState(p, action.Tracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	turn, err = action.StartTurn(turn, 1, "hero", action.Allowance{AttacksPerAction: 1})
	if err != nil {
		t.Fatal(err)
	}
	gate := action.Gate{Eligible: true}
	id := "origin:magic-initiate:cure-wounds"
	cast, err := CastSavedMagicInitiate(s, turn, id, MagicInitiatePoolID, gate)
	if err != nil || cast.Build.Remaining[MagicInitiatePoolID] != 0 || cast.Build.Remaining["magic:slot:1"] != s.Remaining["magic:slot:1"] || cast.Turn.MainAvailable || cast.Turn.Casts[0].UsesSlot || cast.Option.Effects[0].Count != 2 || s.Remaining[MagicInitiatePoolID] != 1 {
		t.Fatal(cast, err)
	}
	turn, err = action.StartTurn(cast.Turn, 2, "hero", action.Allowance{AttacksPerAction: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CastSavedMagicInitiate(cast.Build, turn, id, MagicInitiatePoolID, gate); err == nil {
		t.Fatal("spent free cast accepted")
	}
	slot, err := CastSavedMagicInitiate(cast.Build, turn, id, "magic:slot:1", gate)
	if err != nil || !slot.Turn.Casts[0].UsesSlot || slot.Build.Remaining[MagicInitiatePoolID] != 0 || slot.Build.Remaining["magic:slot:1"] != s.Remaining["magic:slot:1"]-1 {
		t.Fatal(slot, err)
	}
	recovered, err := CompleteSavedStarterRest(slot.Build, ConfirmedStarterRest{Event: resource.LongRest})
	if err != nil || recovered.Build.Remaining[MagicInitiatePoolID] != 1 {
		t.Fatal(recovered, err)
	}
	b, err := EncodeSavedStarterBuild(cast.Build)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSavedStarterBuild(b)
	if err != nil || !reflect.DeepEqual(decoded, cast.Build) {
		t.Fatal(decoded, err)
	}
}

func TestMagicInitiateFighterWithoutClassSlotsAndGuards(t *testing.T) {
	d := builderDraftFixture(t, ruleset.DnD2024)
	d.Origin.Selection.CatalogVersion = "v2"
	d.Progression.Steps = d.Progression.Steps[:1]
	d.Choices.Wizard = nil
	d.Choices.MagicInitiate = &magic.MagicInitiateChoices{Ability: check.CHA, Cantrips: []string{"sacred-flame", "guidance"}, Spell: "bless"}
	p, err := PreviewBuilderDraft(d)
	if err != nil || p.Wizard != nil || len(p.OriginSpells) != 3 {
		t.Fatal(p, err)
	}
	s, err := CaptureStarterBuild(d, p.Starter.Session, Conditions{Status: health.ActiveLife})
	if err != nil {
		t.Fatal(err)
	}
	turn, err := action.NewState(d.Progression.Profile, action.Untracked, "hero")
	if err != nil {
		t.Fatal(err)
	}
	cantrip, err := CastSavedMagicInitiate(s, turn, "origin:magic-initiate:sacred-flame", "", action.Gate{Eligible: true})
	if err != nil || cantrip.Build.Remaining[MagicInitiatePoolID] != 1 || cantrip.Option.Effects[0].Count != 1 {
		t.Fatal(cantrip, err)
	}
	for _, invalid := range []magic.MagicInitiateChoices{
		{Ability: check.STR, Cantrips: []string{"sacred-flame", "guidance"}, Spell: "bless"},
		{Ability: check.WIS, Cantrips: []string{"sacred-flame", "sacred-flame"}, Spell: "bless"},
		{Ability: check.WIS, Cantrips: []string{"fire-bolt", "guidance"}, Spell: "bless"},
		{Ability: check.WIS, Cantrips: []string{"sacred-flame", "guidance"}, Spell: "shield"},
	} {
		d.Choices.MagicInitiate = &invalid
		if _, err := PreviewBuilderDraft(d); err == nil {
			t.Fatal("invalid origin spell accepted", invalid)
		}
	}
}

func TestMagicInitiateLevelExchange(t *testing.T) {
	s := originV2Fixture(t)
	s.Draft.Choices.MagicInitiate = &magic.MagicInitiateChoices{Ability: check.WIS, Cantrips: []string{"sacred-flame", "guidance"}, Spell: "cure-wounds"}
	s.Remaining[MagicInitiatePoolID] = 0
	s.Remaining["magic:slot:1"] = 0
	mode := health.ClampCurrent
	policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{"hit-dice:fighter": resource.PreserveSpent}}}
	step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed}
	r, err := AdvanceSavedStarterBuildWithOrigin(s, step, WizardLevelAdditions{}, &MagicInitiateReplacement{From: "cure-wounds", To: "bless"}, policies)
	if err != nil {
		t.Fatal(err)
	}
	if r.Remaining[MagicInitiatePoolID] != 0 || r.Remaining["magic:slot:1"] != 0 || r.Draft.Choices.MagicInitiate.Spell != "cure-wounds" || len(r.Draft.Choices.MagicInitiateChanges) != 1 || len(s.Draft.Choices.MagicInitiateChanges) != 0 {
		t.Fatal(r)
	}
	v, err := RestoreStarterBuild(r)
	if err != nil || v.Preview.MagicInitiate.Spell != "bless" {
		t.Fatal(v, err)
	}
	b, err := EncodeSavedStarterBuild(r)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSavedStarterBuild(b)
	if err != nil || !reflect.DeepEqual(decoded, r) {
		t.Fatal(decoded, err)
	}
	for _, invalid := range []MagicInitiateReplacement{
		{From: "unknown", To: "bless"},
		{From: "cure-wounds", To: "guidance"},
		{From: "guidance", To: "sacred-flame"},
		{From: "guidance", To: "fire-bolt"},
		{From: "guidance", To: "guidance"},
	} {
		if bad, err := AdvanceSavedStarterBuildWithOrigin(s, step, WizardLevelAdditions{}, &invalid, policies); err == nil || !reflect.DeepEqual(bad, SavedStarterBuild{}) {
			t.Fatal("invalid exchange accepted", invalid)
		}
	}
	for _, history := range [][]magic.MagicInitiateChange{
		{{AtLevel: 1, From: "cure-wounds", To: "bless"}},
		{{AtLevel: 7, From: "cure-wounds", To: "bless"}},
		{{AtLevel: 2, From: "cure-wounds", To: "bless"}, {AtLevel: 2, From: "bless", To: "cure-wounds"}},
		{{AtLevel: 3, From: "cure-wounds", To: "bless"}, {AtLevel: 2, From: "bless", To: "cure-wounds"}},
	} {
		d := r.Draft
		d.Choices.MagicInitiateChanges = history
		if _, err := PreviewBuilderDraft(d); err == nil {
			t.Fatal("invalid history accepted", history)
		}
	}
	d := r.Draft
	d.Choices.MagicInitiate = nil
	if _, err := PreviewBuilderDraft(d); err == nil {
		t.Fatal("history without feat choices accepted")
	}
}
