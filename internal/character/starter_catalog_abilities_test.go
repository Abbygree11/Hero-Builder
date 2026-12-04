package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func findTestCatalogAbility(t *testing.T, s StarterSheet, id string) SheetCatalogAbility {
	t.Helper()
	for _, a := range s.CatalogAbilities {
		if a.ID == id {
			return a
		}
	}
	t.Fatalf("missing catalog ability %s", id)
	return SheetCatalogAbility{}
}

func TestCatalogSubclassProjectionUsesClassLevel(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		p := ProgressionPreview{Progression: progression.Result{Profile: d.Profile, Classes: []magic.ClassLevel{
			{ClassID: "bard", Level: 5, SubclassID: "lore"},
			{ClassID: "monk", Level: 6, SubclassID: "open-hand"},
		}}, Snapshot: Snapshot{Level: 11, Proficiency: 4}}
		var pools []resource.Recoverable
		for _, id := range []string{"class:bard:bardic-inspiration", "class:monk:wholeness-of-body"} {
			pools = append(pools, resource.Recoverable{Pool: resource.Pool{Definition: resource.Definition{ID: id}, State: resource.State{Capacity: 3, Remaining: 2}}})
		}
		s := StarterSheet{CatalogAbilities: starterCatalogAbilities(p, pools)}
		bard := findTestCatalogAbility(t, s, "bard-cutting-words")
		if bard.DieSides != 8 || !bard.RollDie || bard.Action.Cost != action.Reaction || bard.Remaining != 2 {
			t.Fatal("cutting words scaling", bard)
		}
		monk := findTestCatalogAbility(t, s, "monk-wholeness")
		heal := monk.Action.Resolution.Healing
		if edition == ruleset.DnD2014 && (heal.Flat != 18 || monk.Action.Cost != action.Main) ||
			edition == ruleset.DnD2024 && (heal.Dice == nil || heal.Dice.Sides != 8 || heal.Minimum != 1 || monk.Action.Cost != action.Bonus) {
			t.Fatal("wholeness scaling", monk)
		}
		p.Progression.Classes[0].SubclassID = ""
		p.Progression.Classes[1].SubclassID = ""
		for _, a := range starterCatalogAbilities(p, pools) {
			if a.ID == "bard-cutting-words" || a.ID == "monk-wholeness" {
				t.Fatal("subclass ability leaked", a)
			}
		}
	}
}

func TestLayOnHandsConditionOptions(t *testing.T) {
	for _, modern := range []bool{false, true} {
		def := SheetCatalogAbility{ID: "paladin-lay-on-hands-self", Cleanse: starterLayOnHandsOptions(modern, 14)}
		use := StarterCatalogAbilityUse{ID: def.ID, Amount: 2, Cleanse: []string{"poisoned"}}
		if err := validateStarterLayOnHands(def, use, modern, []string{"poisoned"}); (err == nil) != modern {
			t.Fatal("healing and cleansing edition policy", modern, err)
		}
		use.Amount = 0
		use.Cleanse = []string{"blinded"}
		if err := validateStarterLayOnHands(def, use, modern, []string{"blinded"}); (err == nil) != modern {
			t.Fatal("restoring touch edition policy", modern, err)
		}
		def.Cleanse = starterLayOnHandsOptions(modern, 13)
		if err := validateStarterLayOnHands(def, use, modern, []string{"blinded"}); err == nil {
			t.Fatal("restoring touch before level 14")
		}
		use.Cleanse = []string{"poisoned", "poisoned"}
		if err := validateStarterLayOnHands(def, use, modern, []string{"poisoned"}); err == nil {
			t.Fatal("duplicate condition")
		}
		use.Cleanse = []string{"poisoned"}
		if err := validateStarterLayOnHands(def, use, modern, nil); err == nil {
			t.Fatal("inactive own condition")
		}
	}
}

