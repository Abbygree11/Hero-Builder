package character

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestStarterSpellLifecycle(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		t.Run(string(edition), func(t *testing.T) {
			d := scrollWizard(t, edition)
			must := func(next Document, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				d = next
			}
			scroll := func(spell string, index int, self bool, faces []int) {
				t.Helper()
				id := fmt.Sprintf("acquired:%064x", index)
				must(ApplyStarterInventory(d, StarterInventoryChange{Acquire: &StarterItemAcquisition{CatalogID: starterScrollCatalogID, ItemID: spell, Quantity: 1}}, id))
				must(ApplyStarterInventory(d, StarterInventoryChange{CastScroll: &StarterScrollUse{InstanceID: id, ClassID: "wizard", Faces: faces, Self: self}}, ""))
			}
			sheet := func() StarterSheet {
				t.Helper()
				out, err := ProjectStarterSheet(d, 1)
				if err != nil {
					t.Fatal(err)
				}
				return out
			}
			base := sheet()
			const pool = "magic:slot:1"
			must(ApplyStarterCast(d, "wizard:shield", pool, action.Gate{Eligible: true, ReactionConfirmed: true}))
			if got := sheet(); got.ArmorClass != base.ArmorClass+5 || !got.MagicMissileImmune || d.Starter.Remaining[pool] != 1 {
				t.Fatal("shield AC, immunity or slot spend")
			}
			must(ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 5, Type: damage.Force, MagicMissile: true}}))
			if d.Starter.CurrentHP != int64(base.Session.HP.Current) {
				t.Fatal("shield did not block Magic Missile")
			}
			must(ApplyStarterTracking(d, action.Tracked))
			must(StartStarterTurn(d, 1, d.ID, 25))
			if got := sheet(); got.ArmorClass != base.ArmorClass || got.MagicMissileImmune {
				t.Fatal("shield did not expire at the start of the next turn")
			}
			must(ApplyStarterTracking(d, action.Untracked))
			scroll("longstrider", 1, true, nil)
			scroll("longstrider", 2, true, nil)
			if got := sheet(); *got.EffectiveSpeed != *base.EffectiveSpeed+10 || len(got.SpellEffects) != 1 {
				t.Fatal("longstrider should refresh without stacking")
			}
			must(AdvanceStarterTime(d, d.Starter.Lifecycle.Sequence+1, 3600))
			if got := sheet(); *got.EffectiveSpeed != *base.EffectiveSpeed || len(got.SpellEffects) != 0 {
				t.Fatal("longstrider did not expire")
			}
			scroll("detect-magic", 3, false, nil)
			scroll("invisibility", 4, false, []int{1})
			if got := sheet().SpellEffects; len(got) != 1 || got[0].SpellID != "detect-magic" || !got[0].Concentration {
				t.Fatal("failed scroll replaced concentration")
			}
			scroll("invisibility", 5, false, []int{20})
			if got := sheet().SpellEffects; len(got) != 1 || got[0].SpellID != "invisibility" {
				t.Fatal("successful scroll did not replace concentration")
			}
			must(ApplyStarterLife(d, StarterLifeChange{Temporary: &StarterTemporary{Amount: 100, Choice: health.ReplaceTemporary}}))
			hp := d.Starter.CurrentHP
			must(ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 71, ConcentrationFaces: []int{20}}}))
			wantDC := wireDecimal(35)
			if edition == ruleset.DnD2024 {
				wantDC = 30
			}
			got := sheet()
			last := got.RollHistory[len(got.RollHistory)-1]
			if d.Starter.CurrentHP != hp || last.ConcentrationDC != wantDC || last.Outcome != "concentration_lost" || len(got.SpellEffects) != 0 {
				t.Fatal("temporary HP, concentration DC or failure", last)
			}
			scroll("detect-magic", 6, false, nil)
			must(ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 1, ConcentrationFaces: []int{20}}}))
			if starterConcentration(d.Starter) < 0 {
				t.Fatal("successful save ended concentration")
			}
			must(SetStarterIncapacitated(d, true))
			if got := sheet(); len(got.SpellEffects) != 0 || !got.Incapacitated {
				t.Fatal("incapacitation did not end concentration")
			}
			if _, err := ApplyStarterCast(d, "wizard:shield", pool, action.Gate{Eligible: true, ReactionConfirmed: true}); err == nil {
				t.Fatal("incapacitated character cast a spell")
			}
			must(SetStarterIncapacitated(d, false))
			scroll("detect-magic", 7, false, nil)
			must(ApplyStarterManualHP(d, 0))
			if starterConcentration(d.Starter) >= 0 {
				t.Fatal("0 HP retained concentration")
			}
		})
	}
}

