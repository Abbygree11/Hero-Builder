package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type SheetSpellName struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Level wireInt `json:"level"`
}

type SheetWizardBook struct {
	CatalogID      string           `json:"catalogId"`
	CatalogVersion string           `json:"catalogVersion"`
	PreparedLimit  wireInt          `json:"preparedLimit"`
	Book           []SheetSpellName `json:"book"`
	Prepared       []string         `json:"prepared"`
	Cantrips       []string         `json:"cantrips"`
}

type SheetNextClass struct {
	ClassID               string                   `json:"classId"`
	ClassLevel            wireInt                  `json:"classLevel"`
	HitDie                wireInt                  `json:"hitDie"`
	Subclasses            []string                 `json:"subclasses"`
	SourceID              string                   `json:"sourceId"`
	SubclassSources       map[string]string        `json:"subclassSources"`
	RequiresASI           bool                     `json:"requiresAsi"`
	Improvements          [][]BuilderIncrease      `json:"improvements"`
	Feats                 []string                 `json:"feats"`
	FeatIncreases         map[string][]effect.Stat `json:"featIncreases,omitempty"`
	FeatTrainingOptions   []string                 `json:"featTrainingOptions,omitempty"`
	WeaponMasteryRequired wireInt                  `json:"weaponMasteryRequired"`
	WeaponMasteryOptions  []string                 `json:"weaponMasteryOptions"`
	StyleRequired         bool                     `json:"styleRequired"`
	StyleOptions          []string                 `json:"styleOptions"`
	ReplaceStyleOptions   []string                 `json:"replaceStyleOptions"`
	ScholarRequired       bool                     `json:"scholarRequired"`
	ScholarOptions        []check.Skill            `json:"scholarOptions"`
	ExpertiseCount        int                      `json:"expertiseCount"`
	ToolExpertiseOptions  []string                 `json:"toolExpertiseOptions,omitempty"`
	RogueLanguageOptions  []string                 `json:"rogueLanguageOptions,omitempty"`
	ExpertiseOptions      []check.Skill            `json:"expertiseOptions"`
	ExpertiseTrained      []check.Skill            `json:"expertiseTrained"`
	SkillGrantCount       int                      `json:"skillGrantCount"`
	ToolGrantCount        int                      `json:"toolGrantCount,omitempty"`
	ToolGrantOptions      []string                 `json:"toolGrantOptions,omitempty"`
	SkillGrantOptions     []check.Skill            `json:"skillGrantOptions"`
	MetamagicRequired     int                      `json:"metamagicRequired,omitempty"`
	MetamagicOptions      []string                 `json:"metamagicOptions,omitempty"`
	MetamagicKnown        []string                 `json:"metamagicKnown,omitempty"`
	Blocked               string                   `json:"blocked,omitempty"`
}

type SheetClassPreparation struct {
	ClassID         string           `json:"classId"`
	CatalogID       string           `json:"catalogId"`
	CatalogVersion  string           `json:"catalogVersion"`
	Limit           wireInt          `json:"limit"`
	MaxReplacements int              `json:"maxReplacements"`
	Prepared        []string         `json:"prepared"`
	Options         []SheetSpellName `json:"options"`
}

type SheetMagicExchange struct {
	PoolID         string           `json:"poolId"`
	FeatID         string           `json:"featId"`
	CatalogVersion string           `json:"catalogVersion"`
	Known          []SheetSpellName `json:"known"`
	Options        []SheetSpellName `json:"options"`
}

type SheetMasteryClass struct {
	ClassID         string   `json:"classId"`
	Mastered        []string `json:"mastered"`
	Options         []string `json:"options"`
	MaxReplacements int      `json:"maxReplacements"`
}

type SheetDevelopment struct {
	MasteryClasses   []SheetMasteryClass         `json:"masteryClasses,omitempty"`
	MagicExchanges   []SheetMagicExchange        `json:"magicExchanges,omitempty"`
	FeatMagicOptions map[string][]SheetSpellName `json:"featMagicOptions,omitempty"`
	NextClasses      []SheetNextClass            `json:"nextClasses"`
	Sources          []CreatorSource             `json:"sources"`
	Wizard           *SheetWizardBook            `json:"wizard,omitempty"`
	ClassPreparation []SheetClassPreparation     `json:"classPreparation"`
	Mastered         []string                    `json:"mastered"`
	MasteryOptions   []string                    `json:"masteryOptions"`
}

