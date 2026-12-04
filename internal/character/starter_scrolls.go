package character

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const starterScrollCatalogID = "srd-spell-scrolls"

type scrollSpellIndex struct {
	ordered []magic.SpellDefinition
	byID    map[string]magic.SpellDefinition
}

func loadScrollSpells(edition ruleset.EditionID) (scrollSpellIndex, error) {
	p := ruleset.Ref{System: ruleset.DnD5e, Edition: edition, Version: ruleset.InitialVersion}
	c, err := magic.StarterSpellCatalog(p, "srd-spells", "v4")
	if err != nil {
		return scrollSpellIndex{}, err
	}
	out := scrollSpellIndex{ordered: c.Spells, byID: make(map[string]magic.SpellDefinition, len(c.Spells))}
	for _, d := range c.Spells {
		out.byID[d.ID] = d
	}
	return out, nil
}

var scrollSpells2014 = sync.OnceValues(func() (scrollSpellIndex, error) { return loadScrollSpells(ruleset.DnD2014) })
var scrollSpells2024 = sync.OnceValues(func() (scrollSpellIndex, error) { return loadScrollSpells(ruleset.DnD2024) })

func starterScrollSpells(p ruleset.Ref) (scrollSpellIndex, error) {
	if _, err := ruleset.Resolve(p); err != nil {
		return scrollSpellIndex{}, err
	}
	switch p.Edition {
	case ruleset.DnD2014:
		return scrollSpells2014()
	case ruleset.DnD2024:
		return scrollSpells2024()
	default:
		return scrollSpellIndex{}, ruleset.ErrUnavailable
	}
}

func genericStarterScroll(catalog, id string) bool {
	return (catalog == "srd-magic-items" || catalog == "srd-gear") && (id == "spell-scroll" || strings.HasPrefix(id, "spell-scroll-"))
}

type scrollStats struct {
	rarity string
	dc     int
	attack int
}

// SRD 5.1 and 5.2.1 have the same numerical table, independently selected.
func starterScrollStats(level int) scrollStats {
	return [...]scrollStats{
		{"Common", 13, 5}, {"Common", 13, 5}, {"Uncommon", 13, 5}, {"Uncommon", 15, 7},
		{"Rare", 15, 7}, {"Rare", 17, 9}, {"Very Rare", 17, 9}, {"Very Rare", 18, 10},
		{"Very Rare", 18, 10}, {"Legendary", 19, 11},
	}[level]
}

func starterScrollTemplate(p ruleset.Ref, id string) (inventory.Template, error) {
	c, err := starterScrollSpells(p)
	if err != nil {
		return inventory.Template{}, err
	}
	d, ok := c.byID[id]
	if !ok || d.Level < 0 || d.Level > 9 {
		return inventory.Template{}, fmt.Errorf("unknown scroll spell")
	}
	ref := starterItemReference(p, starterScrollCatalogID, id)
	ref.Version = "v4"
	details := inventory.Details{Name: "Spell Scroll: " + d.Name, Kind: inventory.Consumable, Rarity: starterScrollStats(d.Level).rarity, Tags: []string{"spell-scroll", "manual-effect"}}
	if p.Edition == ruleset.DnD2024 && d.Level <= 1 {
		cp := int64(3000 + 2000*d.Level)
		weight := int64(0)
		details.ValueCP, details.WeightMilliLB = &cp, &weight
	}
	t := inventory.Template{Ref: ref, Details: details}
	return t, t.Validate()
}

func ownedStarterScroll(p ruleset.Ref, item inventory.Instance) (magic.SpellDefinition, bool) {
	if item.Origin == nil || !strings.HasSuffix(item.Origin.SourceID, ":"+starterScrollCatalogID) {
		return magic.SpellDefinition{}, false
	}
	t, err := starterScrollTemplate(p, item.Origin.ID)
	if err != nil || !matchStarterItem(item, t) {
		return magic.SpellDefinition{}, false
	}
	c, err := starterScrollSpells(p)
	if err != nil {
		return magic.SpellDefinition{}, false
	}
	return c.byID[item.Origin.ID], true
}

type StarterScrollUse struct {
	InstanceID string
	ClassID    string
	Faces      []int
	Self       bool            `json:",omitempty"`
	Effect     StarterSpellUse `json:",omitempty,omitzero"`
}

type StarterScrollRecord struct {
	SpellID string
	ClassID string
	DC      int
	Check   *StarterFreeRoll
}

type SheetScrollMode struct {
	ClassID       string      `json:"classId"`
	Ability       check.Stat  `json:"ability"`
	CheckDC       int         `json:"checkDc"`
	CheckModifier wireDecimal `json:"checkModifier"`
}

type SheetScroll struct {
	ItemID      string            `json:"itemId"`
	SpellID     string            `json:"spellId"`
	Level       int               `json:"level"`
	Timing      magic.Timing      `json:"timing"`
	CastingTime string            `json:"castingTime"`
	SaveDC      int               `json:"saveDc"`
	AttackBonus int               `json:"attackBonus"`
	Modes       []SheetScrollMode `json:"modes"`
	SelectSelf  bool              `json:"selectSelf,omitempty"`
	TemporaryHP *SheetTemporaryHP `json:"temporaryHp,omitempty"`
}

