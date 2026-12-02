package magic

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestDailyClassPreparation(t *testing.T) {
	scores := ability.Scores{CHA: 16, WIS: 16}
	p := profile(ruleset.DnD2024)
	classes := []ClassLevel{{ClassID: "paladin", Level: 1}}
	old := []ClassSpellChoices{{ClassID: "paladin", Spells: []string{"bless", "cure-wounds"}}}
	if _, err := PrepareClassesAfterLongRest(p, classes, scores, old, []ClassPreparation{{ClassID: "paladin", Spells: []string{"divine-favor", "heroism"}}}); err == nil {
		t.Fatal("two daily replacements accepted")
	}
	next, err := PrepareClassesAfterLongRest(p, classes, scores, old, []ClassPreparation{{ClassID: "paladin", Spells: []string{"bless", "heroism"}}})
	if err != nil || next[0].Spells[1] != "heroism" || old[0].Spells[1] != "cure-wounds" {
		t.Fatal(next, err)
	}
	if _, err := PrepareClassesAfterLongRest(p, classes, scores, old, []ClassPreparation{{ClassID: "paladin", Spells: []string{"bless", "fireball"}}}); err == nil {
		t.Fatal("wrong class or level accepted")
	}
	p = profile(ruleset.DnD2014)
	classes = []ClassLevel{{ClassID: "cleric", Level: 1}}
	old = []ClassSpellChoices{{ClassID: "cleric", Cantrips: []string{"guidance", "sacred-flame", "light"}, Spells: []string{"bless", "cure-wounds", "bane", "command"}}}
	change := ClassPreparation{ClassID: "cleric", Spells: []string{"bless", "cure-wounds", "sanctuary", "command"}, StudyMinutes: 3}
	if _, err := PrepareClassesAfterLongRest(p, classes, scores, old, []ClassPreparation{change}); err == nil {
		t.Fatal("insufficient study accepted")
	}
	change.StudyMinutes = 4
	next, err = PrepareClassesAfterLongRest(p, classes, scores, old, []ClassPreparation{change})
	if err != nil || next[0].Spells[2] != "sanctuary" || old[0].Spells[2] != "bane" {
		t.Fatal(next, err)
	}
}
