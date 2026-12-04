package character

import (
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func useMonkAbility(t *testing.T, d Document, id string, input *StarterActionRollInput) Document {
	t.Helper()
	next, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: id, Roll: input}, nil)
	if err != nil {
		t.Fatal(id, err)
	}
	return next
}

func TestMonkHighLevelDefense(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := testMonkDocumentWithVisit(t, edition, 18, nil)
			id, pool, cost := "monk-empty-body", "class:monk:ki", int64(4)
			if edition == ruleset.DnD2024 {
				id, pool, cost = "monk-superior-defense", "class:monk:focus", 3
			}
			next := useMonkAbility(t, d, id, nil)
			if next.Starter.Remaining[pool] != d.Starter.Remaining[pool]-cost || !starterMonkDefenseActive(next.Starter, id) {
				t.Fatal("defense activation")
			}
			s, err := ProjectStarterSheet(next, 1)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(s.DamageResistances, damage.Slashing) || !slices.Contains(s.DamageResistances, damage.Psychic) || slices.Contains(s.DamageResistances, damage.Force) {
				t.Fatal("non-Force resistances", s.DamageResistances)
			}
			if starterHasCondition(next.Starter, "invisible") != (edition == ruleset.DnD2014) {
				t.Fatal("edition-specific invisibility")
			}
			if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: id}, nil); err == nil {
				t.Fatal("duplicate activation")
			}
			incap, err := SetStarterPersonalCondition(next, StarterPersonalConditionChange{ID: "stunned", Enabled: true})
			if err != nil || starterMonkDefenseActive(incap.Starter, id) != (edition == ruleset.DnD2014) {
				t.Fatal("incapacitation expiry", err)
			}
			expired, err := AdvanceStarterTime(next, next.Starter.Lifecycle.Sequence+1, 60)
			if err != nil || starterMonkDefenseActive(expired.Starter, id) || starterHasCondition(expired.Starter, "invisible") {
				t.Fatal("time expiry", err)
			}
		})
	}
}

func TestMonkFleetStepPersonalBudget(t *testing.T) {
	d := testMonkDocumentWithVisit(t, ruleset.DnD2024, 11, nil)
	d, err := ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 50)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "monk-fleet-step"}, nil); err == nil {
		t.Fatal("requires another bonus action first")
	}
	next := useMonkAbility(t, d, "monk-disengage", nil)
	before := next.Starter.Turn.MovementRemaining
	next = useMonkAbility(t, next, "monk-fleet-step-focus", nil)
	if next.Starter.Turn.BonusAvailable || !next.Starter.Turn.MonkStepUsed || next.Starter.Turn.MovementRemaining <= before || next.Starter.Remaining["class:monk:focus"] != 10 {
		t.Fatal("fleet step budget")
	}
	if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "monk-fleet-step"}, nil); err == nil {
		t.Fatal("fleet step repeated")
	}
	next = useMonkAbility(t, d, "monk-dash", nil)
	if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "monk-fleet-step"}, nil); err == nil {
		t.Fatal("ordinary Step cannot trigger Fleet Step")
	}
}

