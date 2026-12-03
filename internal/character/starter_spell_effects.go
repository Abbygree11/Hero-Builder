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
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const starterSpellEffectPrefix = "spell:"
const starterSelfSpellEffectPrefix = "spell:self:"
const starterConcentrationKey = "starter-concentration"

func starterSpellDefinition(d Document, accessID string, v StarterDocumentView) (magic.SpellDefinition, error) {
	p := v.Build.Preview
	groups := [][]magic.SpellView{p.Spells, p.ClassSpellViews, p.OriginSpells}
	for _, spells := range groups {
		for _, spell := range spells {
			for _, mode := range spell.Modes {
				if mode.AccessID == accessID {
					return starterCanonicalSpell(d, spell.Definition.ID)
				}
			}
		}
	}
	return magic.SpellDefinition{}, fmt.Errorf("spell effect source not found for %q", accessID)
}

// Supplemental spell definitions are only resolvable for a character that
// explicitly selected the corresponding pinned package. Scrolls stay SRD-only.
func starterCanonicalSpell(d Document, id string) (magic.SpellDefinition, error) {
	if strings.HasPrefix(id, "stds-") {
		if d.Draft == nil || !slices.Contains(d.Draft.Choices.SpellPackages, magic.STDSCatalogID+"/"+magic.STDSCatalogVersion) {
			return magic.SpellDefinition{}, fmt.Errorf("supplemental spell package not enabled")
		}
		catalog, err := magic.StarterSpellCatalog(d.Profile, magic.STDSCatalogID, magic.STDSCatalogVersion)
		if err != nil {
			return magic.SpellDefinition{}, err
		}
		for _, spell := range catalog.Spells {
			if spell.ID == id {
				return spell, nil
			}
		}
	} else {
		index, err := starterScrollSpells(d.Profile)
		if err != nil {
			return magic.SpellDefinition{}, err
		}
		if spell, ok := index.byID[id]; ok {
			return spell, nil
		}
	}
	return magic.SpellDefinition{}, fmt.Errorf("unknown canonical spell: %s", id)
}

