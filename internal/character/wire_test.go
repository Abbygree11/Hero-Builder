package character

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
)

func wireFixture(t *testing.T) Document {
	t.Helper()
	d := documentFixture(t)
	weight, value := int64(123), int64(0)
	item := &d.Config.Items[0].Details
	item.WeightMilliLB, item.ValueCP = &weight, &value
	item.Attacks[0].Spec = &inventory.ActionSpec{Resolution: inventory.AttackRoll, Cost: inventory.Action, Origin: inventory.SelfOrigin, Stat: check.DEX, Requirements: &inventory.ActionRequirements{Costs: []inventory.ResourceCost{{PoolID: "wind", Amount: 1}}}}
	d.Session.Resources[0].Rules = append(d.Session.Resources[0].Rules,
		resource.RecoveryRule{Event: resource.LongRest, Mode: resource.FixedRecovery, Amount: 9007199254740993},
		resource.RecoveryRule{Event: resource.Dawn, Mode: resource.RolledRecovery, Dice: dice.Pool{Count: 1, Sides: 4}, Bonus: -1})
	return d
}

func TestWireV2RoundTrip(t *testing.T) {
	d := wireFixture(t)
	b, err := EncodeWireV2(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"version":2`, `"profile":{"systemId":"dnd5e","editionId":"legacy","rulesetVersion":"hb-010d"}`, `"policy":"standard"`, `"temporary":"9007199254740993"`,
		`"baseCapacities":{"wind":"2"}`, `"quantity":"1"`, `"weightMilliLb":"123"`,
		`"valueCp":"0"`, `"amount":"9007199254740993"`, `"amount":"1"`,
		`"bonus":"-1"`, `"constitutionModifier":"3"`, `"remaining":"1"`,
	} {
		if !bytes.Contains(b, []byte(want)) {
			t.Fatalf("missing %s", want)
		}
	}
	out, err := DecodeWireV2(b)
	if err != nil || !reflect.DeepEqual(d, out) {
		t.Fatal(out, err)
	}
	out.Config.Items[0].Details.Attacks[0].Spec.Requirements.Costs[0].Amount = 2
	out.Config.BaseCapacities["wind"] = 99
	*out.Config.Items[0].Details.WeightMilliLB = 0
	if d.Config.Items[0].Details.Attacks[0].Spec.Requirements.Costs[0].Amount != 1 || d.Config.BaseCapacities["wind"] != 2 || *d.Config.Items[0].Details.WeightMilliLB != 123 {
		t.Fatal("alias")
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, b, "", "  "); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeWireV2(pretty.Bytes()); err != nil {
		t.Fatal(err)
	}
}

func TestWireV2Rejects(t *testing.T) {
	b, err := EncodeWireV2(wireFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{`"version":2`, `"version":1`},
		{`"version":2`, `"version":2,"version":2`},
		{`"version":2`, `"version":2,"extra":false`},
		{`"policy":"standard"`, `"policy":"bad"`},
		{`"editionId":"legacy"`, `"editionId":"legacy","editionId":"legacy"`},
		{`"editionId":"legacy",`, ""},
		{`"editionId":"legacy"`, `"editionId":"2024"`},
		{`"rulesetVersion":"hb-010d"`, `"rulesetVersion":"latest"`},
		{`"temporary":"9007199254740993"`, `"temporary":9007199254740993`},
		{`"temporary":"9007199254740993"`, `"temporary":"092"`},
		{`"temporary":"9007199254740993"`, `"temporary":"9223372036854775808"`},
		{`"temporary":"9007199254740993"`, `"temporary":null`},
		{`"str":10`, `"str":2147483648`},
		{`"current":"10",`, ""},
		{`"maximum":"24"`, `"maximum":"25"`},
	} {
		if !bytes.Contains(b, []byte(pair[0])) {
			t.Fatalf("missing fixture field %s", pair[0])
		}
		x := bytes.Replace(b, []byte(pair[0]), []byte(pair[1]), 1)
		if d, err := DecodeWireV2(x); err == nil || !reflect.DeepEqual(d, Document{}) {
			t.Fatalf("accepted %s", pair[1])
		}
	}
	for _, x := range [][]byte{nil, {255}, []byte("null"), append(bytes.Clone(b), []byte(" {}")...), make([]byte, MaxDocumentBytes+1), bytes.Repeat([]byte("["), 66)} {
		if _, err := DecodeWireV2(x); err == nil {
			t.Fatal("accepted invalid wire bytes")
		}
	}
}

func TestWireDecimalLimits(t *testing.T) {
	for _, n := range []wireDecimal{-9223372036854775808, -1, 0, 9223372036854775807} {
		b, err := json.Marshal(n)
		var out wireDecimal
		if err != nil || json.Unmarshal(b, &out) != nil || out != n {
			t.Fatal(n, out, err)
		}
	}
	for _, s := range []string{`"01"`, `"-0"`, `"+1"`, `"1e2"`, `" 1"`, `1`, `null`} {
		var n wireDecimal
		if json.Unmarshal([]byte(s), &n) == nil {
			t.Fatal("accepted", s)
		}
	}
}