func TestStarterCastDurationOverrides(t *testing.T) {
	tests := []struct {
		edition       ruleset.EditionID
		id            string
		level         int
		seconds       int64
		concentration bool
	}{
		{ruleset.DnD2014, "major-image", 4, 600, true},
		{ruleset.DnD2014, "major-image", 6, 0, false},
		{ruleset.DnD2024, "major-image", 4, 0, false},
		{ruleset.DnD2024, "bestow-curse", 4, 600, true},
		{ruleset.DnD2014, "bestow-curse", 5, 28800, false},
		{ruleset.DnD2024, "bestow-curse", 7, 86400, false},
		{ruleset.DnD2024, "bestow-curse", 9, 0, false},
		{ruleset.DnD2024, "hex", 2, 14400, true},
		{ruleset.DnD2014, "hunters-mark", 3, 28800, true},
		{ruleset.DnD2024, "hunters-mark", 5, 86400, true},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%s/%s/%d", tc.edition, tc.id, tc.level), func(t *testing.T) {
			d := scrollWizard(t, tc.edition)
			index, err := starterScrollSpells(d.Profile)
			if err != nil {
				t.Fatal(err)
			}
			spell, ok := index.byID[tc.id]
			if !ok {
				t.Fatal("missing spell")
			}
			if err := startStarterSpellEffect(d, index.byID["detect-magic"], 1, false); err != nil {
				t.Fatal(err)
			}
			if err := startStarterSpellEffect(d, spell, tc.level, false); err != nil {
				t.Fatal(err)
			}
			out, err := ProjectStarterSheet(d, 1)
			if err != nil {
				t.Fatal(err)
			}
			last := out.SpellEffects[len(out.SpellEffects)-1]
			if last.Seconds != wireDecimal(tc.seconds) || last.Concentration != tc.concentration || last.UntilDispelled != (tc.seconds == 0) {
				t.Fatal(last)
			}
			count := 2
			if tc.concentration {
				count = 1
			}
			if len(out.SpellEffects) != count {
				t.Fatal("wrong concentration replacement", out.SpellEffects)
			}
		})
	}
}

func TestOptionalSpellPackageWizardCastAndReload(t *testing.T) {
	d := scrollWizard(t, ruleset.DnD2014)
	const id = "stds-fearsome-visage"
	const pool = "magic:slot:1"
	const pkg = magic.STDSCatalogID + "/" + magic.STDSCatalogVersion
	w := d.Draft.Choices.Wizard
	w.CatalogID, w.Version = magic.STDSCombinedCatalogID, magic.STDSCombinedCatalogVersion
	w.Book[0].SpellID = id
	w.Prepared[0] = id
	if _, err := EncodeDocument(d); err == nil {
		t.Fatal("unselected supplemental source accepted")
	}
	d.Draft.Choices.SpellPackages = []string{pkg}
	sheet, err := ProjectStarterSheet(d, 1)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(sheet.Spells, func(s SheetSpell) bool { return s.ID == id })
	if at < 0 || sheet.Spells[at].CatalogID != magic.STDSCatalogID || sheet.Spells[at].CatalogVersion != magic.STDSCatalogVersion ||
		sheet.Spells[at].Description == "" || sheet.Spells[at].Modes[0].SaveDC == nil || sheet.Spells[at].Modes[0].AttackBonus != nil {
		t.Fatal("supplement provenance or manual rules missing")
	}
	d, err = ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	d, err = StartStarterTurn(d, 1, d.ID, 25)
	if err != nil {
		t.Fatal(err)
	}
	before := d.Starter.Remaining[pool]
	next, err := ApplyStarterCast(d, "wizard:"+id, pool, action.Gate{Eligible: true})
	if err != nil {
		t.Fatal(err)
	}
	if next.Starter.Remaining[pool] != before-1 || next.Starter.Turn.MainAvailable || d.Starter.Remaining[pool] != before ||
		starterConcentration(next.Starter) < 0 || len(next.Starter.Lifecycle.Active) != 1 {
		t.Fatal("supplement cast did not spend action, slot and concentration atomically")
	}
	if next.Starter.Lifecycle.Active[0].SourceID != "stds-spells:"+id {
		t.Fatal("effect lost source identity")
	}
	if _, err := ApplyStarterCast(next, "wizard:"+id, pool, action.Gate{Eligible: true}); err == nil {
		t.Fatal("action reused")
	}
	b, err := EncodeDocument(next)
	if err != nil {
		t.Fatal(err)
	}
	next, err = DecodeDocument(b)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ProjectStarterSheet(next, 2)
	if err != nil || len(out.SpellEffects) != 1 || out.SpellEffects[0].SpellID != id || !out.SpellEffects[0].Concentration {
		t.Fatal("saved spell effect", err)
	}
	next, err = EndStarterSpellEffect(next, out.SpellEffects[0].ID)
	if err != nil || starterConcentration(next.Starter) >= 0 || next.Starter.Remaining[pool] != before-1 {
		t.Fatal("manual end must not refund spell slot", err)
	}
}

