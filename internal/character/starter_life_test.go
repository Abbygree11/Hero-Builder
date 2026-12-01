package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterLifeTransitions(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
		if err != nil {
			t.Fatal(err)
		}
		run := func(c StarterLifeChange) {
			t.Helper()
			d, err = ApplyStarterLife(d, c)
			if err != nil {
				t.Fatal(err)
			}
		}
		hp := d.Starter.CurrentHP
		run(StarterLifeChange{Temporary: &StarterTemporary{Amount: 5, Choice: health.ReplaceTemporary}})
		run(StarterLifeChange{Damage: &StarterDamage{Amount: 3}})
		if d.Starter.CurrentHP != hp || d.Starter.TemporaryHP != 2 {
			t.Fatal(d.Starter)
		}
		run(StarterLifeChange{Damage: &StarterDamage{Amount: hp + 2}})
		if d.Starter.CurrentHP != 0 || d.Starter.Conditions.Status != health.UnstableLife {
			t.Fatal(d.Starter)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 0)
		if err != nil {
			t.Fatal(err)
		}
		save := StarterLifeChange{DeathSave: &StarterDeathSave{Request: roll.Request{D20: true}, Faces: roll.Faces{D20: []int{1}}}}
		run(save)
		if d.Starter.Conditions.Failures != 2 || d.Starter.LastDeathSave.Result.Natural != 1 {
			t.Fatal(d.Starter)
		}
		if _, err := ApplyStarterLife(d, save); err == nil {
			t.Fatal("duplicate death save in one turn")
		}
		d, err = StartStarterTurn(d, 2, "enemy", 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ApplyStarterLife(d, save); err == nil {
			t.Fatal("death save on other turn")
		}
		d, err = StartStarterTurn(d, 3, d.ID, 0)
		if err != nil {
			t.Fatal(err)
		}
		save.DeathSave.Faces.D20[0] = 20
		run(save)
		save.DeathSave.Faces.D20[0] = 1
		if d.Starter.Conditions.Status != health.ActiveLife || d.Starter.CurrentHP != 1 || d.Starter.Conditions.Failures != 0 || d.Starter.LastDeathSave.Input.Faces.D20[0] != 20 {
			t.Fatal(d.Starter)
		}
		b, err := EncodeDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		restored, err := DecodeDocument(b)
		if err != nil || !reflect.DeepEqual(restored, d) {
			t.Fatal(restored, err)
		}
		restored.Starter.LastDeathSave.Result.Total++
		if _, err := EncodeDocument(restored); err == nil {
			t.Fatal("forged death save record accepted")
		}
		run(StarterLifeChange{Damage: &StarterDamage{Amount: hp + 1}})
		if d.Starter.Conditions.Status != health.TerminalLife {
			t.Fatal(d.Starter)
		}
		one := int64(1)
		if _, err := ApplyStarterLife(d, StarterLifeChange{Healing: &one}); err == nil {
			t.Fatal("terminal ordinary healing accepted")
		}
	}
}
