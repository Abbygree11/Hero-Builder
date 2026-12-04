package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterMovementConditionChanges(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := scrollWizard(t, edition)
			must := func(next Document, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			move := func(distance int) {
				t.Helper()
				must(ApplyStarterManualSpend(d, StarterManualSpend{Cost: action.Move, Distance: distance, Confirmed: true}))
			}
			rest := func(want int) {
				t.Helper()
				if got := d.Starter.Turn.MovementRemaining; got != want {
					t.Fatalf("remaining movement = %d, want %d", got, want)
				}
			}
			condition := func(id string, enabled bool) {
				t.Helper()
				must(SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: id, Enabled: enabled}))
			}
			for i := 1; i <= 2; i++ {
				id := fmt.Sprintf("acquired:%064x", i)
				must(ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: starterScrollCatalogID, ItemID: "longstrider", Quantity: 1}}, id))
			}
			cast := func(index int) {
				t.Helper()
				id := fmt.Sprintf("acquired:%064x", index)
				must(ApplyStarterInventory(d, StarterInventoryChange{CastScroll: &StarterScrollUse{InstanceID: id, ClassID: "wizard", Self: true}}, ""))
			}
			must(ApplyStarterTracking(d, action.Tracked))
			must(StartStarterTurn(d, 1, d.ID, 30))
			move(20)
			cast(1)
			rest(20)
			move(15)
			condition("grappled", true)
			condition("restrained", true)
			rest(0)
			condition("grappled", false)
			rest(0)
			condition("restrained", false)
			rest(5)
			must(AdvanceStarterTime(d, d.Starter.Lifecycle.Sequence+1, 3600))
			rest(0)
			must(StartStarterTurn(d, 2, d.ID, 30))
			cast(2)
			rest(40)
			must(EndStarterSpellEffect(d, "spell:self:longstrider"))
			rest(30)
			condition("poisoned", true)
			condition("restrained", true)
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "dex", Faces: &roll.Faces{D20: []int{15, 3}}}, nil))
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.AbilityCheck, ID: "int", Faces: &roll.Faces{D20: []int{15, 4}}}, nil))
			for _, entry := range d.Starter.RollHistory {
				if !entry.Free.Result.Disadvantage || entry.Free.Result.Natural > 4 {
					t.Fatal("condition disadvantage not applied to roll", entry)
				}
			}
			must(ApplyStarterCheckRoll(d, StarterCheckRoll{Kind: check.SavingThrow, ID: "con", Faces: &roll.Faces{D20: []int{15}}}, nil))
			if d.Starter.RollHistory[2].Free.Result.Disadvantage {
				t.Fatal("condition disadvantaged unrelated save")
			}
		})
	}
}

func TestClassMovementScalingAndEquipment(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		d.Starter = &StarterState{}
		for _, tc := range []struct {
			level int
			want  int
		}{{1, 0}, {2, 10}, {5, 10}, {6, 15}, {10, 20}, {14, 25}, {18, 30}, {20, 30}} {
			d.Draft.Progression.Steps = make([]BuilderLevel, tc.level)
			for i := range d.Draft.Progression.Steps {
				d.Draft.Progression.Steps[i].ClassID = "monk"
			}
			if got := starterClassMovementBonus(d); got != tc.want {
				t.Fatal("monk speed", tc, got)
			}
			d.Starter.ShieldID = "shield"
			if got := starterClassMovementBonus(d); got != 0 {
				t.Fatal("shield speed", got)
			}
			d.Starter.ShieldID = ""
		}
		d.Draft.Progression.Steps = nil
		for i := 0; i < 5; i++ {
			d.Draft.Progression.Steps = append(d.Draft.Progression.Steps, BuilderLevel{ClassID: "barbarian"})
		}
		for i := 0; i < 6; i++ {
			d.Draft.Progression.Steps = append(d.Draft.Progression.Steps, BuilderLevel{ClassID: "ranger"})
		}
		want := 10
		if edition == ruleset.DnD2024 {
			want = 20
		}
		if got := starterClassMovementBonus(d); got != want {
			t.Fatal("class speed combination", got, want)
		}
		d.Starter.Movement = &StarterMovement{Base: 30, Spent: 5, DashBase: 30, DashCount: 1}
		d.Starter.Conditions.Status = health.ActiveLife
		if got := starterRemainingMovement(d); got != 55+2*want {
			t.Fatal("class speed and dash", got)
		}
	}
}

func TestStarterMovementExhaustionLedger(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		level   int
		first   int
		dashed  int
	}{{ruleset.DnD2014, 2, 15, 20}, {ruleset.DnD2024, 2, 20, 30}} {
		d := scrollWizard(t, tc.edition)
		baseSheet, err := ProjectStarterSheet(d, 1)
		if err != nil || baseSheet.EffectiveSpeed == nil {
			t.Fatal("base speed", tc, err)
		}
		base := int(*baseSheet.EffectiveSpeed)
		d, err = SetStarterExhaustion(d, tc.level)
		if err != nil {
			t.Fatal(err)
		}
		wantSpeed := max(0, base-10)
		if tc.edition == ruleset.DnD2014 {
			wantSpeed = base / 2
		}
		sheet, err := ProjectStarterSheet(d, 1)
		if err != nil || sheet.MovementBeforeExhaustion == nil || sheet.EffectiveSpeed == nil || int(*sheet.MovementBeforeExhaustion) != base || int(*sheet.EffectiveSpeed) != wantSpeed {
			t.Fatal("sheet speed", tc, base, wantSpeed, err)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 30)
		if err != nil || d.Starter.Turn.MovementRemaining != tc.first {
			t.Fatal("start speed", tc, err)
		}
		d, err = ApplyStarterManualSpend(d, StarterManualSpend{Cost: action.Move, Distance: 10, Confirmed: true})
		if err != nil {
			t.Fatal(err)
		}
		d.Starter.Movement.DashBase, d.Starter.Movement.DashCount = 30, 1
		reconcileStarterMovement(d)
		if d.Starter.Turn.MovementRemaining != tc.dashed {
			t.Fatal("dash speed", tc, d.Starter.Turn.MovementRemaining)
		}
		d.Starter.Conditions.Exhaustion = 0
		reconcileStarterMovement(d)
		if d.Starter.Turn.MovementRemaining != 50 {
			t.Fatal("spent movement must not be reduced or refunded")
		}
	}
}
