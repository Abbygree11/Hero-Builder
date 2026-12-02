package character

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
)

const starterSpellEffectPrefix = "spell:"
const starterSelfSpellEffectPrefix = "spell:self:"
const starterConcentrationKey = "starter-concentration"

func starterSpellDefinition(d Document, accessID string, v StarterDocumentView) (magic.SpellDefinition, error) {
	p := v.Build.Preview
	index, err := starterScrollSpells(d.Profile)
	if err != nil {
		return magic.SpellDefinition{}, err
	}
	groups := [][]magic.SpellView{p.Spells, p.ClassSpellViews, p.OriginSpells}
	for _, spells := range groups {
		for _, spell := range spells {
			for _, mode := range spell.Modes {
				if mode.AccessID == accessID {
					if canonical, ok := index.byID[spell.Definition.ID]; ok {
						return canonical, nil
					}
				}
			}
		}
	}
	return magic.SpellDefinition{}, fmt.Errorf("spell effect source not found for %q", accessID)
}

func starterSpellSeconds(duration string) int64 {
	// Catalog duration text is edition-scoped English metadata, never a
	// translated UI label. Special and open-ended durations stay manual.
	parts := strings.Fields(strings.TrimPrefix(strings.ToLower(duration), "up to "))
	if len(parts) != 2 {
		return 0
	}
	n, err := strconv.ParseInt(parts[0], 10, 32)
	if err != nil || n <= 0 {
		return 0
	}
	switch strings.TrimSuffix(parts[1], "s") {
	case "round":
		return n * 6
	case "minute":
		return n * 60
	case "hour":
		return n * 3600
	case "day":
		return n * 86400
	default:
		return 0
	}
}

func starterSpellInstance(actor string, spell magic.SpellDefinition, self bool) lifecycle.Effect {
	prefix := starterSpellEffectPrefix
	if self {
		prefix = starterSelfSpellEffectPrefix
	}
	e := lifecycle.Effect{ID: prefix + spell.ID, SourceID: "srd-spells:" + spell.ID}
	if seconds := starterSpellSeconds(spell.Duration); seconds > 0 {
		e.Triggers = append(e.Triggers, lifecycle.Trigger{Kind: lifecycle.GameSeconds, Remaining: seconds})
	}
	if spell.ID == "shield" {
		e.Triggers = append(e.Triggers, lifecycle.Trigger{Kind: lifecycle.TurnStart, Key: actor, Remaining: 1})
	}
	if spell.Concentration {
		e.Triggers = append(e.Triggers, lifecycle.Trigger{Kind: lifecycle.ConcentrationLost, Key: starterConcentrationKey})
	}
	return e
}

func supportsStarterSelfSpell(id string) bool {
	switch id {
	case "shield", "shield-of-faith", "longstrider", "pass-without-trace":
		return true
	default:
		return false
	}
}

func starterSpellEffectID(id string) (string, bool) {
	if spell, ok := strings.CutPrefix(id, starterSelfSpellEffectPrefix); ok {
		return spell, true
	}
	if spell, ok := strings.CutPrefix(id, starterSpellEffectPrefix); ok {
		return spell, false
	}
	return "", false
}

func validateStarterSpellEffect(d Document, e lifecycle.Effect) error {
	id, self := starterSpellEffectID(e.ID)
	index, err := starterScrollSpells(d.Profile)
	if err != nil {
		return err
	}
	spell, ok := index.byID[id]
	if !ok || self && !supportsStarterSelfSpell(id) || id == "shield" && !self {
		return fmt.Errorf("invalid starter spell effect")
	}
	want := starterSpellInstance(d.ID, spell, self)
	if e.SourceID != want.SourceID || len(e.Triggers) == 0 || len(e.Triggers) != len(want.Triggers) {
		return fmt.Errorf("invalid starter spell effect triggers")
	}
	for i, t := range e.Triggers {
		maximum := want.Triggers[i]
		if t.Kind != maximum.Kind || t.Key != maximum.Key || t.Remaining > maximum.Remaining {
			return fmt.Errorf("invalid starter spell expiration")
		}
	}
	return nil
}

func starterConcentration(s *StarterState) int {
	return slices.IndexFunc(s.Lifecycle.Active, func(e lifecycle.Effect) bool {
		return slices.ContainsFunc(e.Triggers, func(t lifecycle.Trigger) bool { return t.Kind == lifecycle.ConcentrationLost })
	})
}

func advanceStarterEffect(s *StarterState, kind lifecycle.Kind, key string, amount int64) error {
	if s.Lifecycle.Sequence == math.MaxInt64 {
		return fmt.Errorf("starter lifecycle sequence exhausted")
	}
	r, err := lifecycle.Advance(s.Lifecycle, lifecycle.Event{Sequence: s.Lifecycle.Sequence + 1, Kind: kind, Key: key, Amount: amount})
	if err != nil {
		return err
	}
	s.Lifecycle = r.State
	return nil
}

func endStarterConcentration(s *StarterState) error {
	if starterConcentration(s) < 0 {
		return nil
	}
	return advanceStarterEffect(s, lifecycle.ConcentrationLost, starterConcentrationKey, 0)
}

func startStarterSpellEffect(d Document, spell magic.SpellDefinition, self bool) error {
	if self && !supportsStarterSelfSpell(spell.ID) {
		return fmt.Errorf("unsupported automated self spell effect")
	}
	self = self || spell.ID == "shield"
	s := d.Starter
	if spell.Concentration {
		if err := endStarterConcentration(s); err != nil {
			return err
		}
	}
	e := starterSpellInstance(d.ID, spell, self)
	if len(e.Triggers) == 0 {
		return nil
	}
	s.Lifecycle.Active = slices.DeleteFunc(s.Lifecycle.Active, func(old lifecycle.Effect) bool {
		return old.ID == e.ID
	})
	s.Lifecycle.Active = append(s.Lifecycle.Active, e)
	return nil
}

func EndStarterSpellEffect(d Document, id string) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if spell, _ := starterSpellEffectID(id); spell == "" {
		return Document{}, fmt.Errorf("spell effect required")
	}
	if err := advanceStarterEffect(next.Starter, lifecycle.ManualEnd, id, 0); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func starterSelfSpellActive(s *StarterState, id string) bool {
	return slices.ContainsFunc(s.Lifecycle.Active, func(e lifecycle.Effect) bool {
		return e.ID == starterSelfSpellEffectPrefix+id
	})
}

func reconcileStarterConcentration(s *StarterState) error {
	if starterCanAct(s) {
		return nil
	}
	return endStarterConcentration(s)
}

func starterCanAct(s *StarterState) bool {
	return !s.Incapacitated && s.Conditions.Status == health.ActiveLife
}

func SetStarterIncapacitated(d Document, enabled bool) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if next.Starter.Conditions.Status == health.TerminalLife || next.Starter.Incapacitated == enabled {
		return Document{}, fmt.Errorf("invalid incapacitation change")
	}
	next.Starter.Incapacitated = enabled
	if err := reconcileStarterConcentration(next.Starter); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}
