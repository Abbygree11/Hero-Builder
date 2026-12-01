package damage

import (
	"math"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestMitigateTypedDamage(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
		traits := []Defense{{Type: Fire, Kind: Resistance}, {Type: Fire, Kind: Resistance}, {Type: Fire, Kind: Vulnerability}, {Type: Cold, Kind: Immunity}}
		r, err := Mitigate(p, Fire, 7, traits)
		if err != nil || r.After != 6 || !r.Resistant || !r.Vulnerable || r.Immune {
			t.Fatal(r, err)
		}
		r, err = Mitigate(p, Cold, 7, traits)
		if err != nil || r.After != 0 || !r.Immune {
			t.Fatal(r, err)
		}
		r, err = Mitigate(p, Slashing, 7, traits)
		if err != nil || r.After != 7 {
			t.Fatal(r, err)
		}
		if _, err := Mitigate(p, Fire, math.MaxInt64, []Defense{{Type: Fire, Kind: Vulnerability}}); err == nil {
			t.Fatal("overflow accepted")
		}
		if _, err := Mitigate(p, Fire, -1, nil); err == nil {
			t.Fatal("negative damage accepted")
		}
		if _, err := Mitigate(p, Fire, 0, []Defense{{Type: Cold, Kind: "unknown"}}); err == nil {
			t.Fatal("unrelated invalid trait concealed")
		}
	}
	if _, err := Mitigate(ruleset.DevelopmentRef(), Fire, 1, nil); err == nil {
		t.Fatal("legacy profile accepted")
	}
}
