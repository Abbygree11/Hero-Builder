package exhaustion

import (
	"errors"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func profile(t *testing.T, edition ruleset.EditionID) Policy {
	t.Helper()
	p, err := PolicyForProfile(ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEditionLevels(t *testing.T) {
	old := profile(t, ruleset.DnD2014)
	modern := profile(t, ruleset.DnD2024)
	for level := 0; level <= 6; level++ {
		a, err := Resolve(old, level)
		if err != nil {
			t.Fatal(err)
		}
		b, err := Resolve(modern, level)
		if err != nil {
			t.Fatal(err)
		}
		if a.Impact.CheckDisadvantage != (level >= 1) || a.Impact.AttackDisadvantage != (level >= 3) || a.Impact.SaveDisadvantage != (level >= 3) || a.Impact.HalveMaximumHP != (level >= 4) || a.Impact.D20Penalty != 0 {
			t.Fatal("2014 impact", level, a)
		}
		if b.Impact.CheckDisadvantage || b.Impact.AttackDisadvantage || b.Impact.SaveDisadvantage || b.Impact.HalveMaximumHP || b.Impact.D20Penalty != -2*int64(level) {
			t.Fatal("2024 impact", level, b)
		}
		if a.Impact.Terminal != (level == 6) || b.Impact.Terminal != (level == 6) {
			t.Fatal("terminal flag", level)
		}
		want := int64(35)
		if level >= 5 {
			want = 0
		} else if level >= 2 {
			want = 17
		}
		if speed, err := a.SpeedAfterExhaustion(35); err != nil || speed != want {
			t.Fatal("2014 speed", level, speed, err)
		}
		if speed, err := b.SpeedAfterExhaustion(12); err != nil || speed != max(int64(0), 12-5*int64(level)) {
			t.Fatal("2024 speed", level, speed, err)
		}
	}
}

func TestRestRecovery(t *testing.T) {
	old := profile(t, ruleset.DnD2014)
	modern := profile(t, ruleset.DnD2024)
	for _, p := range []Policy{old, modern} {
		for _, ate := range []bool{false, true} {
			for _, drank := range []bool{false, true} {
				want := 2
				if p == old && (!ate || !drank) {
					want = 3
				}
				got, err := AfterLongRest(p, 3, ate, drank)
				if err != nil || got.Level != want {
					t.Fatal(p.Profile(), ate, drank, got, err)
				}
			}
		}
		if got, err := AfterLongRest(p, 0, true, true); err != nil || got.Level != 0 {
			t.Fatal("zero recovery", got, err)
		}
		if _, err := AfterLongRest(p, 6, true, true); err == nil {
			t.Fatal("terminal state recovered by rest")
		}
	}
}

func TestOverridesAndInvalidInputs(t *testing.T) {
	p := profile(t, ruleset.DnD2024)
	rule := p.Rule()
	rule.Levels[1].D20Penalty = -3
	next, err := p.WithRule(rule, "campaign:example:v1")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Resolve(next, 1)
	if err != nil || r.Source != "campaign:example:v1" || r.Profile != p.Profile() || r.Impact.D20Penalty != -3 || p.Rule().Levels[1].D20Penalty != -2 {
		t.Fatal(r, err)
	}
	if same, err := next.WithRule(rule, next.Source()); err != nil || same != next {
		t.Fatal("identical override", err)
	}
	rule.Levels[1].D20Penalty = -4
	if _, err := next.WithRule(rule, next.Source()); err == nil {
		t.Fatal("conflicting override")
	}
	if _, err := p.WithRule(rule, "base"); err == nil {
		t.Fatal("base override accepted")
	}
	rule.Levels[0].D20Penalty = -1
	if _, err := p.WithRule(rule, "campaign:invalid"); err == nil {
		t.Fatal("invalid zero level accepted")
	}
	for _, level := range []int{-1, 7} {
		if _, err := Resolve(p, level); err == nil {
			t.Fatal("invalid level", level)
		}
	}
	if _, err := Resolve(Policy{}, 0); err == nil {
		t.Fatal("zero policy accepted")
	}
	if _, err := PolicyForProfile(ruleset.DevelopmentRef()); !errors.Is(err, ruleset.ErrUnavailable) {
		t.Fatal("development profile accepted", err)
	}
	if _, err := PolicyForProfile(ruleset.Ref{}); !errors.Is(err, ruleset.ErrUnknownProfile) {
		t.Fatal("unknown profile accepted", err)
	}
	if _, err := r.SpeedAfterExhaustion(-1); err == nil {
		t.Fatal("negative speed accepted")
	}
}
