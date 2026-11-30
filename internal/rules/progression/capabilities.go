package progression

import (
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const SecondWindPoolID = "class:fighter:second-wind"

type SecondWindSpec struct {
	PoolID string
	Sides  int
	Bonus  int
}

// Capabilities contains the supported fixed class grants and initial pool
// templates. Initial balances are for creation only, never for loading.
type Capabilities struct {
	Training         []TrainingGrant
	SavingThrows     []check.Stat
	InitialHitDice   []rest.HitDicePool
	InitialResources []resource.Recoverable
	SecondWind       *SecondWindSpec
}

func deriveCapabilities(r Result) Capabilities {
	out := Capabilities{Training: classTraining(r), InitialResources: magic.InitialPools(r.Slots)}
	if r.Classes[0].ClassID == "fighter" {
		out.SavingThrows = []check.Stat{check.STR, check.CON}
	} else {
		out.SavingThrows = []check.Stat{check.INT, check.WIS}
	}
	for _, c := range r.Classes {
		sides := 6
		if c.ClassID == "fighter" {
			sides = 10
		}
		capacity := int64(c.Level)
		out.InitialHitDice = append(out.InitialHitDice, rest.HitDicePool{
			Pool: resource.Pool{
				Definition: resource.Definition{ID: "hit-dice:" + c.ClassID, SourceID: c.ClassID, Name: "Hit Dice: " + c.ClassID, Kind: resource.HitDie},
				State:      resource.State{Capacity: capacity, Remaining: capacity},
			},
			Sides: sides,
		})
		if c.ClassID != "fighter" {
			continue
		}
		capacity = 1
		short := resource.RecoveryRule{Event: resource.ShortRest, Mode: resource.FullRecovery}
		if r.Profile.Edition == ruleset.DnD2024 {
			capacity = 2
			if c.Level >= 10 {
				capacity = 4
			} else if c.Level >= 4 {
				capacity = 3
			}
			short = resource.RecoveryRule{Event: resource.ShortRest, Mode: resource.FixedRecovery, Amount: 1}
		}
		out.InitialResources = append(out.InitialResources, resource.Recoverable{
			Pool: resource.Pool{
				Definition: resource.Definition{ID: SecondWindPoolID, SourceID: "fighter", Name: "Second Wind", Kind: resource.ClassFeature},
				State:      resource.State{Capacity: capacity, Remaining: capacity},
			},
			Rules: []resource.RecoveryRule{short, {Event: resource.LongRest, Mode: resource.FullRecovery}},
		})
		out.SecondWind = &SecondWindSpec{PoolID: SecondWindPoolID, Sides: 10, Bonus: c.Level}
	}
	return out
}
