package character

import (
	"fmt"
	"math"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// StarterContainerMove relocates the entire owned stack. Empty ContainerID
// means loose carried gear. Container volume is not inferred from weight.
type StarterContainerMove struct {
	InstanceID  string
	ContainerID string
}

type SheetContainer struct {
	ItemID          string       `json:"itemId"`
	KnownMilliLB    wireDecimal  `json:"knownMilliLb"`
	UnknownQuantity wireDecimal  `json:"unknownQuantity"`
	LimitMilliLB    *wireDecimal `json:"limitMilliLb,omitempty"`
}

func starterContainerRule(p ruleset.Ref, i inventory.Instance) (int64, bool) {
	if i.Quantity != 1 || i.Details.Kind != inventory.Container {
		return 0, false
	}
	if i.Origin == nil {
		return 0, true // custom container capacity is not inferred
	}
	switch i.Origin.ID {
	case "backpack", "sack":
		return 30000, true
	case "basket":
		return 40000, true
	case "pouch":
		return 6000, true
	case "chest":
		if p.Edition == ruleset.DnD2014 {
			return 300000, true
		}
		return 0, true
	}
	return 0, false
}

func projectStarterContainers(p ruleset.Ref, s *StarterState) ([]SheetContainer, error) {
	owned := make(map[string]inventory.Instance, len(s.Items))
	indices := map[string]int{}
	var out []SheetContainer
	for _, item := range s.Items {
		owned[item.ID] = item
		if cap, ok := starterContainerRule(p, item); ok {
			c := SheetContainer{ItemID: item.ID}
			if cap > 0 {
				v := wireDecimal(cap)
				c.LimitMilliLB = &v
			}
			indices[item.ID] = len(out)
			out = append(out, c)
		}
	}
	for id, parent := range s.ItemContainers {
		item, ok := owned[id]
		if !ok || parent == "" || id == parent || id == s.ArmorID || id == s.ShieldID || slices.Contains(s.ActiveMagicItemIDs, id) {
			return nil, fmt.Errorf("invalid stored item placement")
		}
		weight := int64(0)
		if item.Details.WeightMilliLB != nil {
			w := *item.Details.WeightMilliLB
			if w < 0 || w > math.MaxInt64/item.Quantity {
				return nil, fmt.Errorf("container weight overflow")
			}
			weight = w * item.Quantity
		}
		for depth := 0; parent != ""; depth++ {
			at, ok := indices[parent]
			if !ok || parent == id || depth >= 32 {
				return nil, fmt.Errorf("invalid container or nesting")
			}
			c := &out[at]
			if item.Details.WeightMilliLB == nil {
				c.UnknownQuantity += wireDecimal(item.Quantity)
			} else {
				if weight > math.MaxInt64-int64(c.KnownMilliLB) {
					return nil, fmt.Errorf("container weight overflow")
				}
				c.KnownMilliLB += wireDecimal(weight)
			}
			if c.LimitMilliLB != nil && c.KnownMilliLB > *c.LimitMilliLB {
				return nil, fmt.Errorf("known container capacity exceeded")
			}
			parent = s.ItemContainers[parent]
		}
	}
	return out, nil
}

func moveStarterItem(s *StarterState, m StarterContainerMove) error {
	if !slices.ContainsFunc(s.Items, func(i inventory.Instance) bool { return i.ID == m.InstanceID }) {
		return fmt.Errorf("item not owned")
	}
	if m.ContainerID == "" {
		delete(s.ItemContainers, m.InstanceID)
		return nil
	}
	if s.ItemContainers == nil {
		s.ItemContainers = map[string]string{}
	}
	s.ItemContainers[m.InstanceID] = m.ContainerID
	return nil
}

// Removed containers release their direct contents without destroying them.
func removeStarterContainerLinks(s *StarterState, id string) {
	delete(s.ItemContainers, id)
	for child, parent := range s.ItemContainers {
		if parent == id {
			delete(s.ItemContainers, child)
		}
	}
}

func pruneStarterContainerLinks(s *StarterState) {
	owned := map[string]bool{}
	for _, item := range s.Items {
		owned[item.ID] = true
	}
	for child, parent := range s.ItemContainers {
		if !owned[child] || !owned[parent] {
			delete(s.ItemContainers, child)
		}
	}
}
