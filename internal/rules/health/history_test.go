package health

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
)

func TestHistoryMulticlass(t *testing.T) {
	h := History{{ClassID: "fighter", HitDie: 10, Mode: First, Constitution: 14}, {ClassID: "fighter", HitDie: 10, Mode: Rolled, Raw: 3, Constitution: 14}, {ClassID: "wizard", HitDie: 6, Mode: Fixed, Constitution: 14}, {ClassID: "fighter", HitDie: 10, Mode: Manual, Raw: 8, Constitution: 14}}
	a, err := h.Maximum(14, ability.Standard, 0)
	if err != nil || a.Maximum != 33 {
		t.Fatalf("initial: %+v %v", a, err)
	}
	b, err := h.Maximum(16, ability.Standard, 2)
	if err != nil || b.Maximum != 39 {
		t.Fatalf("updated: %+v %v", b, err)
	}
	if b.Levels[2].ClassLevel != 1 || b.Levels[2].Base != 4 || b.Levels[3].ClassLevel != 3 || b.Levels[1].Base != 3 || b.Levels[1].ConstitutionDelta != 1 {
		t.Fatalf("breakdown: %+v", b.Levels)
	}
	data, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	var decoded History
	if err = json.Unmarshal(data, &decoded); err != nil || !reflect.DeepEqual(h, decoded) {
		t.Fatalf("roundtrip: %+v %v", decoded, err)
	}
	again, err := decoded.Maximum(16, ability.Standard, 2)
	if err != nil || !reflect.DeepEqual(b, again) {
		t.Fatalf("recalculation: %+v %v", again, err)
	}
}

func TestMinimumAndRetroactiveAdjustment(t *testing.T) {
	h := History{{ClassID: "wizard", HitDie: 6, Mode: First, Constitution: 8}, {ClassID: "wizard", HitDie: 6, Mode: Rolled, Raw: 1, Constitution: 8}}
	a, err := h.Maximum(8, ability.Standard, 0)
	if err != nil || a.Maximum != 6 || a.Levels[1].GainAtLevel != 1 {
		t.Fatalf("minimum: %+v %v", a, err)
	}
	b, err := h.Maximum(10, ability.Standard, 0)
	if err != nil || b.Maximum != 8 {
		t.Fatalf("retroactive: %+v %v", b, err)
	}
	c, err := h.Maximum(6, ability.Standard, 0)
	if err != nil || c.Maximum != 4 {
		t.Fatalf("decrease policy: %+v %v", c, err)
	}
}

func TestFixedAndHomebrew(t *testing.T) {
	for _, d := range []int{6, 8, 10, 12} {
		h := History{{ClassID: "x", HitDie: d, Mode: First, Constitution: 10}, {ClassID: "x", HitDie: d, Mode: Fixed, Constitution: 10}}
		s, e := h.Maximum(10, ability.Standard, 0)
		if e != nil || s.Maximum != int64(d+d/2+1) {
			t.Errorf("d%d: %+v %v", d, s, e)
		}
	}
	h := History{{ClassID: "hb", HitDie: 7, Mode: First, Constitution: 35}, {ClassID: "hb", HitDie: 7, Mode: Fixed, Constitution: 35}}
	s, e := h.Maximum(35, ability.Homebrew, -1)
	if e != nil || s.Maximum != 34 {
		t.Fatalf("homebrew: %+v %v", s, e)
	}
	if _, e = h.Maximum(35, ability.Standard, 0); e == nil {
		t.Fatal("standard accepted homebrew")
	}
}

