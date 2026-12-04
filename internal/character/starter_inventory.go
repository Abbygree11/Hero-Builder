package character

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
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
	Acquire  *StarterItemAcquisition
	Remove   *StarterItemRemoval
	Equip    *StarterEquipmentSelection
	Attune   *string
	Unattune *string

	Move *StarterContainerMove

	ActivateMagic   *string
	DeactivateMagic *string

	DrinkPotion     *StarterPotionUse
	SpendCharges    *StarterChargeSpend
	ItemDawn        *StarterItemDawn
	CastScroll      *StarterScrollUse
	RestoreSlot     *StarterSlotRestore
	Custom          *StarterCustomItemChange `json:",omitempty"`
	UseCustom       *StarterCustomActionUse  `json:",omitempty"`
	EndCustomEffect *string                  `json:",omitempty"`
}

func starterAcquisitionTemplate(p ruleset.Ref, catalog, id string) (inventory.Template, error) {
	switch catalog {
	case "srd-weapons":
		return StarterWeaponTemplate(p, id)
	case "srd-ammunition":
		return StarterAmmunitionTemplate(p, id)
	case starterScrollCatalogID:
		return starterScrollTemplate(p, id)
	case "srd-starter-gear", "srd-gear", "srd-magic-items":
		if genericStarterScroll(catalog, id) {
			return inventory.Template{}, fmt.Errorf("select a concrete spell scroll")
		}
		return equipmentCatalogTemplate(p, catalog, id)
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
	for _, catalog := range []string{"srd-weapons", "srd-ammunition", "srd-starter-gear", "srd-gear", "srd-magic-items", starterScrollCatalogID} {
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
	return ApplyStarterInventoryWithRNG(d, change, acquisitionID, nil)
}

// ApplyStarterInventoryWithRNG uses an injected die source only for item rolls.
func ApplyStarterInventoryWithRNG(d Document, change StarterInventoryChange, acquisitionID string, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	count := 0
	for _, present := range []bool{change.Acquire != nil, change.Remove != nil, change.Equip != nil, change.Attune != nil, change.Unattune != nil, change.ActivateMagic != nil, change.DeactivateMagic != nil, change.DrinkPotion != nil, change.SpendCharges != nil, change.ItemDawn != nil, change.Move != nil, change.CastScroll != nil, change.RestoreSlot != nil, change.Custom != nil, change.UseCustom != nil, change.EndCustomEffect != nil} {
		if present {
			count++
		}
	}
	createsItem := change.Acquire != nil || change.Custom != nil && change.Custom.InstanceID == ""
	if count != 1 || createsItem != (acquisitionID != "") {
		return Document{}, fmt.Errorf("exactly one inventory change required")
	}
	if change.EndCustomEffect != nil {
		return EndStarterCustomEffect(next, *change.EndCustomEffect)
	}
	if change.UseCustom != nil {
		return useStarterCustomAction(next, *change.UseCustom, rng)
	}
	if change.RestoreSlot != nil {
		return restoreStarterItemSlot(next, *change.RestoreSlot, rng)
	}
	if change.CastScroll != nil {
		return castStarterScroll(next, *change.CastScroll, rng)
	}
	if change.DrinkPotion != nil {
		return drinkStarterHealingPotion(next, *change.DrinkPotion, rng)
	}
	if change.SpendCharges != nil {
		return spendStarterItemCharges(next, *change.SpendCharges, rng)
	}
	if change.ItemDawn != nil {
		return recoverStarterItemCharges(next, *change.ItemDawn, rng)
	}
	if s.Turn.Mode != action.Untracked || s.Conditions.Status != health.ActiveLife {
		return Document{}, fmt.Errorf("inventory change requires active untracked character")
	}
	switch {
	case change.Custom != nil:
		if err := applyStarterCustomItem(next.Profile, s, *change.Custom, acquisitionID); err != nil {
			return Document{}, err
		}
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
		if parts, ok := starterPackContents(next.Profile, a.ItemID); ok && a.CatalogID == "srd-gear" {
			if a.Quantity != 1 {
				return Document{}, fmt.Errorf("acquire one equipment pack at a time")
			}
			items, err := acquiredStarterPack(next.Profile, acquisitionID, parts)
			if err != nil {
				return Document{}, err
			}
			for _, item := range items {
				if slices.ContainsFunc(s.Items, func(i inventory.Instance) bool { return i.ID == item.ID }) {
					return Document{}, fmt.Errorf("duplicate pack component")
				}
				s.Items = append(s.Items, item)
			}
			s.CoinsCP -= a.TotalCP
			return validatedStarterCandidate(next)
		}
		item, err := inventory.FromTemplate(acquisitionID, t, a.Quantity)
		if err != nil {
			return Document{}, err
		}
		if err := validateAcquiredStarterItem(next.Profile, item); err != nil {
			return Document{}, err
		}
		s.Items = append(s.Items, item)
		initializeStarterItemCharges(next.Profile, s, item)
		s.CoinsCP -= a.TotalCP
	case change.Remove != nil:
		r := change.Remove
		at := slices.IndexFunc(s.Items, func(i inventory.Instance) bool { return i.ID == r.InstanceID })
		if at < 0 || r.Quantity <= 0 || r.Quantity > s.Items[at].Quantity {
			return Document{}, fmt.Errorf("invalid owned removal")
		}
		if r.Quantity == s.Items[at].Quantity {
			delete(s.CustomItemModifiers, r.InstanceID)
			setStarterCustomActions(s, r.InstanceID, nil)
			s.Items = slices.Delete(s.Items, at, at+1)
			removeStarterContainerLinks(s, r.InstanceID)
			s.AttunedItemIDs = slices.DeleteFunc(s.AttunedItemIDs, func(id string) bool { return id == r.InstanceID })
			removeActiveStarterMagic(s, r.InstanceID)
			deleteStarterItemCharges(s, r.InstanceID)
			if len(s.AttunedItemIDs) == 0 {
				s.AttunedItemIDs = nil
			}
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
	case change.Move != nil:
		if err := moveStarterItem(s, *change.Move); err != nil {
			return Document{}, err
		}
	case change.Equip != nil:
		s.ArmorID = change.Equip.ArmorID
		if s.ArmorID != "" && starterSelfSpellActive(s, "mage-armor") {
			if err := advanceStarterEffect(s, lifecycle.ManualEnd, starterMageArmorID, 0); err != nil {
				return Document{}, err
			}
		}
		s.ShieldID = change.Equip.ShieldID
		delete(s.ItemContainers, s.ArmorID)
		delete(s.ItemContainers, s.ShieldID)
	case change.Attune != nil:
		s.AttunedItemIDs = append(s.AttunedItemIDs, *change.Attune)
	case change.Unattune != nil:
		at := slices.Index(s.AttunedItemIDs, *change.Unattune)
		if at < 0 {
			return Document{}, fmt.Errorf("item is not attuned")
		}
		s.AttunedItemIDs = slices.Delete(s.AttunedItemIDs, at, at+1)
		removeActiveStarterMagic(s, *change.Unattune)
		if len(s.AttunedItemIDs) == 0 {
			s.AttunedItemIDs = nil
		}
	case change.ActivateMagic != nil:
		s.ActiveMagicItemIDs = append(s.ActiveMagicItemIDs, *change.ActivateMagic)
		delete(s.ItemContainers, *change.ActivateMagic)
	case change.DeactivateMagic != nil:
		if !slices.Contains(s.ActiveMagicItemIDs, *change.DeactivateMagic) {
			return Document{}, fmt.Errorf("magic item is not active")
		}
		removeActiveStarterMagic(s, *change.DeactivateMagic)
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

// Equipment may change derived maximum HP, but never heals on activation.
func clampStarterItemHealth(d Document) error {
	preview, err := PreviewBuilderDraft(*d.Draft)
	if err != nil {
		return err
	}
	if err := applyStarterRuntimeItemEffects(&preview.Starter, starterItemSources(d.Profile, d.Starter)); err != nil {
		return err
	}
	if err := applyStarterExhaustion(&preview.Starter, d.Starter.Conditions); err != nil {
		return err
	}
	d.Starter.CurrentHP = min(d.Starter.CurrentHP, preview.Starter.Session.HP.Maximum)
	return nil
}

const starterAttunementLimit = 3

func starterAttunementLimitFor(p ProgressionPreview) int {
	if p.Progression.Profile.Edition == ruleset.DnD2024 && starterCatalogSubclass(p, "rogue", "thief", 13) {
		return 4
	}
	return starterAttunementLimit
}

// A personal sheet records a player/GM-confirmed completed attunement or
// release, not an automatic rest or proof that a curse/prerequisite permits it.
func validateStarterAttunement(s *StarterState, limit int) error {
	if len(s.AttunedItemIDs) > limit || (s.Conditions.Status == health.TerminalLife && len(s.AttunedItemIDs) != 0) {
		return fmt.Errorf("invalid attunement count or life state")
	}
	seen := map[inventory.Reference]bool{}
	instances := map[string]bool{}
	for _, id := range s.AttunedItemIDs {
		at := slices.IndexFunc(s.Items, func(item inventory.Instance) bool { return item.ID == id })
		if at < 0 {
			return fmt.Errorf("attuned item not owned")
		}
		item := s.Items[at]
		if !item.Details.RequiresAttunement || item.Quantity != 1 || instances[id] {
			return fmt.Errorf("invalid or duplicate attuned item type")
		}
		instances[id] = true
		if item.Origin != nil {
			if seen[*item.Origin] {
				return fmt.Errorf("duplicate attuned catalog item type")
			}
			seen[*item.Origin] = true
		}
	}
	return nil
}
