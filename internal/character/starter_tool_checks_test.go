package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
)

func TestToolProficiencyDoesNotStack(t *testing.T) {
	for _, rank := range []int64{0, 2, 4, 8} {
		base := check.Result{Total: 3 + rank, Contributions: []check.Contribution{{ID: "ability", Value: 3}, {ID: "proficiency", Value: rank}}}
		got := starterApplyToolProficiency(base, 4, "smiths-tools", true)
		if got.Total != 3+max(4, rank) || got.Advantage != (rank >= 4) || base.Contributions[1].Value != rank {
			t.Fatal(rank, got)
		}
		legacy := starterApplyToolProficiency(base, 4, "smiths-tools", false)
		if legacy.Advantage || legacy.Total != got.Total {
			t.Fatal("legacy tool rule", legacy)
		}
	}
}

func TestToolExpertiseDoesNotStack(t *testing.T) {
	for _, rank := range []int64{0, 2, 4, 8} {
		base := check.Result{Total: 3 + rank, Contributions: []check.Contribution{{ID: "ability", Value: 3}, {ID: "proficiency", Value: rank}}}
		got := starterApplyToolProficiency(base, 8, "thieves-tools", false)
		if got.Total != 11 || got.Advantage || got.Contributions[1].Value != 8 || base.Contributions[1].Value != rank {
			t.Fatal(rank, got)
		}
	}
}
