package character

import (
	"fmt"

	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const starterFalseLifeID = starterSelfSpellEffectPrefix + "false-life"
const starterMageArmorID = starterSelfSpellEffectPrefix + "mage-armor"

type StarterSpellUse struct {
	Metamagic           string   `json:",omitempty"`
	AdditionalMetamagic []string `json:",omitempty"`
	FreeMetamagic       string   `json:",omitempty"`
	ConfirmMetamagic    bool     `json:",omitempty"`
	DamageFrom          string   `json:",omitempty"`
	DamageTo            string   `json:",omitempty"`
	Faces               []int    `json:",omitempty"`
	TemporaryChoice     string   `json:",omitempty"`
}

func starterFalseLifeDice(p ruleset.Ref) int {
	if p.Edition == ruleset.DnD2024 {
		return 2
	}
	return 1
}

func starterFalseLifeFlat(level int) int { return 4 + 5*(level-1) }

type SheetTemporaryHP struct {
	Count int `json:"count"`
	Flat  int `json:"flat"`
}

func sheetTemporaryHP(p ruleset.Ref, spellID string, level int) *SheetTemporaryHP {
	if spellID != "false-life" {
		return nil
	}
	return &SheetTemporaryHP{Count: starterFalseLifeDice(p), Flat: starterFalseLifeFlat(level)}
}

func finishStarterSpellCast(d Document, spell magic.SpellDefinition, level int, self bool, use StarterSpellUse, rng roll.RNG) error {
	if spell.ID != "false-life" {
		if len(use.Faces) > 0 || use.TemporaryChoice != "" {
			return fmt.Errorf("unexpected temporary hit points options")
		}
		if self && spell.ID == "mage-armor" && d.Starter.ArmorID != "" {
			return fmt.Errorf("Mage Armor requires an unarmored target")
		}
		return startStarterSpellEffect(d, spell, level, self, use.hasMetamagic("extended"))
	}
	switch use.TemporaryChoice {
	case "", "keep", "replace":
	default:
		return fmt.Errorf("invalid temporary hit points choice")
	}
	const term = "spell:false-life"
	q := roll.Request{Terms: []roll.Term{{
		ID: term, Name: spell.Name, Flat: int64(starterFalseLifeFlat(level)),
		Dice: &dice.Pool{Count: starterFalseLifeDice(d.Profile), Sides: 4},
	}}}
	var result roll.Result
	var err error
	if use.Faces != nil {
		result, err = roll.Manual(q, roll.Faces{Terms: map[string][]int{term: use.Faces}})
	} else {
		result, err = roll.Digital(q, rng)
	}
	if err != nil {
		return err
	}
	s := d.Starter
	if s.TemporaryHP == 0 || use.TemporaryChoice == "replace" || use.TemporaryChoice == "" && result.Total > s.TemporaryHP {
		s.TemporaryHP = result.Total
		if err := startStarterSpellEffect(d, spell, level, true, use.hasMetamagic("extended")); err != nil {
			return err
		}
	}
	record := &StarterFreeRoll{Request: q, Faces: roll.RecordedFaces(result), Result: result}
	return appendStarterRoll(s, StarterRollEntry{Free: record})
}

func applyStarterLifecycleResult(s *StarterState, r lifecycle.Result) {
	s.Lifecycle = r.State
	for _, ended := range r.Ended {
		delete(s.CustomEffects, ended.ID)
		if len(s.CustomEffects) == 0 {
			s.CustomEffects = nil
		}
		if ended.ID == starterFalseLifeID {
			s.TemporaryHP = 0
		}
	}
}
