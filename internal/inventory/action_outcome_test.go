package inventory

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/critical"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

func TestAttackOutcome(t *testing.T) {
	i, u := availabilityFixture(t)
	c := AttackResolutionContext{Use: u, TargetAC: 100, CriticalBase: 20, Effects: []critical.Effect{{Key: critical.Key{SourceID: "feat", EffectID: "range"}, Name: "Range", Operation: critical.Set, Value: 19}, {Key: critical.Key{SourceID: "item", EffectID: "reduce"}, Name: "Reduce", Operation: critical.Reduce, Value: 3, Scope: critical.Scope{ItemID: i.ID, ActionID: "normal", OriginID: "echo"}}}}
	for _, tc := range []struct {
		faces    []int
		adv, dis bool
		ac       int64
		want     AttackOutcomeKind
	}{
		{[]int{16}, false, false, 100, AttackCritical}, {[]int{15}, false, false, 100, AttackMiss}, {[]int{15}, false, false, 22, AttackHit}, {[]int{1}, false, false, 1, AttackMiss}, {[]int{20}, false, false, 100, AttackCritical}, {[]int{16, 8}, false, true, 100, AttackMiss}, {[]int{16, 8}, true, false, 100, AttackCritical},
	} {
		c.Use.Actor.Advantage = tc.adv
		c.Use.Actor.Disadvantage = tc.dis
		c.TargetAC = tc.ac
		f := roll.Faces{D20: tc.faces}
		r, e := i.ResolveAttack("normal", c, AttackRollInput{Faces: &f})
		if e != nil || r.Kind != tc.want || r.Threshold == nil || r.Threshold.Threshold != 16 || r.Roll == nil {
			t.Fatal(r, e)
		}
		if tc.want == AttackMiss {
			if r.Damage != nil {
				t.Fatal("damage on miss")
			}
		} else {
			if r.Damage == nil {
				t.Fatal("missing plan")
			}
			d, e := r.Damage.Manual(roll.Faces{})
			if e != nil || d.Total != 8 {
				t.Fatal(d, e)
			}
		}
		if u.Pools[0].State.Remaining != 3 {
			t.Fatal("mutated pool")
		}
	}
}
func TestAttackConflictAndUnavailable(t *testing.T) {
	i, u := availabilityFixture(t)
	c := AttackResolutionContext{Use: u, TargetAC: 15, CriticalBase: 20, Effects: []critical.Effect{{Key: critical.Key{SourceID: "a", EffectID: "a"}, Name: "A", Operation: critical.Set, Value: 19}, {Key: critical.Key{SourceID: "b", EffectID: "b"}, Name: "B", Operation: critical.Set, Value: 18}, {Key: critical.Key{SourceID: "a", EffectID: "independent"}, Name: "Other", Operation: critical.Reduce, Value: 1}}}
	calls := 0
	input := AttackRollInput{RNG: func(int) (int, error) { calls++; return 17, nil }}
	r, e := i.ResolveAttack("normal", c, input)
	if e != nil || r.Kind != AttackUnresolved || r.Threshold == nil || r.Threshold.Threshold != 19 || calls != 0 || r.Roll != nil || r.Damage != nil {
		t.Fatal(r, e, calls)
	}
	c.Exclusions = []critical.Key{{SourceID: "a", EffectID: "a"}}
	r, e = i.ResolveAttack("normal", c, input)
	if e != nil || r.Kind != AttackCritical || r.Threshold.Threshold != 17 || calls != 1 {
		t.Fatal(r, e, calls)
	}
	c.Use.AvailableCosts[AttackAction] = false
	r, e = i.ResolveAttack("normal", c, input)
	if e != nil || r.Kind != AttackUnavailable || r.Roll != nil || r.Threshold != nil || calls != 1 {
		t.Fatal(r, e, calls)
	}
	c.Use.AvailableCosts[AttackAction] = true
	for _, bad := range []AttackRollInput{{}, {Faces: &roll.Faces{D20: []int{21}}}, {Faces: &roll.Faces{D20: []int{20}}, RNG: input.RNG}} {
		if r, e = i.ResolveAttack("normal", c, bad); e == nil || !reflect.DeepEqual(r, AttackOutcome{}) {
			t.Fatal(r, e)
		}
	}
}
