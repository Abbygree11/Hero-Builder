package character

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterSaveReroll struct {
	Sequence int64
	Feature  string
	Faces    []int
}

// The original result is independently replayable even after the bounded
// journal evicts it. The new result replaces it; it never chooses the better.
type StarterSaveRerollEvidence struct {
	Sequence int64
	Feature  string
	Level    int
	Request  roll.Request
	Faces    roll.Faces
	Result   roll.Result
}

func starterSaveRerollSpec(profile ruleset.Ref, feature string, level int) (string, int64, error) {
	if level > 20 {
		return "", 0, fmt.Errorf("invalid reroll level")
	}
	switch feature {
	case "fighter-indomitable":
		if level >= 9 {
			bonus := int64(0)
			if profile.Edition == ruleset.DnD2024 {
				bonus = int64(level)
			}
			return progression.IndomitablePoolID, bonus, nil
		}
	case "monk-save-reroll":
		if level >= 14 {
			if profile.Edition == ruleset.DnD2024 {
				return "class:monk:focus", 0, nil
			}
			return "class:monk:ki", 0, nil
		}
	}
	return "", 0, fmt.Errorf("save reroll not acquired")
}

func starterSaveRerollRequest(profile ruleset.Ref, e StarterSaveRerollEvidence) (roll.Request, error) {
	_, bonus, err := starterSaveRerollSpec(profile, e.Feature, e.Level)
	if err != nil {
		return roll.Request{}, err
	}
	q := e.Request
	if !q.D20 || q.MinimumD20 != 0 {
		return roll.Request{}, fmt.Errorf("invalid original saving throw")
	}
	q.Terms = slices.Clone(q.Terms)
	if bonus != 0 {
		q.Terms = append(q.Terms, roll.Term{ID: "class:fighter:indomitable", Name: "Indomitable", Flat: bonus})
	}
	return q, q.Validate()
}

func starterRerollableSave(e StarterRollEntry) bool {
	return e.Free != nil && e.Free.CheckKind == check.SavingThrow &&
		e.EffectSave == nil && e.Free.SaveReroll == nil && e.Free.ActionPhase == "" && e.Free.Request.D20
}

func validateStarterSaveReroll(profile ruleset.Ref, entries []StarterRollEntry, i int) error {
	row := entries[i]
	f, e := row.Free, row.Free.SaveReroll
	if e == nil {
		return nil
	}
	if f.CheckKind != check.SavingThrow || row.EffectSave != nil || f.ActionPhase != "" ||
		f.ConcentrationDC > 0 && e.Result.Total >= f.ConcentrationDC ||
		f.RelentlessRageDC > 0 && e.Result.Total >= f.RelentlessRageDC ||
		e.Sequence < 1 || e.Sequence != row.Sequence-1 {
		return fmt.Errorf("invalid save reroll reference")
	}
	original, err := roll.Replay(e.Request, e.Faces, e.Result.Source)
	if err != nil || !reflect.DeepEqual(original, e.Result) {
		return fmt.Errorf("invalid original save evidence")
	}
	q, err := starterSaveRerollRequest(profile, *e)
	if err != nil || !reflect.DeepEqual(q, f.Request) || !reflect.DeepEqual(e.Faces.Terms, f.Faces.Terms) {
		return fmt.Errorf("invalid reroll evidence")
	}
	if i > 0 {
		prev := entries[i-1]
		if !starterRerollableSave(prev) || prev.Free.CheckID != f.CheckID || prev.Free.ConcentrationDC != f.ConcentrationDC || prev.Free.RelentlessRageDC != f.RelentlessRageDC ||
			!reflect.DeepEqual(prev.Free.Request, e.Request) || !reflect.DeepEqual(prev.Free.Faces, e.Faces) || !reflect.DeepEqual(prev.Free.Result, e.Result) {
			return fmt.Errorf("reroll source does not match history")
		}
	}
	return nil
}

func ApplyStarterSaveReroll(d Document, c StarterSaveReroll, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	if len(s.RollHistory) == 0 {
		return Document{}, fmt.Errorf("no saving throw to reroll")
	}
	prev := s.RollHistory[len(s.RollHistory)-1]
	if prev.Sequence != c.Sequence || !starterRerollableSave(prev) || prev.Free.ConcentrationDC != 0 || prev.Free.RelentlessRageDC != 0 {
		return Document{}, fmt.Errorf("latest ordinary saving throw required")
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return Document{}, err
	}
	if err := rerollStarterSave(next.Profile, s, v.Build.Preview.Starter.Preview, prev, c, rng); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func rerollStarterSave(profile ruleset.Ref, s *StarterState, p ProgressionPreview, prev StarterRollEntry, c StarterSaveReroll, rng roll.RNG) error {
	levels := starterClassLevels(p)
	level := levels["fighter"]
	if c.Feature == "monk-save-reroll" {
		level = levels["monk"]
	}
	pool, _, err := starterSaveRerollSpec(profile, c.Feature, level)
	if err != nil || s.Remaining[pool] < 1 {
		return fmt.Errorf("save reroll resource unavailable")
	}
	e := StarterSaveRerollEvidence{Sequence: prev.Sequence, Feature: c.Feature, Level: level, Request: prev.Free.Request, Faces: prev.Free.Faces, Result: prev.Free.Result}
	q, err := starterSaveRerollRequest(profile, e)
	if err != nil {
		return err
	}
	faces := roll.Faces{D20: slices.Clone(c.Faces), Terms: e.Faces.Terms}
	source := roll.ManualSource
	if c.Faces == nil {
		if rng == nil {
			return fmt.Errorf("digital reroll requires RNG")
		}
		source = roll.DigitalSource
		for range e.Faces.D20 {
			face, err := rng(20)
			if err != nil {
				return err
			}
			faces.D20 = append(faces.D20, face)
		}
	}
	result, err := roll.Replay(q, faces, source)
	if err != nil {
		return err
	}
	record := &StarterFreeRoll{
		Request: q, Faces: roll.RecordedFaces(result), Result: result,
		CheckKind: check.SavingThrow, CheckID: prev.Free.CheckID, ConcentrationDC: prev.Free.ConcentrationDC, SaveReroll: &e, RelentlessRageDC: prev.Free.RelentlessRageDC,
	}
	if err := appendStarterRoll(s, StarterRollEntry{Free: record}); err != nil {
		return err
	}
	s.Remaining[pool]--
	return nil
}
