package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testStarterInventory(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "inventory-" + string(edition)
		d := completeApplicationDraft(edition)
		p := d.Progression.Profile
		if _, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d); err != nil {
			t.Fatal(err)
		}
		initial, err := s.ExecuteStarterForVerification(ctx, "owner", id, StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: p, Kind: InitializeStarter})
		if err != nil {
			t.Fatal(err)
		}
		buy := StarterInventoryCommand{OperationID: "buy", ExpectedRevision: 2, Profile: p, Change: character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-starter-gear", ItemID: "chain-mail", Quantity: 1, TotalCP: 7500}}}
		r, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, buy)
		if err != nil || r.Revision != 3 || r.Document.Starter.CoinsCP != initial.Document.Starter.CoinsCP-7500 || len(r.Document.Starter.Items) != len(initial.Document.Starter.Items)+1 {
			t.Fatal(r, err)
		}
		armorID := r.Document.Starter.Items[len(r.Document.Starter.Items)-1].ID
		if replay, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, buy); err != nil || !reflect.DeepEqual(replay, r) {
			t.Fatal(replay, err)
		}
		equip := StarterInventoryCommand{OperationID: "equip", ExpectedRevision: 3, Profile: p, Change: character.StarterInventoryChange{Equip: &character.StarterEquipmentSelection{ArmorID: armorID}}}
		r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, equip)
		if err != nil {
			t.Fatal(err)
		}
		v, err := character.ProjectStarterDocument(r.Document)
		if err != nil || v.AC.AC != 17 {
			t.Fatal(v, err)
		}
		bad := buy
		bad.OperationID, bad.ExpectedRevision = "too-expensive", 4
		bad.Change.Acquire = &character.StarterItemAcquisition{CatalogID: "srd-weapons", ItemID: "longsword", Quantity: 1, TotalCP: r.Document.Starter.CoinsCP + 1}
		if _, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, bad); !errors.Is(err, ErrInvalid) {
			t.Fatal(err)
		}
		remove := StarterInventoryCommand{OperationID: "remove", ExpectedRevision: 4, Profile: p, Change: character.StarterInventoryChange{Remove: &character.StarterItemRemoval{InstanceID: armorID, Quantity: 1}}}
		if _, err := s.ExecuteStarterInventoryForVerification(ctx, "other", id, remove); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, remove)
		if err != nil || r.Document.Starter.ArmorID != "" || r.Document.Starter.CoinsCP != initial.Document.Starter.CoinsCP-7500 || !reflect.DeepEqual(r.Document.Starter.Items, initial.Document.Starter.Items) {
			t.Fatal(r, err)
		}
		ammo := StarterInventoryCommand{OperationID: "ammo", ExpectedRevision: 5, Profile: p, Change: character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-ammunition", ItemID: "arrow", Quantity: 20, TotalCP: 100}}}
		r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, ammo)
		if err != nil {
			t.Fatal(err)
		}
		ammoID := r.Document.Starter.Items[len(r.Document.Starter.Items)-1].ID
		spend := StarterInventoryCommand{OperationID: "spend-ammo", ExpectedRevision: 6, Profile: p, Change: character.StarterInventoryChange{Remove: &character.StarterItemRemoval{InstanceID: ammoID, Quantity: 2}}}
		r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, spend)
		if err != nil || r.Document.Starter.Items[len(r.Document.Starter.Items)-1].Quantity != 18 {
			t.Fatal(r, err)
		}
		if _, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, buy); err != nil {
			t.Fatal(err)
		}
		current, err := s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(current, r) {
			t.Fatal(current, err)
		}
		beforeAC, err := character.ProjectStarterDocument(r.Document)
		if err != nil {
			t.Fatal(err)
		}
		cloak := StarterInventoryCommand{OperationID: "magic-cloak", ExpectedRevision: r.Revision, Profile: p, Change: character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: "cloak-of-protection", Quantity: 1}}}
		r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, cloak)
		if err != nil {
			t.Fatal(err)
		}
		owned := r.Document.Starter.Items[len(r.Document.Starter.Items)-1]
		if owned.Origin.ID != "cloak-of-protection" || !owned.Details.RequiresAttunement || owned.Details.Rarity != "Uncommon" {
			t.Fatal(owned)
		}
		afterAC, err := character.ProjectStarterDocument(r.Document)
		if err != nil || afterAC.AC.AC != beforeAC.AC.AC {
			t.Fatal("manual magic item must not silently grant AC", afterAC, err)
		}
		wrongOrb := "dragon-orb"
		if edition == ruleset.DnD2024 {
			wrongOrb = "orb-of-dragonkind"
		}
		badMagic := StarterInventoryCommand{OperationID: "foreign-artifact", ExpectedRevision: r.Revision, Profile: p, Change: character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: wrongOrb, Quantity: 1}}}
		if _, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, badMagic); !errors.Is(err, ErrInvalid) {
			t.Fatal("foreign edition artifact accepted", err)
		}
		current, err = s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(current, r) {
			t.Fatal("magic item round trip", current, err)
		}
		apply := func(op string, change character.StarterInventoryChange) (Result, error) {
			return s.ExecuteStarterInventoryForVerification(ctx, "owner", id, StarterInventoryCommand{OperationID: op, ExpectedRevision: r.Revision, Profile: p, Change: change})
		}
		ids := []string{owned.ID}
		for _, name := range []string{"ring-of-protection", "boots-of-speed", "amulet-of-health", "cloak-of-protection"} {
			next, err := apply("grant-"+name, character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: name, Quantity: 1}})
			if err != nil {
				t.Fatal(err)
			}
			r = next
			ids = append(ids, r.Document.Starter.Items[len(r.Document.Starter.Items)-1].ID)
		}
		for i, itemID := range ids[:3] {
			next, err := apply([]string{"attune-cloak", "attune-ring", "attune-boots"}[i], character.StarterInventoryChange{Attune: &itemID})
			if err != nil {
				t.Fatal(err)
			}
			r = next
		}
		if _, err := apply("fourth-attunement", character.StarterInventoryChange{Attune: &ids[3]}); !errors.Is(err, ErrInvalid) {
			t.Fatal("fourth item accepted", err)
		}
		r, err = apply("release", character.StarterInventoryChange{Unattune: &ids[1]})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := apply("duplicate-attunement", character.StarterInventoryChange{Attune: &ids[4]}); !errors.Is(err, ErrInvalid) {
			t.Fatal("same item type accepted", err)
		}
		r, err = apply("third-attunement", character.StarterInventoryChange{Attune: &ids[3]})
		if err != nil {
			t.Fatal(err)
		}
		r, err = apply("remove-attuned", character.StarterInventoryChange{Remove: &character.StarterItemRemoval{InstanceID: ids[0], Quantity: 1}})
		if err != nil || !reflect.DeepEqual(r.Document.Starter.AttunedItemIDs, []string{ids[2], ids[3]}) {
			t.Fatal(r, err)
		}
		current, err = s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(current, r) {
			t.Fatal("attunement round trip", current, err)
		}
		sheet, err := character.ProjectStarterSheet(r.Document, r.Revision)
		if err != nil || len(sheet.AttunedItemIDs) != 2 || sheet.InventoryWeight.UnknownQuantity == 0 {
			t.Fatal("item state projection", err)
		}
		catalog, potion := "srd-magic-items", "potion-of-healing-common"
		if edition == ruleset.DnD2024 {
			catalog, potion = "srd-gear", "potion-of-healing"
		}
		r, err = apply("potion-buy", character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: catalog, ItemID: potion, Quantity: 2}})
		if err != nil {
			t.Fatal(err)
		}
		potionID := r.Document.Starter.Items[len(r.Document.Starter.Items)-1].ID
		drink := StarterInventoryCommand{OperationID: "drink", ExpectedRevision: r.Revision, Profile: p, Change: character.StarterInventoryChange{DrinkPotion: &character.StarterPotionUse{InstanceID: potionID, Faces: []int{2, 4}}}}
		if _, err := s.ExecuteStarterInventoryForVerification(ctx, "other", id, drink); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, drink)
		if err != nil || r.Document.Starter.RollHistory[0].Free.Result.Total != 8 || r.Document.Starter.Items[len(r.Document.Starter.Items)-1].Quantity != 1 {
			t.Fatal("potion persistence", err)
		}
		if replay, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, drink); err != nil || !reflect.DeepEqual(replay, r) {
			t.Fatal("potion replay", err)
		}
		r, err = apply("wand-buy", character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: "wand-of-magic-detection", Quantity: 1}})
		if err != nil {
			t.Fatal(err)
		}
		wandID := r.Document.Starter.Items[len(r.Document.Starter.Items)-1].ID
		r, err = apply("wand-spend", character.StarterInventoryChange{SpendCharges: &character.StarterChargeSpend{InstanceID: wandID, Amount: 1}})
		if err != nil || r.Document.Starter.ItemCharges[wandID] != 2 {
			t.Fatal("wand balance", err)
		}
		dawn := StarterInventoryCommand{OperationID: "dawn", ExpectedRevision: r.Revision, Profile: p, Change: character.StarterInventoryChange{ItemDawn: &character.StarterItemDawn{Sequence: 1, RecoveryFaces: map[string]int{wandID: 2}}}}
		r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, dawn)
		if err != nil || r.Document.Starter.ItemCharges[wandID] != 3 || r.Document.Starter.ItemDawnSequence != 1 {
			t.Fatal("wand recovery", err)
		}
		if replay, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, dawn); err != nil || !reflect.DeepEqual(replay, r) {
			t.Fatal("dawn replay", err)
		}
		if _, err := apply("new-operation-same-dawn", dawn.Change); !errors.Is(err, ErrInvalid) {
			t.Fatal("duplicate dawn", err)
		}
		r, err = apply("resistance-buy", character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-magic-items", ItemID: "potion-of-resistance-fire", Quantity: 1}})
		if err != nil {
			t.Fatal(err)
		}
		resistanceID := r.Document.Starter.Items[len(r.Document.Starter.Items)-1].ID
		resist := StarterInventoryCommand{OperationID: "resistance-drink", ExpectedRevision: r.Revision, Profile: p, Change: character.StarterInventoryChange{DrinkPotion: &character.StarterPotionUse{InstanceID: resistanceID}}}
		if _, err := s.ExecuteStarterInventoryForVerification(ctx, "other", id, resist); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, resist)
		if err != nil {
			t.Fatal(err)
		}
		if replay, err := s.ExecuteStarterInventoryForVerification(ctx, "owner", id, resist); err != nil || !reflect.DeepEqual(replay, r) {
			t.Fatal("resistance replay", err)
		}
		r, err = apply("scroll-buy", character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: "srd-spell-scrolls", ItemID: "fireball", Quantity: 1}})
		if err != nil {
			t.Fatal(err)
		}
		scrollID := r.Document.Starter.Items[len(r.Document.Starter.Items)-1].ID
		if _, err := apply("wrong-caster", character.StarterInventoryChange{CastScroll: &character.StarterScrollUse{InstanceID: scrollID, ClassID: "wizard"}}); !errors.Is(err, ErrInvalid) {
			t.Fatal("noncaster scroll accepted", err)
		}
		current, err = s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(current, r) {
			t.Fatal("item actions round trip", err)
		}
	}
}

func TestStarterInventoryMemory(t *testing.T) {
	testStarterInventory(t, NewMemoryStore())
}

func TestStarterInventoryPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testStarterInventory(t, NewPostgresStore(db))
}
