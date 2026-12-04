package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterChoices struct {
	Skills               []check.Skill               `json:"skills"`
	OriginSkilled        []string                    `json:"originSkilled,omitempty"`
	Wizard               *magic.WizardChoices        `json:"wizard"`
	ClassSpells          []magic.ClassSpellChoices   `json:"classSpells,omitempty"`
	SpellPackages        []string                    `json:"spellPackages,omitempty"`
	Languages            []string                    `json:"languages,omitempty"`
	SkillReplacements    map[check.Skill]check.Skill `json:"skillReplacements,omitempty"`
	MagicInitiate        *magic.MagicInitiateChoices `json:"magicInitiate,omitempty"`
	HumanMagicInitiate   *magic.MagicInitiateChoices `json:"humanMagicInitiate,omitempty"`
	Equipment            *StarterEquipmentChoices    `json:"equipment,omitempty"`
	MagicInitiateChanges []magic.MagicInitiateChange `json:"magicInitiateChanges,omitempty"`
}

type StarterChoicePreview struct {
	Starter              StarterSession
	MissingSkills        int
	MissingExpertise     int
	Expertise            []check.Skill
	ExpertTools          []string
	SkillOverlaps        []check.Skill
	ClassSkills          []check.Skill
	FeatTools            []string
	ClassTools           []progression.TrainingGrant
	MissingTools         int
	Languages            []string
	MissingLanguages     int
	Wizard               *magic.WizardAcquisition
	Spells               []magic.SpellView
	ClassMagic           magic.ClassSpellAcquisition
	ClassSpellViews      []magic.SpellView
	MagicInitiate        *magic.MagicInitiateAcquisition
	HumanMagicInitiate   *magic.MagicInitiateAcquisition
	MissingMagicInitiate bool
	OriginSpells         []magic.SpellView
	CreationEquipment    StarterEquipmentPreview
	createdSlots         map[int]int64
}

// RogueLanguageOptions lists the open standard and rare language choices.
// Class-specific secret languages are granted by their own features.
func RogueLanguageOptions() []string {
	return []string{"common", "common-sign-language", "draconic", "dwarvish", "elvish", "giant", "gnomish", "goblin", "halfling", "orc", "abyssal", "celestial", "deep-speech", "infernal", "primordial", "sylvan", "undercommon"}
}

func resolveRogueLanguages(s progression.Selection, languages []string) ([]string, error) {
	seen := false
	for _, step := range s.Steps {
		first := step.ClassID == "rogue" && !seen
		if first {
			seen = true
			if !slices.Contains(languages, "thieves-cant") {
				languages = append(languages, "thieves-cant")
			}
		}
		if step.RogueLanguage == "" {
			continue // older saved characters retain their existing languages
		}
		if !first || s.Profile.Edition != ruleset.DnD2024 || !slices.Contains(RogueLanguageOptions(), step.RogueLanguage) || slices.Contains(languages, step.RogueLanguage) {
			return nil, fmt.Errorf("invalid rogue language choice")
		}
		languages = append(languages, step.RogueLanguage)
	}
	return languages, nil
}

