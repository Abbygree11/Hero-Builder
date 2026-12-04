package application

import (
	"encoding/json"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

func (p *previewFields) array(key string) []json.RawMessage {
	if !p.has(key) {
		return nil
	}
	raw := p.f[key]
	var out []json.RawMessage
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &out) != nil || len(out) > 128 {
		p.err = ErrInvalid
		return nil
	}
	return out
}

func (p *previewFields) strings(key string) []string {
	var out []string
	for _, raw := range p.array(key) {
		v, err := apiString(raw)
		if err != nil || !builderID(v) {
			p.err = ErrInvalid
			return nil
		}
		out = append(out, v)
	}
	return out
}

func (p *previewFields) absorb(child *previewFields) {
	if child.err != nil {
		p.err = ErrInvalid
	}
}

func (p *previewFields) balances(key string) map[string]int64 {
	var out map[string]int64
	for _, raw := range p.array(key) {
		row := previewPayload(raw, "poolId", "value")
		id, n := row.str("poolId"), row.decimal("value")
		p.absorb(row)
		if _, exists := out[id]; exists || !builderID(id) || n < 0 {
			p.err = ErrInvalid
		}
		if out == nil {
			out = make(map[string]int64)
		}
		out[id] = n
	}
	return out
}

func previewRest(raw json.RawMessage) (*StarterRestCommand, error) {
	p := previewPayload(raw, "confirmed", "event", "sequence", "seconds", "hitDice", "recoveryInputs", "allocation", "preparation", "classPreparation", "mastery", "masteryChanges", "sorcerousRestoration", "ate", "drank")
	p.confirm()
	c := &StarterRestCommand{Sequence: p.decimal("sequence"), Seconds: p.decimal("seconds")}
	c.Completed.Event = resource.Event(p.str("event"))
	c.Completed.Allocation = p.balances("allocation")
	if p.has("ate") {
		c.Completed.Ate = p.boolean("ate")
	}
	if p.has("drank") {
		c.Completed.Drank = p.boolean("drank")
	}
	if p.has("sorcerousRestoration") {
		c.Completed.SorcerousRestoration = p.boolean("sorcerousRestoration")
	}
	for _, raw := range p.array("hitDice") {
		row := previewPayload(raw, "poolId", "face")
		c.Completed.Rolls = append(c.Completed.Rolls, rest.HitDieRoll{PoolID: row.str("poolId"), Face: row.integer("face")})
		p.absorb(row)
	}
	for _, raw := range p.array("recoveryInputs") {
		row := previewPayload(raw, "poolId", "faces", "choice")
		id := row.str("poolId")
		var input resource.RecoveryInput
		if row.has("faces") {
			input.Faces = row.faces("faces")
		}
		if row.has("choice") {
			n := row.decimal("choice")
			input.Choice = &n
		}
		p.absorb(row)
		if _, exists := c.Completed.Inputs[id]; exists || !builderID(id) {
			p.err = ErrInvalid
		}
		if c.Completed.Inputs == nil {
			c.Completed.Inputs = make(map[string]resource.RecoveryInput)
		}
		c.Completed.Inputs[id] = input
	}
	if p.has("preparation") {
		row := previewPayload(p.f["preparation"], "prepared", "studyMinutes")
		if !row.has("prepared") {
			row.err = ErrInvalid
		}
		c.Completed.Preparation = &magic.WizardPreparation{Prepared: row.strings("prepared"), StudyMinutes: row.integer("studyMinutes")}
		p.absorb(row)
	}
	for _, raw := range p.array("classPreparation") {
		row := previewPayload(raw, "classId", "spells", "studyMinutes")
		if !row.has("spells") {
			row.err = ErrInvalid
		}
		c.Completed.ClassPreparation = append(c.Completed.ClassPreparation, magic.ClassPreparation{ClassID: row.str("classId"), Spells: row.strings("spells"), StudyMinutes: row.integer("studyMinutes")})
		p.absorb(row)
	}
	if p.has("mastery") {
		row := previewPayload(p.f["mastery"], "classId", "from", "to")
		c.Completed.Mastery = &character.WeaponMasteryReplacement{From: row.str("from"), To: row.str("to")}
		if row.has("classId") {
			c.Completed.Mastery.ClassID = row.str("classId")
		}
		p.absorb(row)
	}
	for _, raw := range p.array("masteryChanges") {
		row := previewPayload(raw, "classId", "from", "to")
		c.Completed.MasteryChanges = append(c.Completed.MasteryChanges, character.WeaponMasteryReplacement{ClassID: row.str("classId"), From: row.str("from"), To: row.str("to")})
		p.absorb(row)
	}
	if p.has("mastery") && p.has("masteryChanges") {
		p.err = ErrInvalid
	}
	if p.err != nil {
		return nil, ErrInvalid
	}
	return c, nil
}

