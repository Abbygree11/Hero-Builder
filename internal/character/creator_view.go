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
	Version            int             `json:"version"`
	Profile            ruleset.Ref     `json:"profile"`
	Coverage           string          `json:"coverage"`
	OriginVersion      string          `json:"originVersion"`
	WizardSpellVersion string          `json:"wizardSpellVersion"`
	Origins            []CreatorOrigin `json:"origins"`
	Classes            []CreatorClass  `json:"classes"`
	Skills             []CreatorSkill  `json:"skills"`
	Languages          []string        `json:"languages"`
	Spells             []CreatorSpell  `json:"spells"`
	OriginSpells       []CreatorSpell  `json:"originSpells"`
	MasteryWeapons     []CreatorWeapon `json:"masteryWeapons"`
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
}

type CreatorClass struct {
	ID           string               `json:"id"`
	HitDie       int                  `json:"hitDie"`
	Skills       []check.Skill        `json:"skills"`
	SkillCount   int                  `json:"skillCount"`
	Styles       []string             `json:"styles"`
	MasteryCount int                  `json:"masteryCount"`
	Features     []string             `json:"features"`
	Wizard       *CreatorWizardLimits `json:"wizard,omitempty"`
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

type CreatorSpell struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Level   int      `json:"level"`
	Classes []string `json:"classes"`
	School  string   `json:"school"`
}

type CreatorWeapon struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Mastery string `json:"mastery"`
}

func creatorGrant(g origin.Grant) CreatorGrant {
	return CreatorGrant{ID: g.ID, Kind: g.Kind, Target: g.Target, Value: g.Value}
}

func creatorSpells(profile ruleset.Ref, version string) ([]CreatorSpell, error) {
	c, err := magic.StarterSpellCatalog(profile, "srd-spells", version)
	if err != nil {
		return nil, err
	}
	var out []CreatorSpell
	for _, s := range c.Spells {
		if s.Level <= 1 {
			out = append(out, CreatorSpell{ID: s.ID, Name: s.Name, Level: s.Level, Classes: slices.Clone(s.Classes), School: s.School})
		}
	}
	return out, nil
}

func ProjectCreatorCatalog(profile ruleset.Ref) (CreatorCatalog, error) {
	out := CreatorCatalog{Version: 1, Profile: profile, Coverage: "starter_partial", OriginVersion: "v1", WizardSpellVersion: "v2"}
	if profile.Edition == ruleset.DnD2024 {
		out.OriginVersion = "v2"
	}
	c, err := origin.StarterCatalog(profile, "srd-origin", out.OriginVersion)
	if err != nil {
		return CreatorCatalog{}, err
	}
	for _, def := range c.Definitions {
		row := CreatorOrigin{ID: def.ID, Name: def.Name, Kind: def.Kind, Parent: def.Parent, RequiresVariant: def.RequiresVariant, FixedASI: def.FixedASI, AllowedASI: def.AllowedASI}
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
		row := CreatorClass{ID: def.ID, HitDie: def.HitDie}
		row.Skills, err = progression.StarterSkillOptions(profile, def.ID)
		if err != nil {
			return CreatorCatalog{}, err
		}
		row.SkillCount, err = progression.ValidateStarterSkills(profile, def.ID, nil)
		if err != nil {
			return CreatorCatalog{}, err
		}
		first, err := progression.Resolve(ability.Scores{STR: 10, DEX: 10, CON: 10, INT: 10, WIS: 10, CHA: 10}, progression.Selection{
			Profile: profile, CatalogID: "srd-progression", Version: "v1", AllowMulticlass: true,
			Steps: []progression.Step{{ClassID: def.ID, HPMode: "first"}},
		})
		if err != nil {
			return CreatorCatalog{}, err
		}
		for _, f := range first.Features {
			if f.ClassLevel == 1 {
				row.Features = append(row.Features, f.ID)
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
			row.MasteryCount = first.WeaponMastery.Limit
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
	out.Spells, err = creatorSpells(profile, out.WizardSpellVersion)
	if err != nil {
		return CreatorCatalog{}, err
	}
	if profile.Edition == ruleset.DnD2024 {
		out.OriginSpells, err = creatorSpells(profile, "v3")
		if err != nil {
			return CreatorCatalog{}, err
		}
		w, err := weapon.StarterCatalog(profile, weapon.StarterCatalogID, weapon.StarterVersion)
		if err != nil {
			return CreatorCatalog{}, err
		}
		for _, def := range w.Weapons {
			if def.Mastery != "" {
				out.MasteryWeapons = append(out.MasteryWeapons, CreatorWeapon{ID: def.ID, Name: def.Name, Mastery: string(def.Mastery)})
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
