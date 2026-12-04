package character

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"slices"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const (
	BuilderDraftVersion  = 1
	MaxBuilderDraftBytes = 64 << 10
)

// BuilderDraft is an exchange document of original choices, not a gameplay
// document. Derived scores, grants, equipment, balances and future plans
// are deliberately absent. The codec version is independent of WireVersion.
type BuilderDraft struct {
	Version     int                `json:"version"`
	Base        ability.Scores     `json:"base"`
	Origin      OriginDraft        `json:"origin"`
	Progression BuilderProgression `json:"progression"`
	Choices     StarterChoices     `json:"choices"`
}

type BuilderProgression struct {
	Profile         ruleset.Ref                 `json:"profile"`
	CatalogID       string                      `json:"catalogId"`
	Version         string                      `json:"version"`
	AllowMulticlass bool                        `json:"allowMulticlass"`
	Steps           []BuilderLevel              `json:"steps"`
	MasteryChanges  []progression.MasteryChange `json:"masteryChanges,omitempty"`
}

type BuilderLevel struct {
	ClassID              string                        `json:"classId"`
	SubclassID           string                        `json:"subclassId"`
	HPMode               health.GainMode               `json:"hpMode"`
	HPRaw                int                           `json:"hpRaw"`
	ASI                  []BuilderIncrease             `json:"asi"`
	FeatID               string                        `json:"featId"`
	FeatTraining         []string                      `json:"featTraining,omitempty"`
	FeatMagic            *magic.MagicInitiateChoices   `json:"featMagic,omitempty"`
	MagicExchanges       []magic.MagicInitiateExchange `json:"magicExchanges,omitempty"`
	Scholar              check.Skill                   `json:"scholar,omitempty"`
	Expertise            []check.Skill                 `json:"expertise,omitempty"`
	ToolExpertise        []string                      `json:"toolExpertise,omitempty"`
	RogueLanguage        string                        `json:"rogueLanguage,omitempty"`
	SkillGrants          []check.Skill                 `json:"skillGrants,omitempty"`
	ToolGrants           []string                      `json:"toolGrants,omitempty"`
	FightingStyle        string                        `json:"fightingStyle,omitempty"`
	ReplaceFightingStyle string                        `json:"replaceFightingStyle,omitempty"`
	WeaponMastery        []string                      `json:"weaponMastery,omitempty"`
	Metamagic            []string                      `json:"metamagic,omitempty"`
	ReplaceMetamagic     string                        `json:"replaceMetamagic,omitempty"`
	NewMetamagic         string                        `json:"newMetamagic,omitempty"`
}

type BuilderIncrease struct {
	Stat   effect.Stat `json:"stat"`
	Amount int         `json:"amount"`
}

func (p BuilderProgression) selection() progression.Selection {
	s := progression.Selection{
		Profile:         p.Profile,
		CatalogID:       p.CatalogID,
		Version:         p.Version,
		AllowMulticlass: p.AllowMulticlass,
		Steps:           make([]progression.Step, len(p.Steps)),
		MasteryChanges:  slices.Clone(p.MasteryChanges),
	}
	for i, v := range p.Steps {
		step := progression.Step{ClassID: v.ClassID, SubclassID: v.SubclassID, HPMode: v.HPMode, HPRaw: v.HPRaw, FeatID: v.FeatID, FeatTraining: slices.Clone(v.FeatTraining), FeatMagic: v.FeatMagic, MagicExchanges: slices.Clone(v.MagicExchanges), Scholar: v.Scholar, Expertise: slices.Clone(v.Expertise), ToolExpertise: slices.Clone(v.ToolExpertise), RogueLanguage: v.RogueLanguage, SkillGrants: slices.Clone(v.SkillGrants), ToolGrants: slices.Clone(v.ToolGrants), FightingStyle: v.FightingStyle, ReplaceFightingStyle: v.ReplaceFightingStyle, WeaponMastery: slices.Clone(v.WeaponMastery), Metamagic: slices.Clone(v.Metamagic), ReplaceMetamagic: v.ReplaceMetamagic, NewMetamagic: v.NewMetamagic}
		for _, a := range v.ASI {
			step.ASI = append(step.ASI, progression.Increase{Stat: a.Stat, Amount: a.Amount})
		}
		s.Steps[i] = step
	}
	return s
}

func builderInput(base ability.Scores) Input {
	in := Input{Base: base, Policy: ability.Standard, SelectedAC: "equipment:unarmored"}
	for _, stat := range []check.Stat{check.STR, check.DEX, check.CON, check.INT, check.WIS, check.CHA} {
		in.Checks = append(in.Checks, check.Request{Kind: check.AbilityCheck, Stat: stat}, check.Request{Kind: check.SavingThrow, Stat: stat})
	}
	for _, skill := range []check.Skill{
		check.Athletics, check.Acrobatics, check.SleightOfHand, check.Stealth,
		check.Arcana, check.History, check.Investigation, check.Nature, check.Religion,
		check.AnimalHandling, check.Insight, check.Medicine, check.Perception, check.Survival,
		check.Deception, check.Intimidation, check.Performance, check.Persuasion,
	} {
		in.Checks = append(in.Checks, check.Request{Kind: check.SkillCheck, Skill: skill})
	}
	return in
}

// PreviewBuilderDraft reconstructs all calculation inputs from choices and
// trusted catalogs. Initial session balances are illustrative only; never use
// this preview to replace a saved session. Missing supported choices remain
// visible and do not imply that the profile is ready for play.
func PreviewBuilderDraft(d BuilderDraft) (StarterChoicePreview, error) {
	if d.Version != BuilderDraftVersion || len(d.Progression.Steps) < 1 || len(d.Progression.Steps) > 20 {
		return StarterChoicePreview{}, fmt.Errorf("invalid builder draft version or level count")
	}
	if !checkText(reflect.ValueOf(d)) {
		return StarterChoicePreview{}, fmt.Errorf("invalid builder draft text")
	}
	if err := d.Base.Validate(ability.Standard); err != nil {
		return StarterChoicePreview{}, err
	}
	return PreviewStarterChoices(builderInput(d.Base), d.Origin, d.Progression.selection(), d.Choices)
}

func EncodeBuilderDraft(d BuilderDraft) ([]byte, error) {
	if !checkText(reflect.ValueOf(d)) {
		return nil, fmt.Errorf("invalid builder draft text")
	}
	b, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	if len(b) > MaxBuilderDraftBytes {
		return nil, fmt.Errorf("builder draft too large")
	}
	if _, err := PreviewBuilderDraft(d); err != nil {
		return nil, err
	}
	return b, nil
}

func DecodeBuilderDraft(b []byte) (BuilderDraft, error) {
	if len(b) == 0 || len(b) > MaxBuilderDraftBytes || !utf8.Valid(b) {
		return BuilderDraft{}, fmt.Errorf("invalid builder draft bytes")
	}
	scan := json.NewDecoder(bytes.NewReader(b))
	scan.UseNumber()
	if err := inspectJSON(scan, 0); err != nil {
		return BuilderDraft{}, err
	}
	if _, err := scan.Token(); err != io.EOF {
		return BuilderDraft{}, fmt.Errorf("trailing builder draft content")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var d BuilderDraft
	if err := dec.Decode(&d); err != nil {
		return BuilderDraft{}, err
	}
	canonical, err := EncodeBuilderDraft(d)
	if err != nil {
		return BuilderDraft{}, err
	}
	if !sameShape(b, canonical) {
		return BuilderDraft{}, fmt.Errorf("noncanonical builder draft fields")
	}
	return d, nil
}
