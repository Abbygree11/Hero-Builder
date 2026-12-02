package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Explicitly supported SRD passive items. Attunement is not equivalent to
// wearing an item. Every ID is checked against its own profile template.
func starterPassiveMagicID(p ruleset.Ref, item inventory.Instance) string {
	if item.Origin == nil || item.Quantity != 1 {
		return ""
	}
	id := item.Origin.ID
	_, numeric := starterItemEffectDefinitions[id]
	_, resistance := resistanceVariant(id, "ring-of-resistance-")
	if numeric || resistance || id == "stone-of-good-luck-luckstone" || id == "brooch-of-shielding" {
		t, err := starterAcquisitionTemplate(p, "srd-magic-items", id)
		if err == nil && matchStarterItem(item, t) {
			return id
		}
	}
	return ""
}

func validateActiveStarterMagic(p ruleset.Ref, s *StarterState) error {
	seen := map[string]bool{}
	for _, id := range s.ActiveMagicItemIDs {
		at := slices.IndexFunc(s.Items, func(item inventory.Instance) bool { return item.ID == id })
		if at < 0 || seen[id] || (s.Items[at].Details.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, id)) || !starterItemActivatable(p, s, s.Items[at]) {
			return fmt.Errorf("invalid active magic item")
		}
		seen[id] = true
	}
	return nil
}

func starterItemActivatable(p ruleset.Ref, s *StarterState, item inventory.Instance) bool {
	return starterPassiveMagicID(p, item) != "" || item.Origin == nil && item.Details.Kind != inventory.Armor && item.Details.Kind != inventory.Shield && starterHasWearerModifiers(item.Details.Kind, s.CustomItemModifiers[item.ID])
}

func removeActiveStarterMagic(s *StarterState, id string) {
	s.ActiveMagicItemIDs = slices.DeleteFunc(s.ActiveMagicItemIDs, func(active string) bool { return active == id })
	if len(s.ActiveMagicItemIDs) == 0 {
		s.ActiveMagicItemIDs = nil
	}
}

func applyStarterMagicCheck(p ruleset.Ref, s *StarterState, q check.Request, r check.Result, numeric effect.NumericResult) check.Result {
	for _, c := range numeric.Contributions {
		if strings.HasPrefix(c.SourceID, "magic-item:") && matches(q, r.Stat, c.Target) {
			r.Contributions = append(slices.Clone(r.Contributions), check.Contribution{ID: bonusID(c), Name: c.SourceName, Value: c.Value})
			r.Total += c.Value
		}
	}
	if q.Kind == check.SkillCheck && q.Skill == check.Stealth && starterSelfSpellActive(s, "pass-without-trace") {
		r.Contributions = append(slices.Clone(r.Contributions), check.Contribution{ID: "spell:pass-without-trace", Name: "Pass without Trace", Value: 10})
		r.Total += 10
	}
	for _, item := range s.Items {
		if !slices.Contains(s.ActiveMagicItemIDs, item.ID) {
			continue
		}
		id := starterPassiveMagicID(p, item)
		if id == "stone-of-good-luck-luckstone" || (q.Kind == check.SavingThrow && (id == "cloak-of-protection" || id == "ring-of-protection")) {
			r.Contributions = append(slices.Clone(r.Contributions), check.Contribution{ID: "magic-item:" + item.ID, Name: item.Details.Name, Value: 1})
			r.Total++
		}
	}
	return r
}
