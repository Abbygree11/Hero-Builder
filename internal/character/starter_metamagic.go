package character

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// This is an audit of the last modified cast, not a second resource balance
// or a claim that external targets, damage rolls or components were resolved.
type StarterMetamagicRecord struct {
	SpellID        string   `json:"spellId"`
	Choices        []string `json:"choices"`
	Cost           int64    `json:"cost"`
	FreeChoice     string   `json:"freeChoice,omitempty"`
	SlotLevel      int      `json:"slotLevel"`
	EffectiveLevel int      `json:"effectiveLevel"`
	DamageFrom     string   `json:"damageFrom,omitempty"`
	DamageTo       string   `json:"damageTo,omitempty"`
}

func starterMetamagicElement(id string) bool {
	return slices.Contains([]string{"acid", "cold", "fire", "lightning", "poison", "thunder"}, id)
}

func starterMetamagicManual(choice string) bool {
	return choice != "" && choice != "quickened" && choice != "extended"
}

func starterMetamagicRule(profile ruleset.Ref, spell magic.SpellDefinition, level int, choice string) (int64, error) {
	if choice == "" {
		return 0, nil
	}
	if !slices.Contains(progression.MetamagicOptions(profile), choice) {
		return 0, fmt.Errorf("metamagic unavailable in this edition")
	}
	hasManual := slices.ContainsFunc(spell.Effects, func(e magic.Effect) bool { return e.Kind == magic.ManualEffect })
	hasDamage := slices.ContainsFunc(spell.Effects, func(e magic.Effect) bool { return e.Kind == magic.Damage && e.Sides > 0 })
	modern := profile.Edition == ruleset.DnD2024
	switch choice {
	case "quickened":
		if spell.Timing == magic.Action {
			return 2, nil
		}
	case "extended":
		duration, _ := starterCastDuration(profile, spell, level)
		if seconds := starterSpellSeconds(duration); seconds >= 60 && seconds <= 86400 {
			return 1, nil
		}
	case "careful", "heightened":
		if spell.Save != "" || hasManual {
			if choice == "heightened" {
				if modern {
					return 2, nil
				}
				return 3, nil
			}
			return 1, nil
		}
	case "distant":
		r := strings.ToLower(strings.TrimSpace(spell.Range))
		if r == "touch" {
			return 1, nil
		}
		parts := strings.Fields(r)
		if len(parts) >= 2 {
			n, err := strconv.Atoi(parts[0])
			unit := strings.TrimSuffix(parts[1], ".")
			if err == nil && ((unit == "feet" || unit == "foot" || unit == "ft") && n >= 5 || strings.HasPrefix(unit, "mile") && n >= 1) {
				return 1, nil
			}
		}
	case "empowered":
		if hasManual || hasDamage {
			return 1, nil
		}
	case "seeking":
		if spell.Attack || hasManual {
			return 1, nil
		}
	case "subtle":
		return 1, nil
	case "transmuted":
		if hasManual || slices.ContainsFunc(spell.Effects, func(e magic.Effect) bool {
			return e.Kind == magic.Damage && starterMetamagicElement(e.Type)
		}) {
			return 1, nil
		}
	case "twinned":
		if !strings.HasPrefix(strings.ToLower(spell.Range), "self") {
			if !modern {
				return int64(max(1, level)), nil
			}
			if spell.Level > 0 && level < 9 {
				return 1, nil
			}
		}
	}
	return 0, fmt.Errorf("metamagic not applicable to this spell")
}

func starterFreeMetamagic(p ProgressionPreview, s *StarterState) bool {
	return p.Progression.Profile.Edition == ruleset.DnD2024 && starterClassLevels(p)["sorcerer"] >= 20 && starterInnateSorceryActive(s) &&
		(s.Turn.Mode == action.Untracked || s.Turn.TurnOwner == s.Turn.Actor && !s.Turn.FreeMetamagicUsed)
}

func (use StarterSpellUse) metamagicChoices() []string {
	if use.Metamagic != "" {
		return append([]string{use.Metamagic}, use.AdditionalMetamagic...)
	}
	return slices.Clone(use.AdditionalMetamagic)
}

func (use StarterSpellUse) hasMetamagic(id string) bool {
	return use.Metamagic == id || slices.Contains(use.AdditionalMetamagic, id)
}

