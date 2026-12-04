package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// CreatorCatalog is a read-only projection of pinned starter content.
// It contains neither selected options nor a default character.
type CreatorCatalog struct {
	Version            int                   `json:"version"`
	Profile            ruleset.Ref           `json:"profile"`
	Coverage           string                `json:"coverage"`
	OriginVersion      string                `json:"originVersion"`
	WizardSpellVersion string                `json:"wizardSpellVersion"`
	Origins            []CreatorOrigin       `json:"origins"`
	Classes            []CreatorClass        `json:"classes"`
	Skills             []CreatorSkill        `json:"skills"`
	SkilledTraining    []string              `json:"skilledTraining,omitempty"`
	Languages          []string              `json:"languages"`
	Spells             []CreatorSpell        `json:"spells"`
	SpellPackages      []CreatorSpellPackage `json:"spellPackages,omitempty"`
	OriginSpells       []CreatorSpell        `json:"originSpells"`
	MasteryWeapons     []CreatorWeapon       `json:"masteryWeapons"`
	Sources            []CreatorSource       `json:"sources"`
}

// CreatorSource describes the distribution source of supported definitions,
// independently of the selected ruleset and future campaign settings.
type CreatorSource struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	World     string `json:"world"`
	Group     string `json:"group"`
	GroupName string `json:"groupName"`
	License   string `json:"license"`
	URL       string `json:"url"`
}

type CreatorGrant struct {
	ID     string           `json:"id"`
	Kind   origin.GrantKind `json:"kind"`
	Target string           `json:"target"`
	Value  int              `json:"value"`
}

type CreatorGroup struct {
	ID      string         `json:"id"`
	Count   int            `json:"count"`
	Options []CreatorGrant `json:"options"`
}

type CreatorOrigin struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Kind            origin.Kind       `json:"kind"`
	Parent          string            `json:"parent"`
	RequiresVariant bool              `json:"requiresVariant"`
	FixedASI        []origin.Increase `json:"fixedAsi"`
	AllowedASI      []effect.Stat     `json:"allowedAsi"`
	Grants          []CreatorGrant    `json:"grants"`
	Choices         []CreatorGroup    `json:"choices"`
	SourceID        string            `json:"sourceId"`
}

type CreatorClass struct {
	ID                    string                   `json:"id"`
	HitDie                int                      `json:"hitDie"`
	Skills                []check.Skill            `json:"skills"`
	FixedTools            []string                 `json:"fixedTools,omitempty"`
	ToolGrantCount        int                      `json:"toolGrantCount,omitempty"`
	ToolGrantOptions      []string                 `json:"toolGrantOptions,omitempty"`
	SkillCount            int                      `json:"skillCount"`
	ExpertiseCount        int                      `json:"expertiseCount"`
	ToolExpertiseOptions  []string                 `json:"toolExpertiseOptions,omitempty"`
	RogueLanguageOptions  []string                 `json:"rogueLanguageOptions,omitempty"`
	Styles                []string                 `json:"styles"`
	MasteryCount          int                      `json:"masteryCount"`
	MasteryOptions        []string                 `json:"masteryOptions,omitempty"`
	Features              []string                 `json:"features"`
	Wizard                *CreatorWizardLimits     `json:"wizard,omitempty"`
	ClassMagic            *CreatorClassMagicLimits `json:"classMagic,omitempty"`
	SourceID              string                   `json:"sourceId"`
	FirstSubclasses       []string                 `json:"firstSubclasses"`
	FirstSubclassFeatures map[string][]string      `json:"firstSubclassFeatures,omitempty"`
	Manual                bool                     `json:"manual"`
	GoldDice              int                      `json:"goldDice"`
	GoldMultiplier        int                      `json:"goldMultiplier"`
	GoldPackage           string                   `json:"goldPackage"`
	GoldGP                int64                    `json:"goldGp"`

	EquipmentPackages []CreatorEquipmentPackage `json:"equipmentPackages,omitempty"`
	LegacyPackage     *CreatorLegacyPackage     `json:"legacyPackage,omitempty"`
}

type CreatorClassMagicLimits struct {
	Ability       check.Stat  `json:"ability"`
	CantripLimit  int         `json:"cantripLimit"`
	SpellsByScore map[int]int `json:"spellsByScore"`
	Known         bool        `json:"known"`
}

type CreatorWizardLimits struct {
	CantripLimit int         `json:"cantripLimit"`
	BookLimit    int         `json:"bookLimit"`
	Prepared     map[int]int `json:"preparedByIntelligence"`
}

type CreatorSkill struct {
	ID   check.Skill `json:"id"`
	Stat check.Stat  `json:"stat"`
}

