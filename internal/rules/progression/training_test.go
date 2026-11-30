package progression

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterSkillChoices(t *testing.T) {
	for _, ed := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ruleset.Ref{System: ruleset.DnD5e, Edition: ed, Version: "v1"}
		for _, class := range []string{"fighter", "wizard"} {
			options, err := StarterSkillOptions(p, class)
			if err != nil {
				t.Fatal(err)
			}
			for count := 0; count <= 2; count++ {
				n, err := ValidateStarterSkills(p, class, options[:count])
				if err != nil || n != 2-count {
					t.Fatal(n, err)
				}
			}
			for _, choices := range [][]check.Skill{options[:3], {options[0], options[0]}, {check.Skill("unknown")}} {
				if _, err := ValidateStarterSkills(p, class, choices); err == nil {
					t.Fatal(choices)
				}
			}
			options[0] = "mutated"
			again, _ := StarterSkillOptions(p, class)
			if again[0] == "mutated" {
				t.Fatal("catalog alias")
			}
		}
		for class, skill := range map[string]check.Skill{"fighter": check.Persuasion, "wizard": check.Nature} {
			_, err := ValidateStarterSkills(p, class, []check.Skill{skill})
			if (err == nil) != (ed == ruleset.DnD2024) {
				t.Fatal(ed, class, err)
			}
		}
	}
}
