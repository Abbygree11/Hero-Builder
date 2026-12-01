package health

import "testing"

func TestDamageLifeOrdinaryTransitions(t *testing.T) {
	s := LifeState{HP: State{Maximum: 12, Current: 6, Temporary: 3}, Status: ActiveLife}
	r, err := s.DamageLife(5, false, DeathSavesAtZero)
	if err != nil || r.Life.HP.Current != 4 || r.Damage.TemporaryLost != 3 || r.Life.Status != ActiveLife {
		t.Fatal(r, err)
	}
	r, err = s.DamageLife(9, true, DeathSavesAtZero)
	if err != nil || r.Life.Status != UnstableLife || r.Life.Failures != 0 {
		t.Fatal(r, err)
	}
	r, err = r.Life.DamageLife(1, true, DeathSavesAtZero)
	if err != nil || r.Life.Failures != 2 || r.Life.Status != UnstableLife {
		t.Fatal(r, err)
	}
	r, err = r.Life.DamageLife(0, true, DeathSavesAtZero)
	if err != nil || r.Life.Failures != 2 {
		t.Fatal(r, err)
	}
	r, err = r.Life.DamageLife(1, false, DeathSavesAtZero)
	if err != nil || r.Life.Status != TerminalLife || r.Life.Failures != 0 {
		t.Fatal(r, err)
	}
	r, err = s.DamageLife(21, false, DeathSavesAtZero)
	if err != nil || r.Life.Status != TerminalLife || r.Damage.Excess != 12 {
		t.Fatal(r, err)
	}
	r, err = s.DamageLife(9, false, DeathAtZero)
	if err != nil || r.Life.Status != TerminalLife || s.HP.Current != 6 {
		t.Fatal(r, err)
	}
	stable := LifeState{HP: State{Maximum: 12}, Status: StableLife}
	r, err = stable.DamageLife(1, false, DeathSavesAtZero)
	if err != nil || r.Life.Status != UnstableLife || r.Life.Failures != 1 {
		t.Fatal(r, err)
	}
	stable.HP.Temporary = 3
	if _, err := stable.DamageLife(1, false, DeathSavesAtZero); err == nil {
		t.Fatal("ambiguous temporary HP at zero resolved implicitly")
	}
}