type CreatorSpellPackage struct {
	ID     string         `json:"id"`
	Source CreatorSource  `json:"source"`
	Spells []CreatorSpell `json:"spells"`
}

type CreatorSpell struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Level    int      `json:"level"`
	Classes  []string `json:"classes"`
	School   string   `json:"school"`
	SourceID string   `json:"sourceId"`
}

type CreatorWeapon struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Mastery  string `json:"mastery"`
	SourceID string `json:"sourceId"`
}

func creatorGrant(g origin.Grant) CreatorGrant {
	return CreatorGrant{ID: g.ID, Kind: g.Kind, Target: g.Target, Value: g.Value}
}

func creatorSpells(profile ruleset.Ref, version, sourceID string) ([]CreatorSpell, error) {
	c, err := magic.StarterSpellCatalog(profile, "srd-spells", version)
	if err != nil {
		return nil, err
	}
	var out []CreatorSpell
	for _, s := range c.Spells {
		if s.Level <= 1 {
			out = append(out, CreatorSpell{ID: s.ID, Name: s.Name, Level: s.Level, Classes: slices.Clone(s.Classes), School: s.School, SourceID: sourceID})
		}
	}
	return out, nil
}

// coreCreatorSource is provenance for the supported starter definitions,
// not the full reference compendium or a permission to select its entries.
func coreCreatorSource(profile ruleset.Ref, c origin.Catalog) CreatorSource {
	source := CreatorSource{ID: "srd-5-1", Name: "SRD 5.1", Kind: "official", World: "core", Group: "core", GroupName: "Core D&D", License: c.License, URL: c.Source}
	if profile.Edition == ruleset.DnD2024 {
		source.ID, source.Name = "srd-5-2-1", "SRD 5.2.1"
	}
	return source
}