func TestCatalogPaladinAura(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		p := ProgressionPreview{Progression: progression.Result{Profile: d.Profile, Classes: []magic.ClassLevel{{ClassID: "paladin", Level: 6}}}}
		p.Snapshot.Abilities.Scores.CHA = 16
		s := &StarterState{}
		q := check.Request{Kind: check.SavingThrow, Stat: check.WIS}
		base := check.Result{Stat: check.WIS, Total: 2}
		if got := starterCatalogCheck(p, s, q, base); got.Total != 5 || len(got.Contributions) != 1 {
			t.Fatal("missing aura", got)
		}
		if got := starterCatalogCheck(p, s, check.Request{Kind: check.SkillCheck}, base); got.Total != 2 {
			t.Fatal("aura leaked into skill", got)
		}
		p.Snapshot.Abilities.Scores.CHA = 8
		if got := starterCatalogCheck(p, s, q, base); got.Total != 3 {
			t.Fatal("minimum aura bonus", got)
		}
		if starterCatalogConditionImmune(p, s, "frightened") {
			t.Fatal("early courage")
		}
		p.Progression.Classes[0].Level = 10
		if !starterCatalogConditionImmune(p, s, "frightened") {
			t.Fatal("missing courage")
		}
		s.Incapacitated = true
		want := int64(3)
		if edition == ruleset.DnD2024 {
			want = 2
		}
		if got := starterCatalogCheck(p, s, q, base); got.Total != want {
			t.Fatal("incapacitated aura edition", got)
		}
		s.PersonalConditions = []string{"unconscious"}
		if got := starterCatalogCheck(p, s, q, base); got.Total != 2 || starterCatalogConditionImmune(p, s, "frightened") {
			t.Fatal("unconscious aura", got)
		}
	}
}

func TestMartialArtsScaling(t *testing.T) {
	for _, tc := range []struct {
		level int
		old   int
		new   int
	}{{1, 4, 6}, {5, 6, 8}, {11, 8, 10}, {17, 10, 12}} {
		if starterMartialArtsDie(false, tc.level) != tc.old || starterMartialArtsDie(true, tc.level) != tc.new {
			t.Fatal("martial arts die", tc)
		}
	}
	if starterFlurryCount(false, 20) != 2 || starterFlurryCount(true, 9) != 2 || starterFlurryCount(true, 10) != 3 {
		t.Fatal("flurry count")
	}
}

func TestCatalogPassiveClassGates(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		p := ProgressionPreview{Progression: progression.Result{Profile: d.Profile, Classes: []magic.ClassLevel{{ClassID: "barbarian", Level: 7, SubclassID: "berserker"}, {ClassID: "fighter", Level: 3, SubclassID: "champion"}, {ClassID: "paladin", Level: 7, SubclassID: "devotion"}}}}
		s := &StarterState{}
		if !starterCatalogCheckAdvantage(p, s, check.Request{}, true) || !starterCatalogConditionImmune(p, s, "charmed") {
			t.Fatal("initiative or devotion")
		}
		modern := edition == ruleset.DnD2024
		if starterCatalogCheckAdvantage(p, s, check.Request{Kind: check.SavingThrow, Stat: check.DEX}, false) != modern || starterCatalogCheckAdvantage(p, s, check.Request{Kind: check.SkillCheck, Skill: check.Athletics}, false) != modern {
			t.Fatal("edition-specific danger sense or champion")
		}
		p.Progression.Classes[2].SubclassID = ""
		if starterCatalogConditionImmune(p, s, "charmed") {
			t.Fatal("subclass leaked")
		}
		s.CustomEffects = map[string]StarterCustomEffect{starterRageEffectID: {}}
		if !starterCatalogConditionImmune(p, s, "charmed") || !starterCatalogConditionImmune(p, s, "frightened") {
			t.Fatal("mindless rage")
		}
		s.Incapacitated = true
		if starterCatalogCheckAdvantage(p, s, check.Request{Kind: check.SavingThrow, Stat: check.DEX}, false) {
			t.Fatal("danger sense while incapacitated")
		}
	}
}

