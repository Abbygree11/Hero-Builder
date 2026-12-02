package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Explicitly supported SRD passive items. Attunement is not equivalent to
// wearing an item. Every ID is checked against its own profile template.
func starterPassiveMagicID(p ruleset.Ref, item inventory.Instance) string {
	if item.Origin == nil || item.Quantity != 1 {
		return ""
	}
	id := item.Origin.ID
	switch id {
	case "cloak-of-protection", "ring-of-protection", "bracers-of-defense", "stone-of-good-luck-luckstone", "brooch-of-shielding", "gauntlets-of-ogre-power", "headband-of-intellect":
		t, err := starterAcquisitionTemplate(p, "srd-magic-items", id)
		if err == nil && matchStarterItem(item, t) {
			return id
		}
	}
	if _, ok := resistanceVariant(id, "ring-of-resistance-"); ok {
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
		if at < 0 || seen[id] || (s.Items[at].Details.RequiresAttunement && !slices.Contains(s.AttunedItemIDs, id)) || starterPassiveMagicID(p, s.Items[at]) == "" {
			return fmt.Errorf("invalid active magic item")
		}
		seen[id] = true
	}
	return nil
}

func removeActiveStarterMagic(s *StarterState, id string) {
	s.ActiveMagicItemIDs = slices.DeleteFunc(s.ActiveMagicItemIDs, func(active string) bool { return active == id })
	if len(s.ActiveMagicItemIDs) == 0 {
		s.ActiveMagicItemIDs = nil
	}
}

func starterMagicACBonuses(p ruleset.Ref, s *StarterState) []armor.Bonus {
	var out []armor.Bonus
	for _, item := range s.Items {
		if !slices.Contains(s.ActiveMagicItemIDs, item.ID) {
			continue
		}
		id := "magic-item:" + item.ID
		switch starterPassiveMagicID(p, item) {
		case "cloak-of-protection", "ring-of-protection":
			out = append(out, armor.Bonus{ID: id, Value: 1, Requirement: armor.AnyArmor})
		case "bracers-of-defense":
			out = append(out, armor.Bonus{ID: id, Value: 2, Requirement: armor.NoArmor, NoShield: true})
		}
	}
	return out
}

func applyStarterMagicCheck(p ruleset.Ref, s *StarterState, q check.Request, r check.Result) check.Result {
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