func ProjectCreatorCatalog(profile ruleset.Ref) (CreatorCatalog, error) {
	out := CreatorCatalog{Version: 1, Profile: profile, Coverage: "starter_partial", OriginVersion: "v1", WizardSpellVersion: "v4"}
	out.SkilledTraining = starterSkilledOptions(origin.Result{Profile: profile}, nil, nil)
	if profile.Edition == ruleset.DnD2024 {
		out.OriginVersion = "v2"
	}
	c, err := origin.StarterCatalog(profile, "srd-origin", out.OriginVersion)
	if err != nil {
		return CreatorCatalog{}, err
	}
	source := coreCreatorSource(profile, c)
	out.Sources = []CreatorSource{source}
	for _, def := range c.Definitions {
		row := CreatorOrigin{ID: def.ID, Name: def.Name, Kind: def.Kind, Parent: def.Parent, RequiresVariant: def.RequiresVariant, FixedASI: def.FixedASI, AllowedASI: def.AllowedASI, SourceID: source.ID}
		for _, g := range def.Grants {
			if g.MinLevel <= 1 {
				row.Grants = append(row.Grants, creatorGrant(g))
			}
		}
		for _, group := range def.Choices {
			row.Choices = append(row.Choices, CreatorGroup{ID: group.ID, Count: group.Count, Options: wireSlice(group.Options, creatorGrant)})
		}
		out.Origins = append(out.Origins, row)
	}
	defs, err := progression.StarterClasses(profile, "srd-progression", "v1")
	if err != nil {
		return CreatorCatalog{}, err
	}
	for _, def := range defs {
		row := CreatorClass{ID: def.ID, HitDie: def.HitDie, SourceID: source.ID, Manual: progression.ManualClass(def.ID)}
		row.GoldDice, row.GoldMultiplier, row.GoldGP, err = classStartingGold(def.ID)
		if err != nil {
			return CreatorCatalog{}, err
		}
		row.GoldPackage = "gold"
		if profile.Edition == ruleset.DnD2024 {
			row.GoldPackage = "b"
			if def.ID == "fighter" {
				row.GoldPackage = "c"
			}
		}
		if profile.Edition == ruleset.DnD2024 {
			row.EquipmentPackages, err = modernCreatorPackages(profile, def.ID)
			if err != nil {
				return CreatorCatalog{}, err
			}
		} else {
			plan, err := legacyCreatorPackage(profile, def.ID)
			if err != nil {
				return CreatorCatalog{}, err
			}
			row.LegacyPackage = &plan
		}
		firstStep := progression.Step{ClassID: def.ID, HPMode: "first"}
		if def.SubclassLevel == 1 {
			row.FirstSubclasses = slices.Clone(def.Subclasses)
			firstStep.SubclassID = def.Subclasses[0]
		}
		row.Skills, err = progression.StarterSkillOptions(profile, def.ID)
		if err != nil {
			return CreatorCatalog{}, err
		}
		row.FixedTools = progression.FixedClassTools(profile, def.ID, true)
		row.ToolGrantOptions, row.ToolGrantCount, err = starterClassToolOptions(profile, def.ID, true, 1)
		if err != nil {
			return CreatorCatalog{}, err
		}
		if profile.Edition == ruleset.DnD2024 && def.ID == "rogue" {
			row.RogueLanguageOptions = RogueLanguageOptions()
		}
		row.ExpertiseCount = progression.ExpertiseCount(profile, def.ID, 1)
		if profile.Edition == ruleset.DnD2014 && def.ID == "rogue" {
			row.ToolExpertiseOptions = []string{"thieves-tools"}
		}
		row.SkillCount, err = progression.ValidateStarterSkills(profile, def.ID, nil)
		if err != nil {
			return CreatorCatalog{}, err
		}
		first, err := progression.Resolve(ability.Scores{STR: 10, DEX: 10, CON: 10, INT: 10, WIS: 10, CHA: 10}, progression.Selection{
			Profile: profile, CatalogID: "srd-progression", Version: "v1", AllowMulticlass: true,
			Steps: []progression.Step{firstStep},
		})
		if err != nil {
			return CreatorCatalog{}, err
		}
		for _, f := range first.Features {
			if f.ClassLevel == 1 && f.SubclassID == "" {
				row.Features = append(row.Features, f.ID)
			} else if f.ClassLevel == 1 && f.SubclassID != "" && f.ID != "subclass" {
				if row.FirstSubclassFeatures == nil {
					row.FirstSubclassFeatures = map[string][]string{}
				}
				row.FirstSubclassFeatures[f.SubclassID] = append(row.FirstSubclassFeatures[f.SubclassID], f.ID)
			}
		}
		if def.ID != "wizard" {
			limits := &CreatorClassMagicLimits{SpellsByScore: map[int]int{}}
			for score := 1; score <= 30; score++ {
				m, err := magic.OrdinaryClassSpellLimit(profile, first.Classes[0], score)
				if err != nil {
					return CreatorCatalog{}, err
				}
				limits.Ability, limits.CantripLimit, limits.Known = m.Ability, m.Cantrips, m.Known
				limits.SpellsByScore[score] = m.Spells
			}
			if limits.Ability != "" {
				row.ClassMagic = limits
			}
		}
		if def.ID == "wizard" {
			limits := &CreatorWizardLimits{Prepared: map[int]int{}}
			for intelligence := 1; intelligence <= 30; intelligence++ {
				w, err := magic.ResolveWizardChoices(profile, first.Classes, intelligence, magic.WizardChoices{CatalogID: "srd-spells", Version: out.WizardSpellVersion})
				if err != nil {
					return CreatorCatalog{}, err
				}
				limits.CantripLimit = w.CantripLimit
				limits.Prepared[intelligence] = w.PreparedLimit
				for _, gap := range w.Missing {
					if gap.Kind == "spellbook" && gap.ClassLevel == 1 {
						limits.BookLimit = gap.Count
					}
				}
			}
			row.Wizard = limits
		}
		if def.ID == "fighter" {
			styles, err := progression.StarterFightingStyles(profile)
			if err != nil {
				return CreatorCatalog{}, err
			}
			for _, style := range styles {
				row.Styles = append(row.Styles, style.ID)
			}
		}
		row.MasteryCount = first.WeaponMastery.Limit
		row.MasteryOptions, err = progression.MasteryOptions(first, def.ID)
		if err != nil {
			return CreatorCatalog{}, err
		}
		out.Classes = append(out.Classes, row)
	}
	for _, q := range builderInput(ability.Scores{}).Checks {
		if q.Kind == check.SkillCheck {
			stat, err := check.DefaultStat(q.Skill)
			if err != nil {
				return CreatorCatalog{}, err
			}
			out.Skills = append(out.Skills, CreatorSkill{ID: q.Skill, Stat: stat})
		}
	}
	out.Languages, err = StarterLanguageOptions(profile)
	if err != nil {
		return CreatorCatalog{}, err
	}
	out.Spells, err = creatorSpells(profile, out.WizardSpellVersion, source.ID)
	if err != nil {
		return CreatorCatalog{}, err
	}
	if profile.Edition == ruleset.DnD2014 {
		catalog, err := magic.StarterSpellCatalog(profile, magic.STDSCatalogID, magic.STDSCatalogVersion)
		if err != nil {
			return CreatorCatalog{}, err
		}
		supplement := CreatorSource{ID: magic.STDSCatalogID, Name: "Spells That Don't Suck", Kind: "third-party", World: "core", Group: "third-party", GroupName: "Third-party content", License: catalog.License, URL: catalog.Source}
		pkg := CreatorSpellPackage{ID: magic.STDSCatalogID + "/" + magic.STDSCatalogVersion, Source: supplement}
		for _, spell := range catalog.Spells {
			if spell.Level <= 1 {
				pkg.Spells = append(pkg.Spells, CreatorSpell{ID: spell.ID, Name: spell.Name, Level: spell.Level, Classes: slices.Clone(spell.Classes), School: spell.School, SourceID: supplement.ID})
			}
		}
		out.SpellPackages = append(out.SpellPackages, pkg)
		out.Sources = append(out.Sources, supplement)
	}
	if profile.Edition == ruleset.DnD2024 {
		out.OriginSpells, err = creatorSpells(profile, "v3", source.ID)
		if err != nil {
			return CreatorCatalog{}, err
		}
		w, err := weapon.StarterCatalog(profile, weapon.StarterCatalogID, weapon.StarterVersion)
		if err != nil {
			return CreatorCatalog{}, err
		}
		for _, def := range w.Weapons {
			if def.Mastery != "" {
				out.MasteryWeapons = append(out.MasteryWeapons, CreatorWeapon{ID: def.ID, Name: def.Name, Mastery: string(def.Mastery), SourceID: source.ID})
			}
		}
	}
	return out, nil
}

