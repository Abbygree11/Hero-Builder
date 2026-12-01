package character

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterSheetReadModel(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		draft := completeStarterDocument(t, edition)
		if _, err := ProjectStarterSheet(draft, 1); err == nil {
			t.Fatal("draft exposed as gameplay sheet")
		}
		d, err := InitializeStarterDocument(draft)
		if err != nil {
			t.Fatal(err)
		}
		d.Starter.CurrentHP--
		d.Starter.TemporaryHP = 9007199254740993
		d.Starter.Remaining[progression.SecondWindPoolID] = 0
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 25)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterManualSpend(d, StarterManualSpend{Cost: action.AttackPart, Confirmed: true})
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterFreeRoll(d, roll.Request{D20: true}, &roll.Faces{D20: []int{15}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		before, err := EncodeDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		v, err := ProjectStarterSheet(d, 9007199254740993)
		if err != nil {
			t.Fatal(err)
		}
		if v.Profile != d.Profile || v.ProfileStatus != ruleset.Planned || v.Coverage != "starter_partial" || v.Level != 1 || v.Proficiency != 2 || len(v.Checks) != 30 || v.Session.HP.Current != wireDecimal(d.Starter.CurrentHP) || v.Session.HP.Temporary != 9007199254740993 || v.Turn.MainAvailable || v.Turn.AttacksRemaining != 0 || v.Turn.Phase != "own_turn" || len(v.RollHistory) != 1 || v.RollHistory[0].Total != 15 {
			t.Fatal(v)
		}
		for _, row := range v.Checks {
			if row.ID == "" || row.Stat == "" {
				t.Fatal(row)
			}
			if row.Kind == check.SavingThrow && row.Passive != nil {
				t.Fatal(row)
			}
		}
		speed := wireInt(25)
		if edition == ruleset.DnD2024 {
			speed = 30
		}
		if v.BaseSpeed == nil || *v.BaseSpeed != speed || v.Initiative.Kind != starterInitiativeKind || v.Initiative.Total != wireDecimal(v.Modifiers.DEX) || len(v.Training) == 0 {
			t.Fatal("missing personal statistics", v.BaseSpeed, v.Initiative, v.Training)
		}
		var ac int64
		for _, detail := range v.ACDetails {
			ac += int64(detail.Value)
		}
		if ac != int64(v.ArmorClass) {
			t.Fatal("AC explanation differs from actual AC", v.ACDetails)
		}
		found := false
		for _, pool := range v.Session.Resources {
			if pool.Pool.Definition.ID == progression.SecondWindPoolID {
				found = pool.Pool.State.Remaining == 0
			}
		}
		if !found {
			t.Fatal("spent resource was not projected")
		}
		encoded, err := EncodeStarterSheet(d, 9007199254740993)
		if err != nil || !bytes.Contains(encoded, []byte(`"revision":"9007199254740993"`)) || !bytes.Contains(encoded, []byte(`"temporary":"9007199254740993"`)) {
			t.Fatal(string(encoded), err)
		}
		again, err := EncodeStarterSheet(d, 9007199254740993)
		if err != nil || !bytes.Equal(encoded, again) {
			t.Fatal("nondeterministic projection", err)
		}
		if edition == ruleset.DnD2024 {
			if len(v.Spells) == 0 {
				t.Fatal("origin spell access missing")
			}
			for _, spell := range v.Spells {
				if spell.CatalogID == "" || spell.CatalogVersion == "" || spell.ID == "" {
					t.Fatal(spell)
				}
			}
		}
		v.RollHistory[0].D20[0] = 1
		after, err := EncodeDocument(d)
		if err != nil || !reflect.DeepEqual(before, after) {
			t.Fatal("projection mutated document", err)
		}
	}
}
