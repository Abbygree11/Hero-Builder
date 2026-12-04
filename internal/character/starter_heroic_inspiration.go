package character

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type StarterHeroicInspirationUse struct {
	Operation string
	Sequence  int64
	TermID    string
	Index     int
	Face      *int
}

type StarterHeroicRerollEvidence struct {
	Sequence int64
	TermID   string
	Index    int
	Request  roll.Request
	Faces    roll.Faces
	Result   roll.Result
}

func starterHeroicWarrior(p ProgressionPreview) bool {
	return p.Progression.Profile.Edition == ruleset.DnD2024 && starterCatalogSubclass(p, "fighter", "champion", 10)
}

func starterHeroicSource(e StarterRollEntry) bool {
	f := e.Free
	return f != nil && e.EffectSave == nil && f.ActionPhase == "" && f.ConcentrationDC == 0 && f.RelentlessRageDC == 0 &&
		f.HeroicReroll == nil && f.SaveReroll == nil && f.TacticalMind == nil
}

// An empty term selects a d20; otherwise the exact dice term and index
// identify one die. Other dice are retained even for advantage/disadvantage.
func starterHeroicDie(e StarterHeroicRerollEvidence) (int, error) {
	if e.Index < 0 {
		return 0, fmt.Errorf("invalid Heroic Inspiration die")
	}
	if e.TermID == "" && e.Index < len(e.Faces.D20) {
		return 20, nil
	}
	for _, term := range e.Request.Terms {
		if term.ID == e.TermID && term.Dice != nil && e.Index < len(e.Faces.Terms[term.ID]) {
			return term.Dice.Sides, nil
		}
	}
	return 0, fmt.Errorf("unknown Heroic Inspiration die")
}

func starterHeroicFaces(e StarterHeroicRerollEvidence, face int) roll.Faces {
	f := roll.Faces{D20: slices.Clone(e.Faces.D20), Terms: maps.Clone(e.Faces.Terms)}
	if e.TermID == "" {
		f.D20[e.Index] = face
	} else {
		f.Terms[e.TermID] = slices.Clone(f.Terms[e.TermID])
		f.Terms[e.TermID][e.Index] = face
	}
	return f
}

func validateStarterHeroicReroll(profile ruleset.Ref, entries []StarterRollEntry, i int) error {
	row := entries[i]
	f, e := row.Free, row.Free.HeroicReroll
	if e == nil {
		return nil
	}
	if profile.Edition != ruleset.DnD2024 || e.Sequence < 1 || e.Sequence != row.Sequence-1 ||
		f.ActionPhase != "" || row.EffectSave != nil || f.ConcentrationDC != 0 || f.RelentlessRageDC != 0 || f.SaveReroll != nil || f.TacticalMind != nil {
		return fmt.Errorf("invalid Heroic Inspiration reference")
	}
	old, err := roll.Replay(e.Request, e.Faces, e.Result.Source)
	if err != nil || !reflect.DeepEqual(old, e.Result) || !reflect.DeepEqual(e.Request, f.Request) {
		return fmt.Errorf("invalid original Heroic Inspiration roll")
	}
	sides, err := starterHeroicDie(*e)
	if err != nil {
		return err
	}
	var faces []int
	if e.TermID == "" {
		faces = f.Faces.D20
	} else {
		faces = f.Faces.Terms[e.TermID]
	}
	if e.Index >= len(faces) || faces[e.Index] < 1 || faces[e.Index] > sides || !reflect.DeepEqual(starterHeroicFaces(*e, faces[e.Index]), f.Faces) {
		return fmt.Errorf("Heroic Inspiration changed other dice")
	}
	if i > 0 {
		prev := entries[i-1]
		if !starterHeroicSource(prev) || prev.Free.CheckKind != f.CheckKind || prev.Free.CheckID != f.CheckID ||
			!reflect.DeepEqual(prev.Free.Request, e.Request) || !reflect.DeepEqual(prev.Free.Faces, e.Faces) || !reflect.DeepEqual(prev.Free.Result, e.Result) {
			return fmt.Errorf("Heroic Inspiration source mismatch")
		}
	}
	return nil
}

func ApplyStarterHeroicInspiration(d Document, c StarterHeroicInspirationUse, rng roll.RNG) (Document, error) {
	next, err := copyInitializedStarter(d)
	if err != nil {
		return Document{}, err
	}
	s := next.Starter
	if next.Profile.Edition != ruleset.DnD2024 {
		return Document{}, fmt.Errorf("Heroic Inspiration requires 2024 profile")
	}
	if c.Operation != "reroll" {
		if c.Sequence != 0 || c.TermID != "" || c.Index != 0 || c.Face != nil {
			return Document{}, fmt.Errorf("unexpected Heroic Inspiration context")
		}
		switch c.Operation {
		case "grant":
			if s.HeroicInspiration {
				return Document{}, fmt.Errorf("already holding Heroic Inspiration")
			}
			s.HeroicInspiration = true
		case "spend":
			if !s.HeroicInspiration {
				return Document{}, fmt.Errorf("Heroic Inspiration unavailable")
			}
			s.HeroicInspiration = false
		default:
			return Document{}, fmt.Errorf("unknown Heroic Inspiration operation")
		}
		return validatedStarterCandidate(next)
	}
	if !s.HeroicInspiration || len(s.RollHistory) == 0 {
		return Document{}, fmt.Errorf("Heroic Inspiration unavailable")
	}
	prev := s.RollHistory[len(s.RollHistory)-1]
	if c.Sequence != prev.Sequence || !starterHeroicSource(prev) {
		return Document{}, fmt.Errorf("latest ordinary roll required")
	}
	e := StarterHeroicRerollEvidence{Sequence: prev.Sequence, TermID: c.TermID, Index: c.Index, Request: prev.Free.Request, Faces: prev.Free.Faces, Result: prev.Free.Result}
	sides, err := starterHeroicDie(e)
	if err != nil {
		return Document{}, err
	}
	source, face := roll.ManualSource, 0
	if c.Face == nil {
		if rng == nil {
			return Document{}, fmt.Errorf("digital Heroic Inspiration requires RNG")
		}
		source = roll.DigitalSource
		face, err = rng(sides)
		if err != nil {
			return Document{}, err
		}
	} else {
		face = *c.Face
	}
	result, err := roll.Replay(e.Request, starterHeroicFaces(e, face), source)
	if err != nil {
		return Document{}, err
	}
	f := &StarterFreeRoll{Request: e.Request, Faces: roll.RecordedFaces(result), Result: result, CheckKind: prev.Free.CheckKind, CheckID: prev.Free.CheckID, HeroicReroll: &e}
	if err := appendStarterRoll(s, StarterRollEntry{Free: f}); err != nil {
		return Document{}, err
	}
	s.HeroicInspiration = false
	return validatedStarterCandidate(next)
}
