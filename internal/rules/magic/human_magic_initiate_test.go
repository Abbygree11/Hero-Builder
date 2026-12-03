package magic

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestHumanMagicInitiateIndependentAccess(t *testing.T) {
	p := ruleset.Ref{System: ruleset.DnD5e, Edition: ruleset.DnD2024, Version: ruleset.InitialVersion}
	c := MagicInitiateChoices{Ability: check.WIS, Cantrips: []string{"guidance", "produce-flame"}, Spell: "cure-wounds"}
	a, err := ResolveHumanMagicInitiate(p, "druid", c)
	if err != nil || a.PoolID != HumanMagicInitiatePrefix+"druid" || a.Selection.Version != "v4" {
		t.Fatal(a, err)
	}
	b, err := ExchangeMagicInitiate(a, "produce-flame", "druidcraft")
	if err != nil || b.PoolID != a.PoolID || b.Ability != a.Ability || b.Selection.Access[1].SpellID != "druidcraft" {
		t.Fatal(b, err)
	}
	if _, err := ExchangeMagicInitiate(a, "produce-flame", "cure-wounds"); err == nil {
		t.Fatal("invalid spell level")
	}
}
