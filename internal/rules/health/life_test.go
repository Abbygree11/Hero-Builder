package health

import "testing"

func TestLifeStateTransitions(t *testing.T) {
	s, err := BeginLifeState(State{Maximum: 12, Temporary: 2}, UnstableLife)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		s, err = s.ResolveDeathSave(10, 10)
		if err != nil {
			t.Fatal(err)
		}
	}
	if s.Status != StableLife || s.Successes != 0 || s.Failures != 0 || s.HP.Current != 0 {
		t.Fatal(s)
	}
	if _, err := s.ResolveDeathSave(20, 20); err == nil {
		t.Fatal("stable character cannot roll")
	}
	s, err = s.HealLife(1)
	if err != nil || s.Status != ActiveLife || s.HP.Current != 1 || s.HP.Temporary != 2 {
		t.Fatal(s, err)
	}
}

func TestLifeStateNaturalFaces(t *testing.T) {
	s, err := BeginLifeState(State{Maximum: 12}, UnstableLife)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.ResolveDeathSave(1, 30)
	if err != nil || a.Failures != 2 || a.Successes != 0 {
		t.Fatal(a, err)
	}
	b, err := a.ResolveDeathSave(2, 9)
	if err != nil || b.Status != TerminalLife || b.Failures != 0 {
		t.Fatal(b, err)
	}
	if _, err := b.HealLife(5); err == nil {
		t.Fatal("ordinary healing of terminal state")
	}
	c, err := a.ResolveDeathSave(20, 1)
	if err != nil || c.Status != ActiveLife || c.HP.Current != 1 || c.Failures != 0 {
		t.Fatal(c, err)
	}
	d, err := a.Stabilize()
	if err != nil || d.Status != StableLife || d.Failures != 0 || a.Failures != 2 {
		t.Fatal(d, err)
	}
	if _, err := s.ResolveDeathSave(0, 10); err == nil {
		t.Fatal("invalid face")
	}
	if _, err := BeginLifeState(State{Maximum: 12}, ActiveLife); err == nil {
		t.Fatal("zero HP inferred active")
	}
	if _, err := BeginLifeState(State{Maximum: 12, Current: 1}, StableLife); err == nil {
		t.Fatal("positive HP stable state")
	}
}