func TestMonkQuiveringPalmLifecycleAndEditionDamage(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := testMonkDocumentWithVisit(t, edition, 17, nil)
			pool, cost := "class:monk:ki", int64(3)
			if edition == ruleset.DnD2024 {
				pool, cost = "class:monk:focus", 4
			}
			marked := useMonkAbility(t, d, "monk-palm-mark", nil)
			if !starterQuiveringPalmActive(marked.Starter) || marked.Starter.Remaining[pool] != 17-cost {
				t.Fatal("marker and canonical resource")
			}
			if _, err := ApplyStarterCatalogAbility(marked, StarterCatalogAbilityUse{ID: "monk-palm-mark"}, nil); err == nil {
				t.Fatal("multiple vibration targets")
			}
			b, err := EncodeDocument(marked)
			if err != nil {
				t.Fatal(err)
			}
			marked, err = DecodeDocument(b)
			if err != nil || !starterQuiveringPalmActive(marked.Starter) {
				t.Fatal("persistent mark", err)
			}
			if _, err := ApplyStarterCatalogAbility(marked, StarterCatalogAbilityUse{ID: "monk-palm-end"}, nil); err == nil {
				t.Fatal("unconfirmed save")
			}
			faces := []int{10, 10, 10, 10, 10, 10, 10, 10, 10, 10}
			next := useMonkAbility(t, marked, "monk-palm-end", &StarterActionRollInput{SaveResult: "success", DamageFaces: faces})
			if starterQuiveringPalmActive(next.Starter) || next.Starter.Remaining[pool] != 17-cost {
				t.Fatal("detonation must consume mark but not points")
			}
			s, err := ProjectStarterSheet(next, 1)
			if err != nil {
				t.Fatal(err)
			}
			last := s.RollHistory[len(s.RollHistory)-1]
			kind, total := damage.Necrotic, int64(100)
			if edition == ruleset.DnD2024 {
				kind, total = damage.Force, 50
			}
			if last.Damage == nil || int64(last.Damage.ByType[kind]) != total {
				t.Fatal("edition damage", last)
			}
			if edition == ruleset.DnD2014 {
				failed := useMonkAbility(t, marked, "monk-palm-end", &StarterActionRollInput{SaveResult: "failure"})
				last := failed.Starter.RollHistory[len(failed.Starter.RollHistory)-1].Free
				if last.ActionPhase != "save" || last.ActionOutcome != "failure" {
					t.Fatal("legacy failed save should not roll damage")
				}
			}
			dismissed := useMonkAbility(t, marked, "monk-palm-dismiss", nil)
			if starterQuiveringPalmActive(dismissed.Starter) {
				t.Fatal("harmless dismissal")
			}
			expired, err := AdvanceStarterTime(marked, marked.Starter.Lifecycle.Sequence+1, 17*86400)
			if err != nil || starterQuiveringPalmActive(expired.Starter) {
				t.Fatal("vibration expiration", err)
			}
		})
	}
}

func TestMonkWeaponMartialArts(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testMonkDocumentWithVisit(t, edition, 17, nil)
		v, err := ProjectStarterDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		p := v.Build.Preview.Starter.Preview
		w, err := weapon.Lookup(d.Profile, weapon.StarterCatalogID, weapon.StarterVersion, "quarterstaff")
		if err != nil || !starterMonkWeapon(p, w, "", "") || starterMonkWeapon(p, w, "armor", "") || starterMonkWeapon(p, w, "", "shield") {
			t.Fatal("martial arts equipment gate", err)
		}
		q := WeaponAttackRequest{WeaponID: w.ID, Mode: weapon.Melee, Hands: 1, Stat: check.DEX, Distance: 5, martialArts: true}
		a, err := previewWeaponAttack(p, q)
		if err != nil || a.Damage[0].Dice.Sides != starterMartialArtsDie(edition == ruleset.DnD2024, 17) {
			t.Fatal("martial arts weapon damage", err, a)
		}
		q.monkDamageDie = "native"
		a, err = previewWeaponAttack(p, q)
		if err != nil || a.Damage[0].Dice.Sides != w.Dice.Sides {
			t.Fatal("native weapon die", err, a)
		}
		q.monkDamageDie = "martial"
		a, err = previewWeaponAttack(p, q)
		if err != nil || a.Damage[0].Dice.Sides != starterMartialArtsDie(edition == ruleset.DnD2024, 17) {
			t.Fatal("explicit Martial Arts die", err, a)
		}
		q.martialArts = false
		if _, err := previewWeaponAttack(p, q); err == nil {
			t.Fatal("non-finesse weapon accepted Dexterity without Martial Arts")
		}
	}
}

func TestMonkTranquilityAfterLongRest(t *testing.T) {
	d := testMonkDocumentWithVisit(t, ruleset.DnD2014, 11, nil)
	d, err := ApplyStarterRest(d, ConfirmedStarterRest{Event: resource.LongRest}, d.Starter.Lifecycle.Sequence+1, 28800)
	if err != nil || !starterTranquilityActive(d.Starter) {
		t.Fatal("long rest sanctuary", err)
	}
	s, err := ProjectStarterSheet(d, 1)
	if err != nil || s.MonkTranquilityDC <= 0 {
		t.Fatal("sanctuary DC", err)
	}
	next := useMonkAbility(t, d, "monk-unarmed-dex", &StarterActionRollInput{AttackFaces: []int{1}})
	if starterTranquilityActive(next.Starter) {
		t.Fatal("attack must end sanctuary")
	}
	next = useMonkAbility(t, d, "monk-tranquility-end", nil)
	if starterTranquilityActive(next.Starter) {
		t.Fatal("explicit end")
	}
}

