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
