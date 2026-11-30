// Package ruleset identifies versioned game rules independently of storage and wire formats.
// Registration describes a profile; it does not implement its mechanics.
package ruleset

import (
	"errors"
	"fmt"
)

type SystemID string
type EditionID string
type Version string

const (
	DnD5e SystemID = "dnd5e"

	Legacy  EditionID = "legacy"
	DnD2014 EditionID = "2014"
	DnD2024 EditionID = "2024"

	LegacyVersion  Version = "hb-010d"
	InitialVersion Version = "v1"
)

// Ref is an exact profile identity, never an implicit latest-version selector.
type Ref struct {
	System  SystemID  `json:"systemId"`
	Edition EditionID `json:"editionId"`
	Version Version   `json:"rulesetVersion"`
}

type Status string

const (
	// LegacyOnly identifies the existing incomplete engine, not a D&D edition.
	LegacyOnly Status = "legacy_only"
	// Planned profiles are recognized but must not be used for gameplay.
	Planned Status = "planned"
)

type Profile struct {
	Ref    Ref
	Status Status
}

var (
	ErrUnknownProfile = errors.New("unknown ruleset profile")
	ErrUnavailable    = errors.New("ruleset profile unavailable")
)

// Profiles returns a fresh, deterministic list. The legacy identity is
// reserved for compatibility; the other entries are development targets.
func Profiles() []Profile {
	return []Profile{
		{Ref: Ref{System: DnD5e, Edition: Legacy, Version: LegacyVersion}, Status: LegacyOnly},
		{Ref: Ref{System: DnD5e, Edition: DnD2014, Version: InitialVersion}, Status: Planned},
		{Ref: Ref{System: DnD5e, Edition: DnD2024, Version: InitialVersion}, Status: Planned},
	}
}

// Resolve accepts only a complete, exact, registered identity.
func Resolve(ref Ref) (Profile, error) {
	for _, p := range Profiles() {
		if p.Ref == ref {
			return p, nil
		}
	}
	return Profile{}, fmt.Errorf("%w: %q/%q/%q", ErrUnknownProfile, ref.System, ref.Edition, ref.Version)
}

// RequireEngine checks whether a profile may use the current engine.
// It does not dispatch calculations or enable creation of edition characters.
func RequireEngine(ref Ref) (Profile, error) {
	p, err := Resolve(ref)
	if err != nil {
		return Profile{}, err
	}
	if p.Status != LegacyOnly {
		return Profile{}, ErrUnavailable
	}
	return p, nil
}

// FromLegacyRules recognizes the exact historical rules field. This is a
// classification, not a document migration or an assertion of edition fidelity.
func FromLegacyRules(version string) (Ref, error) {
	if version != string(LegacyVersion) {
		return Ref{}, ErrUnknownProfile
	}
	return Ref{System: DnD5e, Edition: Legacy, Version: LegacyVersion}, nil
}
