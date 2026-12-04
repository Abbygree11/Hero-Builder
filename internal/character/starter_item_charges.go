package character

import (
	"fmt"
	"math"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterChargeSpend struct {
	InstanceID string
	Amount     int
	LastFace   *int
	ThiefFace  *int
	FastHands  bool
}

type StarterItemDawn struct {
	Sequence      int64
	RecoveryFaces map[string]int
}

type SheetItemCharge struct {
	ItemID         string  `json:"itemId"`
	Remaining      wireInt `json:"remaining"`
	Capacity       wireInt `json:"capacity"`
	MaxSpend       wireInt `json:"maxSpend"`
	RecoverySides  wireInt `json:"recoverySides"`
	RecoveryFlat   wireInt `json:"recoveryFlat"`
	DestroyOnEmpty bool    `json:"destroyOnEmpty"`

	Cost          action.Cost `json:"cost"`
	RecoveryEvent string      `json:"recoveryEvent"`

	SlotRestorer bool               `json:"slotRestorer"`
	RestoreSlots []SheetRestoreSlot `json:"restoreSlots,omitempty"`
}

type itemChargeRule struct {
	capacity       int
	maxSpend       int
	recoverySides  int
	recoveryFlat   int
	destroyOnEmpty bool
}

// This bounded group uses the item's own profile and template. Spell/target
// effects are manual; charges and last-charge destruction are real.
func starterChargeRule(p ruleset.Ref, item inventory.Instance) (itemChargeRule, bool) {
	if item.Origin == nil || item.Quantity != 1 {
		return itemChargeRule{}, false
	}
	id := item.Origin.ID
	var r itemChargeRule
	switch id {
	case "pearl-of-power":
		r = itemChargeRule{1, 1, 0, 1, false}
	case "wand-of-magic-detection", "wand-of-secrets":
		r = itemChargeRule{3, 1, 3, 0, false}
	case "wand-of-magic-missiles", "wand-of-fireballs", "wand-of-lightning-bolts":
		maxSpend := 7
		if p.Edition == ruleset.DnD2024 {
			maxSpend = 3
		}
		r = itemChargeRule{7, maxSpend, 6, 1, true}
	case "wand-of-paralysis", "wand-of-polymorph", "wand-of-web", "wand-of-wonder":
		r = itemChargeRule{7, 1, 6, 1, true}
	default:
		return itemChargeRule{}, false
	}
	t, err := starterAcquisitionTemplate(p, "srd-magic-items", id)
	return r, err == nil && matchStarterItem(item, t)
}

func initializeStarterItemCharges(p ruleset.Ref, s *StarterState, item inventory.Instance) {
	if r, ok := ownedStarterChargeRule(p, s, item); ok {
		if s.ItemCharges == nil {
			s.ItemCharges = map[string]int{}
		}
		s.ItemCharges[item.ID] = r.capacity
	}
}

func deleteStarterItemCharges(s *StarterState, id string) {
	delete(s.CustomItemCharges, id)
	if len(s.CustomItemCharges) == 0 {
		s.CustomItemCharges = nil
	}
	delete(s.ItemCharges, id)
	if len(s.ItemCharges) == 0 {
		s.ItemCharges = nil
	}
}

func validateStarterItemCharges(p ruleset.Ref, s *StarterState) error {
	if s.ItemDawnSequence < 0 {
		return fmt.Errorf("invalid item dawn sequence")
	}
	count, customCount := 0, 0
	for _, item := range s.Items {
		if c, ok := s.CustomItemCharges[item.ID]; ok {
			if item.Origin != nil || c.Validate() != nil {
				return fmt.Errorf("invalid custom item charge rule")
			}
			customCount++
		}
		if r, ok := ownedStarterChargeRule(p, s, item); ok {
			count++
			n, exists := s.ItemCharges[item.ID]
			if !exists || n < 0 || n > r.capacity {
				return fmt.Errorf("invalid owned item charges")
			}
		}
	}
	if len(s.ItemCharges) != count || len(s.CustomItemCharges) != customCount {
		return fmt.Errorf("unexpected item charge state")
	}
	return nil
}

func starterItemDie(s *StarterState, item inventory.Instance, id string, sides, flat int, face *int, rng roll.RNG) (int, error) {
	q := roll.Request{Terms: []roll.Term{{ID: id, Name: item.Details.Name, Flat: int64(flat), Dice: &dice.Pool{Count: 1, Sides: sides}}}}
	var r roll.Result
	var err error
	if face != nil {
		r, err = roll.Manual(q, roll.Faces{Terms: map[string][]int{id: {*face}}})
	} else {
		r, err = roll.Digital(q, rng)
	}
	if err != nil {
		return 0, err
	}
	if err := appendStarterRoll(s, StarterRollEntry{Free: &StarterFreeRoll{Request: q, Faces: roll.RecordedFaces(r), Result: r}}); err != nil {
		return 0, err
	}
	return int(r.Total), nil
}

func spendStarterItemCharges(next Document, spend StarterChargeSpend, rng roll.RNG) (Document, error) {
	s := next.Starter
	if !starterCanAct(s) {
		return Document{}, fmt.Errorf("inactive character cannot use item")
	}
	at := slices.IndexFunc(s.Items, func(item inventory.Instance) bool { return item.ID == spend.InstanceID })
	if at < 0 {
		return Document{}, fmt.Errorf("item not owned")
	}
	item := s.Items[at]
	r, ok := ownedStarterChargeRule(next.Profile, s, item)
	remaining := s.ItemCharges[item.ID]
	if !ok || item.Origin != nil && item.Origin.ID == "pearl-of-power" || spend.Amount <= 0 || spend.Amount > remaining || spend.Amount > r.maxSpend || (item.Details.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, item.ID)) {
		return Document{}, fmt.Errorf("invalid item charge spend")
	}
	cost, err := starterFastHandsMagicCost(next, item, starterChargeCost(s, item), spend.FastHands)
	if err != nil {
		return Document{}, err
	}
	turn, _, err := action.Apply(s.Turn, nil, action.Use{Cost: cost, Eligible: true, ReactionConfirmed: cost == action.Reaction})
	if err != nil {
		return Document{}, err
	}
	preserved, err := starterThiefPreserveCharge(next, item, spend.ThiefFace, rng)
	if err != nil {
		return Document{}, err
	}
	if !preserved {
		remaining -= spend.Amount
	}
	last := remaining == 0 && r.destroyOnEmpty
	if !last && spend.LastFace != nil {
		return Document{}, fmt.Errorf("unexpected last-charge die")
	}
	if last {
		face, err := starterItemDie(s, item, "item-last-charge", 20, 0, spend.LastFace, rng)
		if err != nil {
			return Document{}, err
		}
		if face == 1 {
			s.Items = slices.Delete(s.Items, at, at+1)
			removeStarterContainerLinks(s, item.ID)
			if len(s.Items) == 0 {
				s.Items = nil
			}
			s.AttunedItemIDs = slices.DeleteFunc(s.AttunedItemIDs, func(id string) bool { return id == item.ID })
			if len(s.AttunedItemIDs) == 0 {
				s.AttunedItemIDs = nil
			}
			removeActiveStarterMagic(s, item.ID)
			deleteStarterItemCharges(s, item.ID)
			s.Turn = turn
			return validatedStarterCandidate(next)
		}
	}
	s.ItemCharges[item.ID] = remaining
	s.Turn = turn
	return validatedStarterCandidate(next)
}

