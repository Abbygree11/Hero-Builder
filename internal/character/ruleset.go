package character

import "github.com/Abbygree11/Hero-Builder/internal/ruleset"

// LegacyRuleset identifies the current document's engine without changing
// its serialized format. It never silently classifies it as 2014 or 2024.
// This checks version identity only, not the complete document.
func (d Document) LegacyRuleset() (ruleset.Ref, error) {
	if d.Schema != SchemaVersion {
		return ruleset.Ref{}, ruleset.ErrUnknownProfile
	}
	return ruleset.FromLegacyRules(d.Rules)
}
