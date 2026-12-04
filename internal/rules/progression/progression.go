// Package progression replays an ordered, version-pinned class history.
// The starter subset is not a full character creation validator.
package progression

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type Step struct {
	ClassID              string
	SubclassID           string
	HPMode               health.GainMode
	HPRaw                int
	ASI                  []Increase
	FeatID               string
	FeatTraining         []string
	FeatMagic            *magic.MagicInitiateChoices
	MagicExchanges       []magic.MagicInitiateExchange
	Scholar              check.Skill
	Expertise            []check.Skill
	ToolExpertise        []string
	RogueLanguage        string
	SkillGrants          []check.Skill
	ToolGrants           []string
	FightingStyle        string
	ReplaceFightingStyle string
	WeaponMastery        []string
	Metamagic            []string
	ReplaceMetamagic     string
	NewMetamagic         string
}

type Increase struct {
	Stat   effect.Stat
	Amount int
}

type Selection struct {
	Profile         ruleset.Ref
	CatalogID       string
	Version         string
	AllowMulticlass bool
	Steps           []Step
	MasteryChanges  []MasteryChange
}

type Definition struct {
	ID            string
	HitDie        int
	SubclassLevel int
	Subclasses    []string
	ASILevels     []int
}

type Feature struct {
	ClassID        string
	SubclassID     string
	ID             string
	ClassLevel     int
	CharacterLevel int
}

type Result struct {
	Profile          ruleset.Ref
	Scores           ability.Scores
	Classes          []magic.ClassLevel
	History          health.History
	Sources          []effect.Source
	Features         []Feature
	AttacksPerAction int
	Slots            magic.Layout
	HP               health.Summary
	Capabilities     Capabilities
	Scholar          check.Skill
	MissingScholar   bool
	FightingStyles   FightingStyleState
	WeaponMastery    WeaponMasteryState
	Metamagic        MetamagicState
	Feats            []string
	MagicInitiates   []magic.MagicInitiateAcquisition
}

func StarterClasses(profile ruleset.Ref, id, version string) ([]Definition, error) {
	if _, err := ruleset.Resolve(profile); err != nil {
		return nil, err
	}
	if id != "srd-progression" || version != "v1" {
		return nil, fmt.Errorf("unknown progression catalog")
	}
	wizardSubclass, wizardLevel := "evocation", 2
	switch profile.Edition {
	case ruleset.DnD2014:
	case ruleset.DnD2024:
		wizardSubclass, wizardLevel = "evoker", 3
	default:
		return nil, ruleset.ErrUnavailable
	}
	return append([]Definition{
		{ID: "fighter", HitDie: 10, SubclassLevel: 3, Subclasses: []string{"champion"}, ASILevels: []int{4, 6, 8, 12, 14, 16, 19}},
		{ID: "wizard", HitDie: 6, SubclassLevel: wizardLevel, Subclasses: []string{wizardSubclass}, ASILevels: []int{4, 8, 12, 16, 19}},
	}, expandedClasses(profile)...), nil
}

func qualifies(id string, s ability.Scores) bool {
	switch id {
	case "fighter":
		return s.STR >= 13 || s.DEX >= 13
	case "wizard":
		return s.INT >= 13
	default:
		return expandedQualifies(id, s)
	}
}

func score(s *ability.Scores, stat effect.Stat) *int {
	switch stat {
	case effect.STR:
		return &s.STR
	case effect.DEX:
		return &s.DEX
	case effect.CON:
		return &s.CON
	case effect.INT:
		return &s.INT
	case effect.WIS:
		return &s.WIS
	case effect.CHA:
		return &s.CHA
	}
	return nil
}

func improvement(s ability.Scores, increases []Increase, level int) (effect.Source, error) {
	if len(increases) < 1 || len(increases) > 2 {
		return effect.Source{}, fmt.Errorf("invalid ability improvement allocation")
	}
	src := effect.Source{ID: "progression:asi:" + strconv.Itoa(level), Name: "Ability Score Improvement", Kind: effect.Class}
	seen := map[effect.Stat]bool{}
	total := 0
	for _, a := range increases {
		v := score(&s, a.Stat)
		if v == nil || seen[a.Stat] || a.Amount < 1 || a.Amount > 2 || *v > 20-a.Amount {
			return effect.Source{}, fmt.Errorf("invalid ability improvement")
		}
		total += a.Amount
		seen[a.Stat] = true
		cap := 20
		src.Effects = append(src.Effects, effect.AbilityEffect{
			ID: "asi-" + string(a.Stat), Stat: a.Stat, Amount: a.Amount, Cap: &cap, Priority: level,
		})
	}
	if total != 2 {
		return effect.Source{}, fmt.Errorf("ability improvement must allocate two points")
	}
	return src, nil
}

