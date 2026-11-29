package ability

import (
	"encoding/json"
	"testing"
)

func TestScoresModifiers(t *testing.T) {
	s := Scores{8, 17, 14, 16, 10, 13}
	want := Modifiers{-1, 3, 2, 3, 0, 1}
	got, err := s.Modifiers(Standard)
	if err != nil || got != want {
		t.Fatalf("Modifiers = %+v, %v; want %+v", got, err, want)
	}
}

func TestScoresValidation(t *testing.T) {
	valid := Scores{1, 30, 10, 10, 10, 10}
	if err := valid.Validate(Standard); err != nil {
		t.Fatal(err)
	}
	for _, policy := range []ScorePolicy{Standard, Homebrew} {
		for i := 0; i < 6; i++ {
			for _, bad := range []int{0, -1} {
				values := [6]int{10, 10, 10, 10, 10, 10}
				values[i] = bad
				s := Scores{values[0], values[1], values[2], values[3], values[4], values[5]}
				if err := s.Validate(policy); err == nil {
					t.Errorf("accepted invalid score at index %d: %d", i, bad)
				}
				if got, err := s.Modifiers(policy); err == nil || got != (Modifiers{}) {
					t.Errorf("invalid scores returned partial result: %+v, %v", got, err)
				}
			}
		}
	}
	for i := 0; i < 6; i++ {
		values := [6]int{10, 10, 10, 10, 10, 10}
		values[i] = 31
		s := Scores{values[0], values[1], values[2], values[3], values[4], values[5]}
		if err := s.Validate(Standard); err == nil {
			t.Errorf("standard accepted 31 at index %d", i)
		}
		if err := s.Validate(Homebrew); err != nil {
			t.Errorf("homebrew rejected 31: %v", err)
		}
	}
	if err := valid.Validate(ScorePolicy(99)); err == nil {
		t.Fatal("unknown policy accepted")
	}
}

func TestScoresJSON(t *testing.T) {
	s := Scores{8, 17, 14, 16, 10, 13}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"str":8,"dex":17,"con":14,"int":16,"wis":10,"cha":13}` {
		t.Fatalf("unexpected JSON: %s", data)
	}
	var got Scores
	if err := json.Unmarshal(data, &got); err != nil || got != s {
		t.Fatalf("round trip = %+v, %v", got, err)
	}
	var incomplete Scores
	if err := json.Unmarshal([]byte(`{"str":10}`), &incomplete); err != nil {
		t.Fatal(err)
	}
	if err := incomplete.Validate(Standard); err == nil {
		t.Fatal("incomplete score set accepted")
	}
}
