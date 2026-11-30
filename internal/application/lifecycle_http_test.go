package application

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

func TestDecodeLifecycleEvent(t *testing.T) {
	raw := `{"operationId":"time","expectedRevision":"1","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"},"event":{"sequence":"1","kind":"game_seconds","key":"","amount":"9007199254740993"}}`
	c, err := decodeLifecycleEvent([]byte(raw))
	if err != nil || c.Event.Amount != 9007199254740993 {
		t.Fatal(c, err)
	}
	for _, pair := range [][2]string{
		{`"version":4`, `"version":3`},
		{`"sequence":"1"`, `"sequence":1`},
		{`"sequence":"1"`, `"sequence":"0"`},
		{`"amount":"9007199254740993"`, `"amount":"01"`},
		{`"amount":"9007199254740993"`, `"amount":"0"`},
		{`"kind":"game_seconds"`, `"kind":"long_rest"`},
		{`"kind":"game_seconds"`, `"kind":"concentration_lost"`},
		{`"key":""`, `"key":null`},
		{`"key":""`, `"key":"actor"`},
		{`"key":"",`, ""},
		{`"operationId":"time"`, `"operationId":"time","policies":{}`},
		{`"sequence":"1"`, `"sequence":"1","sequence":"2"`},
	} {
		if _, err := decodeLifecycleEvent([]byte(strings.Replace(raw, pair[0], pair[1], 1))); err == nil {
			t.Fatal("accepted", pair)
		}
	}
}

func TestManualLifecycleFailClosed(t *testing.T) {
	ctx := context.Background()
	s := New(NewMemoryStore())
	d, c, _ := lifecycleCommandFixture()
	created, err := s.Create(ctx, "owner", "create", d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExecuteManualLifecycle(ctx, "owner", d.ID, c); !errors.Is(err, ErrInvalid) {
		t.Fatal("inferred resize policy", err)
	}
	loaded, err := s.Load(ctx, "owner", d.ID)
	if err != nil || !reflect.DeepEqual(loaded, created) {
		t.Fatal(loaded, err)
	}
	// The same operation ID is still usable: a failed operation has no receipt.
	c.Event.Amount = 30
	got, err := s.ExecuteManualLifecycle(ctx, "owner", d.ID, c)
	if err != nil || got.Revision != 2 || got.Document.Lifecycle.State.Active[0].Triggers[0].Remaining != 30 {
		t.Fatal(got, err)
	}
	if _, err := s.ExecuteLifecycle(ctx, "owner", d.ID, c, character.ResizePolicies{}); !errors.Is(err, ErrOperationReuse) {
		t.Fatal("manual and trusted receipt domains overlap", err)
	}
}

func TestManualLifecycleEnd(t *testing.T) {
	ctx := context.Background()
	s := New(NewMemoryStore())
	d, c, _ := lifecycleCommandFixture()
	// Only the AC contribution is timed. HP and pool capacity remain active.
	d.Lifecycle.Bindings = []character.EffectBinding{{InstanceID: "temporary", SourceID: "spell", EffectID: "ac"}}
	d.Lifecycle.State.Active = append(d.Lifecycle.State.Active, lifecycle.Effect{ID: "permanent", SourceID: "spell"})
	d.Lifecycle.Bindings = append(d.Lifecycle.Bindings, character.EffectBinding{InstanceID: "permanent", SourceID: "spell", EffectID: "hp"})
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	c.Event = lifecycle.Event{Sequence: 1, Kind: lifecycle.ManualEnd, Key: "permanent"}
	if _, err := s.ExecuteManualLifecycle(ctx, "owner", d.ID, c); !errors.Is(err, ErrInvalid) {
		t.Fatal("permanent instance removed", err)
	}
	c.Event.Key = "temporary"
	got, err := s.ExecuteManualLifecycle(ctx, "owner", d.ID, c)
	if err != nil || got.Revision != 2 || len(got.Document.Lifecycle.State.Active) != 1 || got.Document.Lifecycle.State.Active[0].ID != "permanent" {
		t.Fatal(got, err)
	}
	snap, err := character.CalculateWithLifecycle(got.Document.Config, got.Document.Lifecycle.State, got.Document.Lifecycle.Bindings)
	if err != nil || snap.AC.AC != 10 || !reflect.DeepEqual(got.Document.Session, d.Session) {
		t.Fatal(snap, err)
	}
}