// Resolve replays decisions in order from permanent starting scores (after
// origin, before class improvements). Temporary item or spell effects cannot
// establish a multiclass prerequisite. HP records CON before this step's ASI;
// later CON changes are handled by the existing health history calculation.
func Resolve(start ability.Scores, s Selection) (Result, error) {
	definitions, err := StarterClasses(s.Profile, s.CatalogID, s.Version)
	if err != nil {
		return Result{}, err
	}
	if err := start.Validate(ability.Standard); err != nil {
		return Result{}, err
	}
	if len(s.Steps) < 1 || len(s.Steps) > 20 {
		return Result{}, fmt.Errorf("invalid progression length")
	}
	if len(s.MasteryChanges) > MaxMasteryChanges {
		return Result{}, fmt.Errorf("too many mastery changes")
	}
	last := 0
	for _, c := range s.MasteryChanges {
		if c.AfterLevel < 1 || c.AfterLevel < last || c.AfterLevel > len(s.Steps) {
			return Result{}, fmt.Errorf("invalid mastery change chronology")
		}
		last = c.AfterLevel
	}
	changeIndex := 0
	defs := map[string]Definition{}
	for _, d := range definitions {
		defs[d.ID] = d
	}
	out := Result{Profile: s.Profile, Scores: start, AttacksPerAction: 1}
	index := map[string]int{}
	featHPPerLevel := 0
	for i, step := range s.Steps {
		d, ok := defs[step.ClassID]
		if !ok {
			return Result{}, fmt.Errorf("unsupported class: %q", step.ClassID)
		}
		n, exists := index[d.ID]
		if !exists {
			if i > 0 {
				if !s.AllowMulticlass || !qualifies(d.ID, out.Scores) {
					return Result{}, fmt.Errorf("new class prerequisite not met")
				}
				for _, c := range out.Classes {
					if !qualifies(c.ClassID, out.Scores) {
						return Result{}, fmt.Errorf("existing class prerequisite not met")
					}
				}
			}
			n = len(out.Classes)
			index[d.ID] = n
			out.Classes = append(out.Classes, magic.ClassLevel{ClassID: d.ID})
		}
		class := &out.Classes[n]
		class.Level++
		if err := applyMetamagic(&out, step, class.Level); err != nil {
			return Result{}, err
		}
		if err := validateScholar(s.Profile, d.ID, class.Level, step.Scholar); err != nil {
			return Result{}, err
		}
		if s.Profile.Edition == ruleset.DnD2024 && d.ID == "wizard" && class.Level == 2 {
			out.Scholar = step.Scholar
			out.MissingScholar = step.Scholar == ""
			out.Features = append(out.Features, Feature{ClassID: d.ID, ID: "scholar", ClassLevel: 2, CharacterLevel: i + 1})
		}
		if class.Level == d.SubclassLevel {
			if !slices.Contains(d.Subclasses, step.SubclassID) {
				return Result{}, fmt.Errorf("required or unsupported subclass selection")
			}
			class.SubclassID = step.SubclassID
			out.Features = append(out.Features, Feature{ClassID: d.ID, SubclassID: class.SubclassID, ID: "subclass", ClassLevel: class.Level, CharacterLevel: i + 1})
		} else if step.SubclassID != "" {
			return Result{}, fmt.Errorf("subclass selection at wrong level")
		}
		if err := applyFightingStyle(&out, step, class.SubclassID, class.Level); err != nil {
			return Result{}, err
		}
		if err := applyWeaponMastery(&out, step, class.Level); err != nil {
			return Result{}, err
		}
		if i == 0 && step.HPMode != health.First || i > 0 && step.HPMode != health.Fixed && step.HPMode != health.Rolled {
			return Result{}, fmt.Errorf("unsupported HP acquisition mode")
		}
		out.History = append(out.History, health.Level{ClassID: d.ID, HitDie: d.HitDie, Mode: step.HPMode, Raw: step.HPRaw, Constitution: out.Scores.CON})
		seenExchanges := map[string]bool{}
		for _, change := range step.MagicExchanges {
			if s.Profile.Edition != ruleset.DnD2024 || i == 0 || seenExchanges[change.PoolID] || change.From == "" || change.To == "" || change.From == change.To {
				return Result{}, fmt.Errorf("invalid magic initiate exchange")
			}
			seenExchanges[change.PoolID] = true
			if change.PoolID == magic.MagicInitiatePoolID || strings.HasPrefix(change.PoolID, magic.HumanMagicInitiatePrefix) {
				// Origin acquisition is validated with the actual origin selection.
				continue
			}
			idx := slices.IndexFunc(out.MagicInitiates, func(a magic.MagicInitiateAcquisition) bool { return a.PoolID == change.PoolID })
			if idx < 0 {
				return Result{}, fmt.Errorf("magic initiate not previously acquired")
			}
			a, err := magic.ExchangeMagicInitiate(out.MagicInitiates[idx], change.From, change.To)
			if err != nil {
				return Result{}, err
			}
			out.MagicInitiates[idx] = a
		}
		list := magicInitiateList(step.FeatID)
		if (list != "") != (step.FeatMagic != nil) {
			return Result{}, fmt.Errorf("magic initiate requires exactly one choice")
		}
		if step.FeatID == "skilled" && len(step.FeatTraining) != 3 || step.FeatID != "skilled" && len(step.FeatTraining) != 0 {
			return Result{}, fmt.Errorf("invalid feat training selection")
		}
		if slices.Contains(d.ASILevels, class.Level) {
			feat, featOK := findAdvancementFeat(s.Profile, out.Scores, out.Feats, i+1, out.Classes, step.FeatID)
			switch {
			case step.FeatID == "" && len(step.ASI) > 0:
				src, err := improvement(out.Scores, step.ASI, i+1)
				if err != nil {
					return Result{}, err
				}
				out.Sources = append(out.Sources, src)
			case featOK:
				if list != "" {
					a, err := magic.ResolveFeatMagicInitiate(s.Profile, list, *step.FeatMagic)
					if err != nil {
						return Result{}, err
					}
					out.MagicInitiates = append(out.MagicInitiates, a)
				}
				src, err := featIncreaseSource(feat, step.ASI, i+1)
				if err != nil {
					return Result{}, err
				}
				out.Feats = append(out.Feats, feat.ID)
				if len(src.Effects) != 0 {
					out.Sources = append(out.Sources, src)
				}
				if feat.HPPerLevel > 0 {
					featHPPerLevel += feat.HPPerLevel
					out.Sources = append(out.Sources, effect.Source{
						ID: "progression:feat:" + feat.ID, Name: feat.Name, Kind: effect.Feat,
						Bonuses: []effect.NumericEffect{{ID: "hp", Target: effect.Target{Kind: effect.MaximumHP}, PerLevel: feat.HPPerLevel}},
					})
				}
			default:
				return Result{}, fmt.Errorf("required or unsupported advancement choice")
			}
		} else if len(step.ASI) != 0 || step.FeatID != "" {
			return Result{}, fmt.Errorf("advancement choice at wrong class level")
		}
		if class.Level == 1 {
			id := "spellcasting"
			if d.ID == "fighter" {
				id = "second-wind"
			} else if ManualClass(d.ID) {
				id = "manual-class-mechanics"
			}
			out.Features = append(out.Features, Feature{ClassID: d.ID, ID: id, ClassLevel: 1, CharacterLevel: i + 1})
		}
		// Extra Attack from distinct classes does not stack.
		attacks := 1
		switch d.ID {
		case "fighter":
			switch {
			case class.Level >= 20:
				attacks = 4
			case class.Level >= 11:
				attacks = 3
			case class.Level >= 5:
				attacks = 2
			}
		case "barbarian", "monk", "paladin", "ranger":
			if class.Level >= 5 {
				attacks = 2
			}
		}
		if attacks > out.AttacksPerAction {
			out.AttacksPerAction = attacks
			out.Features = append(out.Features, Feature{ClassID: d.ID, ID: "extra-attack", ClassLevel: class.Level, CharacterLevel: i + 1})
		}
		if d.ID == "barbarian" && class.Level == 20 {
			out.Sources = append(out.Sources, primalChampionSource(s.Profile, i+1))
		}
		if d.ID == "monk" && class.Level == 20 && s.Profile.Edition == ruleset.DnD2024 {
			out.Sources = append(out.Sources, bodyAndMindSource(i+1))
		}
		appendManualFeatures(&out, d.ID, class.SubclassID, class.Level, i+1)
		resolved, err := effect.ResolveAbilities(start, ability.Standard, out.Sources, nil)
		if err != nil {
			return Result{}, err
		}
		out.Scores = resolved.Scores
		for changeIndex < len(s.MasteryChanges) && s.MasteryChanges[changeIndex].AfterLevel == i+1 {
			if err := applyMasteryChange(&out, s.MasteryChanges[changeIndex]); err != nil {
				return Result{}, err
			}
			changeIndex++
		}
	}
	adjustment := featHPPerLevel * len(s.Steps)
	// Draconic Resilience scales with sorcerer levels, not character level.
	// Use the same numerical source for the ordinary snapshot and level plan.
	for _, class := range out.Classes {
		if class.ClassID != "sorcerer" || !(s.Profile.Edition == ruleset.DnD2014 && class.SubclassID == "draconic-bloodline" || s.Profile.Edition == ruleset.DnD2024 && class.Level >= 3 && class.SubclassID == "draconic-sorcery") {
			continue
		}
		adjustment += class.Level
		out.Sources = append(out.Sources, effect.Source{
			ID: "progression:subclass:draconic-resilience", Name: "Draconic Resilience", Kind: effect.Subclass,
			Bonuses: []effect.NumericEffect{{ID: "hp", Target: effect.Target{Kind: effect.MaximumHP}, Fixed: class.Level}},
		})
	}
	out.HP, err = out.History.Maximum(out.Scores.CON, ability.Standard, adjustment)
	if err != nil {
		return Result{}, err
	}
	out.Slots, err = magic.ResolveSlots(s.Profile, out.Classes, "")
	if err != nil {
		return Result{}, err
	}
	out.Capabilities = deriveCapabilities(out)
	return out, nil
}

