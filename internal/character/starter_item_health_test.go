package character

import (
	"fmt"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterItemConstitutionAndHealth(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d, err := InitializeStarterDocument(completeStarterDocument(t, edition))
			if err != nil {
				t.Fatal(err)
			}
			project := func() StarterSession {
				t.Helper()
				v, err := ProjectStarterDocument(d)
				if err != nil {
					t.Fatal(err)
				}
				return v.Build.Preview.Starter
			}
			apply := func(c StarterInventoryChange, id string) {
				t.Helper()
				next, err := ApplyStarterInventory(d, c, id)
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			base := project()
			id := fmt.Sprintf("acquired:%064x", 1)
			apply(StarterInventoryChange{Custom: &StarterCustomItemChange{Name: "Health charm", Modifiers: []StarterItemModifier{
				{Target: "con", Amount: 2},
				{Target: "maximum_hp", Amount: 2, PerLevel: 1},
			}}}, id)
			apply(StarterInventoryChange{ActivateMagic: &id}, "")
			active := project()
			if active.Session.HP.Maximum != base.Session.HP.Maximum+4 || active.Session.HP.Current != base.Session.HP.Current ||
				active.Session.ConstitutionModifier != base.Session.ConstitutionModifier+1 ||
				active.Preview.Snapshot.HP.Levels[0].ConstitutionDelta != base.Preview.Snapshot.HP.Levels[0].ConstitutionDelta+1 {
				t.Fatal("activation must recalculate maximum but not heal", active.Session.HP)
			}
			d, err = ApplyStarterSecondWind(d, 10, true)
			if err != nil {
				t.Fatal("healing with effective maximum", err)
			}
			if got := project().Session.HP; got.Current != got.Maximum {
				t.Fatal("healing did not use effective maximum", got)
			}
			d, err = ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.LongRest}, 1, 28800)
			if err != nil {
				t.Fatal("rest with active health item", err)
			}
			step := BuilderLevel{ClassID: "fighter", HPMode: health.Fixed}
			plan, err := ProjectStarterAdvancementPlan(d, step)
			if err != nil {
				t.Fatal(err)
			}
			mode := health.PreserveMissing
			policies := StarterAdvancementPolicies{Resize: ResizePolicies{HP: &mode, Resources: map[string]resource.ResizeMode{}}, NewRemaining: map[string]int64{}}
			for _, pool := range plan.Pools {
				if pool.Before != nil {
					policies.Resize.Resources[pool.ID] = resource.PreserveSpent
				} else {
					policies.NewRemaining[pool.ID] = int64(pool.After)
				}
			}
			d, err = ApplyStarterAdvancement(d, StarterLevelChange{Level: step, Policies: policies})
			if err != nil {
				t.Fatal("advancement with active health item", err)
			}
			permanent, err := PreviewBuilderDraft(*d.Draft)
			if err != nil {
				t.Fatal(err)
			}
			want := permanent.Starter.Session.HP.Maximum
			if got := project().Session.HP; got.Maximum != want+6 || got.Maximum != int64(plan.HPAfter) || got.Current != got.Maximum {
				t.Fatal("effective level-up differs from preview", got, want, plan)
			}
			apply(StarterInventoryChange{DeactivateMagic: &id}, "")
			if got := project().Session.HP; got.Maximum != want || got.Current != want {
				t.Fatal("deactivation must clamp current HP", got)
			}
			apply(StarterInventoryChange{ActivateMagic: &id}, "")
			if got := project().Session.HP; got.Maximum != want+6 || got.Current != want {
				t.Fatal("reactivation unexpectedly healed", got)
			}
			apply(StarterInventoryChange{Remove: &StarterItemRemoval{InstanceID: id, Quantity: 1}}, "")
			if got := project().Session.HP; got.Maximum != want || got.Current != want {
				t.Fatal("removal left runtime health changes", got)
			}
			amulet := fmt.Sprintf("acquired:%064x", 2)
			apply(StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: "amulet-of-health", Quantity: 1}}, amulet)
			if _, err := ApplyStarterInventory(d, StarterInventoryChange{ActivateMagic: &amulet}, ""); err == nil {
				t.Fatal("amulet activated before attunement")
			}
			apply(StarterInventoryChange{Attune: &amulet}, "")
			apply(StarterInventoryChange{ActivateMagic: &amulet}, "")
			amuletCon := max(19, permanent.Starter.Preview.Snapshot.Abilities.Scores.CON)
			modifier, err := ability.Modifier(amuletCon)
			if err != nil {
				t.Fatal(err)
			}
			bonus := int64(modifier) - permanent.Starter.Session.ConstitutionModifier
			if got := project(); got.Preview.Snapshot.Abilities.Scores.CON != amuletCon || got.Session.HP.Maximum != want+2*bonus || got.Session.HP.Current != want {
				t.Fatal("amulet did not use shared health calculation", got.Session.HP)
			}
			apply(StarterInventoryChange{Unattune: &amulet}, "")
			if got := project().Session.HP; got.Maximum != want || got.Current != want {
				t.Fatal("amulet effect survived release", got)
			}
		})
	}
}
