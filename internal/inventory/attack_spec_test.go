package inventory

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
)

func actionFixture(t *testing.T) Instance {
	t.Helper()
	i, e := NewCustom("item", Details{Name: "Example", Kind: Weapon, Damage: damage.Formula{{Type: damage.Force, Ability: &damage.AbilityTerm{Stat: damage.DEX, Coefficient: 2}}}, Attacks: []Attack{
		{ID: "normal", Name: "Normal", Mode: InheritDamage, Spec: &ActionSpec{Resolution: AttackRoll, Cost: AttackAction, Origin: AlternateOrigin, Stat: check.DEX, Range: &ActionRange{Normal: 30, Long: 120}}},
		{ID: "save", Name: "Save", Mode: InheritDamage, Spec: &ActionSpec{Resolution: TargetSave, Cost: BonusAction, Origin: SelfOrigin, Stat: check.INT, SaveStat: check.WIS, DCBase: 8}},
		{ID: "fixed", Name: "Fixed", Mode: NoDamage, Spec: &ActionSpec{Resolution: TargetSave, Cost: Action, Origin: SelfOrigin, SaveStat: check.CON, DCBase: 15}},
		{ID: "utility", Name: "Utility", Mode: NoDamage, Spec: &ActionSpec{Resolution: Automatic, Cost: Reaction, Origin: SelfOrigin}},
		{ID: "legacy", Name: "Legacy", Mode: NoDamage},
	}}, 1)
	if e != nil {
		t.Fatal(e)
	}
	return i
}
func actionScores() ability.Scores {
	return ability.Scores{STR: 10, DEX: 18, CON: 14, INT: 16, WIS: 12, CHA: 10}
}
func TestPrepareAttack(t *testing.T) {
	i := actionFixture(t)
	c := ActionContext{Scores: actionScores(), Proficiency: 3, Trained: true, Advantage: true, Bonuses: []check.Bonus{{ID: "magic", Name: "Magic", Value: 1}}, Extra: []roll.Term{{ID: "bless", Name: "Bonus", Dice: &dice.Pool{Count: 1, Sides: 4}}}}
	p, e := i.PrepareAction("normal", c)
	if e != nil || p.Roll == nil || p.Damage[0].Flat != 8 || p.Spec.Origin != AlternateOrigin || p.ItemID != "item" {
		t.Fatal(p, e)
	}
	r, e := roll.Manual(*p.Roll, roll.Faces{D20: []int{7, 16}, Terms: map[string][]int{"bless": {3}}})
	if e != nil || r.Natural != 16 || r.Total != 27 {
		t.Fatal(r, e)
	}
	c.Trained = false
	c.Scores.DEX = 20
	p, e = i.PrepareAction("normal", c)
	if e != nil || p.Damage[0].Flat != 10 {
		t.Fatal(p, e)
	}
	r, e = roll.Manual(*p.Roll, roll.Faces{D20: []int{7, 16}, Terms: map[string][]int{"bless": {3}}})
	if e != nil || r.Total != 25 {
		t.Fatal(r, e)
	}
	p.Spec.Range.Normal = 1
	p.Roll.Terms[len(p.Roll.Terms)-1].Dice.Sides = 8
	if i.Details.Attacks[0].Spec.Range.Normal != 30 || c.Extra[0].Dice.Sides != 4 {
		t.Fatal("alias")
	}
}
func TestPrepareSaveAndUtility(t *testing.T) {
	i := actionFixture(t)
	c := ActionContext{Scores: actionScores(), Proficiency: 3, Trained: true, Bonuses: []check.Bonus{{ID: "magic", Name: "Magic", Value: 1}}}
	p, e := i.PrepareAction("save", c)
	if e != nil || p.DC == nil || *p.DC != 15 || p.Roll != nil || p.Spec.SaveStat != check.WIS || p.Damage[0].Flat != 8 {
		t.Fatal(p, e)
	}
	c.Trained = false
	c.Bonuses = nil
	p, e = i.PrepareAction("fixed", c)
	if e != nil || p.DC == nil || *p.DC != 15 || p.Damage != nil {
		t.Fatal(p, e)
	}
	p, e = i.PrepareAction("utility", c)
	if e != nil || p.DC != nil || p.Roll != nil || p.Damage != nil {
		t.Fatal(p, e)
	}
	data, e := json.Marshal(i)
	if e != nil {
		t.Fatal(e)
	}
	var decoded Instance
	if e = json.Unmarshal(data, &decoded); e != nil || decoded.Validate() != nil || !reflect.DeepEqual(i, decoded) {
		t.Fatal(e)
	}
	copy, e := i.Copy("copy", 1)
	if e != nil {
		t.Fatal(e)
	}
	copy.Details.Attacks[0].Spec.Range.Long = 99
	if i.Details.Attacks[0].Spec.Range.Long != 120 {
		t.Fatal("copy alias")
	}
}
func TestActionSpecErrors(t *testing.T) {
	i := actionFixture(t)
	for _, s := range []ActionSpec{{}, {Resolution: AttackRoll, Cost: Action, Origin: SelfOrigin}, {Resolution: AttackRoll, Cost: Action, Origin: SelfOrigin, Stat: check.DEX, DCBase: 8}, {Resolution: TargetSave, Cost: Action, Origin: SelfOrigin, DCBase: 8}, {Resolution: Automatic, Cost: Action, Origin: SelfOrigin, Stat: check.INT}, {Resolution: Automatic, Cost: "bad", Origin: SelfOrigin}, {Resolution: Automatic, Cost: Action, Origin: "bad"}, {Resolution: Automatic, Cost: Action, Origin: SelfOrigin, Range: &ActionRange{Normal: 20, Long: 10}}} {
		d := i.Details.Clone()
		d.Attacks[0].Spec = &s
		if d.Validate() == nil {
			t.Fatalf("accepted %+v", s)
		}
	}
	c := ActionContext{Scores: actionScores(), Proficiency: 3}
	for _, id := range []string{"missing", "legacy"} {
		if p, e := i.PrepareAction(id, c); e == nil || !reflect.DeepEqual(p, PreparedAction{}) {
			t.Fatal(p, e)
		}
	}
	c.Advantage = true
	if _, e := i.PrepareAction("save", c); e == nil {
		t.Fatal("save advantage on actor")
	}
	c.Advantage = false
	c.Trained = true
	if _, e := i.PrepareAction("fixed", c); e == nil {
		t.Fatal("fixed DC proficiency")
	}
	if _, e := i.PrepareAction("utility", c); e == nil {
		t.Fatal("automatic proficiency")
	}
	c.Trained = false
	c.Proficiency = -1
	if _, e := i.PrepareAction("normal", c); e == nil {
		t.Fatal("bad PB")
	}
}
