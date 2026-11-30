package application

import (
	"context"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
)

func testLifecyclePersistence(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	d := testDocument()
	d.Config.Sources = []effect.Source{
		{ID: "spell", Name: "Spell", Kind: effect.Spell, Bonuses: []effect.NumericEffect{
			{ID: "hp", Target: effect.Target{Kind: effect.MaximumHP}, Fixed: 5},
			{ID: "ac", Target: effect.Target{Kind: effect.ArmorClass}, Fixed: 1},
		}},
	}
	d.Lifecycle = character.LifecycleData{
		State: lifecycle.State{Sequence: 9007199254740993, Active: []lifecycle.Effect{
			{ID: "armor", SourceID: "spell", Triggers: []lifecycle.Trigger{{Kind: lifecycle.GameSeconds, Remaining: 9007199254740995}}},
		}},
		Bindings: []character.EffectBinding{
			{InstanceID: "expired", SourceID: "spell", EffectID: "hp"},
			{InstanceID: "armor", SourceID: "spell", EffectID: "ac"},
		},
	}
	s := New(store)
	if _, err := s.Create(ctx, "owner", "create", d); err != nil {
		t.Fatal(err)
	}
	cmd := command("hp", 1, SetCurrentHP, "", 7)
	r, err := s.Execute(ctx, "owner", d.ID, cmd)
	if err != nil || r.Revision != 2 || !reflect.DeepEqual(r.Document.Lifecycle, d.Lifecycle) {
		t.Fatal(r, err)
	}
	loaded, err := New(store).Load(ctx, "owner", d.ID)
	if err != nil || !reflect.DeepEqual(loaded, r) || loaded.Document.Session.HP.Maximum != 12 {
		t.Fatal(loaded, err)
	}
	replay, err := s.Execute(ctx, "owner", d.ID, cmd)
	if err != nil || !reflect.DeepEqual(replay, r) {
		t.Fatal(replay, err)
	}
}

func TestMemoryLifecyclePersistence(t *testing.T) {
	testLifecyclePersistence(t, NewMemoryStore())
}

func TestPostgresLifecyclePersistence(t *testing.T) {
	db, _ := postgresFixture(t)
	testLifecyclePersistence(t, NewPostgresStore(db))
}
