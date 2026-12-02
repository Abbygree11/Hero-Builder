package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func findTestCatalogAbility(t *testing.T, s StarterSheet, id string) SheetCatalogAbility {
	t.Helper()
	for _, a := range s.CatalogAbilities {
		if a.ID == id {
			return a
		}
	}
	t.Fatalf("missing catalog ability %s", id)
	return SheetCatalogAbility{}
}

func TestCatalogSubclassProjectionUsesClassLevel(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		p := ProgressionPreview{Progression: progression.Result{Profile: d.Profile, Classes: []magic.ClassLevel{
			{ClassID: "bard", Level: 5, SubclassID: "lore"},
			{ClassID: "monk", Level: 6, SubclassID: "open-hand"},
		}}, Snapshot: Snapshot{Level: 11, Proficiency: 4}}
		var pools []resource.Recoverable
		for _, id := range []string{"class:bard:bardic-inspiration", "class:monk:wholeness-of-body"} {
			pools = append(pools, resource.Recoverable{Pool: resource.Pool{Definition: resource.Definition{ID: id}, State: resource.State{Capacity: 3, Remaining: 2}}})
		}
		s := StarterSheet{CatalogAbilities: starterCatalogAbilities(p, pools)}
		bard := findTestCatalogAbility(t, s, "bard-cutting-words")
		if bard.DieSides != 8 || !bard.RollDie || bard.Action.Cost != action.Reaction || bard.Remaining != 2 {
			t.Fatal("cutting words scaling", bard)
		}
		monk := findTestCatalogAbility(t, s, "monk-wholeness")
		heal := monk.Action.Resolution.Healing
		if edition == ruleset.DnD2014 && (heal.Flat != 18 || monk.Action.Cost != action.Main) ||
			edition == ruleset.DnD2024 && (heal.Dice == nil || heal.Dice.Sides != 8 || heal.Minimum != 1 || monk.Action.Cost != action.Bonus) {
			t.Fatal("wholeness scaling", monk)
		}
		p.Progression.Classes[0].SubclassID = ""
		p.Progression.Classes[1].SubclassID = ""
		for _, a := range starterCatalogAbilities(p, pools) {
			if a.ID == "bard-cutting-words" || a.ID == "monk-wholeness" {
				t.Fatal("subclass ability leaked", a)
			}
		}
	}
}

func TestLayOnHandsConditionOptions(t *testing.T) {
	for _, modern := range []bool{false, true} {
		def := SheetCatalogAbility{ID: "paladin-lay-on-hands-self", Cleanse: starterLayOnHandsOptions(modern, 14)}
		use := StarterCatalogAbilityUse{ID: def.ID, Amount: 2, Cleanse: []string{"poisoned"}}
		if err := validateStarterLayOnHands(def, use, modern, []string{"poisoned"}); (err == nil) != modern {
			t.Fatal("healing and cleansing edition policy", modern, err)
		}
		use.Amount = 0
		use.Cleanse = []string{"blinded"}
		if err := validateStarterLayOnHands(def, use, modern, []string{"blinded"}); (err == nil) != modern {
			t.Fatal("restoring touch edition policy", modern, err)
		}
		def.Cleanse = starterLayOnHandsOptions(modern, 13)
		if err := validateStarterLayOnHands(def, use, modern, []string{"blinded"}); err == nil {
			t.Fatal("restoring touch before level 14")
		}
		use.Cleanse = []string{"poisoned", "poisoned"}
		if err := validateStarterLayOnHands(def, use, modern, []string{"poisoned"}); err == nil {
			t.Fatal("duplicate condition")
		}
		use.Cleanse = []string{"poisoned"}
		if err := validateStarterLayOnHands(def, use, modern, nil); err == nil {
			t.Fatal("inactive own condition")
		}
	}
}
