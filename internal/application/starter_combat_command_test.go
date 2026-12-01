package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func testPersistedCombat(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	s := New(store)
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		id := "combat-" + string(edition)
		d := completeApplicationDraft(edition)
		p := d.Progression.Profile
		if _, err := s.CreateBuilderDraft(ctx, "owner", "create", id, "Hero", d); err != nil {
			t.Fatal(err)
		}
		r, err := s.ExecuteStarterForVerification(ctx, "owner", id, StarterVerificationCommand{OperationID: "init", ExpectedRevision: 1, Profile: p, Kind: InitializeStarter})
		if err != nil {
			t.Fatal(err)
		}
		buy := func(op, catalog, item string, qty, price int64) string {
			t.Helper()
			r, err = s.ExecuteStarterInventoryForVerification(ctx, "owner", id, StarterInventoryCommand{OperationID: op, ExpectedRevision: r.Revision, Profile: p, Change: character.StarterInventoryChange{Acquire: &character.StarterItemAcquisition{CatalogID: catalog, ItemID: item, Quantity: qty, TotalCP: price}}})
			if err != nil {
				t.Fatal(err)
			}
			return r.Document.Starter.Items[len(r.Document.Starter.Items)-1].ID
		}
		bow := buy("bow", "srd-weapons", "longbow", 1, 5000)
		ammo := buy("ammo", "srd-ammunition", "arrow", 3, 10)
		mode := action.Tracked
		session := func(c StarterSessionCommand) {
			t.Helper()
			c.Profile, c.ExpectedRevision = p, r.Revision
			r, err = s.ExecuteStarterSessionForVerification(ctx, "owner", id, c)
			if err != nil {
				t.Fatal(err)
			}
		}
		session(StarterSessionCommand{OperationID: "track", Tracking: &mode})
		session(StarterSessionCommand{OperationID: "turn1", Turn: &StarterTurnCommand{Sequence: 1, Owner: id, Movement: 25}})
		attack := StarterCombatCommand{OperationID: "unresolved", ExpectedRevision: r.Revision, Profile: p, Weapon: &character.StarterWeaponChange{
			ItemID: bow, AmmunitionItemID: ammo,
			Mode: weapon.Ranged, Hands: 2, Distance: 20, Eligible: true,
			Attack: roll.Faces{D20: []int{10}},
		}}
		if edition == ruleset.DnD2024 {
			// DEX 12 incurs the 2024 Heavy ranged weapon disadvantage.
			attack.Weapon.Attack.D20 = []int{10, 15}
		}
		run := func(c StarterCombatCommand) Result {
			t.Helper()
			out, err := s.ExecuteStarterCombatForVerification(ctx, "owner", id, c)
			if err != nil {
				t.Fatal(c, err)
			}
			return out
		}
		r = run(attack)
		unresolved := r
		if r.Document.Starter.LastWeaponAttack.Outcome.Kind != inventory.AttackUnresolved || r.Document.Starter.LastWeaponAttack.Outcome.Damage != nil || r.Document.Starter.LastWeaponAttack.Outcome.Roll.Disadvantage != (edition == ruleset.DnD2024) || r.Document.Starter.Items[len(r.Document.Starter.Items)-1].Quantity != 2 || r.Document.Starter.Turn.MainAvailable {
			t.Fatal(r)
		}
		if replay := run(attack); !reflect.DeepEqual(replay, unresolved) {
			t.Fatal(replay)
		}
		again := attack
		again.OperationID, again.ExpectedRevision = "second-attack", r.Revision
		if _, err := s.ExecuteStarterCombatForVerification(ctx, "owner", id, again); !errors.Is(err, ErrInvalid) {
			t.Fatal(err)
		}
		session(StarterSessionCommand{OperationID: "turn2", Turn: &StarterTurnCommand{Sequence: 2, Owner: id, Movement: 25}})
		attack.OperationID, attack.ExpectedRevision = "critical", r.Revision
		attack.Weapon.Attack.D20 = []int{20}
		if edition == ruleset.DnD2024 {
			attack.Weapon.Attack.D20 = []int{20, 20}
		}
		attack.Weapon.Target = character.WeaponTarget{AC: 15, Creature: true, Size: "medium"}
		if _, err := s.ExecuteStarterCombatForVerification(ctx, "owner", id, attack); !errors.Is(err, ErrInvalid) {
			t.Fatal("missing damage faces accepted", err)
		}
		attack.Weapon.Damage = &character.WeaponDamageFaces{Initial: []int{3, 5}}
		r = run(attack)
		hit := r
		if r.Document.Starter.LastWeaponAttack.Outcome.Kind != inventory.AttackCritical || r.Document.Starter.LastWeaponAttack.Outcome.Damage == nil || len(r.Document.Starter.LastWeaponAttack.Outcome.Damage.Initial) != 2 || len(r.Document.Starter.Items) != len(unresolved.Document.Starter.Items) {
			t.Fatal(r)
		}
		attack.Weapon.Damage.Initial[0] = 4
		if _, err := s.ExecuteStarterCombatForVerification(ctx, "owner", id, attack); !errors.Is(err, ErrOperationReuse) {
			t.Fatal(err)
		}
		session(StarterSessionCommand{OperationID: "digital-turn", Turn: &StarterTurnCommand{Sequence: 3, Movement: 25}})
		digital := attack
		digital.OperationID, digital.ExpectedRevision = "digital", r.Revision
		digital.Digital = true
		weaponInput := *attack.Weapon
		weaponInput.Attack, weaponInput.Damage = roll.Faces{}, nil
		digital.Weapon = &weaponInput
		draws := 0
		rng := func(sides int) (int, error) {
			draws++
			if sides == 20 {
				return 20, nil
			}
			return 4, nil
		}
		r, err = s.executeStarterCombat(ctx, "owner", id, digital, rng)
		if err != nil || r.Document.Starter.LastWeaponAttack.Outcome.Roll.Source != roll.DigitalSource || r.Document.Starter.LastWeaponAttack.Outcome.Kind != inventory.AttackCritical || len(r.Document.Starter.RollHistory) != 3 || len(r.Document.Starter.Items) != len(unresolved.Document.Starter.Items)-1 {
			t.Fatal(r, err)
		}
		n := draws
		replayed, err := s.executeStarterCombat(ctx, "owner", id, digital, rng)
		if err != nil || draws != n || !reflect.DeepEqual(replayed, r) {
			t.Fatal(replayed, err, draws)
		}
		digitalHit := r
		hurt := StarterCombatCommand{OperationID: "hurt", ExpectedRevision: r.Revision, Profile: p, Life: &character.StarterLifeChange{Damage: &character.StarterDamage{Amount: r.Document.Starter.CurrentHP}}}
		r = run(hurt)
		if r.Document.Starter.Conditions.Status != health.UnstableLife {
			t.Fatal(r)
		}
		if replay := run(hurt); !reflect.DeepEqual(replay, r) {
			t.Fatal(replay)
		}
		session(StarterSessionCommand{OperationID: "turn4", Turn: &StarterTurnCommand{Sequence: 4, Owner: id}})
		save := StarterCombatCommand{OperationID: "save", ExpectedRevision: r.Revision, Profile: p, Life: &character.StarterLifeChange{DeathSave: &character.StarterDeathSave{Request: roll.Request{D20: true}, Faces: roll.Faces{D20: []int{20}}}}}
		digitalSave := save
		digitalSave.OperationID = "digital-save"
		digitalSave.Digital = true
		digitalSave.Life = &character.StarterLifeChange{DeathSave: &character.StarterDeathSave{Request: roll.Request{D20: true}}}
		r, err = s.executeStarterCombat(ctx, "owner", id, digitalSave, rng)
		if err != nil || r.Document.Starter.LastDeathSave.Result.Source != roll.DigitalSource {
			t.Fatal(r, err)
		}
		if r.Document.Starter.CurrentHP != 1 || r.Document.Starter.Conditions.Status != health.ActiveLife || r.Document.Starter.LastDeathSave.Result.Natural != 20 || !reflect.DeepEqual(r.Document.Starter.LastWeaponAttack, digitalHit.Document.Starter.LastWeaponAttack) || len(r.Document.Starter.RollHistory) != 4 {
			t.Fatal(r)
		}
		if _, err := s.ExecuteStarterCombatForVerification(ctx, "other", id, save); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
		current, err := s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(current, r) {
			t.Fatal(current, err)
		}
		// Old receipts return old outcomes, without reintroducing spent ammo.
		again = attack
		again.Weapon.Damage.Initial[0] = 3
		if replay := run(again); !reflect.DeepEqual(replay, hit) {
			t.Fatal(replay)
		}
		current, err = s.LoadStarterForVerification(ctx, "owner", id)
		if err != nil || !reflect.DeepEqual(current, r) {
			t.Fatal(current, err)
		}
	}
}

func TestPersistedCombatMemory(t *testing.T) {
	testPersistedCombat(t, NewMemoryStore())
}

func TestPersistedCombatPostgres(t *testing.T) {
	db, _ := postgresFixture(t)
	testPersistedCombat(t, NewPostgresStore(db))
}