func TestCatalogPartialProficiency(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{{ClassID: "bard", Level: 2}, {ClassID: "fighter", Level: 7, SubclassID: "champion"}}}, Snapshot: Snapshot{Proficiency: 3}}
		passive := int64(11)
		r := check.Result{Stat: check.DEX, Total: 1, Passive: &passive, Contributions: []check.Contribution{{ID: "proficiency"}}}
		got := starterCatalogCheck(p, &StarterState{}, check.Request{Kind: check.SkillCheck, Skill: check.Stealth}, r)
		want := int64(2)
		if edition == ruleset.DnD2014 {
			want = 3
		}
		if got.Total != want || *got.Passive != 10+want || len(got.Contributions) != 2 || r.Total != 1 || *r.Passive != 11 {
			t.Fatal("partial proficiency", edition, got)
		}
		abilityCheck := starterCatalogCheck(p, &StarterState{}, check.Request{Kind: check.AbilityCheck, Stat: check.DEX}, r)
		want = 1
		if edition == ruleset.DnD2014 {
			want = 3
		}
		if abilityCheck.Total != want {
			t.Fatal("ability and initiative edition", edition, abilityCheck)
		}
		r.Contributions[0].Value = 3
		if got := starterCatalogCheck(p, &StarterState{}, check.Request{Kind: check.SkillCheck, Skill: check.Stealth}, r); got.Total != r.Total {
			t.Fatal("stacked proficiency", got)
		}
	}
}

func TestFiendBlessingAndLegacyStillness(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{
			{ClassID: "warlock", Level: 5, SubclassID: "fiend"},
			{ClassID: "monk", Level: 10},
		}}}
		s := StarterSheet{CatalogAbilities: starterCatalogAbilities(p, nil)}
		a := findTestCatalogAbility(t, s, "warlock-dark-blessing")
		if a.Action.Cost != action.Free || a.Action.Resolution.Temporary.Flat != 5 || a.Action.Resolution.Temporary.Minimum != 1 {
			t.Fatal("Fiend temporary HP", a)
		}
		if edition == ruleset.DnD2014 {
			a = findTestCatalogAbility(t, s, "monk-stillness-charmed")
			if a.Action.Cost != action.Main || !starterCatalogConditionImmune(p, &StarterState{}, "poisoned") {
				t.Fatal("legacy monk benefits")
			}
		} else if starterCatalogConditionImmune(p, &StarterState{}, "poisoned") {
			t.Fatal("legacy poison immunity leaked into 2024")
		}
	}
}

func TestAdditionalCatalogClassActions(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := completeStarterDocument(t, edition)
		p := ProgressionPreview{Progression: progression.Result{Profile: d.Profile, Classes: []magic.ClassLevel{
			{ClassID: "paladin", Level: 3},
			{ClassID: "ranger", Level: 10},
			{ClassID: "rogue", Level: 3, SubclassID: "thief"},
		}}}
		var pools []resource.Recoverable
		for _, id := range []string{"class:paladin:divine-sense", "class:paladin:channel-divinity", "class:ranger:tireless"} {
			pools = append(pools, resource.Recoverable{Pool: resource.Pool{Definition: resource.Definition{ID: id}, State: resource.State{Capacity: 3, Remaining: 2}}})
		}
		s := StarterSheet{CatalogAbilities: starterCatalogAbilities(p, pools)}
		if a := findTestCatalogAbility(t, s, "rogue-fast-hands"); a.Action.Cost != action.Bonus {
			t.Fatal("fast hands cost", a)
		}
		if edition == ruleset.DnD2014 {
			if a := findTestCatalogAbility(t, s, "paladin-divine-sense-2014"); a.Action.Cost != action.Main || a.PoolID != "class:paladin:divine-sense" {
				t.Fatal("legacy sense", a)
			}
		} else {
			if a := findTestCatalogAbility(t, s, "paladin-divine-sense-2024"); a.Action.Cost != action.Bonus || a.PoolID != "class:paladin:channel-divinity" {
				t.Fatal("modern sense", a)
			}
			a := findTestCatalogAbility(t, s, "ranger-tireless")
			if a.Action.Resolution.Temporary.Dice.Sides != 8 || a.Action.Cost != action.Main {
				t.Fatal("tireless", a)
			}
			if starterInitiativeMinimum(d.Profile, "druid", 20, 0, false) != 1 {
				t.Fatal("archdruid initiative")
			}
		}
	}
}

