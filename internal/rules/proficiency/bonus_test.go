package proficiency

import "testing"

func TestBonusByCharacterLevel(t *testing.T) {
	want := []int{2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 6, 6, 6, 6}
	for i, expected := range want {
		got, err := Bonus(i + 1)
		if err != nil || got != expected {
			t.Errorf("Bonus(%d) = %d, %v; want %d", i+1, got, err, expected)
		}
	}
}

func TestBonusInvalidLevel(t *testing.T) {
	for _, level := range []int{-1, 0, 21, 100} {
		if got, err := Bonus(level); err == nil || got != 0 {
			t.Errorf("Bonus(%d) = %d, %v; want error and zero", level, got, err)
		}
	}
}