// PreviewStarterChoices derives class skill ranks and spell access from choices.
// Other class features remain unsupported; an empty gap list is not play readiness.
func PreviewStarterChoices(in Input, d OriginDraft, s progression.Selection, choices StarterChoices) (StarterChoicePreview, error) {
	if len(s.Steps) == 0 {
		return StarterChoicePreview{}, fmt.Errorf("missing actual progression")
	}
	catalog, err := d.catalog()
	if err != nil {
		return StarterChoicePreview{}, err
	}
	o, err := origin.Resolve(catalog, d.Selection, 1)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	languages, missingLanguages, err := resolveStarterLanguages(o, choices.Languages)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	languages, err = resolveRogueLanguages(s, languages)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	skills, overlaps, missing, err := resolveClassSkills(o, s.Steps[0].ClassID, choices.Skills, choices.SkillReplacements)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	features, err := resolveStarterSkillFeatures(o, s, skills, choices.OriginSkilled...)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	next := in
	next.Checks = slices.Clone(in.Checks)
	for i := range next.Checks {
		q := &next.Checks[i]
		if q.Kind != check.SkillCheck {
			continue
		}
		if slices.Contains(features.Expertise, q.Skill) {
			q.Rank = check.Expertise
		} else if slices.Contains(features.ClassSkills, q.Skill) && (q.Rank == check.None || q.Rank == check.Half) {
			q.Rank = check.Proficient
		}
	}
	initial, err := InitialStarterSession(next, d, s)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	out := StarterChoicePreview{Starter: initial, MissingSkills: missing + features.MissingSkills, MissingExpertise: features.MissingExpertise, Expertise: features.Expertise, ExpertTools: features.ExpertTools, SkillOverlaps: overlaps, ClassSkills: features.ClassSkills, FeatTools: features.FeatTools, ClassTools: features.ClassTools, MissingTools: features.MissingTools, Languages: languages, MissingLanguages: missingLanguages}
	if s.Profile.Edition == ruleset.DnD2024 && s.Steps[0].ClassID == "monk" && choices.Equipment != nil && choices.Equipment.ClassPackage == "a" && choices.Equipment.GearChoice != "" && len(s.Steps[0].ToolGrants) == 1 && choices.Equipment.GearChoice != s.Steps[0].ToolGrants[0] {
		return StarterChoicePreview{}, fmt.Errorf("monk starting equipment must match chosen tool training")
	}
	out.CreationEquipment, err = previewStarterEquipment(d, s.Steps[0].ClassID, s.Steps[0].SubclassID, choices.Equipment)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	changes := slices.Clone(choices.MagicInitiateChanges)
	for i, step := range s.Steps {
		for _, change := range step.MagicExchanges {
			if change.PoolID == magic.MagicInitiatePoolID {
				changes = append(changes, magic.MagicInitiateChange{AtLevel: i + 1, From: change.From, To: change.To})
			}
		}
	}
	slices.SortFunc(changes, func(a, b magic.MagicInitiateChange) int { return a.AtLevel - b.AtLevel })
	if err := projectMagicInitiate(&out, choices.MagicInitiate, changes, len(s.Steps)); err != nil {
		return StarterChoicePreview{}, err
	}
	if err := projectHumanMagicInitiate(&out, choices.HumanMagicInitiate, s); err != nil {
		return StarterChoicePreview{}, err
	}
	if err := projectOrdinaryClassSpells(&out, choices.ClassSpells, choices.SpellPackages...); err != nil {
		return StarterChoicePreview{}, err
	}
	hasWizard := false
	for _, c := range initial.Preview.Progression.Classes {
		if c.ClassID == "wizard" {
			hasWizard = true
		}
	}
	if !hasWizard {
		if choices.Wizard != nil {
			return StarterChoicePreview{}, fmt.Errorf("wizard choices without wizard class")
		}
		return out, nil
	}
	w := magic.WizardChoices{CatalogID: "srd-spells", Version: "v1"}
	if choices.Wizard != nil {
		w = *choices.Wizard
	}
	if len(choices.SpellPackages) > 0 {
		id, version, err := magic.ClassSpellCatalogRef(s.Profile, choices.SpellPackages)
		if err != nil {
			return StarterChoicePreview{}, err
		}
		if choices.Wizard != nil && (w.CatalogID != id || w.Version != version) {
			return StarterChoicePreview{}, fmt.Errorf("wizard catalog differs from selected package set")
		}
		w.CatalogID, w.Version = id, version
	} else if w.CatalogID != "srd-spells" {
		return StarterChoicePreview{}, fmt.Errorf("wizard supplemental catalog requires explicit package opt-in")
	}
	acquired, err := magic.ResolveWizardChoices(s.Profile, initial.Preview.Progression.Classes, initial.Preview.Snapshot.Abilities.Scores.INT, w)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	out.Wizard = &acquired
	mod, err := ability.Modifier(initial.Preview.Snapshot.Abilities.Scores.INT)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	var pools []resource.Recoverable
	for _, p := range initial.Session.Resources {
		if p.Pool.Definition.Kind == resource.SpellSlot || p.Pool.Definition.Kind == resource.PactSlot {
			pools = append(pools, p)
		}
	}
	out.Spells, err = magic.PreviewSpellList(acquired.Selection, initial.Preview.Progression.Classes, "", pools, map[check.Stat]int{check.INT: mod})
	if err != nil {
		return StarterChoicePreview{}, err
	}
	return out, nil
}
