package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestTacticalShiftSecondWindAtomic(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		d.Draft.Progression.Steps = append(d.Draft.Progression.Steps,
			BuilderLevel{ClassID: "fighter", HPMode: health.Fixed},
			BuilderLevel{ClassID: "fighter", HPMode: health.Fixed, SubclassID: "champion"},
			BuilderLevel{ClassID: "fighter", HPMode: health.Fixed, ASI: []BuilderIncrease{{Stat: effect.WIS, Amount: 2}}},
			BuilderLevel{ClassID: "fighter", HPMode: health.Fixed},
		)
		d, err := InitializeStarterDocument(d)
		if err != nil {
			t.Fatal(edition, err)
		}
		d, err = ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		d, err = ApplyStarterManualHP(d, d.Starter.CurrentHP-10)
		if err != nil {
			t.Fatal(err)
		}
		s, err := ProjectStarterSheet(d, 1)
		if err != nil {
			t.Fatal(err)
		}
		limit := s.TacticalShiftLimit
		if edition == ruleset.DnD2014 {
			if limit != 0 {
				t.Fatal("legacy shift")
			}
			if _, err := ApplyStarterSecondWindWithShift(d, 5, true, 1); err == nil {
				t.Fatal("legacy shift accepted")
			}
			continue
		}
		if limit <= 0 {
			t.Fatal("missing shift")
		}
		if _, err := ApplyStarterSecondWindWithShift(d, 5, true, limit+1); err == nil {
			t.Fatal("over-limit shift accepted")
		}
		next, err := ApplyStarterSecondWindWithShift(d, 5, true, limit)
		if err != nil {
			t.Fatal(err)
		}
		if next.Starter.CurrentHP != d.Starter.CurrentHP+10 || next.Starter.Remaining[progression.SecondWindPoolID] != d.Starter.Remaining[progression.SecondWindPoolID]-1 || next.Starter.Turn.BonusAvailable || !d.Starter.Turn.BonusAvailable {
			t.Fatal("second wind transaction")
		}
		b, err := EncodeDocument(next)
		if err != nil {
			t.Fatal(err)
		}
		next, err = DecodeDocument(b)
		if err != nil {
			t.Fatal(err)
		}
		f := next.Starter.RollHistory[len(next.Starter.RollHistory)-1].Free
		if f.CatalogAbilityID != "fighter-tactical-shift" || f.Result.Total != int64(limit) {
			t.Fatal("missing movement evidence")
		}
		if _, err := ApplyStarterSecondWindWithShift(next, 5, true, 1); err == nil {
			t.Fatal("second bonus action accepted")
		}
	}
}