func TestOptionalSpellPackageCreatorProjection(t *testing.T) {
	for _, edition := range []ruleset.EditionID{ruleset.DnD2014, ruleset.DnD2024} {
		c, err := ProjectCreatorCatalog(completeStarterDocument(t, edition).Profile)
		if err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(c.Spells, func(s CreatorSpell) bool { return s.SourceID == magic.STDSCatalogID }) {
			t.Fatal("supplement leaked into default choices")
		}
		if edition == ruleset.DnD2014 {
			if len(c.SpellPackages) != 1 || len(c.SpellPackages[0].Spells) != 41 || c.SpellPackages[0].ID != magic.STDSCatalogID+"/"+magic.STDSCatalogVersion {
				t.Fatal("missing explicit package", c.SpellPackages)
			}
		} else if len(c.SpellPackages) != 0 {
			t.Fatal("package leaked into modern edition")
		}
	}
}

func TestSupplementalSpellUpcastLifecycle(t *testing.T) {
	tests := []struct {
		id            string
		slot          int
		seconds       int64
		concentration bool
	}{
		{"alter-weather", 7, 28800, true},
		{"alter-weather", 8, 86400, true},
		{"alter-weather", 9, 604800, true},
		{"injunction", 7, 31536000, false},
		{"injunction", 8, 31536000, false},
		{"injunction", 9, 0, false},
		{"animal-ally", 4, 28800, true},
		{"animal-ally", 6, 86400, true},
		{"befriend-beast", 2, 86400, false},
		{"captivate", 5, 240, false},
		{"circle-of-protection", 5, 43200, true},
		{"circle-of-protection", 8, 86400, true},
		{"circle-of-protection", 9, 0, false},
		{"sky-omen", 7, 28800, true},
		{"sky-omen", 8, 86400, true},
		{"sky-omen", 9, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.id+"/"+fmt.Sprint(tc.slot), func(t *testing.T) {
			d := scrollWizard(t, ruleset.DnD2014)
			d.Draft.Choices.SpellPackages = []string{magic.STDSCatalogID + "/" + magic.STDSCatalogVersion}
			d.Draft.Choices.Wizard.CatalogID = magic.STDSCombinedCatalogID
			d.Draft.Choices.Wizard.Version = magic.STDSCombinedCatalogVersion
			spell, err := starterCanonicalSpell(d, "stds-"+tc.id)
			if err != nil {
				t.Fatal(err)
			}
			if err := startStarterSpellEffect(d, spell, tc.slot, false); err != nil {
				t.Fatal(err)
			}
			b, err := EncodeDocument(d)
			if err != nil {
				t.Fatal(err)
			}
			d, err = DecodeDocument(b)
			if err != nil {
				t.Fatal(err)
			}
			s, err := ProjectStarterSheet(d, 1)
			if err != nil || len(s.SpellEffects) != 1 {
				t.Fatal("effect projection", err)
			}
			e := s.SpellEffects[0]
			if e.SpellID != spell.ID || e.Seconds != wireDecimal(tc.seconds) || e.Concentration != tc.concentration || e.UntilDispelled != (tc.seconds == 0) {
				t.Fatal(e)
			}
		})
	}
}

func TestSupplementalElementalFormImmunity(t *testing.T) {
	d := scrollWizard(t, ruleset.DnD2014)
	d.Draft.Choices.SpellPackages = []string{magic.STDSCatalogID + "/" + magic.STDSCatalogVersion}
	d.Draft.Choices.Wizard.CatalogID = magic.STDSCombinedCatalogID
	d.Draft.Choices.Wizard.Version = magic.STDSCombinedCatalogVersion
	for _, tc := range []struct {
		id   string
		kind damage.Type
	}{
		{"stds-form-of-fire", damage.Fire},
		{"stds-form-of-ice", damage.Cold},
	} {
		spell, err := starterCanonicalSpell(d, tc.id)
		if err != nil {
			t.Fatal(err)
		}
		// No explicit self flag: the spell is inherently personal.
		if err := startStarterSpellEffect(d, spell, 6, false); err != nil {
			t.Fatal(err)
		}
		b, err := EncodeDocument(d)
		if err != nil {
			t.Fatal(err)
		}
		d, err = DecodeDocument(b)
		if err != nil {
			t.Fatal(err)
		}
		sheet, err := ProjectStarterSheet(d, 1)
		if err != nil || len(sheet.SpellEffects) != 1 || !slices.Contains(sheet.DamageImmunities, tc.kind) {
			t.Fatal("missing personal immunity", err)
		}
		hp := d.Starter.CurrentHP
		d, err = ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 5, Type: tc.kind}})
		if err != nil || d.Starter.CurrentHP != hp {
			t.Fatal("immune damage changed HP", err)
		}
	}
	// Replacing concentration also removes the old immunity.
	sheet, err := ProjectStarterSheet(d, 1)
	if err != nil || slices.Contains(sheet.DamageImmunities, damage.Fire) {
		t.Fatal("old form immunity remained", err)
	}
	d, err = AdvanceStarterTime(d, d.Starter.Lifecycle.Sequence+1, 600)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err = ProjectStarterSheet(d, 1)
	if err != nil || slices.Contains(sheet.DamageImmunities, damage.Cold) {
		t.Fatal("expired form immunity remained", err)
	}
}