func sheetDevelopment(d BuilderDraft, p StarterChoicePreview) (SheetDevelopment, error) {
	cat, err := d.Origin.catalog()
	if err != nil {
		return SheetDevelopment{}, err
	}
	initial, err := origin.Resolve(cat, d.Origin.Selection, 1)
	if err != nil {
		return SheetDevelopment{}, err
	}
	start, err := effect.ResolveAbilities(d.Base, ability.Standard, initial.Sources, nil)
	if err != nil {
		return SheetDevelopment{}, err
	}
	options, err := progression.NextOptions(start.Scores, d.Progression.selection())
	if err != nil {
		return SheetDevelopment{}, err
	}
	r := p.Starter.Preview.Progression
	source := coreCreatorSource(r.Profile, cat)
	out := SheetDevelopment{Mastered: slices.Clone(r.WeaponMastery.Weapons), Sources: []CreatorSource{source}}
	if r.Profile.Edition == ruleset.DnD2024 {
		catalog, err := magic.StarterSpellCatalog(r.Profile, "srd-spells", "v4")
		if err != nil {
			return SheetDevelopment{}, err
		}
		out.FeatMagicOptions = map[string][]SheetSpellName{}
		for _, class := range []string{"cleric", "druid", "wizard"} {
			for _, spell := range catalog.Spells {
				if spell.Level <= 1 && slices.Contains(spell.Classes, class) {
					id := "magic-initiate-" + class
					out.FeatMagicOptions[id] = append(out.FeatMagicOptions[id], SheetSpellName{ID: spell.ID, Name: spell.Name, Level: wireInt(spell.Level)})
				}
			}
		}
	}
	for _, a := range starterMagicInitiates(p) {
		catalog, err := magic.StarterSpellCatalog(r.Profile, a.Selection.CatalogID, a.Selection.Version)
		if err != nil {
			return SheetDevelopment{}, err
		}
		row := SheetMagicExchange{PoolID: a.PoolID, FeatID: "magic-initiate-" + a.List, CatalogVersion: a.Selection.Version}
		for _, spell := range catalog.Spells {
			if spell.Level > 1 || !slices.Contains(spell.Classes, a.List) {
				continue
			}
			entry := SheetSpellName{ID: spell.ID, Name: spell.Name, Level: wireInt(spell.Level)}
			if slices.ContainsFunc(a.Selection.Access, func(access magic.SpellAccess) bool { return access.SpellID == spell.ID }) {
				row.Known = append(row.Known, entry)
			} else {
				row.Options = append(row.Options, entry)
			}
		}
		out.MagicExchanges = append(out.MagicExchanges, row)
	}
	styles, err := progression.StarterFightingStyles(r.Profile)
	if err != nil {
		return SheetDevelopment{}, err
	}
	for _, o := range options {
		row := SheetNextClass{
			ClassID: o.ClassID, ClassLevel: wireInt(o.ClassLevel), HitDie: wireInt(o.HitDie),
			Subclasses: o.Subclasses, SourceID: source.ID, RequiresASI: o.RequiresASI, Feats: o.Feats, FeatIncreases: o.FeatIncreases,
			WeaponMasteryRequired: wireInt(o.WeaponMasteryRequired), WeaponMasteryOptions: o.WeaponMasteryOptions, Blocked: o.Blocked,
		}
		row.Feats = slices.DeleteFunc(slices.Clone(row.Feats), func(id string) bool {
			for _, e := range p.Starter.Preview.Origin.Entitlements {
				if e.Grant.Kind == origin.Feat && (e.Grant.Target == id || strings.HasPrefix(id, "magic-initiate-") && e.Grant.Target == "human-"+id) && id != "skilled" {
					return true
				}
			}
			return false
		})
		if o.ClassID == "sorcerer" {
			row.MetamagicRequired = progression.MetamagicAdditions(r.Profile, o.ClassLevel)
			for _, id := range progression.MetamagicOptions(r.Profile) {
				if !slices.Contains(r.Metamagic.Known, id) {
					row.MetamagicOptions = append(row.MetamagicOptions, id)
				}
			}
			if r.Profile.Edition == ruleset.DnD2024 {
				row.MetamagicKnown = slices.Clone(r.Metamagic.Known)
			}
		}
		if len(o.Subclasses) != 0 {
			row.SubclassSources = map[string]string{}
			for _, id := range o.Subclasses {
				row.SubclassSources[id] = source.ID
			}
		}
		for _, option := range o.Improvements {
			row.Improvements = append(row.Improvements, wireSlice(option, func(i progression.Increase) BuilderIncrease {
				return BuilderIncrease{Stat: i.Stat, Amount: i.Amount}
			}))
		}
		if o.ClassID == "fighter" {
			additional := 10
			if r.Profile.Edition == ruleset.DnD2024 {
				additional = 7
			}
			champion := slices.ContainsFunc(r.Classes, func(c magic.ClassLevel) bool { return c.ClassID == "fighter" && c.SubclassID == "champion" })
			row.StyleRequired = o.ClassLevel == 1 || champion && o.ClassLevel == additional
			for _, style := range styles {
				if r.FightingStyles.Has(style.ID) {
					continue
				}
				if row.StyleRequired {
					row.StyleOptions = append(row.StyleOptions, style.ID)
				}
				if r.Profile.Edition == ruleset.DnD2024 && o.ClassLevel > 1 {
					row.ReplaceStyleOptions = append(row.ReplaceStyleOptions, style.ID)
				}
			}
		}
		trained := starterTrainedSkills(p.Starter.Preview.Origin, p.ClassSkills)
		if slices.Contains(row.Feats, "skilled") {
			tools := slices.Clone(p.FeatTools)
			for _, grant := range p.ClassTools {
				tools = append(tools, grant.Target)
			}
			for _, grant := range progression.ClassToolTraining(r) {
				tools = append(tools, grant.Target)
			}
			tools = append(tools, progression.FixedClassTools(r.Profile, o.ClassID, false)...)
			row.FeatTrainingOptions = starterSkilledOptions(p.Starter.Preview.Origin, trained, tools)
			if len(row.FeatTrainingOptions) < 3 {
				row.Feats = slices.DeleteFunc(row.Feats, func(id string) bool { return id == "skilled" })
			}
		}
		subclass := ""
		for _, c := range r.Classes {
			if c.ClassID == o.ClassID {
				subclass = c.SubclassID
			}
		}
		if len(o.Subclasses) == 1 {
			subclass = o.Subclasses[0]
		}
		skillOptions, count, err := progression.AdditionalSkillChoices(r.Profile, o.ClassID, subclass, o.ClassLevel, len(d.Progression.Steps)+1)
		if err != nil {
			return SheetDevelopment{}, err
		}
		row.ToolGrantOptions, row.ToolGrantCount, err = starterClassToolOptions(r.Profile, o.ClassID, false, o.ClassLevel)
		if err != nil {
			return SheetDevelopment{}, err
		}
		row.SkillGrantCount = count
		for _, skill := range skillOptions {
			if !slices.Contains(trained, skill) {
				row.SkillGrantOptions = append(row.SkillGrantOptions, skill)
			}
		}
		if r.Profile.Edition == ruleset.DnD2024 && o.ClassID == "rogue" && o.ClassLevel == 1 {
			for _, lang := range RogueLanguageOptions() {
				if !slices.Contains(p.Languages, lang) {
					row.RogueLanguageOptions = append(row.RogueLanguageOptions, lang)
				}
			}
		}
		row.ExpertiseCount = progression.ExpertiseCount(r.Profile, o.ClassID, o.ClassLevel)
		if row.ExpertiseCount > 0 {
			if r.Profile.Edition == ruleset.DnD2014 && o.ClassID == "rogue" && !slices.Contains(p.ExpertTools, "thieves-tools") {
				row.ToolExpertiseOptions = []string{"thieves-tools"}
			}
			for _, skill := range trained {
				if !slices.Contains(p.Expertise, skill) {
					row.ExpertiseTrained = append(row.ExpertiseTrained, skill)
				}
			}
			row.ExpertiseOptions = append(slices.Clone(row.ExpertiseTrained), row.SkillGrantOptions...)
		}
		if row.Blocked == "" && (len(row.SkillGrantOptions) < row.SkillGrantCount || len(row.ExpertiseTrained)+row.SkillGrantCount+len(row.ToolExpertiseOptions) < row.ExpertiseCount) {
			row.Blocked = "no_supported_advancement_choice"
		}
		if o.ClassID == "wizard" && o.ClassLevel == 2 && r.Profile.Edition == ruleset.DnD2024 {
			row.ScholarRequired = true
			skills, err := progression.ScholarOptions(r.Profile)
			if err != nil {
				return SheetDevelopment{}, err
			}
			for _, skill := range skills {
				trained := slices.Contains(p.ClassSkills, skill)
				for _, e := range p.Starter.Preview.Origin.Entitlements {
					if e.Grant.Kind == origin.Skill && e.Grant.Target == string(skill) {
						trained = true
					}
				}
				if trained && !slices.Contains(p.Expertise, skill) {
					row.ScholarOptions = append(row.ScholarOptions, skill)
				}
			}
			if len(row.ScholarOptions) == 0 && row.Blocked == "" {
				row.Blocked = "no_supported_advancement_choice"
			}
		}
		out.NextClasses = append(out.NextClasses, row)
	}
	for _, class := range r.Classes {
		limit := progression.MasteryRestLimit(r.Profile, class.ClassID)
		if limit == 0 {
			continue
		}
		row := SheetMasteryClass{ClassID: class.ClassID, MaxReplacements: limit}
		for _, choice := range r.WeaponMastery.Selections {
			if choice.ClassID == class.ClassID {
				row.Mastered = append(row.Mastered, choice.WeaponID)
			}
		}
		row.Options, err = progression.MasteryOptions(r, class.ClassID)
		if err != nil {
			return SheetDevelopment{}, err
		}
		out.MasteryClasses = append(out.MasteryClasses, row)
	}
	if len(out.Mastered) != 0 {
		w, err := weapon.StarterCatalog(r.Profile, weapon.StarterCatalogID, weapon.StarterVersion)
		if err != nil {
			return SheetDevelopment{}, err
		}
		for _, def := range w.Weapons {
			if def.Mastery != "" && !slices.Contains(out.Mastered, def.ID) {
				out.MasteryOptions = append(out.MasteryOptions, def.ID)
			}
		}
	}
	if p.Wizard != nil && d.Choices.Wizard != nil {
		w := d.Choices.Wizard
		catalog, err := magic.StarterSpellCatalog(r.Profile, w.CatalogID, w.Version)
		if err != nil {
			return SheetDevelopment{}, err
		}
		book := &SheetWizardBook{CatalogID: w.CatalogID, CatalogVersion: w.Version, PreparedLimit: wireInt(p.Wizard.PreparedLimit), Prepared: slices.Clone(w.Prepared), Cantrips: slices.Clone(w.Cantrips)}
		for _, learned := range w.Book {
			for _, def := range catalog.Spells {
				if def.ID == learned.SpellID {
					book.Book = append(book.Book, SheetSpellName{ID: def.ID, Name: def.Name, Level: wireInt(def.Level)})
					break
				}
			}
		}
		out.Wizard = book
	}
	for _, c := range r.Classes {
		limit, ok := p.ClassMagic.Limits[c.ClassID]
		replacements := magic.DailyPreparationReplacements(r.Profile, c.ClassID)
		current, index := storedClassSpells(d.Choices.ClassSpells, c.ClassID)
		if !ok || replacements == 0 || index < 0 {
			continue
		}
		row := SheetClassPreparation{ClassID: c.ClassID, CatalogID: p.ClassMagic.Selection.CatalogID, CatalogVersion: p.ClassMagic.Selection.Version, Limit: wireInt(limit.Spells), MaxReplacements: replacements, Prepared: slices.Clone(current.Spells)}
		catalog, err := magic.StarterSpellCatalog(r.Profile, row.CatalogID, row.CatalogVersion)
		if err != nil {
			return SheetDevelopment{}, err
		}
		for _, spell := range catalog.Spells {
			if spell.Level > 0 && spell.Level <= limit.MaxSpellLevel && slices.Contains(spell.Classes, c.ClassID) {
				row.Options = append(row.Options, SheetSpellName{ID: spell.ID, Name: spell.Name, Level: wireInt(spell.Level)})
			}
		}
		out.ClassPreparation = append(out.ClassPreparation, row)
	}
	return out, nil
}