type CreatorPreview struct {
	Version       int            `json:"version"`
	Ready         bool           `json:"ready"`
	Gaps          []string       `json:"gaps"`
	Abilities     wireScores     `json:"abilities"`
	MaximumHP     wireDecimal    `json:"maximumHp"`
	Proficiency   int            `json:"proficiency"`
	Wizard        *CreatorWizard `json:"wizard,omitempty"`
	MissingSkills int            `json:"missingSkills"`
	SkillOverlaps []check.Skill  `json:"skillOverlaps"`
	Candidate     *StarterSheet  `json:"candidate,omitempty"`
}

type CreatorWizard struct {
	CantripLimit  int                     `json:"cantripLimit"`
	PreparedLimit int                     `json:"preparedLimit"`
	Missing       []magic.WizardChoiceGap `json:"missing"`
}

// PrepareCreator is pure. A complete candidate is initialized in memory, not
// persisted. Incomplete valid drafts expose actual diagnostics, never fake HP.
func PrepareCreator(id, name string, draft BuilderDraft, personal PersonalDetails) (CreatorPreview, Document, error) {
	if len(draft.Progression.Steps) != 1 {
		return CreatorPreview{}, Document{}, fmt.Errorf("creator requires exactly one level")
	}
	if err := validatePersonalDetails(&personal); err != nil {
		return CreatorPreview{}, Document{}, err
	}
	// The creator does not ask permission to multiclass; actual advancement
	// still checks the exact profile and both classes' prerequisites.
	draft.Progression.AllowMulticlass = true
	d, err := NewBuilderDocument(id, name, draft)
	if err != nil {
		return CreatorPreview{}, Document{}, err
	}
	p, err := PreviewBuilderDraft(*d.Draft)
	if err != nil {
		return CreatorPreview{}, Document{}, err
	}
	gaps, err := StarterCreationGaps(d)
	if err != nil {
		return CreatorPreview{}, Document{}, err
	}
	snap := p.Starter.Preview.Snapshot
	out := CreatorPreview{Version: 1, Ready: len(gaps) == 0, Gaps: append([]string{}, gaps...), Abilities: toWireScores(snap.Abilities.Scores), MaximumHP: wireDecimal(snap.HP.Maximum), Proficiency: snap.Proficiency, MissingSkills: p.MissingSkills, SkillOverlaps: p.SkillOverlaps}
	if p.Wizard != nil {
		out.Wizard = &CreatorWizard{CantripLimit: p.Wizard.CantripLimit, PreparedLimit: p.Wizard.PreparedLimit, Missing: p.Wizard.Missing}
	}
	if !out.Ready {
		return out, Document{}, nil
	}
	d, err = InitializeStarterDocument(d)
	if err != nil {
		return CreatorPreview{}, Document{}, err
	}
	if personal != (PersonalDetails{}) {
		d.Starter.Personal = &personal
	}
	v, err := ProjectStarterSheet(d, 1)
	if err != nil {
		return CreatorPreview{}, Document{}, err
	}
	out.Candidate = &v
	return out, d, nil
}