func TestSupplementalDeflectPersonalEffect(t *testing.T) {
	d := scrollWizard(t, ruleset.DnD2014)
	const id = "stds-deflect"
	const pool = "magic:slot:1"
	d.Draft.Choices.SpellPackages = []string{magic.STDSCatalogID + "/" + magic.STDSCatalogVersion}
	w := d.Draft.Choices.Wizard
	w.CatalogID, w.Version = magic.STDSCombinedCatalogID, magic.STDSCombinedCatalogVersion
	w.Book[0].SpellID = id
	w.Prepared[0] = id
	d, err := ApplyStarterTracking(d, action.Tracked)
	if err != nil {
		t.Fatal(err)
	}
	before := d.Starter.Remaining[pool]
	gate := action.Gate{Eligible: true, ReactionConfirmed: true}
	if _, err := ApplyStarterCast(d, "wizard:"+id, pool, gate); err == nil {
		t.Fatal("tracked reaction must require a started turn")
	}
	if d.Starter.Remaining[pool] != before || len(d.Starter.Lifecycle.Active) != 0 {
		t.Fatal("rejected reaction changed the source document")
	}
	d, err = StartStarterTurn(d, 1, d.ID, 25)
	if err != nil {
		t.Fatal(err)
	}
	d, err = EndStarterOwnTurn(d)
	if err != nil {
		t.Fatal(err)
	}
	base, err := ProjectStarterSheet(d, 1)
	if err != nil {
		t.Fatal(err)
	}
	d, err = ApplyStarterCast(d, "wizard:"+id, pool, gate)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ProjectStarterSheet(d, 1)
	if err != nil || got.ArmorClass != wireDecimal(int64(base.ArmorClass)+min(int64(5), max(int64(0), 21-int64(base.ArmorClass)))) || !got.MagicMissileImmune || d.Starter.Remaining[pool] != before-1 || d.Starter.Turn.ReactionAvailable {
		t.Fatal("deflect AC, immunity or resource consumption", err)
	}
	if _, err := ApplyStarterCast(d, "wizard:"+id, pool, gate); err == nil {
		t.Fatal("second reaction before the next own turn must be rejected")
	}
	if d.Starter.Remaining[pool] != before-1 || len(d.Starter.Lifecycle.Active) != 1 {
		t.Fatal("rejected second reaction changed the source document")
	}
	hp := d.Starter.CurrentHP
	d, err = ApplyStarterLife(d, StarterLifeChange{Damage: &StarterDamage{Amount: 5, Type: damage.Force, MagicMissile: true}})
	if err != nil || d.Starter.CurrentHP != hp {
		t.Fatal("magic missile damage was not blocked", err)
	}
	spell, err := starterCanonicalSpell(d, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := startStarterSpellEffect(d, spell, 5, false); err != nil {
		t.Fatal(err)
	}
	b, err := EncodeDocument(d)
	if err != nil {
		t.Fatal(err)
	}
	d, err = DecodeDocument(b)
	if err != nil {
		t.Fatal(err)
	}
	bonus, maximum := starterDeflectBonus(d.Starter)
	if bonus != 7 || maximum != 23 || len(d.Starter.Lifecycle.Active) != 1 {
		t.Fatal("scaled deflect did not replace or persist", bonus, maximum)
	}
	d, err = StartStarterTurn(d, 2, d.ID, 25)
	if err != nil {
		t.Fatal(err)
	}
	got, err = ProjectStarterSheet(d, 1)
	if err != nil || got.ArmorClass != base.ArmorClass || got.MagicMissileImmune || !d.Starter.Turn.ReactionAvailable || d.Starter.Remaining[pool] != before-1 {
		t.Fatal("deflect did not expire on turn start", err)
	}
}