func starterSpellSourceID(id string) string {
	if strings.HasPrefix(id, "stds-") {
		return magic.STDSCatalogID + ":" + id
	}
	return "srd-spells:" + id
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

const untilDispelled = "until dispelled"

func starterCastDuration(p ruleset.Ref, spell magic.SpellDefinition, level int) (duration string, concentration bool) {
	switch spell.ID {
	case "stds-alter-weather":
		switch {
		case level >= 9:
			return "7 days", true
		case level >= 8:
			return "24 hours", true
		case level >= 7:
			return "8 hours", true
		}
	case "stds-animal-ally":
		switch {
		case level >= 6:
			return "24 hours", true
		case level >= 4:
			return "8 hours", true
		}
	case "stds-befriend-beast":
		// Higher slots also offer a target-count/duration choice. Until
		// that choice is modeled, track the guaranteed 24-hour duration.
		if level >= 2 {
			return "24 hours", false
		}
	case "stds-captivate":
		if level >= 3 {
			return fmt.Sprintf("%d minutes", level-1), false
		}
	case "stds-circle-of-protection":
		switch {
		case level >= 9:
			return untilDispelled, false
		case level >= 7:
			return "24 hours", true
		case level >= 5:
			return "12 hours", true
		}
	case "stds-injunction":
		switch {
		case level >= 9:
			return untilDispelled, false
		case level >= 7:
			// Use a 365-day game year; world-specific calendars remain manual.
			return "365 days", false
		}
	case "stds-sky-omen":
		switch {
		case level >= 9:
			return untilDispelled, false
		case level >= 8:
			return "24 hours", true
		case level >= 7:
			return "8 hours", true
		}
	case "hex", "hunters-mark":
		switch {
		case level >= 5:
			return "24 hours", true
		case level >= 3:
			return "8 hours", true
		case level == 2 && spell.ID == "hex" && p.Edition == ruleset.DnD2024:
			return "4 hours", true
		}
	case "bestow-curse":
		switch {
		case level >= 9:
			return untilDispelled, false
		case level >= 7:
			return "24 hours", false
		case level >= 5:
			return "8 hours", false
		case level == 4:
			return "10 minutes", true
		}
	case "major-image":
		if level >= 6 || level >= 4 && p.Edition == ruleset.DnD2024 {
			return untilDispelled, false
		}
	}
	return spell.Duration, spell.Concentration
}

func starterSpellInstance(p ruleset.Ref, actor string, spell magic.SpellDefinition, level int, self bool) (lifecycle.Effect, bool) {
	prefix := starterSpellEffectPrefix
	if self {
		prefix = starterSelfSpellEffectPrefix
	}
	e := lifecycle.Effect{ID: prefix + spell.ID, SourceID: starterSpellSourceID(spell.ID)}
	duration, concentration := starterCastDuration(p, spell, level)
	if duration != spell.Duration || concentration != spell.Concentration {
		e.SourceID += ":" + strconv.Itoa(level)
		e.ID += ":" + strconv.Itoa(level)
	}
	// Deflect scales its personal AC bonus, not its duration. Keep the
	// instance ID stable so recasting at a different slot replaces it.
	if spell.ID == "stds-deflect" && level > spell.Level {
		e.SourceID += ":" + strconv.Itoa(level)
	}
	if seconds := starterSpellSeconds(duration); seconds > 0 {
		e.Triggers = append(e.Triggers, lifecycle.Trigger{Kind: lifecycle.GameSeconds, Remaining: seconds})
	}
	if spell.ID == "shield" || spell.ID == "stds-deflect" {
		e.Triggers = append(e.Triggers, lifecycle.Trigger{Kind: lifecycle.TurnStart, Key: actor, Remaining: 1})
	}
	if concentration {
		e.Triggers = append(e.Triggers, lifecycle.Trigger{Kind: lifecycle.ConcentrationLost, Key: starterConcentrationKey})
	}
	return e, len(e.Triggers) > 0 || duration == untilDispelled && duration != spell.Duration
}

// These spells have no alternative target. Resolve their supported personal
// effects even when a client omits the optional self-target flag.
func starterRequiredSelfSpell(id string) bool {
	switch id {
	case "shield", "stds-deflect", "stds-form-of-fire", "stds-form-of-ice":
		return true
	default:
		return false
	}
}

func supportsStarterSelfSpell(id string) bool {
	if starterRequiredSelfSpell(id) {
		return true
	}
	switch id {
	case "shield-of-faith", "longstrider", "pass-without-trace", "mage-armor", "false-life":
		return true
	default:
		return false
	}
}

func starterSpellEffectID(id string) (string, bool) {
	if spell, ok := strings.CutPrefix(id, starterSelfSpellEffectPrefix); ok {
		spell, _, _ = strings.Cut(spell, ":")
		return spell, true
	}
	if spell, ok := strings.CutPrefix(id, starterSpellEffectPrefix); ok {
		spell, _, _ = strings.Cut(spell, ":")
		return spell, false
	}
	return "", false
}

func validateStarterSpellEffect(d Document, e lifecycle.Effect) error {
	id, self := starterSpellEffectID(e.ID)
	spell, err := starterCanonicalSpell(d, id)
	if err != nil {
		return err
	}
	if self && !supportsStarterSelfSpell(id) || starterRequiredSelfSpell(id) && !self {
		return fmt.Errorf("invalid starter spell effect")
	}
	level := spell.Level
	source := strings.TrimSuffix(e.SourceID, ":extended")
	extended := source != e.SourceID
	if raw, ok := strings.CutPrefix(source, starterSpellSourceID(id)+":"); ok {
		level, err = strconv.Atoi(raw)
		if err != nil || level <= spell.Level || level > 9 {
			return fmt.Errorf("invalid starter spell cast level")
		}
	}
	want, tracked := starterSpellInstance(d.Profile, d.ID, spell, level, self)
	if extended && !extendStarterSpellInstance(&want) {
		return fmt.Errorf("invalid extended spell duration")
	}
	if !tracked || e.ID != want.ID || e.SourceID != want.SourceID || len(e.Triggers) != len(want.Triggers) {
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
	applyStarterLifecycleResult(s, r)
	return nil
}

func endStarterConcentration(s *StarterState) error {
	if starterConcentration(s) < 0 {
		return nil
	}
	return advanceStarterEffect(s, lifecycle.ConcentrationLost, starterConcentrationKey, 0)
}

func startStarterSpellEffect(d Document, spell magic.SpellDefinition, level int, self bool, extended ...bool) error {
	if self && !supportsStarterSelfSpell(spell.ID) {
		return fmt.Errorf("unsupported automated self spell effect")
	}
	self = self || starterRequiredSelfSpell(spell.ID)
	s := d.Starter
	_, concentration := starterCastDuration(d.Profile, spell, level)
	if concentration {
		if err := endStarterConcentration(s); err != nil {
			return err
		}
	}
	e, tracked := starterSpellInstance(d.Profile, d.ID, spell, level, self)
	if len(extended) > 0 && extended[0] && !extendStarterSpellInstance(&e) {
		return fmt.Errorf("invalid extended spell duration")
	}
	if !tracked {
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
	if spell, _ := starterSpellEffectID(id); spell == "" && id != starterInnateSorceryEffectID {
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
	return !starterHasCondition(s, "incapacitated") && s.Conditions.Status == health.ActiveLife
}

func SetStarterIncapacitated(d Document, enabled bool) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if next.Starter.Conditions.Status == health.TerminalLife || next.Starter.Incapacitated == enabled || enabled && starterConditionImmune(next.Starter, "incapacitated") {
		return Document{}, fmt.Errorf("invalid incapacitation change")
	}
	next.Starter.Incapacitated = enabled
	reconcileStarterWildShape(next.Starter)
	if err := reconcileStarterConcentration(next.Starter); err != nil {
		return Document{}, err
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func extendStarterSpellInstance(e *lifecycle.Effect) bool {
	for i := range e.Triggers {
		t := &e.Triggers[i]
		if t.Kind == lifecycle.GameSeconds && t.Remaining >= 60 && t.Remaining <= 86400 {
			t.Remaining = 2 * min(t.Remaining, 43200)
			e.SourceID += ":extended"
			return true
		}
	}
	return false
}

func starterExtendedConcentration(s *StarterState) bool {
	i := starterConcentration(s)
	return i >= 0 && strings.HasSuffix(s.Lifecycle.Active[i].SourceID, ":extended")
}

// starterDeflectBonus projects the saved casting level into the common AC
// calculation. Validation independently reconstructs the canonical instance.
func starterDeflectBonus(s *StarterState) (bonus, maximum int64) {
	for _, e := range s.Lifecycle.Active {
		if e.ID != starterSelfSpellEffectPrefix + "stds-deflect" {
			continue
		}
		level := 1
		if raw, ok := strings.CutPrefix(e.SourceID, starterSpellSourceID("stds-deflect") + ":"); ok {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 2 || n > 9 {
				return 0, 0
			}
			level = n
		}
		scale := int64((level - 1) / 2)
		return 5 + scale, 21 + scale
	}
	return 0, 0
}