type SheetScrollResult struct {
	SpellID    string       `json:"spellId"`
	Name       string       `json:"name"`
	ClassID    string       `json:"classId"`
	Success    bool         `json:"success"`
	CheckDC    int          `json:"checkDc"`
	CheckTotal *wireDecimal `json:"checkTotal,omitempty"`
}

func scrollCheck(d Document, v StarterDocumentView, stat check.Stat) (check.Result, error) {
	p := v.Build.Preview.Starter.Preview
	requests := builderInput(d.Draft.Base).Checks
	for i, q := range requests {
		if q.Kind == check.AbilityCheck && q.Stat == stat {
			r := applyStarterMagicCheck(d.Profile, d.Starter, q, p.Snapshot.Checks[i], p.Snapshot.Numeric)
			adv, dis := starterCustomCheckModes(d.Starter, q, r.Stat, false)
			return applyStarterArmorCheck(v.Armor, q, r, adv, dis || starterConditionCheckDisadvantage(d.Starter, q)), nil
		}
	}
	return check.Result{}, fmt.Errorf("missing casting ability check")
}

// A 2024 Thief uses Intelligence (Arcana) for higher-level scrolls,
// including actual skill proficiency and Reliable Talent.
func thiefScrollCheck(d Document, v StarterDocumentView) (check.Result, int, error) {
	p := v.Build.Preview.Starter.Preview
	for i, q := range builderInput(d.Draft.Base).Checks {
		if q.Kind != check.SkillCheck || q.Skill != check.Arcana {
			continue
		}
		r := applyStarterMagicCheck(d.Profile, d.Starter, q, p.Snapshot.Checks[i], p.Snapshot.Numeric)
		r = starterCatalogCheck(p, d.Starter, q, r)
		adv, dis := starterCustomCheckModes(d.Starter, q, r.Stat, false)
		r = applyStarterArmorCheck(v.Armor, q, r, adv, dis || starterConditionCheckDisadvantage(d.Starter, q))
		return r, starterCatalogCheckMinimum(p, q, r, false), nil
	}
	return check.Result{}, 0, fmt.Errorf("missing Arcana check")
}

func projectStarterScroll(d Document, v StarterDocumentView, itemID string, spell magic.SpellDefinition) (SheetScroll, error) {
	stats := starterScrollStats(spell.Level)
	out := SheetScroll{ItemID: itemID, SpellID: spell.ID, Level: spell.Level, Timing: spell.Timing, CastingTime: spell.CastingTime, SaveDC: stats.dc, AttackBonus: stats.attack}
	out.SelectSelf = supportsStarterSelfSpell(spell.ID) && spell.ID != "shield" && spell.ID != "false-life"
	out.TemporaryHP = sheetTemporaryHP(d.Profile, spell.ID, spell.Level)
	p := v.Build.Preview.Starter.Preview.Progression
	for _, access := range p.Slots.Classes {
		if !slices.Contains(spell.Classes, access.ClassID) {
			continue
		}
		m := SheetScrollMode{ClassID: access.ClassID, Ability: access.Ability}
		maxLevel := access.MaxSpellLevel
		if access.Pact {
			for _, class := range p.Classes {
				if class.ClassID == access.ClassID && class.Level >= 11 {
					maxLevel = min(9, (class.Level+1)/2)
				}
			}
		}
		if spell.Level > maxLevel {
			r, err := scrollCheck(d, v, access.Ability)
			if err != nil {
				return SheetScroll{}, err
			}
			m.CheckDC, m.CheckModifier = 10+spell.Level, wireDecimal(r.Total)
		}
		out.Modes = append(out.Modes, m)
	}
	if d.Profile.Edition == ruleset.DnD2024 && starterCatalogSubclass(v.Build.Preview.Starter.Preview, "rogue", "thief", 13) {
		m := SheetScrollMode{ClassID: "rogue", Ability: check.INT}
		if spell.Level >= 2 {
			r, _, err := thiefScrollCheck(d, v)
			if err != nil {
				return SheetScroll{}, err
			}
			m.CheckDC, m.CheckModifier = 10+spell.Level, wireDecimal(r.Total)
		}
		out.Modes = append(out.Modes, m)
	}
	return out, nil
}

