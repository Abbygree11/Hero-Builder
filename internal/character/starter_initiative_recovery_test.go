package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestInitiativeResourceMinimum(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		classID string
		level   int
		remain  int64
		use     bool
		want    int64
	}{
		{ruleset.DnD2014, "bard", 19, 0, false, 0},
		{ruleset.DnD2014, "bard", 20, 0, false, 1},
		{ruleset.DnD2014, "bard", 20, 1, false, 0},
		{ruleset.DnD2024, "bard", 18, 1, false, 2},
		{ruleset.DnD2014, "monk", 20, 0, false, 4},
		{ruleset.DnD2014, "monk", 20, 1, false, 0},
		{ruleset.DnD2024, "monk", 15, 2, false, 4},
		{ruleset.DnD2024, "monk", 15, 0, true, 0},
	} {
		if got := starterInitiativeMinimum(ruleset.Ref{Edition: tc.edition}, tc.classID, tc.level, tc.remain, tc.use); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestPersistentRageRefillsCanonicalPoolOnce(t *testing.T) {
	const rage = "class:barbarian:rage"
	const feature = "class:barbarian:persistent-rage"
	p := ruleset.Ref{Edition: ruleset.DnD2024}
	capacity := map[string]int64{rage: 5, feature: 1}
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		for _, level := range []int{14, 15} {
			s := &StarterState{Remaining: map[string]int64{rage: 2, feature: 1}}
			p.Edition = edition
			err := starterRecoverPersistentRage(p, level, s, capacity)
			if edition == ruleset.DnD2024 && level == 15 {
				if err != nil || s.Remaining[rage] != 5 || s.Remaining[feature] != 0 || starterRageActive(s) {
					t.Fatal("refill", err)
				}
				s.Remaining[rage] = 1
				if err := starterRecoverPersistentRage(p, level, s, capacity); err == nil || s.Remaining[rage] != 1 {
					t.Fatal("repeat refill accepted")
				}
			} else if err == nil || s.Remaining[rage] != 2 || s.Remaining[feature] != 1 {
				t.Fatal("wrong edition or early use", edition, level)
			}
		}
	}
}
