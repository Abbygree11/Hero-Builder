package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestRageWeaponBonusByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		for _, tc := range []struct {
			level int
			want  int
		}{{1, 2}, {8, 2}, {9, 3}, {15, 3}, {16, 4}} {
			if got := starterRageWeaponBonus(d.Profile, true, tc.level, check.STR, true); got != tc.want {
				t.Fatal("rage damage", got, tc)
			}
			want := 0
			if edition == ruleset.DnD2024 {
				want = tc.want
			}
			if got := starterRageWeaponBonus(d.Profile, true, tc.level, check.STR, false); got != want {
				t.Fatal("ranged strength rage", got, tc)
			}
			if starterRageWeaponBonus(d.Profile, true, tc.level, check.DEX, true) != 0 || starterRageWeaponBonus(d.Profile, false, tc.level, check.STR, true) != 0 {
				t.Fatal("rage bonus leaked")
			}
		}
	}
}