func TestMonkManualFlurry(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testMonkDocumentWithVisit(t, edition, 10, nil)
		pool := "class:monk:ki"
		if edition == ruleset.DnD2024 {
			pool = "class:monk:focus"
		}
		next := useMonkAbility(t, d, "monk-flurry", nil)
		count := starterFlurryCount(edition == ruleset.DnD2024, 10)
		if next.Starter.Turn.FlurryRemaining != count || next.Starter.Remaining[pool] != 9 {
			t.Fatal("manual Flurry grant")
		}
		if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "monk-flurry"}, nil); err == nil {
			t.Fatal("overlapping Flurry")
		}
		next = useMonkAbility(t, next, "monk-flurry-dex", &StarterActionRollInput{AttackFaces: []int{1}})
		if next.Starter.Turn.FlurryRemaining != count-1 || next.Starter.Remaining[pool] != 9 || next.Starter.Turn.MonkOpenHandReady {
			t.Fatal("manual Flurry strike")
		}
		next = useMonkAbility(t, next, "monk-flurry-end", nil)
		if next.Starter.Turn.FlurryRemaining != 0 || next.Starter.Remaining[pool] != 9 {
			t.Fatal("discard unused strikes")
		}
	}
}

func TestMonkOpenHandTechniqueOneOptionPerFlurryHit(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testMonkDocumentWithVisit(t, edition, 3, nil)
		d, err := ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		if edition == ruleset.DnD2014 {
			d = useMonkAbility(t, d, "monk-unarmed-dex", &StarterActionRollInput{AttackFaces: []int{1}})
		}
		d = useMonkAbility(t, d, "monk-flurry", nil)
		if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "monk-open-hand-topple"}, nil); err == nil {
			t.Fatal("effect before hit")
		}
		ac := 5
		d = useMonkAbility(t, d, "monk-flurry-dex", &StarterActionRollInput{TargetAC: &ac, AttackFaces: []int{15}, DamageFaces: []int{3}})
		if !d.Starter.Turn.MonkOpenHandReady {
			t.Fatal("Flurry hit must grant option")
		}
		d = useMonkAbility(t, d, "monk-open-hand-topple", &StarterActionRollInput{SaveResult: "failure"})
		if d.Starter.Turn.MonkOpenHandReady {
			t.Fatal("option consumed")
		}
		if _, err := ApplyStarterCatalogAbility(d, StarterCatalogAbilityUse{ID: "monk-open-hand-push", Roll: &StarterActionRollInput{SaveResult: "failure"}}, nil); err == nil {
			t.Fatal("second option for one hit")
		}
		d = useMonkAbility(t, d, "monk-flurry-dex", &StarterActionRollInput{AttackFaces: []int{1}})
		if d.Starter.Turn.MonkOpenHandReady {
			t.Fatal("miss grants no option")
		}
	}
}