// PreviewPlan validates a future suffix without rewriting the actual prefix.
// It is not a search, and an invalid suffix never changes actual progression.
func PreviewPlan(start ability.Scores, actual Selection, future []Step) (Result, error) {
	if _, err := Resolve(start, actual); err != nil {
		return Result{}, err
	}
	if len(future) > 20-len(actual.Steps) {
		return Result{}, fmt.Errorf("plan exceeds maximum level")
	}
	actual.Steps = append(slices.Clone(actual.Steps), future...)
	return Resolve(start, actual)
}

// Primal Champion raises permanent scores, not temporary item bonuses.
func primalChampionSource(profile ruleset.Ref, priority int) effect.Source {
	cap := 24
	if profile.Edition == ruleset.DnD2024 {
		cap = 25
	}
	return effect.Source{
		ID: "progression:barbarian:primal-champion", Name: "Primal Champion", Kind: effect.Class,
		Effects: []effect.AbilityEffect{
			{ID: "strength", Stat: effect.STR, Amount: 4, Cap: &cap, Priority: priority},
			{ID: "constitution", Stat: effect.CON, Amount: 4, Cap: &cap, Priority: priority},
		},
	}
}

// Body and Mind is a permanent 2024 class capstone, replayed once at level 20.
func bodyAndMindSource(priority int) effect.Source {
	cap := 25
	return effect.Source{
		ID: "progression:monk:body-and-mind", Name: "Body and Mind", Kind: effect.Class,
		Effects: []effect.AbilityEffect{
			{ID: "dexterity", Stat: effect.DEX, Amount: 4, Cap: &cap, Priority: priority},
			{ID: "wisdom", Stat: effect.WIS, Amount: 4, Cap: &cap, Priority: priority},
		},
	}
}
