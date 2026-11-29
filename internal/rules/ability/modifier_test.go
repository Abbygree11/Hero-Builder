package ability

import "testing"

func TestModifierStandardScores(t *testing.T) {
	want := []int{-5, -4, -4, -3, -3, -2, -2, -1, -1, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10}
	for i, expected := range want {
		score := i + 1
		got, err := Modifier(score)
		if err != nil || got != expected {
			t.Errorf("Modifier(%d) = %d, %v; want %d, nil", score, got, err, expected)
		}
	}
}

func TestModifierHomebrewScore(t *testing.T) {
	got, err := Modifier(35)
	if err != nil || got != 12 {
		t.Fatalf("Modifier(35) = %d, %v; want 12, nil", got, err)
	}
}

func TestModifierRejectsInvalidScores(t *testing.T) {
	for _, score := range []int{0, -1, -100} {
		if _, err := Modifier(score); err == nil {
			t.Errorf("Modifier(%d) accepted an invalid score", score)
		}
	}
}
