package ruleset

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestProfiles(t *testing.T) {
	want := []Profile{
		{Ref: Ref{System: DnD5e, Edition: Legacy, Version: LegacyVersion}, Status: LegacyOnly},
		{Ref: Ref{System: DnD5e, Edition: DnD2014, Version: InitialVersion}, Status: Planned},
		{Ref: Ref{System: DnD5e, Edition: DnD2024, Version: InitialVersion}, Status: Planned},
	}
	got := Profiles()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("profiles = %#v", got)
	}
	got[0] = Profile{}
	if !reflect.DeepEqual(Profiles(), want) {
		t.Fatal("registry changed through returned slice")
	}
	for _, p := range want {
		resolved, err := Resolve(p.Ref)
		if err != nil || resolved != p {
			t.Fatalf("resolve %v: %v, %v", p.Ref, resolved, err)
		}
		engine, err := RequireEngine(p.Ref)
		if p.Status == LegacyOnly {
			if err != nil || engine != p {
				t.Fatalf("legacy engine: %v, %v", engine, err)
			}
		} else if !errors.Is(err, ErrUnavailable) || engine != (Profile{}) {
			t.Fatalf("planned engine accepted: %v, %v", engine, err)
		}
	}
}

func TestUnknownProfiles(t *testing.T) {
	for _, ref := range []Ref{
		{},
		{System: "pathfinder", Edition: "2e", Version: InitialVersion},
		{System: "DND5E", Edition: DnD2024, Version: InitialVersion},
		{System: DnD5e, Edition: "2025", Version: InitialVersion},
		{System: DnD5e, Edition: DnD2014, Version: LegacyVersion},
		{System: DnD5e, Edition: DnD2024, Version: ""},
		{System: DnD5e, Edition: Legacy, Version: InitialVersion},
		{System: DnD5e, Edition: DnD2024, Version: "latest"},
	} {
		if got, err := Resolve(ref); !errors.Is(err, ErrUnknownProfile) || got != (Profile{}) {
			t.Errorf("Resolve(%v) = %v, %v", ref, got, err)
		}
		if got, err := RequireEngine(ref); !errors.Is(err, ErrUnknownProfile) || got != (Profile{}) {
			t.Errorf("RequireEngine(%v) = %v, %v", ref, got, err)
		}
	}
}

func TestLegacyIdentity(t *testing.T) {
	want := Ref{System: DnD5e, Edition: Legacy, Version: LegacyVersion}
	got, err := FromLegacyRules("hb-010d")
	if err != nil || got != want {
		t.Fatalf("legacy identity: %v, %v", got, err)
	}
	for _, v := range []string{"", "2014", "2024", "hb-010d ", "v1"} {
		if got, err := FromLegacyRules(v); !errors.Is(err, ErrUnknownProfile) || got != (Ref{}) {
			t.Errorf("legacy %q: %v, %v", v, got, err)
		}
	}
}

func TestRefJSON(t *testing.T) {
	want := Ref{System: DnD5e, Edition: DnD2024, Version: InitialVersion}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"systemId":"dnd5e","editionId":"2024","rulesetVersion":"v1"}` {
		t.Fatalf("unexpected identity: %s", data)
	}
	var got Ref
	if err := json.Unmarshal(data, &got); err != nil || got != want {
		t.Fatalf("round trip: %v, %v", got, err)
	}
}