func starterMetamagicRecord(d Document, p ProgressionPreview, spell magic.SpellDefinition, level int, use StarterSpellUse) (*StarterMetamagicRecord, error) {
	choices := use.metamagicChoices()
	if len(choices) == 0 {
		if use.ConfirmMetamagic || use.FreeMetamagic != "" || use.DamageFrom != "" || use.DamageTo != "" {
			return nil, fmt.Errorf("unexpected metamagic options")
		}
		return nil, nil
	}
	limit := 1
	if d.Profile.Edition == ruleset.DnD2024 && starterClassLevels(p)["sorcerer"] >= 7 && starterInnateSorceryActive(d.Starter) {
		limit = 2
	}
	if use.FreeMetamagic != "" && (!starterFreeMetamagic(p, d.Starter) || !slices.Contains(choices, use.FreeMetamagic)) {
		return nil, fmt.Errorf("free metamagic unavailable")
	}
	r := &StarterMetamagicRecord{SpellID: spell.ID, Choices: choices, FreeChoice: use.FreeMetamagic, SlotLevel: level, EffectiveLevel: level,
		DamageFrom: use.DamageFrom, DamageTo: use.DamageTo}
	ordinary := 0
	seen := map[string]bool{}
	for _, id := range choices {
		if seen[id] || !slices.Contains(p.Progression.Metamagic.Known, id) {
			return nil, fmt.Errorf("metamagic unavailable or duplicate")
		}
		seen[id] = true
		if id != "empowered" && id != "seeking" {
			ordinary++
		}
		if starterMetamagicManual(id) && !use.ConfirmMetamagic {
			return nil, fmt.Errorf("confirm external metamagic eligibility and outcome")
		}
		cost, err := starterMetamagicRule(d.Profile, spell, level, id)
		if err != nil {
			return nil, err
		}
		if id != r.FreeChoice {
			r.Cost += cost
		}
	}
	if ordinary > limit || r.Cost > d.Starter.Remaining[starterSorceryPointPool] {
		return nil, fmt.Errorf("metamagic combination or points unavailable")
	}
	if seen["twinned"] && d.Profile.Edition == ruleset.DnD2024 {
		r.EffectiveLevel++
	}
	if seen["extended"] {
		if _, err := starterMetamagicRule(d.Profile, spell, r.EffectiveLevel, "extended"); err != nil {
			return nil, err
		}
	}
	if err := validateMetamagicRecordForSpell(d.Profile, spell, r); err != nil {
		return nil, err
	}
	return r, nil
}

func validateMetamagicRecordForSpell(profile ruleset.Ref, spell magic.SpellDefinition, r *StarterMetamagicRecord) error {
	if r.SpellID != spell.ID || r.SlotLevel < spell.Level || r.SlotLevel > 9 || spell.Level == 0 && r.SlotLevel != 0 || len(r.Choices) == 0 || len(r.Choices) > 4 {
		return fmt.Errorf("invalid metamagic record")
	}
	seen := map[string]bool{}
	var total int64
	for _, id := range r.Choices {
		cost, err := starterMetamagicRule(profile, spell, r.SlotLevel, id)
		if id == "" || seen[id] || err != nil {
			return fmt.Errorf("invalid recorded metamagic choice")
		}
		seen[id] = true
		if id != r.FreeChoice {
			total += cost
		}
	}
	if total != r.Cost || r.FreeChoice != "" && (profile.Edition != ruleset.DnD2024 || !seen[r.FreeChoice]) {
		return fmt.Errorf("invalid metamagic record cost")
	}
	effective := r.SlotLevel
	if seen["twinned"] && profile.Edition == ruleset.DnD2024 {
		effective++
	}
	if r.EffectiveLevel != effective {
		return fmt.Errorf("invalid effective spell level")
	}
	if seen["transmuted"] {
		if !starterMetamagicElement(r.DamageFrom) || !starterMetamagicElement(r.DamageTo) || r.DamageFrom == r.DamageTo ||
			!slices.ContainsFunc(spell.Effects, func(e magic.Effect) bool {
				return e.Kind == magic.ManualEffect || e.Kind == magic.Damage && e.Type == r.DamageFrom
			}) {
			return fmt.Errorf("invalid transmuted damage")
		}
	} else if r.DamageFrom != "" || r.DamageTo != "" {
		return fmt.Errorf("unexpected damage replacement")
	}
	return nil
}

func validateStarterMetamagic(d Document) error {
	r := d.Starter.LastMetamagic
	if r == nil {
		return nil
	}
	index, err := starterScrollSpells(d.Profile)
	if err != nil {
		return err
	}
	spell, ok := index.byID[r.SpellID]
	if !ok {
		return fmt.Errorf("unknown recorded spell")
	}
	return validateMetamagicRecordForSpell(d.Profile, spell, r)
}

func applySheetMetamagic(d Document, p ProgressionPreview, spells []SheetSpell) {
	if len(p.Progression.Metamagic.Known) == 0 {
		return
	}
	index, err := starterScrollSpells(d.Profile)
	if err != nil {
		return
	}
	free := starterFreeMetamagic(p, d.Starter)
	for i := range spells {
		spell, ok := index.byID[spells[i].ID]
		if !ok {
			continue
		}
		for j := range spells[i].Modes {
			for k := range spells[i].Modes[j].Options {
				o := &spells[i].Modes[j].Options[k]
				o.FreeMetamagic = free
				for _, choice := range p.Progression.Metamagic.Known {
					cost, err := starterMetamagicRule(d.Profile, spell, max(spell.Level, int(o.Level)), choice)
					if err == nil && (free || cost <= d.Starter.Remaining[starterSorceryPointPool]) {
						o.Metamagic = append(o.Metamagic, choice)
						if o.MetamagicCosts == nil {
							o.MetamagicCosts = map[string]int64{}
						}
						o.MetamagicCosts[choice] = cost
					}
				}
			}
		}
	}
}
