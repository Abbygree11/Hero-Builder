package application

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
)

const conditionMeta = `"operationId":"event","expectedRevision":"1","version":4,"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"}`

func TestDecodeLifeEvent(t *testing.T) {
	raw := "{" + conditionMeta + `,"kind":"death_save","face":10,"total":"9007199254740993"}`
	c, err := decodeLifeEvent([]byte(raw))
	if err != nil || c.Face != 10 || c.Total != 9007199254740993 {
		t.Fatal(c, err)
	}
	for _, pair := range [][2]string{
		{`"version":4`, `"version":3`},
		{`"face":10`, `"face":"10"`},
		{`"face":10`, `"face":21`},
		{`"face":10`, `"face":10,"face":10`},
		{`"total":"9007199254740993"`, `"total":9007199254740993`},
		{`"total":"9007199254740993"`, `"total":null`},
		{`"kind":"death_save"`, `"kind":"stabilize"`},
		{`"kind":"death_save"`, `"kind":"unknown"`},
	} {
		if _, err := decodeLifeEvent([]byte(strings.Replace(raw, pair[0], pair[1], 1))); err == nil {
			t.Fatal("accepted", pair)
		}
	}
	if _, err := decodeLifeEvent([]byte("{" + conditionMeta + `,"kind":"stabilize"}`)); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeCompletedRest(t *testing.T) {
	raw := "{" + conditionMeta + `,"sequence":"1","kind":"short_rest","rolls":[{"poolId":"dice","face":6}],"inputs":[{"poolId":"rolled","faces":[1,2]},{"poolId":"choice","choice":"9007199254740993"}]}`
	c, err := decodeCompletedRest([]byte(raw))
	if err != nil || len(c.Rest.Rolls) != 1 || c.Rest.Rolls[0].Face != 6 || len(c.Rest.Inputs["rolled"].Faces) != 2 || *c.Rest.Inputs["choice"].Choice != 9007199254740993 {
		t.Fatal(c, err)
	}
	for _, pair := range [][2]string{
		{`"sequence":"1"`, `"sequence":1`},
		{`"sequence":"1"`, `"sequence":"0"`},
		{`"kind":"short_rest"`, `"kind":"long_rest"`},
		{`"kind":"short_rest"`, `"kind":"dawn"`},
		{`"face":6`, `"face":0`},
		{`"faces":[1,2]`, `"faces":[1,null]`},
		{`"faces":[1,2]`, `"faces":[]`},
		{`"faces":[1,2]`, `"faces":[1,2],"choice":"1"`},
		{`"poolId":"choice"`, `"poolId":"rolled"`},
		{`"choice":"9007199254740993"`, `"choice":"-1"`},
		{`"inputs":[`, `"policies":{},"inputs":[`},
		{`"rolls":[{"poolId":"dice","face":6}]`, `"rolls":null`},
	} {
		if _, err := decodeCompletedRest([]byte(strings.Replace(raw, pair[0], pair[1], 1))); err == nil {
			t.Fatal("accepted", pair)
		}
	}
	if _, err := decodeCompletedRest([]byte("{" + conditionMeta + `,"sequence":"1","kind":"long_rest","rolls":[],"inputs":[]}`)); err != nil {
		t.Fatal(err)
	}
}

func testLifeEventPersistence(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	d := testDocument()
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Execute(ctx, "owner", d.ID, command("zero", 1, SetCurrentHP, "", 0)); err != nil {
		t.Fatal(err)
	}
	c := LifeCommand{Meta: TransitionMeta{OperationID: "save", ExpectedRevision: 2, Schema: character.SchemaVersion, Profile: d.Profile}, Kind: DeathSave, Face: 10, Total: 10}
	if _, err := s.ExecuteLifeEvent(ctx, "other", d.ID, c); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	r, err := s.ExecuteLifeEvent(ctx, "owner", d.ID, c)
	if err != nil || r.Revision != 3 || r.Document.Conditions.Successes != 1 {
		t.Fatal(r, err)
	}
	loaded, err := New(store).Load(ctx, "owner", d.ID)
	if err != nil || !reflect.DeepEqual(r, loaded) {
		t.Fatal(loaded, err)
	}
	stable := c
	stable.Meta.OperationID = "stable"
	stable.Meta.ExpectedRevision = 3
	stable.Kind, stable.Face, stable.Total = Stabilization, 0, 0
	after, err := s.ExecuteLifeEvent(ctx, "owner", d.ID, stable)
	if err != nil || after.Revision != 4 || after.Document.Conditions != (character.Conditions{Status: health.StableLife}) {
		t.Fatal(after, err)
	}
	replay, err := s.ExecuteLifeEvent(ctx, "owner", d.ID, c)
	if err != nil || !reflect.DeepEqual(replay, r) {
		t.Fatal(replay, err)
	}
	c.Total++
	if _, err := s.ExecuteLifeEvent(ctx, "owner", d.ID, c); !errors.Is(err, ErrOperationReuse) {
		t.Fatal(err)
	}
	loaded, err = s.Load(ctx, "owner", d.ID)
	if err != nil || !reflect.DeepEqual(loaded, after) {
		t.Fatal(loaded, err)
	}
}

func TestMemoryLifeEventPersistence(t *testing.T) {
	testLifeEventPersistence(t, NewMemoryStore())
}

func TestPostgresLifeEventPersistence(t *testing.T) {
	db, _ := postgresFixture(t)
	testLifeEventPersistence(t, NewPostgresStore(db))
}
