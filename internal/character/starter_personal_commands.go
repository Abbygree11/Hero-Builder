package character

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// A confirmed correction changes only an existing balance, never capacity.
func ApplyStarterResourceCorrection(d Document, poolID string, remaining int64) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	if _, ok := next.Starter.Remaining[poolID]; !ok || remaining < 0 {
		return Document{}, fmt.Errorf("unknown resource or invalid balance")
	}
	next.Starter.Remaining[poolID] = remaining
	return validatedStarterCandidate(next)
}

// Initiative is a personal Dexterity check with a distinct journal identity.
// No initiative order, encounter state or automatic turn starts are stored.
const starterInitiativeKind check.Kind = "initiative"

func validSheetCheckIdentity(kind check.Kind, id string) bool {
	if kind == starterInitiativeKind {
		return id == "initiative"
	}
	for _, q := range builderInput(ability.Scores{}).Checks {
		if q.Kind == kind && (q.Skill != "" && string(q.Skill) == id || q.Skill == "" && string(q.Stat) == id) {
			return true
		}
	}
	return false
}

// Initiative alone receives the 2024 Alert proficiency bonus; ordinary
// Dexterity checks do not inherit it. Both sheet and roll use this result.
func starterInitiativeResult(p ProgressionPreview, r check.Result) check.Result {
	for _, c := range p.Snapshot.Numeric.Contributions {
		if c.Target.Kind == effect.Initiative {
			r.Contributions = append(append([]check.Contribution(nil), r.Contributions...), check.Contribution{ID: bonusID(c), Name: c.SourceName, Value: c.Value})
			r.Total += c.Value
		}
	}
	if p.Progression.Profile.Edition == "2024" {
		id := ""
		for _, e := range p.Origin.Entitlements {
			if e.Grant.Kind == origin.Feat && e.Grant.Target == "alert" {
				id = "origin:alert"
				break
			}
		}
		if id == "" && slices.Contains(p.Progression.Feats, "alert") {
			id = "progression:feat:alert"
		}
		if id != "" {
			r.Contributions = append(append([]check.Contribution(nil), r.Contributions...), check.Contribution{ID: id, Name: "Alert", Value: int64(p.Snapshot.Proficiency)})
			r.Total += int64(p.Snapshot.Proficiency)
		}
	}
	return r
}

// A check selects a calculated sheet row and explicit situational modifiers.
type StarterCheckRoll struct {
	Kind                 check.Kind
	ID                   string
	Advantage            bool
	Disadvantage         bool
	Flat                 int64
	Faces                *roll.Faces
	AgainstCondition     string `json:",omitempty"`
	Sense                string `json:",omitempty"`
	ToolID               string `json:",omitempty"`
	UsePrimalKnowledge   bool   `json:",omitempty"`
	UseUncannyMetabolism bool   `json:",omitempty"`
	UsePersistentRage    bool   `json:",omitempty"`
	VisibleDexThreat     bool   `json:",omitempty"`
	UseSupremeSneak      bool   `json:",omitempty"`
	MetabolismFaces      []int  `json:",omitempty"`
}

