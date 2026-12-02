package character

import "github.com/Abbygree11/Hero-Builder/internal/rules/origin"

// Standard carrying capacity, with known permanent size grants and
// Powerful Build. Current supported origins are Small or Medium; temporary
// transformation size, magical containers and optional 2014 encumbrance
// require their own state. The wallet stores CP value, not coin count.
func starterCarryCapacity(p ProgressionPreview) int64 {
	size := "medium"
	powerful := false
	for _, e := range p.Origin.Entitlements {
		if e.Grant.Kind == origin.Size {
			size = e.Grant.Target
		}
		if e.Grant.Kind == origin.Feature && e.Grant.Target == "powerful-build" {
			powerful = true
		}
	}
	return carryingCapacityMilliLB(p.Snapshot.Abilities.Scores.STR, size, powerful)
}

func carryingCapacityMilliLB(strength int, size string, powerful bool) int64 {
	rank := 2
	switch size {
	case "tiny":
		rank = 0
	case "small":
		rank = 1
	case "large":
		rank = 3
	case "huge":
		rank = 4
	case "gargantuan":
		rank = 5
	}
	if powerful {
		rank = min(rank+1, 5)
	}
	base := int64(strength) * 15000
	if rank == 0 {
		return base / 2
	}
	if rank > 2 {
		return base << (rank - 2)
	}
	return base
}