type SheetPoolChange struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Before  *wireDecimal `json:"before,omitempty"`
	After   wireDecimal  `json:"after"`
	Removed bool         `json:"removed,omitempty"`
}

type SheetAdvancementChoices struct {
	CatalogID      string           `json:"catalogId"`
	CatalogVersion string           `json:"catalogVersion"`
	NewCatalog     bool             `json:"newCatalog"`
	CantripCount   wireInt          `json:"cantripCount"`
	BookCount      wireInt          `json:"bookCount"`
	PreparedCount  wireInt          `json:"preparedCount"`
	CantripOptions []SheetSpellName `json:"cantripOptions"`
	BookOptions    []SheetSpellName `json:"bookOptions"`
	KnownBook      []SheetSpellName `json:"knownBook"`
}

type SheetAdvancementPlan struct {
	HPBefore      wireDecimal               `json:"hpBefore"`
	HPAfter       wireDecimal               `json:"hpAfter"`
	Pools         []SheetPoolChange         `json:"pools"`
	Wizard        *SheetAdvancementChoices  `json:"wizard,omitempty"`
	ClassMagic    *SheetClassMagicPlan      `json:"classMagic,omitempty"`
	PersonalPools []SheetPersonalPoolChange `json:"personalPools,omitempty"`
}

