package progression

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const SecondWindPoolID = "class:fighter:second-wind"
const ActionSurgePoolID = "class:fighter:action-surge"
const IndomitablePoolID = "class:fighter:indomitable"
const BoonFatePoolID = "feat:boon-of-fate"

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
	if slices.Contains(r.Feats, "boon-of-fate") {
		out.InitialResources = append(out.InitialResources, resource.Recoverable{
			Pool: resource.Pool{
				Definition: resource.Definition{ID: BoonFatePoolID, SourceID: "boon-of-fate", Name: "Boon of Fate", Kind: resource.Custom},
				State:      resource.State{Capacity: 1, Remaining: 1},
			},
			Rules: []resource.RecoveryRule{{Event: resource.ShortRest, Mode: resource.FullRecovery}, {Event: resource.LongRest, Mode: resource.FullRecovery}},
		})
	}
	for _, a := range r.MagicInitiates {
		out.InitialResources = append(out.InitialResources, resource.Recoverable{
			Pool: resource.Pool{
				Definition: resource.Definition{ID: a.PoolID, SourceID: "magic-initiate-" + a.List, Name: "Magic Initiate (" + a.List + ")", Kind: resource.Custom},
				State:      resource.State{Capacity: 1, Remaining: 1},
			},
			Rules: []resource.RecoveryRule{{Event: resource.LongRest, Mode: resource.FullRecovery}},
		})
	}
	out.SavingThrows = initialSavingThrows(r.Classes[0].ClassID)
	grantSave := func(stat check.Stat) {
		if !slices.Contains(out.SavingThrows, stat) {
			out.SavingThrows = append(out.SavingThrows, stat)
		}
	}
	defs, _ := StarterClasses(r.Profile, "srd-progression", "v1")
	for _, c := range r.Classes {
		if c.ClassID == "monk" && c.Level >= 14 {
			for _, stat := range []check.Stat{check.STR, check.DEX, check.CON, check.INT, check.WIS, check.CHA} {
				grantSave(stat)
			}
		}
		if c.ClassID == "rogue" && c.Level >= 15 {
			grantSave(check.WIS)
			if r.Profile.Edition == ruleset.DnD2024 {
				grantSave(check.CHA)
			}
		}
		sides := 0
		for _, d := range defs {
			if d.ID == c.ClassID {
				sides = d.HitDie
				break
			}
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
			out.InitialResources = append(out.InitialResources, expandedClassPools(r, c)...)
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
		if c.Level >= 9 {
			uses := int64(1)
			if c.Level >= 17 {
				uses = 3
			} else if c.Level >= 13 {
				uses = 2
			}
			out.InitialResources = append(out.InitialResources, resource.Recoverable{
				Pool: resource.Pool{
					Definition: resource.Definition{ID: IndomitablePoolID, SourceID: "fighter", Name: "Indomitable", Kind: resource.ClassFeature},
					State:      resource.State{Capacity: uses, Remaining: uses},
				},
				Rules: []resource.RecoveryRule{{Event: resource.LongRest, Mode: resource.FullRecovery}},
			})
		}
		if c.Level >= 2 {
			uses := int64(1)
			if c.Level >= 17 {
				uses = 2
			}
			out.InitialResources = append(out.InitialResources, resource.Recoverable{
				Pool: resource.Pool{
					Definition: resource.Definition{ID: ActionSurgePoolID, SourceID: "fighter", Name: "Action Surge", Kind: resource.ClassFeature},
					State:      resource.State{Capacity: uses, Remaining: uses},
				},
				Rules: []resource.RecoveryRule{{Event: resource.ShortRest, Mode: resource.FullRecovery}, {Event: resource.LongRest, Mode: resource.FullRecovery}},
			})
		}
	}
	return out
}
