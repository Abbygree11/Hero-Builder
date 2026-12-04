package character

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const tacticalMindTerm = "class:fighter:tactical-mind"

type StarterTacticalMindUse struct {
	Sequence int64
	DC       int
	Face     *int
}

type StarterTacticalMindEvidence struct {
	Sequence int64
	DC       int
	Level    int
	Request  roll.Request
	Faces    roll.Faces
	Result   roll.Result
}

func starterTacticalMindAvailable(profile ruleset.Ref, p ProgressionPreview, s *StarterState) bool {
	return profile.Edition == ruleset.DnD2024 && starterClassLevels(p)["fighter"] >= 2 && s.Remaining[progression.SecondWindPoolID] > 0
}

func tacticalMindSource(e StarterRollEntry) bool {
	f := e.Free
	return f != nil && e.EffectSave == nil && f.TacticalMind == nil && f.SaveReroll == nil && f.Request.D20 &&
		f.ActionPhase == "" && (f.CheckKind == check.AbilityCheck || f.CheckKind == check.SkillCheck)
}

func tacticalMindRequest(e StarterTacticalMindEvidence) (roll.Request, error) {
	q := e.Request
	if e.Level < 2 || e.Level > 20 || e.DC < 1 || e.DC > 100 || e.Result.Total >= int64(e.DC) || !q.D20 {
		return roll.Request{}, fmt.Errorf("Tactical Mind requires a failed ability check")
	}
	q.Terms = append(slices.Clone(q.Terms), roll.Term{ID: tacticalMindTerm, Name: "Tactical Mind", Dice: &dice.Pool{Count: 1, Sides: 10}})
	return q, q.Validate()
}

func validateStarterTacticalMind(profile ruleset.Ref, entries []StarterRollEntry, i int) error {
	row := entries[i]
	f, e := row.Free, row.Free.TacticalMind
	if e == nil {
		return nil
	}
	if profile.Edition != ruleset.DnD2024 || e.Sequence < 1 || e.Sequence != row.Sequence-1 || f.SaveReroll != nil ||
		f.ActionPhase != "" || row.EffectSave != nil || f.CheckKind != check.AbilityCheck && f.CheckKind != check.SkillCheck {
		return fmt.Errorf("invalid Tactical Mind reference")
	}
	old, err := roll.Replay(e.Request, e.Faces, e.Result.Source)
	if err != nil || !reflect.DeepEqual(old, e.Result) {
		return fmt.Errorf("invalid original Tactical Mind check")
	}
	q, err := tacticalMindRequest(*e)
	if err != nil || !reflect.DeepEqual(q, f.Request) || !reflect.DeepEqual(f.Faces.D20, e.Faces.D20) {
		return fmt.Errorf("invalid Tactical Mind dice request")
	}
	terms := maps.Clone(f.Faces.Terms)
	delete(terms, tacticalMindTerm)
	if !maps.EqualFunc(terms, e.Faces.Terms, func(a, b []int) bool { return slices.Equal(a, b) }) {
		return fmt.Errorf("Tactical Mind changed original dice")
	}
	if i > 0 {
		prev := entries[i-1]
		if !tacticalMindSource(prev) || prev.Free.CheckKind != f.CheckKind || prev.Free.CheckID != f.CheckID ||
			!reflect.DeepEqual(prev.Free.Request, e.Request) || !reflect.DeepEqual(prev.Free.Faces, e.Faces) || !reflect.DeepEqual(prev.Free.Result, e.Result) {
			return fmt.Errorf("Tactical Mind source mismatch")
		}
	}
	return nil
}

func ApplyStarterTacticalMind(d Document, c StarterTacticalMindUse, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	p := v.Build.Preview.Starter.Preview
	if !starterTacticalMindAvailable(next.Profile, p, s) || len(s.RollHistory) == 0 {
		return Document{}, fmt.Errorf("Tactical Mind unavailable")
	}
	prev := s.RollHistory[len(s.RollHistory)-1]
	if prev.Sequence != c.Sequence || !tacticalMindSource(prev) {
		return Document{}, fmt.Errorf("latest ordinary ability check required")
	}
	e := StarterTacticalMindEvidence{Sequence: prev.Sequence, DC: c.DC, Level: starterClassLevels(p)["fighter"], Request: prev.Free.Request, Faces: prev.Free.Faces, Result: prev.Free.Result}
	q, err := tacticalMindRequest(e)
	if err != nil {
		return Document{}, err
	}
	source, face := roll.ManualSource, 0
	if c.Face == nil {
		if rng == nil {
			return Document{}, fmt.Errorf("digital Tactical Mind requires RNG")
		}
		source = roll.DigitalSource
		face, err = rng(10)
		if err != nil {
			return Document{}, err
		}
	} else {
		face = *c.Face
	}
	faces := roll.Faces{D20: slices.Clone(e.Faces.D20), Terms: maps.Clone(e.Faces.Terms)}
	if faces.Terms == nil {
		faces.Terms = map[string][]int{}
	}
	faces.Terms[tacticalMindTerm] = []int{face}
	result, err := roll.Replay(q, faces, source)
	if err != nil {
		return Document{}, err
	}
	if err := appendStarterRoll(s, StarterRollEntry{Free: &StarterFreeRoll{Request: q, Faces: roll.RecordedFaces(result), Result: result, CheckKind: prev.Free.CheckKind, CheckID: prev.Free.CheckID, TacticalMind: &e}}); err != nil {
		return Document{}, err
	}
	if result.Total >= int64(c.DC) {
		s.Remaining[progression.SecondWindPoolID]--
	}
	return validatedStarterCandidate(next)
}