type SheetPersonalPoolChange struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	CapacityBefore  int    `json:"capacityBefore"`
	CapacityAfter   int    `json:"capacityAfter"`
	RemainingBefore int    `json:"remainingBefore"`
	RemainingAfter  int    `json:"remainingAfter"`
}

// ProjectStarterAdvancementPlan calculates only new maxima and required
// choices, not a candidate balance or a committed character. No initial
// session balance is ever returned as an actual current balance.
func ProjectStarterAdvancementPlan(d Document, level BuilderLevel) (SheetAdvancementPlan, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return SheetAdvancementPlan{}, err
	}
	if next.Starter.Turn.Mode != action.Untracked || next.Starter.Conditions.Status != health.ActiveLife {
		return SheetAdvancementPlan{}, fmt.Errorf("advancement unavailable")
	}
	before, err := RestoreStarterBuild(next.savedStarter())
	if err != nil {
		return SheetAdvancementPlan{}, err
	}
	draft := *next.Draft
	draft.Progression.Steps = append(slices.Clone(draft.Progression.Steps), level)
	newCatalog := level.ClassID == "wizard" && draft.Choices.Wizard == nil
	if newCatalog {
		id, version, err := magic.ClassSpellCatalogRef(draft.Progression.Profile, draft.Choices.SpellPackages)
		if err != nil {
			return SheetAdvancementPlan{}, err
		}
		draft.Choices.Wizard = &magic.WizardChoices{CatalogID: id, Version: version}
	}
	after, err := PreviewBuilderDraft(draft)
	if err != nil {
		return SheetAdvancementPlan{}, err
	}
	r := after.Starter.Preview.Progression
	if after.MissingSkills != 0 || after.MissingTools != 0 || after.MissingExpertise != 0 || r.MissingScholar || r.Metamagic.Missing != 0 || len(r.FightingStyles.MissingLevels) != 0 || len(r.WeaponMastery.Missing) != 0 {
		return SheetAdvancementPlan{}, fmt.Errorf("incomplete class choices")
	}
	if err := applyStarterRuntimeItemEffects(&after.Starter, starterItemSources(next.Profile, next.Starter)); err != nil {
		return SheetAdvancementPlan{}, err
	}
	if err := applyStarterExhaustion(&after.Starter, next.Starter.Conditions); err != nil {
		return SheetAdvancementPlan{}, err
	}
	old, target := before.Preview.Starter.Session, after.Starter.Session
	out := SheetAdvancementPlan{HPBefore: wireDecimal(old.HP.Maximum), HPAfter: wireDecimal(target.HP.Maximum)}
	oldSnap, newSnap := before.Preview.Starter.Preview.Snapshot, after.Starter.Preview.Snapshot
	for _, g := range sheetPersonalAbilities(next.Starter, oldSnap.Level, oldSnap.Proficiency, starterClassLevels(before.Preview.Starter.Preview)) {
		capacity := g.StarterPersonalAbilityGroup.capacity(newSnap.Level, newSnap.Proficiency, starterClassLevels(after.Starter.Preview))
		if capacity != g.Capacity {
			out.PersonalPools = append(out.PersonalPools, SheetPersonalPoolChange{ID: g.ID, Name: g.Name, CapacityBefore: g.Capacity, CapacityAfter: capacity, RemainingBefore: g.Remaining, RemainingAfter: max(0, capacity-g.Spent)})
		}
	}
	existing := map[string]int64{}
	for _, entry := range old.HitDice {
		existing[entry.Pool.Definition.ID] = entry.Pool.State.Capacity
	}
	for _, entry := range old.Resources {
		existing[entry.Pool.Definition.ID] = entry.Pool.State.Capacity
	}
	add := func(p resource.Pool) {
		id, capacity := p.Definition.ID, p.State.Capacity
		value, ok := existing[id]
		if ok && value == capacity {
			return
		}
		change := SheetPoolChange{ID: id, Name: p.Definition.Name, After: wireDecimal(capacity)}
		if ok {
			b := wireDecimal(value)
			change.Before = &b
		}
		out.Pools = append(out.Pools, change)
	}
	for _, entry := range target.HitDice {
		add(entry.Pool)
	}
	for _, entry := range target.Resources {
		add(entry.Pool)
	}
	for _, entry := range old.Resources {
		if starterUnlimitedPoolTransition(before.Preview.Starter.Preview, after.Starter.Preview, entry.Pool.Definition.ID) {
			b := wireDecimal(entry.Pool.State.Capacity)
			out.Pools = append(out.Pools, SheetPoolChange{ID: entry.Pool.Definition.ID, Name: entry.Pool.Definition.Name, Before: &b, Removed: true})
		}
	}
	out.ClassMagic, err = classMagicPlan(r.Profile, level.ClassID, draft.Choices.ClassSpells, before.Preview.ClassMagic, after.ClassMagic)
	if err != nil {
		return SheetAdvancementPlan{}, err
	}
	if level.ClassID == "wizard" {
		w, acquired := draft.Choices.Wizard, after.Wizard
		if w == nil || acquired == nil {
			return SheetAdvancementPlan{}, fmt.Errorf("missing wizard acquisition context")
		}
		classLevel := 0
		for _, class := range r.Classes {
			if class.ClassID == "wizard" {
				classLevel = class.Level
			}
		}
		choices := &SheetAdvancementChoices{CatalogID: w.CatalogID, CatalogVersion: w.Version, NewCatalog: newCatalog}
		for _, gap := range acquired.Missing {
			switch gap.Kind {
			case "cantrips":
				choices.CantripCount = wireInt(gap.Count)
			case "spellbook":
				if gap.ClassLevel != classLevel {
					return SheetAdvancementPlan{}, fmt.Errorf("incomplete earlier wizard acquisition")
				}
				choices.BookCount = wireInt(gap.Count)
			case "prepared":
				if newCatalog || r.Profile.Edition == ruleset.DnD2024 {
					choices.PreparedCount = wireInt(gap.Count)
				}
			}
		}
		catalog, err := magic.StarterSpellCatalog(r.Profile, w.CatalogID, w.Version)
		if err != nil {
			return SheetAdvancementPlan{}, err
		}
		for _, def := range catalog.Spells {
			if !slices.Contains(def.Classes, "wizard") {
				continue
			}
			row := SheetSpellName{ID: def.ID, Name: def.Name, Level: wireInt(def.Level)}
			switch {
			case def.Level == 0 && !slices.Contains(w.Cantrips, def.ID):
				choices.CantripOptions = append(choices.CantripOptions, row)
			case slices.ContainsFunc(w.Book, func(b magic.LearnedWizardSpell) bool { return b.SpellID == def.ID }):
				if !slices.Contains(w.Prepared, def.ID) {
					choices.KnownBook = append(choices.KnownBook, row)
				}
			case def.Level > 0 && def.Level <= min(9, (classLevel+1)/2):
				choices.BookOptions = append(choices.BookOptions, row)
			}
		}
		out.Wizard = choices
	}
	return out, nil
}