func TestInvalidHistory(t *testing.T) {
	first := Level{ClassID: "fighter", HitDie: 10, Mode: First, Constitution: 10}
	for _, tc := range []struct {
		h      History
		con    int
		policy ability.ScorePolicy
		adjust int
	}{
		{nil, 10, ability.Standard, 0}, {make(History, 21), 10, ability.Standard, 0},
		{History{first}, 0, ability.Standard, 0}, {History{first}, 31, ability.Standard, 0}, {History{first}, 10, ability.ScorePolicy(9), 0}, {History{first}, 1000001, ability.Homebrew, 0},
		{History{first}, 10, ability.Standard, -10}, {History{first}, 10, ability.Standard, 1000001},
		{History{{ClassID: "", HitDie: 10, Mode: First, Constitution: 10}}, 10, ability.Standard, 0},
		{History{{ClassID: "x", HitDie: 4, Mode: First, Constitution: 10}}, 10, ability.Standard, 0},
		{History{{ClassID: "x", HitDie: 1001, Mode: First, Constitution: 10}}, 10, ability.Homebrew, 0},
		{History{{ClassID: "x", HitDie: 10, Mode: Fixed, Constitution: 10}}, 10, ability.Standard, 0},
		{History{{ClassID: "x", HitDie: 10, Mode: First, Raw: 1, Constitution: 10}}, 10, ability.Standard, 0},
		{History{{ClassID: "x", HitDie: 10, Mode: First, Constitution: 0}}, 10, ability.Standard, 0},
		{History{first, {ClassID: "wizard", HitDie: 6, Mode: First, Constitution: 10}}, 10, ability.Standard, 0},
		{History{first, {ClassID: "fighter", HitDie: 8, Mode: Fixed, Constitution: 10}}, 10, ability.Standard, 0},
		{History{first, {ClassID: "fighter", HitDie: 10, Mode: Fixed, Raw: 2, Constitution: 10}}, 10, ability.Standard, 0},
		{History{first, {ClassID: "fighter", HitDie: 10, Mode: Rolled, Raw: 11, Constitution: 10}}, 10, ability.Standard, 0},
		{History{first, {ClassID: "fighter", HitDie: 10, Mode: Rolled, Raw: 0, Constitution: 10}}, 10, ability.Standard, 0},
		{History{first, {ClassID: "fighter", HitDie: 10, Mode: Manual, Raw: 0, Constitution: 10}}, 10, ability.Standard, 0},
		{History{first, {ClassID: "fighter", HitDie: 10, Mode: Manual, Raw: 1000001, Constitution: 10}}, 10, ability.Standard, 0},
		{History{first, {ClassID: "fighter", HitDie: 10, Mode: "unknown", Constitution: 10}}, 10, ability.Standard, 0},
	} {
		got, err := tc.h.Maximum(tc.con, tc.policy, tc.adjust)
		if err == nil || !reflect.DeepEqual(got, Summary{}) {
			t.Errorf("invalid case %+v: %+v %v", tc, got, err)
		}
	}
}

func TestTwentyLevels(t *testing.T) {
	h := History{{ClassID: "fighter", HitDie: 10, Mode: First, Constitution: 14}}
	for i := 1; i < 20; i++ {
		h = append(h, Level{ClassID: "fighter", HitDie: 10, Mode: Fixed, Constitution: 14})
	}
	s, e := h.Maximum(16, ability.Standard, 0)
	if e != nil || s.Maximum != 184 || s.Levels[19].ClassLevel != 20 {
		t.Fatalf("20 levels: %+v %v", s, e)
	}
}

func TestManualFirstAndDifferentHistoricalCon(t *testing.T) {
	h := History{{ClassID: "fighter", HitDie: 10, Mode: Manual, Raw: 12, Constitution: 12}, {ClassID: "fighter", HitDie: 10, Mode: Rolled, Raw: 4, Constitution: 16}}
	before := append(History(nil), h...)
	s, e := h.Maximum(18, ability.Standard, 0)
	if e != nil || s.Maximum != 24 || s.Levels[0].ConstitutionDelta != 3 || s.Levels[1].ConstitutionDelta != 1 {
		t.Fatalf("mixed history: %+v %v", s, e)
	}
	if !reflect.DeepEqual(h, before) {
		t.Fatal("calculation mutated history")
	}
}
