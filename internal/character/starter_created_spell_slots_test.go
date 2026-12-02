package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testStarterCreatedSpellSlots(t *testing.T, d Document) {
	t.Helper()
	const ordinary = "magic:slot:1"
	const extra = "magic:created-slot:1"
	use := StarterCatalogAbilityUse{ID: "sorcerer-create-slot", SlotLevel: 1}
	if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: use.ID, SlotLevel: 2}, nil); err == nil {
		t.Fatal("sorcerer level 2 created a second-level slot")
	}
	tracked, err := ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	tracked, err = StartStarterTurn(tracked, 1, tracked.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	tracked, err = ApplyStarterCatalogAbility(tracked, use, nil)
	if err != nil || tracked.Starter.Turn.BonusAvailable || tracked.Starter.CreatedSpellSlots[1] != 1 {
		t.Fatal("slot creation must consume a bonus action", err)
	}

	created, err := ApplyStarterCatalogAbility(d, use, nil)
	if err != nil {
		t.Fatal(err)
	}
	if created.Starter.Remaining[ordinary] != d.Starter.Remaining[ordinary] ||
		created.Starter.Remaining[starterSorceryPointPool] != 0 || created.Starter.CreatedSpellSlots[1] != 1 {
		t.Fatal("creation must preserve the full ordinary slot pool and spend two points")
	}
	b, err := EncodeDocument(created)
	if err != nil {
		t.Fatal(err)
	}
	created, err = DecodeDocument(b)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := EncodeSavedStarterBuild(created.savedStarter())
	if err != nil {
		t.Fatal(err)
	}
	saved, err := DecodeSavedStarterBuild(wire)
	if err != nil || saved.createdSlots[1] != 1 {
		t.Fatal("casting checkpoint lost the created slot", err)
	}
	short, err := ApplyStarterRest(created, ConfirmedStarterRest{Event: resource.ShortRest}, created.Starter.Lifecycle.Sequence+1, 3600)
	if err != nil || short.Starter.CreatedSpellSlots[1] != 1 {
		t.Fatal("short rest must retain created slots", err)
	}
	sheet, err := ProjectStarterSheet(short, 1)
	if err != nil || len(sheet.CreatedSpellSlots) != 1 || sheet.CreatedSpellSlots[0].Count != 1 {
		t.Fatal("created slot missing from the sheet", err)
	}
	var accessID, featAccessID string
	for _, spell := range sheet.Spells {
		if spell.Level != 1 || spell.Timing != magic.Action {
			continue
		}
		for _, mode := range spell.Modes {
			for _, opt := range mode.Options {
				if opt.PoolID == extra && opt.Remaining == 1 {
					if mode.Source == magic.ClassSource {
						accessID = mode.AccessID
					} else if spell.ID == "bless" {
						featAccessID = mode.AccessID
					}
				}
			}
		}
	}
	if accessID == "" {
		t.Fatal("no created slot option for an acquired spell")
	}
	spent, err := ApplyStarterCast(short, accessID, extra, action.Gate{Eligible: true})
	if err != nil || len(spent.Starter.CreatedSpellSlots) != 0 || spent.Starter.Remaining[ordinary] != short.Starter.Remaining[ordinary] {
		t.Fatal("casting must spend the selected created slot only", err)
	}
	if _, err := ApplyStarterCast(spent, accessID, extra, action.Gate{Eligible: true}); err == nil {
		t.Fatal("an expended created slot cannot be cast again")
	}
	if d.Profile.Edition == ruleset.DnD2024 {
		feat, err := ApplyStarterCast(short, featAccessID, extra, action.Gate{Eligible: true})
		if featAccessID == "" || err != nil || len(feat.Starter.CreatedSpellSlots) != 0 ||
			feat.Starter.Remaining[MagicInitiatePoolID] != short.Starter.Remaining[MagicInitiatePoolID] {
			t.Fatal("Magic Initiate should spend a created slot without using its free cast", err)
		}
	}
	converted, err := ApplyStarterCatalogAbility(short, StarterCatalogAbilityUse{ID: "sorcerer-slot-to-points", SlotPoolID: extra}, nil)
	if err != nil || len(converted.Starter.CreatedSpellSlots) != 0 || converted.Starter.Remaining[starterSorceryPointPool] != 1 {
		t.Fatal("converting a created slot must spend it and restore one point", err)
	}
	long, err := ApplyStarterRest(short, ConfirmedStarterRest{Event: resource.LongRest}, short.Starter.Lifecycle.Sequence+1, 28800)
	if err != nil || len(long.Starter.CreatedSpellSlots) != 0 || long.Starter.Remaining[ordinary] != d.Starter.Remaining[ordinary] ||
		long.Starter.Remaining[starterSorceryPointPool] != d.Starter.Remaining[starterSorceryPointPool] {
		t.Fatal("long rest must remove the extra slot and apply normal resource recovery", err)
	}
}

func TestSorcerySlotCreationEditionThresholds(t *testing.T) {
	old := ruleset.Ref{Edition: ruleset.DnD2014}
	modern := ruleset.Ref{Edition: ruleset.DnD2024}
	if magic.SorcerySlotCost(old, 7, 5) != 7 || magic.SorcerySlotCost(modern, 7, 5) != 0 ||
		magic.SorcerySlotCost(modern, 9, 5) != 7 || magic.SorcerySlotCost(old, 20, 6) != 0 {
		t.Fatal("incorrect edition-specific Flexible Casting thresholds")
	}
}