func TestGrapplerActionProjection(t *testing.T) {
	p := ProgressionPreview{Progression: progression.Result{
		Profile: completeStarterDocument(t, ruleset.DnD2014).Profile,
		Feats:   []string{"grappler"},
	}}
	p.Snapshot.Abilities.Scores.STR = 13
	s := StarterSheet{CatalogAbilities: starterCatalogAbilities(p, nil)}
	a := findTestCatalogAbility(t, s, "feat-grappler-pin")
	if a.Action.Cost != action.Main || a.Action.Charges != 0 || !validStarterCatalogAbilityID(a.ID) {
		t.Fatal("incorrect feat action cost", a)
	}
	p.Snapshot.Abilities.Scores.STR = 12
	for _, a := range starterCatalogAbilities(p, nil) {
		if a.ID == "feat-grappler-pin" {
			t.Fatal("feat remained active below prerequisite")
		}
	}
	p.Snapshot.Abilities.Scores.STR = 13
	p.Progression.Profile.Edition = ruleset.DnD2024
	for _, a := range starterCatalogAbilities(p, nil) {
		if a.ID == "feat-grappler-pin" {
			t.Fatal("2014 action leaked into 2024")
		}
	}
}

func TestAdditionalConfirmedCatalogActions(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{
			Profile: completeStarterDocument(t, edition).Profile,
			Classes: []magic.ClassLevel{{ClassID: "monk", Level: 5}, {ClassID: "warlock", Level: 6, SubclassID: "fiend"}},
		}}
		var pools []resource.Recoverable
		monk := "class:monk:ki"
		if edition == ruleset.DnD2024 {
			monk = "class:monk:focus"
		}
		for _, id := range []string{monk, "class:warlock:dark-luck", "origin:goliath:giant-boon-fire", "origin:goliath:large-form"} {
			pools = append(pools, resource.Recoverable{Pool: resource.Pool{Definition: resource.Definition{ID: id}, State: resource.State{Capacity: 2, Remaining: 1}}})
		}
		s := StarterSheet{CatalogAbilities: starterCatalogAbilities(p, pools)}
		a := findTestCatalogAbility(t, s, "monk-stunning-strike")
		if a.Action.Cost != action.Free || a.PoolID != monk || a.Action.Resolution.SaveStat != "con" || a.Action.Charges != 1 {
			t.Fatal("stunning strike", a)
		}
		a = findTestCatalogAbility(t, s, "warlock-dark-luck")
		if !a.RollDie || a.DieSides != 10 || a.Remaining != 1 {
			t.Fatal("dark luck", a)
		}
		if edition == ruleset.DnD2024 {
			a = findTestCatalogAbility(t, s, "goliath-fire")
			if a.Action.Resolution.Damage[0].Dice.Sides != 10 || a.Action.Cost != action.Free {
				t.Fatal("giant fire", a)
			}
			a = findTestCatalogAbility(t, s, "goliath-large")
			if a.Action.DurationSeconds != 600 || len(a.Action.Modifiers) != 2 || a.Action.Cost != action.Bonus {
				t.Fatal("large form", a)
			}
		}
	}
}

func TestCatalogFearActionsByEdition(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{
			{ClassID: "barbarian", Level: 10, SubclassID: "berserker"},
			{ClassID: "paladin", Level: 9, SubclassID: "devotion"},
		}}}
		pools := []resource.Recoverable{{Pool: resource.Pool{Definition: resource.Definition{ID: "class:paladin:channel-divinity"}, State: resource.State{Capacity: 2, Remaining: 1}}}}
		defs := map[string]SheetCatalogAbility{}
		for _, a := range starterCatalogAbilities(p, pools) {
			defs[a.ID] = a
		}
		legacy := edition == ruleset.DnD2014
		for _, id := range []string{"barbarian-intimidating-presence", "barbarian-intimidating-extend", "paladin-turn-unholy", "paladin-abjure-foes"} {
			a, ok := defs[id]
			want := legacy == (id != "paladin-abjure-foes")
			if ok != want {
				t.Fatal(edition, id, ok)
			}
			if !ok {
				continue
			}
			if a.Action.Cost != action.Main || !validStarterCatalogAbilityID(id) {
				t.Fatal(id, a)
			}
			if id == "paladin-turn-unholy" || id == "paladin-abjure-foes" {
				if a.PoolID != "class:paladin:channel-divinity" || a.Action.Charges != 1 || a.Remaining != 1 {
					t.Fatal("shared channel divinity", a)
				}
			} else if a.PoolID != "" || a.Action.Charges != 0 {
				t.Fatal("legacy intimidation has no pool", a)
			}
			if id != "barbarian-intimidating-extend" && (a.Action.Resolution == nil || a.Action.Resolution.Mode != "save" || !a.Action.Resolution.Proficiency) {
				t.Fatal("missing save DC", a)
			}
		}
	}
}