// Dawn is a confirmed external game event, distinct from rest. One event
// restores every depleted supported owned item; repeated sequence is rejected.
func recoverStarterItemCharges(next Document, dawn StarterItemDawn, rng roll.RNG) (Document, error) {
	s := next.Starter
	if s.Turn.Mode != action.Untracked || s.ItemDawnSequence == math.MaxInt64 || dawn.Sequence != s.ItemDawnSequence+1 {
		return Document{}, fmt.Errorf("invalid item dawn event")
	}
	used, recovered := 0, 0
	for _, item := range s.Items {
		r, ok := ownedStarterChargeRule(next.Profile, s, item)
		if !ok || starterChargeRecovery(s, item) != "dawn" || s.ItemCharges[item.ID] == r.capacity {
			continue
		}
		var face *int
		if value, present := dawn.RecoveryFaces[item.ID]; present {
			face = &value
			used++
		}
		n := r.recoveryFlat
		if r.recoverySides > 0 {
			var err error
			n, err = starterItemDie(s, item, "item-charge-recovery", r.recoverySides, r.recoveryFlat, face, rng)
			if err != nil {
				return Document{}, err
			}
		} else if face != nil {
			return Document{}, fmt.Errorf("fixed recovery does not require dice")
		}
		s.ItemCharges[item.ID] = min(r.capacity, s.ItemCharges[item.ID]+n)
		recovered++
	}
	if used != len(dawn.RecoveryFaces) || recovered == 0 {
		return Document{}, fmt.Errorf("invalid recovery dice or no depleted items")
	}
	s.ItemDawnSequence = dawn.Sequence
	return validatedStarterCandidate(next)
}