func previewAdvancement(raw json.RawMessage) (character.StarterLevelChange, error) {
	p := previewPayload(raw, "confirmed", "level", "wizard", "magicInitiate", "preparedAdditions", "classMagic", "hpResize", "resourceResize", "newRemaining")
	p.confirm()
	q := previewPayload(p.f["level"], "classId", "subclassId", "hpMode", "hpRaw", "asi", "featId", "scholar", "fightingStyle", "replaceFightingStyle", "weaponMastery", "expertise", "skillGrants", "featTraining", "featMagic", "magicExchanges", "metamagic", "replaceMetamagic", "newMetamagic")
	level := character.BuilderLevel{ClassID: q.str("classId"), HPMode: health.GainMode(q.str("hpMode")), HPRaw: q.integer("hpRaw")}
	for key, dst := range map[string]*string{"subclassId": &level.SubclassID, "featId": &level.FeatID, "fightingStyle": &level.FightingStyle, "replaceFightingStyle": &level.ReplaceFightingStyle, "replaceMetamagic": &level.ReplaceMetamagic, "newMetamagic": &level.NewMetamagic} {
		if q.has(key) {
			*dst = q.str(key)
		}
	}
	if q.has("scholar") {
		level.Scholar = check.Skill(q.str("scholar"))
	}
	level.WeaponMastery = q.strings("weaponMastery")
	level.Metamagic = q.strings("metamagic")
	level.FeatTraining = q.strings("featTraining")
	if q.has("featMagic") {
		row := previewPayload(q.f["featMagic"], "ability", "cantrips", "spell")
		level.FeatMagic = &magic.MagicInitiateChoices{Ability: check.Stat(row.str("ability")), Cantrips: row.strings("cantrips"), Spell: row.str("spell")}
		q.absorb(row)
	}
	for _, raw := range q.array("magicExchanges") {
		row := previewPayload(raw, "poolId", "from", "to")
		level.MagicExchanges = append(level.MagicExchanges, magic.MagicInitiateExchange{PoolID: row.str("poolId"), From: row.str("from"), To: row.str("to")})
		q.absorb(row)
	}
	for _, id := range q.strings("expertise") {
		level.Expertise = append(level.Expertise, check.Skill(id))
	}
	for _, id := range q.strings("skillGrants") {
		level.SkillGrants = append(level.SkillGrants, check.Skill(id))
	}
	for _, raw := range q.array("asi") {
		row := previewPayload(raw, "stat", "amount")
		level.ASI = append(level.ASI, character.BuilderIncrease{Stat: effect.Stat(row.str("stat")), Amount: row.integer("amount")})
		q.absorb(row)
	}
	p.absorb(q)
	c := character.StarterLevelChange{Level: level, PreparedAdditions: p.strings("preparedAdditions")}
	if p.has("classMagic") {
		row := previewPayload(p.f["classMagic"], "classId", "cantrips", "spells")
		c.ClassMagic = &magic.ClassSpellChoices{ClassID: row.str("classId"), Cantrips: row.strings("cantrips"), Spells: row.strings("spells")}
		p.absorb(row)
	}
	if p.has("wizard") {
		row := previewPayload(p.f["wizard"], "catalogVersion", "cantrips", "book")
		if row.has("catalogVersion") {
			c.Wizard.CatalogVersion = row.str("catalogVersion")
		}
		c.Wizard.Cantrips, c.Wizard.Book = row.strings("cantrips"), row.strings("book")
		p.absorb(row)
	}
	if p.has("magicInitiate") {
		row := previewPayload(p.f["magicInitiate"], "from", "to")
		c.MagicInitiate = &character.MagicInitiateReplacement{From: row.str("from"), To: row.str("to")}
		p.absorb(row)
	}
	if p.has("hpResize") {
		var mode health.ResizeMode
		switch p.str("hpResize") {
		case "clamp_current":
			mode = health.ClampCurrent
		case "preserve_missing":
			mode = health.PreserveMissing
		default:
			p.err = ErrInvalid
		}
		c.Policies.Resize.HP = &mode
	}
	for _, raw := range p.array("resourceResize") {
		row := previewPayload(raw, "poolId", "mode")
		id := row.str("poolId")
		var mode resource.ResizeMode
		switch row.str("mode") {
		case "preserve_remaining":
			mode = resource.PreserveRemaining
		case "preserve_spent":
			mode = resource.PreserveSpent
		default:
			row.err = ErrInvalid
		}
		p.absorb(row)
		if _, exists := c.Policies.Resize.Resources[id]; exists || !builderID(id) {
			p.err = ErrInvalid
		}
		if c.Policies.Resize.Resources == nil {
			c.Policies.Resize.Resources = make(map[string]resource.ResizeMode)
		}
		c.Policies.Resize.Resources[id] = mode
	}
	c.Policies.NewRemaining = p.balances("newRemaining")
	if p.err != nil {
		return character.StarterLevelChange{}, ErrInvalid
	}
	return c, nil
}