// A completed cast consumes exactly one scroll, even on a failed check.
// An interrupted casting is not submitted. External spell effects are manual.
func castStarterScroll(next Document, use StarterScrollUse, rng roll.RNG) (Document, error) {
	s := next.Starter
	if !starterCanAct(s) {
		return Document{}, fmt.Errorf("inactive character cannot read scroll")
	}
	at := slices.IndexFunc(s.Items, func(item inventory.Instance) bool { return item.ID == use.InstanceID })
	if at < 0 {
		return Document{}, fmt.Errorf("scroll not owned")
	}
	item := s.Items[at]
	spell, ok := ownedStarterScroll(next.Profile, item)
	if !ok {
		return Document{}, fmt.Errorf("not a concrete spell scroll")
	}
	if use.Self && !supportsStarterSelfSpell(spell.ID) {
		return Document{}, fmt.Errorf("unsupported automated self spell effect")
	}
	if spell.ID != "false-life" && (len(use.Effect.Faces) > 0 || use.Effect.TemporaryChoice != "") {
		return Document{}, fmt.Errorf("unexpected temporary hit points options")
	}
	v, err := ProjectStarterDocument(next)
	if err != nil || v.Armor.SpellcastingBlocked {
		return Document{}, fmt.Errorf("scroll casting unavailable")
	}
	row, err := projectStarterScroll(next, v, item.ID, spell)
	if err != nil {
		return Document{}, err
	}
	mode := slices.IndexFunc(row.Modes, func(m SheetScrollMode) bool { return m.ClassID == use.ClassID })
	if mode < 0 {
		return Document{}, fmt.Errorf("spell not on a supported casting class list")
	}
	m := row.Modes[mode]
	turn, err := action.CastItemSpell(s.Turn, spell.Timing, spell.Level, spell.Timing == magic.Reaction)
	if err != nil {
		return Document{}, err
	}
	record := StarterScrollRecord{SpellID: spell.ID, ClassID: m.ClassID, DC: m.CheckDC}
	if m.CheckDC > 0 {
		var checkResult check.Result
		var minimum int
		if m.ClassID == "rogue" {
			checkResult, minimum, err = thiefScrollCheck(next, v)
		} else {
			checkResult, err = scrollCheck(next, v, m.Ability)
		}
		if err != nil {
			return Document{}, err
		}
		q, err := roll.FromCheck(checkResult, nil)
		if err != nil {
			return Document{}, err
		}
		q.MinimumD20 = minimum
		var result roll.Result
		if use.Faces != nil {
			result, err = roll.Manual(q, roll.Faces{D20: use.Faces})
		} else {
			result, err = roll.Digital(q, rng)
		}
		if err != nil {
			return Document{}, err
		}
		record.Check = &StarterFreeRoll{Request: q, Faces: roll.RecordedFaces(result), Result: result}
		if m.ClassID == "rogue" {
			record.Check.CheckKind, record.Check.CheckID = check.SkillCheck, string(check.Arcana)
		}
		if err := appendStarterRoll(s, StarterRollEntry{Free: record.Check}); err != nil {
			return Document{}, err
		}
		if result.Total < int64(m.CheckDC) {
			// The attempted action is spent, but no spell was cast.
			turn.Casts = slices.Clone(s.Turn.Casts)
		}
	} else if use.Faces != nil {
		return Document{}, fmt.Errorf("unexpected scroll check dice")
	}
	if item.Quantity == 1 {
		s.Items = slices.Delete(s.Items, at, at+1)
		removeStarterContainerLinks(s, item.ID)
		if len(s.Items) == 0 {
			s.Items = nil
		}
	} else {
		s.Items[at], err = item.WithQuantity(item.Quantity - 1)
		if err != nil {
			return Document{}, err
		}
	}
	s.LastScroll, s.Turn = &record, turn
	if record.Check == nil || record.Check.Result.Total >= int64(record.DC) {
		if err := finishStarterSpellCast(next, spell, spell.Level, use.Self, use.Effect, rng); err != nil {
			return Document{}, err
		}
	}
	if err := clampStarterItemHealth(next); err != nil {
		return Document{}, err
	}
	return validatedStarterCandidate(next)
}

func validateStarterScrollRecord(p ruleset.Ref, r *StarterScrollRecord) error {
	if r == nil {
		return nil
	}
	c, err := starterScrollSpells(p)
	if err != nil {
		return err
	}
	d, ok := c.byID[r.SpellID]
	thief := p.Edition == ruleset.DnD2024 && r.ClassID == "rogue"
	if !ok || !thief && !slices.Contains(d.Classes, r.ClassID) || (r.Check == nil) != (r.DC == 0) || thief && (r.Check != nil) != (d.Level >= 2) {
		return fmt.Errorf("invalid scroll record")
	}
	if r.Check != nil {
		f := r.Check
		if r.DC != 10+d.Level || d.Level == 0 || !f.Request.D20 || thief && (f.CheckKind != check.SkillCheck || f.CheckID != string(check.Arcana)) || !thief && (f.CheckKind != "" || f.CheckID != "") {
			return fmt.Errorf("invalid scroll check")
		}
		replayed, err := roll.Replay(f.Request, f.Faces, f.Result.Source)
		if err != nil || !reflect.DeepEqual(replayed, f.Result) {
			return fmt.Errorf("invalid scroll check evidence")
		}
	}
	return nil
}

func sheetScrollResult(p ruleset.Ref, r StarterScrollRecord) SheetScrollResult {
	out := SheetScrollResult{SpellID: r.SpellID, ClassID: r.ClassID, CheckDC: r.DC, Success: true}
	if c, err := starterScrollSpells(p); err == nil {
		out.Name = c.byID[r.SpellID].Name
	}
	if r.Check != nil {
		total := wireDecimal(r.Check.Result.Total)
		out.CheckTotal = &total
		out.Success = r.Check.Result.Total >= int64(r.DC)
	}
	return out
}