// StarterCustomChargeRule is an owned definition, not an editable balance.
// A reaction requires the owner's confirmation of the external trigger.
type StarterCustomChargeRule struct {
	Capacity      int         `json:"capacity"`
	MaxSpend      int         `json:"maxSpend"`
	Cost          action.Cost `json:"cost"`
	RecoveryEvent string      `json:"recoveryEvent"`
	RecoverySides int         `json:"recoverySides"`
	RecoveryFlat  int         `json:"recoveryFlat"`
}

func (c StarterCustomChargeRule) Validate() error {
	if c.Capacity < 1 || c.Capacity > 100 || c.MaxSpend < 1 || c.MaxSpend > c.Capacity {
		return fmt.Errorf("invalid custom item charge capacity")
	}
	switch c.Cost {
	case action.Main, action.Bonus, action.Reaction, action.Free:
	default:
		return fmt.Errorf("invalid custom item action cost")
	}
	switch c.RecoveryEvent {
	case "dawn":
		if c.RecoveryFlat < 0 || c.RecoveryFlat > 100 || c.RecoverySides == 0 && c.RecoveryFlat == 0 ||
			c.RecoverySides != 0 && !slices.Contains([]int{4, 6, 8, 10, 12, 20, 100}, c.RecoverySides) {
			return fmt.Errorf("invalid custom dawn recovery")
		}
	case "short_rest", "long_rest", "none":
		if c.RecoveryFlat != 0 || c.RecoverySides != 0 {
			return fmt.Errorf("unexpected custom recovery dice")
		}
	default:
		return fmt.Errorf("invalid custom recovery event")
	}
	return nil
}

func setStarterCustomCharges(s *StarterState, id string, c *StarterCustomChargeRule) {
	if c == nil {
		deleteStarterItemCharges(s, id)
		return
	}
	remaining := c.Capacity
	if old, ok := s.CustomItemCharges[id]; ok {
		// Preserve spent uses, even if capacity increases.
		remaining = max(0, c.Capacity-(old.Capacity-s.ItemCharges[id]))
	}
	if s.CustomItemCharges == nil {
		s.CustomItemCharges = make(map[string]StarterCustomChargeRule)
	}
	if s.ItemCharges == nil {
		s.ItemCharges = make(map[string]int)
	}
	s.CustomItemCharges[id], s.ItemCharges[id] = *c, remaining
}

func ownedStarterChargeRule(p ruleset.Ref, s *StarterState, item inventory.Instance) (itemChargeRule, bool) {
	if c, ok := s.CustomItemCharges[item.ID]; ok && item.Origin == nil && item.Quantity == 1 {
		return itemChargeRule{c.Capacity, c.MaxSpend, c.RecoverySides, c.RecoveryFlat, false}, true
	}
	return starterChargeRule(p, item)
}

func starterChargeCost(s *StarterState, item inventory.Instance) action.Cost {
	if c, ok := s.CustomItemCharges[item.ID]; ok {
		return c.Cost
	}
	return action.Main
}

func starterChargeRecovery(s *StarterState, item inventory.Instance) string {
	if c, ok := s.CustomItemCharges[item.ID]; ok {
		return c.RecoveryEvent
	}
	return "dawn"
}

func recoverStarterCustomRestCharges(s *StarterState, long bool) {
	for id, c := range s.CustomItemCharges {
		if c.RecoveryEvent == "short_rest" || long && c.RecoveryEvent == "long_rest" {
			s.ItemCharges[id] = c.Capacity
		}
	}
}
