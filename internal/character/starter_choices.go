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
)

type StarterChoices struct {
	Skills               []check.Skill               `json:"skills"`
	Wizard               *magic.WizardChoices        `json:"wizard"`
	ClassSpells          []magic.ClassSpellChoices   `json:"classSpells,omitempty"`
	Languages            []string                    `json:"languages,omitempty"`
	SkillReplacements    map[check.Skill]check.Skill `json:"skillReplacements,omitempty"`
	MagicInitiate        *magic.MagicInitiateChoices `json:"magicInitiate,omitempty"`
	Equipment            *StarterEquipmentChoices    `json:"equipment,omitempty"`
	MagicInitiateChanges []magic.MagicInitiateChange `json:"magicInitiateChanges,omitempty"`
}

type StarterChoicePreview struct {
	Starter              StarterSession
	MissingSkills        int
	SkillOverlaps        []check.Skill
	ClassSkills          []check.Skill
	Languages            []string
	MissingLanguages     int
	Wizard               *magic.WizardAcquisition
	Spells               []magic.SpellView
	ClassMagic           magic.ClassSpellAcquisition
	ClassSpellViews      []magic.SpellView
	MagicInitiate        *magic.MagicInitiateAcquisition
	MissingMagicInitiate bool
	OriginSpells         []magic.SpellView
	CreationEquipment    StarterEquipmentPreview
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
	skills, overlaps, missing, err := resolveClassSkills(o, s.Steps[0].ClassID, choices.Skills, choices.SkillReplacements)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	next := in
	next.Checks = slices.Clone(in.Checks)
	for i := range next.Checks {
		q := &next.Checks[i]
		if q.Kind == check.SkillCheck && slices.Contains(skills, q.Skill) && (q.Rank == check.None || q.Rank == check.Half) {
			q.Rank = check.Proficient
		}
	}
	initial, err := InitialStarterSession(next, d, s)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	// Scholar must be based on an actual class or origin proficiency,
	// not on a rank asserted by a calculation request. Recalculate rather
	// than adding another proficiency bonus to the existing result.
	scholar := initial.Preview.Progression.Scholar
	if scholar != "" {
		trained := slices.Contains(skills, scholar)
		for _, e := range initial.Preview.Origin.Entitlements {
			if e.Grant.Kind == origin.Skill && e.Grant.Target == string(scholar) {
				trained = true
			}
		}
		if !trained {
			return StarterChoicePreview{}, fmt.Errorf("scholar requires an acquired skill proficiency")
		}
		for i := range next.Checks {
			if next.Checks[i].Kind == check.SkillCheck && next.Checks[i].Skill == scholar {
				next.Checks[i].Rank = check.Expertise
			}
		}
		initial, err = InitialStarterSession(next, d, s)
		if err != nil {
			return StarterChoicePreview{}, err
		}
	}
	out := StarterChoicePreview{Starter: initial, MissingSkills: missing, SkillOverlaps: overlaps, ClassSkills: skills, Languages: languages, MissingLanguages: missingLanguages}
	out.CreationEquipment, err = previewStarterEquipment(d, s.Steps[0].ClassID, s.Steps[0].SubclassID, choices.Equipment)
	if err != nil {
		return StarterChoicePreview{}, err
	}
	if err := projectMagicInitiate(&out, choices.MagicInitiate, choices.MagicInitiateChanges, len(s.Steps)); err != nil {
		return StarterChoicePreview{}, err
	}
	if err := projectOrdinaryClassSpells(&out, choices.ClassSpells); err != nil {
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