func TestModernIntimidatingPresenceProjection(t *testing.T) {
	p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: ruleset.DnD2024}, Classes: []magic.ClassLevel{{ClassID: "barbarian", Level: 14, SubclassID: "berserker"}}}}
	pools := []resource.Recoverable{
		{Pool: resource.Pool{Definition: resource.Definition{ID: starterIntimidatingPresencePool}, State: resource.State{Capacity: 1, Remaining: 1}}},
		{Pool: resource.Pool{Definition: resource.Definition{ID: "class:barbarian:rage"}, State: resource.State{Capacity: 5, Remaining: 2}}},
	}
	s := StarterSheet{CatalogAbilities: starterCatalogAbilities(p, pools)}
	a := findTestCatalogAbility(t, s, "barbarian-intimidating-presence-2024")
	if a.Action.Cost != action.Bonus || a.PoolID != starterIntimidatingPresencePool || a.Action.Charges != 1 || a.Action.Resolution.Ability != "str" || a.Action.Resolution.SaveStat != "wis" {
		t.Fatal(a)
	}
	for _, a := range s.CatalogAbilities {
		if a.ID == "barbarian-intimidating-restore" {
			t.Fatal("cannot restore an unused feature")
		}
	}
	pools[0].Pool.State.Remaining = 0
	s.CatalogAbilities = starterCatalogAbilities(p, pools)
	a = findTestCatalogAbility(t, s, "barbarian-intimidating-restore")
	if a.Action.Cost != action.Free || a.PoolID != "class:barbarian:rage" || a.Action.Charges != 1 {
		t.Fatal(a)
	}
	p.Progression.Classes[0].Level = 13
	for _, a := range starterCatalogAbilities(p, pools) {
		if a.ID == "barbarian-intimidating-presence-2024" || a.ID == "barbarian-intimidating-restore" {
			t.Fatal("feature before level fourteen")
		}
	}
}

func TestDangerSenseEditionVisibilityAndConditions(t *testing.T) {
	q := check.Request{Kind: check.SavingThrow, Stat: check.DEX}
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: edition}, Classes: []magic.ClassLevel{{ClassID: "barbarian", Level: 1}, {ClassID: "fighter", Level: 3}}}}
		s := &StarterState{}
		if starterDangerSenseAdvantage(p, s, q, true) {
			t.Fatal("early class acquisition")
		}
		p.Progression.Classes[0].Level = 2
		modern := edition == ruleset.DnD2024
		if starterDangerSenseAdvantage(p, s, q, false) != modern || !starterDangerSenseAdvantage(p, s, q, true) {
			t.Fatal("visibility gate", edition)
		}
		for _, condition := range []string{"blinded", "deafened", "incapacitated"} {
			s.PersonalConditions = []string{condition}
			want := modern && condition != "incapacitated"
			if starterDangerSenseAdvantage(p, s, q, true) != want {
				t.Fatal("condition gate", edition, condition)
			}
		}
		s.PersonalConditions = nil
		if starterDangerSenseAdvantage(p, s, check.Request{Kind: check.AbilityCheck, Stat: check.DEX}, true) ||
			starterDangerSenseAdvantage(p, s, check.Request{Kind: check.SavingThrow, Stat: check.STR}, true) {
			t.Fatal("unrelated roll")
		}
	}
}