func TestMonkGrappleShoveBudgets(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testMonkDocumentWithVisit(t, edition, 5, nil)
		d, err := ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 40)
		if err != nil {
			t.Fatal(err)
		}
		if edition == ruleset.DnD2014 {
			next := useMonkAbility(t, d, "monk-maneuver-attack-grapple-str", &StarterActionRollInput{AttackFaces: []int{15}})
			if next.Starter.Turn.AttacksRemaining != 1 {
				t.Fatal("legacy grapple must replace one attack")
			}
			last := next.Starter.RollHistory[len(next.Starter.RollHistory)-1].Free
			if last.CheckKind != check.SkillCheck || last.CheckID != "athletics" || last.Result.Natural != 15 {
				t.Fatal("legacy Athletics contest history", last)
			}
			if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "monk-maneuver-bonus-shove-str"}, nil); err == nil {
				t.Fatal("legacy bonus shove")
			}
			continue
		}
		input := &StarterActionRollInput{SaveStat: damage.DEX, SaveResult: "failure"}
		next := useMonkAbility(t, d, "monk-maneuver-attack-grapple-dex", input)
		if next.Starter.Turn.AttacksRemaining != 1 || next.Starter.Turn.MonkOpenHandReady {
			t.Fatal("grapple must replace one attack, not count as hit")
		}
		last := next.Starter.RollHistory[len(next.Starter.RollHistory)-1].Free
		if last.ActionPhase != "save" || last.Request.Terms[0].Name != "dex" {
			t.Fatal("target save evidence", last)
		}
		if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "monk-maneuver-attack-shove-dex"}, nil); err == nil {
			t.Fatal("save must be confirmed")
		}
		next = useMonkAbility(t, next, "monk-flurry", nil)
		next = useMonkAbility(t, next, "monk-maneuver-flurry-shove-str", input)
		if next.Starter.Turn.FlurryRemaining != 1 || next.Starter.Remaining["class:monk:focus"] != 4 || next.Starter.Turn.MonkOpenHandReady {
			t.Fatal("Flurry maneuver budget")
		}
		bonus := useMonkAbility(t, d, "monk-maneuver-bonus-shove-dex", input)
		if bonus.Starter.Turn.BonusAvailable || bonus.Starter.Turn.AttacksRemaining != 0 {
			t.Fatal("bonus maneuver budget")
		}
	}
}

func TestMonkPatientDefenseAndPoolRecovery(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testMonkDocumentWithVisit(t, edition, 10, nil)
		d, err := ApplyStarterTracking(d, action.Tracked)
		if err != nil {
			t.Fatal(err)
		}
		d, err = StartStarterTurn(d, 1, d.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		pool := "class:monk:ki"
		var input *StarterActionRollInput
		if edition == ruleset.DnD2024 {
			pool = "class:monk:focus"
			input = &StarterActionRollInput{TemporaryFaces: []int{4, 5}}
		}
		next := useMonkAbility(t, d, "monk-patient-defense", input)
		if next.Starter.Turn.BonusAvailable || next.Starter.Remaining[pool] != 9 || !starterMonkDefenseActive(next.Starter, "monk-patient-defense") {
			t.Fatal("Dodge and shared resource")
		}
		if edition == ruleset.DnD2024 && next.Starter.TemporaryHP != 9 {
			t.Fatal("Heightened Focus temporary hit points")
		}
		s, err := ProjectStarterSheet(next, 1)
		if err != nil {
			t.Fatal(err)
		}
		dexSave := slices.ContainsFunc(s.Checks, func(c SheetCheck) bool {
			return c.Kind == check.SavingThrow && c.ID == "dex" && c.Advantage
		})
		if !dexSave {
			t.Fatal("Dodge Dexterity saving throw advantage")
		}
		if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "monk-wind-dash"}, nil); err == nil {
			t.Fatal("spent bonus action reused")
		}
		held, err := SetStarterPersonalCondition(next, StarterPersonalConditionChange{ID: "grappled", Enabled: true})
		if err != nil || starterMonkDefenseActive(held.Starter, "monk-patient-defense") {
			t.Fatal("Dodge lost at zero speed", err)
		}
		next, err = EndStarterOwnTurn(next)
		if err != nil {
			t.Fatal(err)
		}
		next, err = StartStarterTurn(next, 2, next.ID, 30)
		if err != nil || starterMonkDefenseActive(next.Starter, "monk-patient-defense") {
			t.Fatal("Dodge expires on own next turn", err)
		}
		next, err = ApplyStarterTracking(next, action.Untracked)
		if err != nil {
			t.Fatal(err)
		}
		next, err = ApplyStarterRest(next, ConfirmedStarterRest{Event: resource.ShortRest}, next.Starter.Lifecycle.Sequence+1, 3600)
		if err != nil || next.Starter.Remaining[pool] != 10 {
			t.Fatal("shared pool short rest", err)
		}
	}
}

