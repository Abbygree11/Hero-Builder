package character

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterItemAcquisition struct {
	CatalogID string
	ItemID    string
	Quantity  int64
	TotalCP   int64
}

type StarterItemRemoval struct {
	InstanceID string
	Quantity   int64
}

type StarterEquipmentSelection struct {
	ArmorID  string
	ShieldID string
}

// StarterInventoryChange is a trusted out-of-combat confirmation, not a
// public shop DTO. Acquiring at zero price is an explicitly confirmed grant.
// TotalCP is the confirmed total transaction price, not inferred catalog value.
type StarterInventoryChange struct {
	Acquire *StarterItemAcquisition
	Remove  *StarterItemRemoval
	Equip   *StarterEquipmentSelection
}

func starterAcquisitionTemplate(p ruleset.Ref, catalog, id string) (inventory.Template, error) {
	switch catalog {
	case "srd-weapons":
		return StarterWeaponTemplate(p, id)
	case "srd-ammunition":
		return StarterAmmunitionTemplate(p, id)
	case "srd-starter-gear":
		var item startingItem
		switch id {
		case "chain-mail":
			item = startingItem{id, "Chain Mail", inventory.Armor, 1}
		case "leather-armor":
			item = startingItem{id, "Leather Armor", inventory.Armor, 1}
		case "studded-leather":
			item = startingItem{id, "Studded Leather Armor", inventory.Armor, 1}
		case "shield":
			item = startingItem{id, "Shield", inventory.Shield, 1}
		default:
			return inventory.Template{}, fmt.Errorf("unsupported acquisition gear")
		}
		t := starterGear(p, item)
		return t, t.Validate()
	default:
		return inventory.Template{}, fmt.Errorf("unsupported acquisition catalog")
	}
}

func acquiredStarterID(id string) bool {
	raw, ok := strings.CutPrefix(id, "acquired:")
	if !ok || len(raw) != 64 || strings.ToLower(raw) != raw {
		return false
	}
	_, err := hex.DecodeString(raw)
	return err == nil
}

func validateAcquiredStarterItem(p ruleset.Ref, item inventory.Instance) error {
	if !acquiredStarterID(item.ID) || item.Origin == nil {
		return fmt.Errorf("invalid acquired item identity")
	}
	for _, catalog := range []string{"srd-weapons", "srd-ammunition", "srd-starter-gear"} {
		t, err := starterAcquisitionTemplate(p, catalog, item.Origin.ID)
		if err == nil && matchStarterItem(item, t) {
			if t.Details.Kind != inventory.Consumable && item.Quantity != 1 {
				return fmt.Errorf("nonstackable acquired item")
			}
			return nil
		}
	}
	return fmt.Errorf("acquired item is not a canonical profile template")
}

func ApplyStarterInventory(d Document, change StarterInventoryChange, acquisitionID string) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	if s.Turn.Mode != action.Untracked || s.Conditions.Status != health.ActiveLife {
		return Document{}, fmt.Errorf("inventory change requires active untracked character")
	}
	count := 0
	for _, present := range []bool{change.Acquire != nil, change.Remove != nil, change.Equip != nil} {
		if present {
			count++
		}
	}
	if count != 1 || (change.Acquire != nil) != (acquisitionID != "") {
		return Document{}, fmt.Errorf("exactly one inventory change required")
	}
	switch {
	case change.Acquire != nil:
		a := change.Acquire
		if !acquiredStarterID(acquisitionID) || a.TotalCP < 0 || a.TotalCP > s.CoinsCP ||
			slices.ContainsFunc(s.Items, func(i inventory.Instance) bool { return i.ID == acquisitionID }) {
			return Document{}, fmt.Errorf("invalid acquisition identity or funds")
		}
		t, err := starterAcquisitionTemplate(next.Profile, a.CatalogID, a.ItemID)
		if err != nil {
			return Document{}, err
		}
		item, err := inventory.FromTemplate(acquisitionID, t, a.Quantity)
		if err != nil {
			return Document{}, err
		}
		if err := validateAcquiredStarterItem(next.Profile, item); err != nil {
			return Document{}, err
		}
		s.Items = append(s.Items, item)
		s.CoinsCP -= a.TotalCP
	case change.Remove != nil:
		r := change.Remove
		at := slices.IndexFunc(s.Items, func(i inventory.Instance) bool { return i.ID == r.InstanceID })
		if at < 0 || r.Quantity <= 0 || r.Quantity > s.Items[at].Quantity {
			return Document{}, fmt.Errorf("invalid owned removal")
		}
		if r.Quantity == s.Items[at].Quantity {
			s.Items = slices.Delete(s.Items, at, at+1)
			if len(s.Items) == 0 {
				s.Items = nil
			}
			if s.ArmorID == r.InstanceID {
				s.ArmorID = ""
			}
			if s.ShieldID == r.InstanceID {
				s.ShieldID = ""
			}
			if s.FocusItemID == r.InstanceID {
				s.FocusItemID = ""
			}
		} else {
			s.Items[at], err = s.Items[at].WithQuantity(s.Items[at].Quantity - r.Quantity)
			if err != nil {
				return Document{}, err
			}
		}
	case change.Equip != nil:
		s.ArmorID = change.Equip.ArmorID
		s.ShieldID = change.Equip.ShieldID
	}
	return validatedStarterCandidate(next)
}