func ApplyStarterCheckRoll(d Document, c StarterCheckRoll, rng roll.RNG) (Document, error) {
	v, err := ProjectStarterDocument(d)
	if err != nil {
		return Document{}, err
	}
	x, err := starterExhaustion(d.Profile, d.Starter.Conditions)
	if err != nil {
		return Document{}, err
	}
	requests := builderInput(d.Draft.Base).Checks
	results := v.Build.Preview.Starter.Preview.Snapshot.Checks
	if len(requests) != len(results) {
		return Document{}, fmt.Errorf("check layout mismatch")
	}
	for i, request := range requests {
		id := string(request.Stat)
		if request.Skill != "" {
			id = string(request.Skill)
		}
		initiative := c.Kind == starterInitiativeKind && c.ID == "initiative" && request.Kind == check.AbilityCheck && request.Stat == check.DEX
		if !initiative && (request.Kind != c.Kind || id != c.ID) {
			continue
		}
		if !initiative && (c.UseUncannyMetabolism || c.MetabolismFaces != nil || c.UsePersistentRage) || !c.UseUncannyMetabolism && c.MetabolismFaces != nil {
			return Document{}, fmt.Errorf("invalid initiative recovery context")
		}
		if c.AgainstCondition != "" && (request.Kind != check.SavingThrow || !validStarterPersonalCondition(c.AgainstCondition) && c.AgainstCondition != "incapacitated") || c.Sense != "" && (initiative || request.Kind == check.SavingThrow || c.Sense != "sight" && c.Sense != "hearing") {
			return Document{}, fmt.Errorf("invalid check context")
		}
		if c.VisibleDexThreat && (initiative || d.Profile.Edition != ruleset.DnD2014 || request.Kind != check.SavingThrow || request.Stat != check.DEX || starterClassLevels(v.Build.Preview.Starter.Preview)["barbarian"] < 2) {
			return Document{}, fmt.Errorf("visible threat confirmation unavailable")
		}
		sneakLimit := 0
		if c.UseSupremeSneak {
			var available bool
			sneakLimit, available = starterSupremeSneakLimit(d, v)
			if !available || initiative || request.Kind != check.SkillCheck || request.Skill != check.Stealth {
				return Document{}, fmt.Errorf("Supreme Sneak unavailable")
			}
		}
		if c.ToolID != "" {
			if initiative || request.Kind == check.SavingThrow || !slices.ContainsFunc(starterTrainedTools(v.Build.Preview), func(t SheetToolTraining) bool { return t.ID == c.ToolID }) {
				return Document{}, fmt.Errorf("tool proficiency unavailable for check")
			}
			request.ToolTrained = true
		}
		baseResult := results[i]
		if c.UsePrimalKnowledge {
			calc := v.Build.Preview.Starter.Preview
			if initiative || !starterPrimalKnowledgeAvailable(calc, d.Starter, request) {
				return Document{}, fmt.Errorf("primal knowledge unavailable")
			}
			request.Stat = check.STR
			baseResult, err = starterPrimalKnowledgeCheck(calc.Snapshot, request, baseResult)
			if err != nil {
				return Document{}, err
			}
		}
		if reason := starterConditionForcedFailure(d.Starter, request, c.Sense); !initiative && reason != "" {
			return recordStarterForcedFailure(d, c, reason)
		}
		var terms []roll.Term
		if c.Flat != 0 {
			terms = []roll.Term{{ID: "situational-modifier", Name: "Situational modifier", Flat: c.Flat}}
		}
		result := applyStarterMagicCheck(d.Profile, d.Starter, request, baseResult, v.Build.Preview.Starter.Preview.Snapshot.Numeric)
		if request.ToolTrained {
			pb := v.Build.Preview.Starter.Preview.Snapshot.Proficiency
			if slices.Contains(v.Build.Preview.ExpertTools, c.ToolID) {
				pb *= 2
			}
			result = starterApplyToolProficiency(result, pb, c.ToolID, request.Kind == check.SkillCheck && d.Profile.Edition == ruleset.DnD2024)
		}
		result = starterWildShapeCheck(d.Profile, d.Starter, request, result)
		result = starterCatalogCheck(v.Build.Preview.Starter.Preview, d.Starter, request, result)
		if initiative {
			result = starterInitiativeResult(v.Build.Preview.Starter.Preview, result)
		}
		disadvantage := c.Disadvantage || starterExhaustionCheckDisadvantage(x, request.Kind) || starterConditionCheckDisadvantage(d.Starter, request) ||
			initiative && starterHasCondition(d.Starter, "incapacitated") && d.Profile.Edition == ruleset.DnD2024
		adv, dis := starterCustomCheckModes(d.Starter, request, result.Stat, initiative)
		calc := v.Build.Preview.Starter.Preview
		adv = adv || starterCatalogCheckAdvantage(calc, d.Starter, request, initiative) || initiative && d.Profile.Edition == ruleset.DnD2024 && starterHasCondition(d.Starter, "invisible") || c.AgainstCondition != "" && slices.Contains(starterCatalogSaveAdvantages(calc, d.Starter), c.AgainstCondition)
		adv = adv || c.VisibleDexThreat && starterDangerSenseAdvantage(calc, d.Starter, request, true)
		result = applyStarterArmorCheck(v.Armor, request, result, c.Advantage || adv || c.UseSupremeSneak, disadvantage || dis)
		terms = appendStarterExhaustionTerm(terms, x)
		q, err := roll.FromCheck(result, terms)
		if err != nil {
			return Document{}, err
		}
		q.MinimumD20 = starterCatalogCheckMinimum(calc, request, result, initiative)
		q.MinimumTotal = starterCatalogCheckTotalMinimum(calc, d.Starter, request, result, initiative)
		checkRNG := rng
		if c.Faces != nil {
			checkRNG = nil
		}
		next, err := applyStarterRecordedRoll(d, q, c.Faces, checkRNG, c.Kind, c.ID)
		if err != nil {
			return next, err
		}
		if c.UseSupremeSneak && next.Starter.Turn.Mode == action.Tracked {
			next.Starter.Movement.SupremeSneakLimit = &sneakLimit
			return validatedStarterCandidate(next)
		}
		if !initiative {
			return next, nil
		}
		return applyStarterInitiativeRecovery(next, c, rng)
	}
	return Document{}, fmt.Errorf("unknown sheet check")
}