func TestMonkLegacyMartialArtsBonusTrigger(t *testing.T) {
	d := testMonkDocumentWithVisit(t, ruleset.DnD2014, 3, nil)
	d, err := ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	contest := useMonkAbility(t, d, "monk-maneuver-attack-grapple-str", &StarterActionRollInput{AttackFaces: []int{15}})
	if _, err := ApplyStarterCatalogAbility(contest, StarterCatalogAbilityUse{ID: "monk-bonus-dex", Roll: &StarterActionRollInput{AttackFaces: []int{1}}}, nil); err == nil {
		t.Fatal("grapple alone does not trigger bonus Martial Arts strike")
	}
	strike := useMonkAbility(t, d, "monk-unarmed-dex", &StarterActionRollInput{AttackFaces: []int{1}})
	if !strike.Starter.Turn.MonkMartialAttackUsed {
		t.Fatal("qualifying attack does not require a hit")
	}
	bonus := useMonkAbility(t, strike, "monk-bonus-dex", &StarterActionRollInput{AttackFaces: []int{1}})
	if bonus.Starter.Turn.BonusAvailable {
		t.Fatal("bonus strike action cost")
	}
}

func TestMonkWholenessOfBodyRecovery(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		d := testMonkDocumentWithVisit(t, edition, 6, nil)
		const pool = "class:monk:wholeness-of-body"
		d, err := ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 20}})
		if err != nil {
			t.Fatal(err)
		}
		want := int64(18)
		var input *StarterActionRollInput
		if edition == ruleset.DnD2024 {
			s, err := ProjectStarterSheet(d, 1)
			if err != nil {
				t.Fatal(err)
			}
			want = int64(max(1, 4+s.Modifiers.WIS))
			input = &StarterActionRollInput{HealingFaces: []int{4}}
		}
		next := useMonkAbility(t, d, "monk-wholeness", input)
		if next.Starter.CurrentHP != d.Starter.CurrentHP+want || next.Starter.Remaining[pool] != d.Starter.Remaining[pool]-1 {
			t.Fatal("Wholeness healing and own resource")
		}
		for next.Starter.Remaining[pool] > 0 {
			next = useMonkAbility(t, next, "monk-wholeness", input)
		}
		if _, err := ApplyStarterCatalogAbility(next, StarterCatalogAbilityUse{ID: "monk-wholeness", Roll: input}, nil); err == nil {
			t.Fatal("exhausted Wholeness use")
		}
		next, err = ApplyStarterRest(next, ConfirmedStarterRest{Event: resource.LongRest}, next.Starter.Lifecycle.Sequence+1, 28800)
		if err != nil || next.Starter.Remaining[pool] != d.Starter.Remaining[pool] {
			t.Fatal("Wholeness long-rest recovery", err)
		}
	}
}

func TestMonkLegacyPersonalPassives(t *testing.T) {
	d := testMonkDocumentWithVisit(t, ruleset.DnD2014, 10, nil)
	ac := 5
	strike := useMonkAbility(t, d, "monk-unarmed-dex", &StarterActionRollInput{TargetAC: &ac, AttackFaces: []int{15}, DamageFaces: []int{3}})
	for _, entry := range strike.Starter.RollHistory {
		if entry.Free == nil || !entry.Free.MagicalDamage {
			t.Fatal("Ki-Empowered Strikes evidence")
		}
	}
	b, err := EncodeDocument(strike)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := DecodeDocument(b)
	if err != nil || !loaded.Starter.RollHistory[len(loaded.Starter.RollHistory)-1].Free.MagicalDamage {
		t.Fatal("magical strike round trip", err)
	}
	if _, err := SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "poisoned", Enabled: true}); err == nil {
		t.Fatal("Purity of Body poison condition immunity")
	}
	poison, err := ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 12, Type: damage.Poison}})
	if err != nil || poison.Starter.CurrentHP != d.Starter.CurrentHP {
		t.Fatal("Purity of Body poison damage immunity", err)
	}
	charmed, err := SetStarterPersonalCondition(d, StarterPersonalConditionChange{ID: "charmed", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	clean := useMonkAbility(t, charmed, "monk-stillness-charmed", nil)
	if starterHasCondition(clean.Starter, "charmed") {
		t.Fatal("Stillness of Mind")
	}
	if _, err := ApplyStarterCatalogAbility(clean, StarterCatalogAbilityUse{ID: "monk-stillness-charmed"}, nil); err == nil {
		t.Fatal("cannot cleanse absent condition")
	}
}
