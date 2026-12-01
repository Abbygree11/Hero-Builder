package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func completeStarterDocument(t *testing.T, edition ruleset.EditionID) Document {
	t.Helper()
	d := builderDraftFixture(t, edition)
	d.Progression.Steps = d.Progression.Steps[:1]
	d.Progression.Steps[0].FightingStyle = "defense"
	d.Choices.Wizard = nil
	if edition == ruleset.DnD2014 {
		d.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "gold", GoldRolls: []int{1, 2, 3, 4, 4}}
	} else {
		d.Origin.Selection.CatalogVersion = "v2"
		d.Origin.Selection.Choices["acolyte"]["equipment"] = []string{"package"}
		d.Choices.Languages = []string{"dwarvish", "elvish"}
		d.Progression.Steps[0].WeaponMastery = []string{"longsword", "dagger", "longbow"}
		d.Choices.MagicInitiate = &magic.MagicInitiateChoices{Ability: check.WIS, Cantrips: []string{"sacred-flame", "guidance"}, Spell: "bless"}
		d.Choices.Equipment = &StarterEquipmentChoices{ClassPackage: "c"}
	}
	out, err := NewBuilderDocument("hero", "Hero", d)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestInitializeAndRestoreStarterDocument(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		initial, err := InitializeStarterDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		if d.Starter != nil || initial.Starter.Turn.Actor != d.ID {
			t.Fatal("input changed")
		}
		if _, err := InitializeStarterDocument(initial); err == nil {
			t.Fatal("initial state reissued")
		}
		wantCoins := int64(14000)
		if edition == ruleset.DnD2024 {
			wantCoins = 16300
			if len(initial.Starter.Items) != 5 {
				t.Fatal(initial.Starter.Items)
			}
			initial.Starter.Items = initial.Starter.Items[1:]
		}
		if initial.Starter.CoinsCP != wantCoins {
			t.Fatal(initial.Starter.CoinsCP)
		}
		initial.Starter.CoinsCP -= 100
		initial.Starter.CurrentHP--
		initial.Starter.TemporaryHP = 9007199254740993
		initial.Starter.Remaining["class:fighter:second-wind"] = 0
		b, err := EncodeDocument(initial)
		if err != nil {
			t.Fatal(err)
		}
		out, err := DecodeDocument(b)
		if err != nil || !reflect.DeepEqual(initial, out) {
			t.Fatal(out, err)
		}
		v, err := ProjectStarterDocument(out)
		if err != nil || v.Build.Preview.Starter.Session.HP.Current != initial.Starter.CurrentHP || v.Build.Preview.Starter.Session.HP.Temporary != initial.Starter.TemporaryHP {
			t.Fatal(v, err)
		}
		if _, err := ruleset.RequireEngine(out.Profile); err == nil {
			t.Fatal("planned profile enabled")
		}
	}
}

func TestStarterInitializationGuards(t *testing.T) {
	d, err := NewBuilderDocument("hero", "Hero", builderDraftFixture(t, ruleset.DnD2024))
	if err != nil {
		t.Fatal(err)
	}
	if gaps, err := StarterCreationGaps(d); err != nil || len(gaps) == 0 {
		t.Fatal(gaps, err)
	}
	if _, err := InitializeStarterDocument(d); err == nil {
		t.Fatal("incomplete draft initialized")
	}
	for _, change := range []func(*Document){
		func(d *Document) { d.Starter.CoinsCP = -1 },
		func(d *Document) { d.Starter.CurrentHP = 999 },
		func(d *Document) { delete(d.Starter.Remaining, "class:fighter:second-wind") },
		func(d *Document) { d.Starter.Turn.Actor = "other" },
		func(d *Document) { d.Starter.Items[0].Quantity++ },
		func(d *Document) { d.Starter.Items = append(d.Starter.Items, d.Starter.Items[0]) },
		func(d *Document) { d.Starter.Items[0].Origin.SourceID = "dnd5e:2014:v1:srd-starter-gear" },
		func(d *Document) { d.Starter.ArmorID = "absent" },
	} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, ruleset.DnD2024))
		if err != nil {
			t.Fatal(err)
		}
		change(&d)
		if _, err := EncodeDocument(d); err == nil {
			t.Fatal("invalid starter state accepted")
		}
	}
}
