package application

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Abbygree11/Hero-Builder/internal/character"
	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const starterPreviewWireVersion = 1

// RegisterStarterPreview is deliberately separate from Register. Only an
// explicitly enabled development server exposes this partial rules slice.
func (h *CharacterHTTP) RegisterStarterPreview(mux *http.ServeMux) {
	h.registerCreatorPreview(mux)
	mux.Handle("GET /api/v5/characters/{id}/starter-preview", h.auth.Require(http.HandlerFunc(h.loadStarterPreview)))
	mux.Handle("POST /api/v5/characters/{id}/starter-preview/commands", h.auth.Require(http.HandlerFunc(h.executeStarterPreview)))
	mux.Handle("POST /api/v5/characters/{id}/starter-preview/weapon-preview", h.auth.Require(http.HandlerFunc(h.previewStarterWeapon)))
	mux.Handle("POST /api/v5/characters/{id}/starter-preview/rest-preview", h.auth.Require(http.HandlerFunc(h.previewStarterRest)))
	mux.Handle("POST /api/v5/characters/{id}/starter-preview/advancement-plan", h.auth.Require(http.HandlerFunc(h.planStarterAdvancement)))
	mux.Handle("POST /api/v5/characters/{id}/starter-preview/advancement-preview", h.auth.Require(http.HandlerFunc(h.previewStarterAdvancement)))
}

type previewCommand struct {
	OperationID string
	Revision    int64
	Profile     ruleset.Ref
	Kind        string
	Payload     json.RawMessage
}

func decodePreviewProfile(raw json.RawMessage) (ruleset.Ref, error) {
	f, err := apiObject(raw, "systemId", "editionId", "rulesetVersion")
	if err != nil {
		return ruleset.Ref{}, ErrInvalid
	}
	system, e1 := apiString(f["systemId"])
	edition, e2 := apiString(f["editionId"])
	version, e3 := apiString(f["rulesetVersion"])
	p := ruleset.Ref{System: ruleset.SystemID(system), Edition: ruleset.EditionID(edition), Version: ruleset.Version(version)}
	if _, err := ruleset.Resolve(p); e1 != nil || e2 != nil || e3 != nil || err != nil || (p.Edition != ruleset.DnD2014 && p.Edition != ruleset.DnD2024) {
		return ruleset.Ref{}, ErrInvalid
	}
	return p, nil
}

func decodePreviewCommand(b []byte) (previewCommand, error) {
	f, err := apiObject(b, "version", "operationId", "expectedRevision", "profile", "kind", "payload")
	if err != nil || len(f) != 6 || string(f["version"]) != strconv.Itoa(starterPreviewWireVersion) {
		return previewCommand{}, ErrInvalid
	}
	op, e1 := apiString(f["operationId"])
	rev, e2 := apiDecimal(f["expectedRevision"])
	profile, e3 := decodePreviewProfile(f["profile"])
	kind, e4 := apiString(f["kind"])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || !builderID(op) || rev < 1 {
		return previewCommand{}, ErrInvalid
	}
	return previewCommand{OperationID: op, Revision: rev, Profile: profile, Kind: kind, Payload: f["payload"]}, nil
}

// Strict helpers reject null, noncanonical numbers, unknown fields and
// duplicate keys. Every operation defines its own allowed and required keys.
type previewFields struct {
	f   map[string]json.RawMessage
	err error
}

func previewPayload(raw json.RawMessage, keys ...string) *previewFields {
	f, err := apiObject(raw, keys...)
	return &previewFields{f: f, err: err}
}

func (p *previewFields) has(key string) bool { return p.f[key] != nil }

func (p *previewFields) str(key string) string {
	v, err := apiString(p.f[key])
	if err != nil {
		p.err = ErrInvalid
	}
	return v
}

func (p *previewFields) decimal(key string) int64 {
	v, err := apiDecimal(p.f[key])
	if err != nil {
		p.err = ErrInvalid
	}
	return v
}

func (p *previewFields) integer(key string) int {
	raw := string(p.f[key])
	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || strconv.FormatInt(v, 10) != raw {
		p.err = ErrInvalid
	}
	return int(v)
}

func (p *previewFields) boolean(key string) bool {
	switch string(p.f[key]) {
	case "true":
		return true
	case "false":
		return false
	default:
		p.err = ErrInvalid
		return false
	}
}

func (p *previewFields) faces(key string) []int {
	raw := p.f[key]
	var values []json.RawMessage
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &values) != nil || len(values) > roll.MaxDice {
		p.err = ErrInvalid
		return nil
	}
	var out []int
	for _, v := range values {
		n, err := strconv.ParseInt(string(v), 10, 32)
		if err != nil || strconv.FormatInt(n, 10) != string(v) || n < 1 || n > dice.MaxSides {
			p.err = ErrInvalid
			return nil
		}
		out = append(out, int(n))
	}
	return out
}

func (p *previewFields) confirm() {
	if !p.boolean("confirmed") {
		p.err = ErrInvalid
	}
}

func previewStarterSpellUse(p *previewFields) character.StarterSpellUse {
	var use character.StarterSpellUse
	if p.has("metamagic") {
		use.Metamagic = p.str("metamagic")
	}
	if p.has("additionalMetamagic") {
		use.AdditionalMetamagic = p.strings("additionalMetamagic")
	}
	if p.has("freeMetamagic") {
		use.FreeMetamagic = p.str("freeMetamagic")
	}
	if p.has("confirmMetamagic") {
		use.ConfirmMetamagic = p.boolean("confirmMetamagic")
	}
	if p.has("damageFrom") {
		use.DamageFrom = p.str("damageFrom")
	}
	if p.has("damageTo") {
		use.DamageTo = p.str("damageTo")
	}
	if p.has("effectFaces") {
		use.Faces = p.faces("effectFaces")
		if len(use.Faces) == 0 {
			p.err = ErrInvalid
		}
	}
	if p.has("temporaryChoice") {
		use.TemporaryChoice = p.str("temporaryChoice")
	}
	return use
}

func previewItemDamageComponent(p *previewFields, raw json.RawMessage) damage.Component {
	v := previewPayload(raw, "type", "flat", "dice", "ability")
	c := damage.Component{Type: damage.Type(v.str("type")), Flat: v.integer("flat")}
	if v.has("dice") {
		d := previewPayload(v.f["dice"], "count", "sides")
		c.Dice = &dice.Pool{Count: d.integer("count"), Sides: d.integer("sides")}
		if d.err != nil {
			v.err = ErrInvalid
		}
	}
	if v.has("ability") {
		a := previewPayload(v.f["ability"], "stat", "coefficient")
		c.Ability = &damage.AbilityTerm{Stat: damage.Stat(a.str("stat")), Coefficient: a.integer("coefficient")}
		if a.err != nil {
			v.err = ErrInvalid
		}
	}
	if v.err != nil {
		p.err = ErrInvalid
	}
	return c
}

func previewItemDamageFormula(p *previewFields, raw json.RawMessage) damage.Formula {
	var rows []json.RawMessage
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &rows) != nil || len(rows) < 1 || len(rows) > 8 {
		p.err = ErrInvalid
		return nil
	}
	var out damage.Formula
	for _, row := range rows {
		out = append(out, previewItemDamageComponent(p, row))
	}
	return out
}

func previewCustomModifiers(p *previewFields, raw json.RawMessage) []character.StarterItemModifier {
	var out []character.StarterItemModifier
	var rows []json.RawMessage
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &rows) != nil || len(rows) > 16 {
		p.err = ErrInvalid
		return nil
	}
	for _, row := range rows {
		f := previewPayload(row, "target", "amount", "perLevel", "component", "condition", "targetId", "operation", "when")
		modifier := character.StarterItemModifier{Target: f.str("target")}
		if f.has("targetId") {
			modifier.TargetID = f.str("targetId")
		}
		if f.has("operation") {
			modifier.Operation = f.str("operation")
		}
		if f.has("when") {
			w := previewPayload(f.f["when"], "all", "any", "none")
			modifier.When = &effect.FactCondition{}
			for key, dest := range map[string]*[]string{"all": &modifier.When.All, "any": &modifier.When.Any, "none": &modifier.When.None} {
				if !w.has(key) {
					continue
				}
				raw := w.f[key]
				if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, dest) != nil || len(*dest) > 18 {
					w.err = ErrInvalid
				}
			}
			if w.err != nil {
				f.err = ErrInvalid
			}
		}
		if f.has("condition") {
			modifier.Condition = f.str("condition")
		}
		if !f.has("component") || f.has("amount") {
			modifier.Amount = f.integer("amount")
		}
		if f.has("component") {
			c := previewItemDamageComponent(f, f.f["component"])
			modifier.Component = &c
		}
		if f.has("perLevel") {
			modifier.PerLevel = f.integer("perLevel")
		}
		if f.err != nil {
			p.err = ErrInvalid
		}
		out = append(out, modifier)
	}
	return out
}

func previewActionAmount(p *previewFields, raw json.RawMessage) *character.StarterActionAmount {
	f := previewPayload(raw, "flat", "dice", "ability")
	c := &character.StarterActionAmount{Flat: f.integer("flat")}
	if f.has("dice") {
		d := previewPayload(f.f["dice"], "count", "sides")
		c.Dice = &dice.Pool{Count: d.integer("count"), Sides: d.integer("sides")}
		if d.err != nil {
			f.err = ErrInvalid
		}
	}
	if f.has("ability") {
		a := previewPayload(f.f["ability"], "stat", "coefficient")
		c.Ability = &damage.AbilityTerm{Stat: damage.Stat(a.str("stat")), Coefficient: a.integer("coefficient")}
		if a.err != nil {
			f.err = ErrInvalid
		}
	}
	if f.err != nil {
		p.err = ErrInvalid
	}
	return c
}

func previewActionResolution(p *previewFields, raw json.RawMessage) *character.StarterActionResolution {
	f := previewPayload(raw, "mode", "ability", "proficiency", "flat", "saveStat", "halfOnSave", "damage", "healing", "temporary")
	a := &character.StarterActionResolution{Mode: f.str("mode"), Flat: f.integer("flat"), Proficiency: f.boolean("proficiency"), HalfOnSave: f.boolean("halfOnSave")}
	if f.has("ability") {
		a.Ability = damage.Stat(f.str("ability"))
	}
	if f.has("saveStat") {
		a.SaveStat = damage.Stat(f.str("saveStat"))
	}
	if f.has("damage") {
		a.Damage = previewItemDamageFormula(f, f.f["damage"])
	}
	if f.has("healing") {
		a.Healing = previewActionAmount(f, f.f["healing"])
	}
	if f.has("temporary") {
		a.Temporary = previewActionAmount(f, f.f["temporary"])
	}
	if f.err != nil {
		p.err = ErrInvalid
	}
	return a
}

func previewActionRoll(p *previewFields, raw json.RawMessage) *character.StarterActionRollInput {
	f := previewPayload(raw, "targetAc", "saveResult", "saveStat", "advantage", "disadvantage", "reckless", "frenzy", "studiedAttack", "brutalStrikes", "attackFaces", "damageFaces", "healingFaces", "temporaryFaces", "temporaryChoice")
	a := &character.StarterActionRollInput{}
	if f.has("studiedAttack") {
		a.StudiedAttack = f.boolean("studiedAttack")
	}
	if f.has("brutalStrikes") {
		a.BrutalStrikes = f.strings("brutalStrikes")
	}
	if f.has("frenzy") {
		a.Frenzy = f.boolean("frenzy")
	}
	if f.has("reckless") {
		a.Reckless = f.boolean("reckless")
	}
	if f.has("targetAc") {
		ac := f.integer("targetAc")
		a.TargetAC = &ac
	}
	if f.has("saveResult") {
		a.SaveResult = f.str("saveResult")
	}
	if f.has("saveStat") {
		a.SaveStat = damage.Stat(f.str("saveStat"))
	}
	if f.has("advantage") {
		a.Advantage = f.boolean("advantage")
	}
	if f.has("disadvantage") {
		a.Disadvantage = f.boolean("disadvantage")
	}
	for key, dst := range map[string]*[]int{"attackFaces": &a.AttackFaces, "damageFaces": &a.DamageFaces, "healingFaces": &a.HealingFaces, "temporaryFaces": &a.TemporaryFaces} {
		if f.has(key) {
			*dst = f.faces(key)
			if len(*dst) == 0 {
				f.err = ErrInvalid
			}
		}
	}
	if f.has("temporaryChoice") {
		a.TemporaryChoice = f.str("temporaryChoice")
	}
	if f.err != nil {
		p.err = ErrInvalid
	}
	return a
}

func previewCustomActions(p *previewFields, raw json.RawMessage) []character.StarterCustomAction {
	var out []character.StarterCustomAction
	var actions []json.RawMessage
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &actions) != nil || len(actions) > 8 {
		p.err = ErrInvalid
		return nil
	}
	for _, row := range actions {
		f := previewPayload(row, "id", "name", "cost", "charges", "consume", "durationSeconds", "modifiers", "resolution", "expiration", "effectGroup")
		def := character.StarterCustomAction{ID: f.str("id"), Name: f.str("name"), Cost: action.Cost(f.str("cost")), Charges: f.integer("charges"), Consume: f.boolean("consume"), DurationSeconds: int64(f.integer("durationSeconds"))}
		def.Modifiers = previewCustomModifiers(f, f.f["modifiers"])
		if f.has("effectGroup") {
			def.EffectGroup = f.str("effectGroup")
		}
		if f.has("expiration") {
			x := previewPayload(f.f["expiration"], "rounds", "turnStarts", "turnEnds", "shortRest", "longRest", "concentration", "conditionEnded", "manual", "save")
			def.Expiration = &character.StarterEffectExpiration{Rounds: x.integer("rounds"), TurnStarts: x.integer("turnStarts"), TurnEnds: x.integer("turnEnds"), ShortRest: x.boolean("shortRest"), LongRest: x.boolean("longRest"), Concentration: x.boolean("concentration"), Manual: x.boolean("manual")}
			if x.has("save") {
				q := previewPayload(x.f["save"], "stat", "dc", "againstCondition")
				def.Expiration.Save = &character.StarterEffectSave{Stat: check.Stat(q.str("stat")), DC: q.integer("dc")}
				if q.has("againstCondition") {
					def.Expiration.Save.AgainstCondition = q.str("againstCondition")
				}
				if q.err != nil {
					x.err = ErrInvalid
				}
			}
			if x.has("conditionEnded") {
				def.Expiration.ConditionEnded = x.str("conditionEnded")
			}
			if x.err != nil {
				f.err = ErrInvalid
			}
		}
		if f.has("resolution") {
			def.Resolution = previewActionResolution(f, f.f["resolution"])
		}
		if f.err != nil {
			p.err = ErrInvalid
		}
		out = append(out, def)
	}
	return out
}

func previewCustomItem(p *previewFields) character.StarterCustomItemChange {
	c := character.StarterCustomItemChange{Name: p.str("name"), Description: p.str("description"), RequiresAttunement: p.boolean("requiresAttunement")}
	if p.has("instanceId") {
		c.InstanceID = p.str("instanceId")
		if !builderID(c.InstanceID) {
			p.err = ErrInvalid
		}
	}
	if p.has("kind") {
		c.Kind = inventory.Kind(p.str("kind"))
	}
	if p.has("charges") {
		f := previewPayload(p.f["charges"], "capacity", "maxSpend", "cost", "recoveryEvent", "recoverySides", "recoveryFlat")
		c.Charges = &character.StarterCustomChargeRule{Capacity: f.integer("capacity"), MaxSpend: f.integer("maxSpend"), Cost: action.Cost(f.str("cost")), RecoveryEvent: f.str("recoveryEvent"), RecoverySides: f.integer("recoverySides"), RecoveryFlat: f.integer("recoveryFlat")}
		if f.err != nil {
			p.err = ErrInvalid
		}
	}
	if p.has("weaponBase") {
		c.WeaponBase = p.str("weaponBase")
	}
	if p.has("weaponDamage") {
		c.WeaponDamage = previewItemDamageFormula(p, p.f["weaponDamage"])
	}
	if p.has("useAttackAbility") {
		c.UseAttackAbility = p.boolean("useAttackAbility")
	}
	if p.has("weaponAttacks") {
		raw := p.f["weaponAttacks"]
		var attacks []json.RawMessage
		if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &attacks) != nil || len(attacks) > 8 {
			p.err = ErrInvalid
			return c
		}
		for _, row := range attacks {
			f := previewPayload(row, "id", "name", "damageMode", "damage")
			attack := inventory.Attack{ID: f.str("id"), Name: f.str("name"), Mode: inventory.DamageMode(f.str("damageMode"))}
			if f.has("damage") {
				attack.Damage = previewItemDamageFormula(f, f.f["damage"])
			}
			if f.err != nil {
				p.err = ErrInvalid
			}
			c.WeaponAttacks = append(c.WeaponAttacks, attack)
		}
	}
	if p.has("armorCategory") {
		c.ArmorCategory = inventory.ArmorCategory(p.str("armorCategory"))
	}
	if p.has("armorBase") {
		value := p.integer("armorBase")
		c.ArmorBase = &value
	}
	if p.has("shieldAC") {
		value := p.integer("shieldAC")
		c.ShieldAC = &value
	}
	c.Modifiers = previewCustomModifiers(p, p.f["modifiers"])
	if p.has("actions") {
		c.Actions = previewCustomActions(p, p.f["actions"])
	}
	return c
}

func previewFreeRoll(raw json.RawMessage) (roll.Request, *roll.Faces, error) {
	p := previewPayload(raw, "d20", "advantage", "disadvantage", "count", "sides", "flat", "d20Faces", "diceFaces")
	q := roll.Request{D20: p.boolean("d20"), Advantage: p.boolean("advantage"), Disadvantage: p.boolean("disadvantage")}
	flat := p.decimal("flat")
	count, sides := p.integer("count"), p.integer("sides")
	term := roll.Term{ID: "manual-modifier", Name: "Modifier", Flat: flat}
	if count != 0 || sides != 0 {
		term.ID, term.Name = "manual-dice", "Dice"
		term.Dice = &dice.Pool{Count: count, Sides: sides}
	}
	if term.Dice != nil || flat != 0 || !q.D20 {
		q.Terms = []roll.Term{term}
	}
	var faces *roll.Faces
	if p.has("d20Faces") || p.has("diceFaces") {
		faces = &roll.Faces{}
		if q.D20 || p.has("d20Faces") {
			faces.D20 = p.faces("d20Faces")
		}
		if term.Dice != nil || p.has("diceFaces") {
			faces.Terms = map[string][]int{term.ID: p.faces("diceFaces")}
		}
	}
	if p.err != nil || q.Validate() != nil {
		return roll.Request{}, nil, ErrInvalid
	}
	return q, faces, nil
}

func previewWeapon(raw json.RawMessage) (character.StarterWeaponChange, bool, error) {
	p := previewPayload(raw, "confirmed", "itemId", "attackId", "otherItemId", "ammunitionItemId", "mode", "hands", "stat", "monkDamageDie", "distance", "closeEnemy", "advantage", "disadvantage", "lightExtra", "useNick", "applyStyle", "useMastery", "tacticalReplace", "sneakAttack", "sneakAttackAlly", "reckless", "frenzy", "legacyFrenzyAttack", "retaliation", "reactionAttack", "studiedAttack", "brutalStrikes", "cunningStrikes", "cunningPoisonKit", "cunningTripEligible", "targetAc", "attackFaces", "damageFaces", "rerolls", "extraDamageFaces")
	p.confirm()
	c := character.StarterWeaponChange{
		ItemID: p.str("itemId"), Mode: weapon.Kind(p.str("mode")), Hands: p.integer("hands"),
		Distance: p.integer("distance"), Eligible: true,
		Advantage: p.boolean("advantage"), Disadvantage: p.boolean("disadvantage"),
	}
	for key, dst := range map[string]*string{"attackId": &c.AttackID, "otherItemId": &c.OtherItemID, "ammunitionItemId": &c.AmmunitionItemID, "monkDamageDie": &c.MonkDamageDie} {
		if p.has(key) {
			*dst = p.str(key)
		}
	}
	for key, dst := range map[string]*bool{"closeEnemy": &c.CloseEnemy, "lightExtra": &c.LightExtra, "useNick": &c.UseNick, "applyStyle": &c.Choice.ApplyStyle, "useMastery": &c.Choice.UseMastery, "sneakAttack": &c.SneakAttack, "sneakAttackAlly": &c.SneakAttackAlly, "reckless": &c.Reckless, "frenzy": &c.Frenzy, "legacyFrenzyAttack": &c.LegacyFrenzyAttack, "retaliation": &c.Retaliation, "reactionAttack": &c.ReactionAttack, "studiedAttack": &c.StudiedAttack, "cunningPoisonKit": &c.CunningPoisonKit, "cunningTripEligible": &c.CunningTripEligible} {
		if p.has(key) {
			*dst = p.boolean(key)
		}
	}
	if p.has("stat") {
		c.Stat = check.Stat(p.str("stat"))
	}
	if p.has("tacticalReplace") {
		c.Choice.TacticalReplace = weapon.Mastery(p.str("tacticalReplace"))
	}
	if p.has("brutalStrikes") {
		c.BrutalStrikes = p.strings("brutalStrikes")
	}
	if p.has("cunningStrikes") {
		c.CunningStrikes = p.strings("cunningStrikes")
	}
	c.Target.UnknownAC = true
	if p.has("targetAc") {
		ac := p.decimal("targetAc")
		if ac <= 0 {
			p.err = ErrInvalid
		}
		c.Target = character.WeaponTarget{AC: ac}
	}
	digital := !p.has("attackFaces")
	if !digital {
		c.Attack.D20 = p.faces("attackFaces")
		if p.has("damageFaces") {
			c.Damage = &character.WeaponDamageFaces{Initial: p.faces("damageFaces")}
			if p.has("rerolls") {
				c.Damage.Rerolls = p.faces("rerolls")
			}
			if p.has("extraDamageFaces") {
				c.Damage.Extra = p.faces("extraDamageFaces")
			}
		} else if p.has("rerolls") || p.has("extraDamageFaces") {
			p.err = ErrInvalid
		}
	} else if p.has("damageFaces") || p.has("rerolls") || p.has("extraDamageFaces") {
		p.err = ErrInvalid
	}
	if p.err != nil {
		return character.StarterWeaponChange{}, false, ErrInvalid
	}
	return c, digital, nil
}

// The preview adapter only translates explicit player confirmations into
// existing typed transitions. It never accepts a storage document, actor
// identity, arbitrary grants, trusted rule formulas or a target entity.
func (s *Service) executePreview(ctx context.Context, owner, id string, c previewCommand) (Result, error) {
	v := StarterVerificationCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile}
	session := StarterSessionCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile}
	combat := StarterCombatCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile}
	inv := StarterInventoryCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile}
	var p *previewFields
	switch c.Kind {
	case "rest":
		rest, err := previewRest(c.Payload)
		if err != nil {
			return Result{}, err
		}
		session.Rest = rest
		return s.ExecuteStarterSessionForVerification(ctx, owner, id, session)
	case "advance_level":
		change, err := previewAdvancement(c.Payload)
		if err != nil {
			return Result{}, err
		}
		return s.ExecuteStarterAdvancementForVerification(ctx, owner, id, StarterAdvancementCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, Change: change})
	case "champion_critical_move":
		p = previewPayload(c.Payload, "confirmed", "sequence", "distance")
		p.confirm()
		input := character.StarterChampionCriticalMove{Sequence: p.decimal("sequence"), Distance: p.integer("distance")}
		if p.err != nil {
			return Result{}, ErrInvalid
		}
		return s.executeStarterPersonal(ctx, owner, id, starterPersonalCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, ChampionCriticalMove: &input}, roll.RandomFace)
	case "heroic_inspiration":
		p = previewPayload(c.Payload, "confirmed", "operation", "sequence", "termId", "index", "face")
		p.confirm()
		input := character.StarterHeroicInspirationUse{Operation: p.str("operation")}
		if p.has("sequence") {
			input.Sequence = p.decimal("sequence")
		}
		if p.has("termId") {
			input.TermID = p.str("termId")
		}
		if p.has("index") {
			input.Index = p.integer("index")
		}
		if p.has("face") {
			face := p.integer("face")
			input.Face = &face
		}
		if p.err != nil {
			return Result{}, ErrInvalid
		}
		return s.executeStarterPersonal(ctx, owner, id, starterPersonalCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, HeroicInspiration: &input}, roll.RandomFace)
	case "tactical_mind":
		p = previewPayload(c.Payload, "confirmed", "sequence", "dc", "face")
		p.confirm()
		input := character.StarterTacticalMindUse{Sequence: p.decimal("sequence"), DC: p.integer("dc")}
		if p.has("face") {
			face := p.integer("face")
			input.Face = &face
		}
		if p.err != nil || input.Sequence < 1 {
			return Result{}, ErrInvalid
		}
		return s.executeStarterPersonal(ctx, owner, id, starterPersonalCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, TacticalMind: &input}, roll.RandomFace)
	case "reroll_save":
		p = previewPayload(c.Payload, "confirmed", "sequence", "feature", "faces")
		p.confirm()
		input := character.StarterSaveReroll{Sequence: p.decimal("sequence"), Feature: p.str("feature")}
		if p.has("faces") {
			input.Faces = p.faces("faces")
			if len(input.Faces) == 0 {
				p.err = ErrInvalid
			}
		}
		if p.err != nil || input.Sequence < 1 {
			return Result{}, ErrInvalid
		}
		return s.executeStarterPersonal(ctx, owner, id, starterPersonalCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, SaveReroll: &input}, roll.RandomFace)
	case "check_roll":
		p = previewPayload(c.Payload, "checkKind", "checkId", "advantage", "disadvantage", "flat", "faces", "againstCondition", "sense", "toolId", "uncannyMetabolism", "metabolismFaces", "primalKnowledge", "persistentRage", "visibleDexThreat", "supremeSneak")
		input := character.StarterCheckRoll{
			Kind: check.Kind(p.str("checkKind")), ID: p.str("checkId"),
			Advantage: p.boolean("advantage"), Disadvantage: p.boolean("disadvantage"), Flat: p.decimal("flat"),
		}
		if p.has("faces") {
			input.Faces = &roll.Faces{D20: p.faces("faces")}
		}
		if p.has("againstCondition") {
			input.AgainstCondition = p.str("againstCondition")
		}
		if p.has("sense") {
			input.Sense = p.str("sense")
		}
		if p.has("toolId") {
			input.ToolID = p.str("toolId")
		}
		if p.has("primalKnowledge") {
			input.UsePrimalKnowledge = p.boolean("primalKnowledge")
		}
		if p.has("supremeSneak") {
			input.UseSupremeSneak = p.boolean("supremeSneak")
		}
		if p.has("visibleDexThreat") {
			input.VisibleDexThreat = p.boolean("visibleDexThreat")
		}
		if p.has("persistentRage") {
			input.UsePersistentRage = p.boolean("persistentRage")
		}
		if p.has("uncannyMetabolism") {
			input.UseUncannyMetabolism = p.boolean("uncannyMetabolism")
		}
		if p.has("metabolismFaces") {
			input.MetabolismFaces = p.faces("metabolismFaces")
			if len(input.MetabolismFaces) != 1 {
				p.err = ErrInvalid
			}
		}
		if p.err != nil || !builderID(input.ID) || input.Flat < -roll.MaxFlat || input.Flat > roll.MaxFlat {
			return Result{}, ErrInvalid
		}
		return s.executeStarterPersonal(ctx, owner, id, starterPersonalCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, Check: &input}, roll.RandomFace)
	case "edit_personal_text":
		p = previewPayload(c.Payload, "confirmed", "field", "text")
		p.confirm()
		input := starterTextChange{Field: p.str("field"), Text: p.str("text")}
		if p.err != nil {
			return Result{}, ErrInvalid
		}
		return s.executeStarterPersonal(ctx, owner, id, starterPersonalCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, Text: &input}, nil)
	case "correct_resource":
		p = previewPayload(c.Payload, "confirmed", "poolId", "remaining")
		p.confirm()
		input := starterResourceCorrection{PoolID: p.str("poolId"), Remaining: p.decimal("remaining")}
		if p.err != nil {
			return Result{}, ErrInvalid
		}
		return s.executeStarterPersonal(ctx, owner, id, starterPersonalCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, Correction: &input}, nil)
	case "initialize":
		p = previewPayload(c.Payload, "confirmed")
		p.confirm()
		v.Kind = InitializeStarter
	case "set_current_hp":
		p = previewPayload(c.Payload, "confirmed", "value")
		p.confirm()
		v.Kind, v.Value = StarterManualHP, p.decimal("value")
	case "second_wind":
		p = previewPayload(c.Payload, "confirmed", "face", "shiftDistance")
		p.confirm()
		v.Kind, v.Face, v.Eligible = StarterSecondWind, p.integer("face"), true
		if p.has("shiftDistance") {
			v.ShiftDistance = p.integer("shiftDistance")
		}
	case "tracking":
		p = previewPayload(c.Payload, "confirmed", "mode")
		p.confirm()
		mode := action.Mode(p.str("mode"))
		session.Tracking = &mode
	case "start_turn":
		p = previewPayload(c.Payload, "confirmed", "sequence", "movement")
		p.confirm()
		session.Turn = &StarterTurnCommand{Sequence: p.decimal("sequence"), Movement: p.integer("movement")}
	case "end_turn":
		p = previewPayload(c.Payload, "confirmed", "selfRestoration", "rageActivity")
		p.confirm()
		yes := true
		session.EndTurn = &yes
		if p.has("rageActivity") {
			session.RageActivity = p.boolean("rageActivity")
		}
		if p.has("selfRestoration") {
			session.SelfRestoration = p.str("selfRestoration")
		}
	case "spend_action":
		p = previewPayload(c.Payload, "confirmed", "cost", "distance")
		p.confirm()
		session.ManualSpend = &character.StarterManualSpend{Cost: action.Cost(p.str("cost")), Distance: p.integer("distance"), Confirmed: true}
	case "save_personal_abilities":
		p = previewPayload(c.Payload, "confirmed", "groupId", "name", "base", "perLevel", "levelClassId", "perProficiency", "recovery", "actions")
		p.confirm()
		def := &character.StarterPersonalAbilityGroup{Name: p.str("name"), Base: p.integer("base"), PerLevel: p.integer("perLevel"), PerProficiency: p.integer("perProficiency"), Recovery: p.str("recovery"), Actions: previewCustomActions(p, p.f["actions"])}
		if p.has("levelClassId") {
			def.LevelClassID = p.str("levelClassId")
		}
		session.PersonalAbility = &character.StarterPersonalAbilityChange{ID: p.str("groupId"), Save: def}
	case "remove_personal_abilities":
		p = previewPayload(c.Payload, "confirmed", "groupId")
		p.confirm()
		session.PersonalAbility = &character.StarterPersonalAbilityChange{ID: p.str("groupId"), Remove: true}
	case "wild_shape":
		p = previewPayload(c.Payload, "confirmed", "operation", "formId", "replaceId", "attackId", "roll")
		p.confirm()
		use := &character.StarterWildShapeUse{Operation: p.str("operation")}
		if p.has("formId") {
			use.FormID = p.str("formId")
		}
		if p.has("replaceId") {
			use.ReplaceID = p.str("replaceId")
		}
		if p.has("attackId") {
			use.AttackID = p.str("attackId")
		}
		if p.has("roll") {
			use.Roll = previewActionRoll(p, p.f["roll"])
		}
		session.WildShape = use
	case "use_catalog_ability":
		p = previewPayload(c.Payload, "confirmed", "abilityId", "roll", "amount", "otherAmount", "featureFaces", "cleanse", "slotPoolId", "slotLevel", "pounceDistance", "legacyFrenzy")
		p.confirm()
		use := &character.StarterCatalogAbilityUse{ID: p.str("abilityId")}
		if p.has("legacyFrenzy") {
			use.LegacyFrenzy = p.boolean("legacyFrenzy")
		}
		if p.has("pounceDistance") {
			use.PounceDistance = p.integer("pounceDistance")
		}
		if p.has("slotPoolId") {
			use.SlotPoolID = p.str("slotPoolId")
		}
		if p.has("slotLevel") {
			use.SlotLevel = p.integer("slotLevel")
			if use.SlotLevel < 1 || use.SlotLevel > 5 {
				p.err = ErrInvalid
			}
		}
		if p.has("amount") {
			use.Amount = p.integer("amount")
		}
		if p.has("otherAmount") {
			use.OtherAmount = p.integer("otherAmount")
		}
		if p.has("featureFaces") {
			use.FeatureFaces = p.faces("featureFaces")
		}
		if p.has("cleanse") {
			raw := p.f["cleanse"]
			var values []json.RawMessage
			if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &values) != nil || len(values) > 7 {
				p.err = ErrInvalid
			}
			for _, value := range values {
				id, err := apiString(value)
				if err != nil {
					p.err = ErrInvalid
				}
				use.Cleanse = append(use.Cleanse, id)
			}
		}
		if p.has("roll") {
			use.Roll = previewActionRoll(p, p.f["roll"])
		}
		session.CatalogAbility = use
	case "use_personal_ability":
		p = previewPayload(c.Payload, "confirmed", "groupId", "actionId", "roll")
		p.confirm()
		use := &character.StarterPersonalAbilityUse{ActionID: p.str("actionId")}
		if p.has("roll") {
			use.Roll = previewActionRoll(p, p.f["roll"])
		}
		session.PersonalAbility = &character.StarterPersonalAbilityChange{ID: p.str("groupId"), Use: use}
	case "effect_save":
		p = previewPayload(c.Payload, "confirmed", "effectId", "advantage", "disadvantage", "flat", "faces")
		p.confirm()
		session.EffectSave = &character.StarterEffectSaveUse{EffectID: p.str("effectId"), Advantage: p.boolean("advantage"), Disadvantage: p.boolean("disadvantage"), Flat: p.decimal("flat")}
		if p.has("faces") {
			session.EffectSave.Faces = &roll.Faces{D20: p.faces("faces")}
		}
	case "advance_rounds":
		p = previewPayload(c.Payload, "confirmed", "sequence", "rounds")
		p.confirm()
		session.Time = &StarterTimeCommand{Sequence: p.decimal("sequence"), Rounds: p.decimal("rounds")}
	case "advance_time":
		p = previewPayload(c.Payload, "confirmed", "sequence", "seconds")
		p.confirm()
		session.Time = &StarterTimeCommand{Sequence: p.decimal("sequence"), Seconds: p.decimal("seconds")}
	case "stonecunning":
		p = previewPayload(c.Payload, "confirmed")
		p.confirm()
		yes := true
		session.Stonecunning = &yes
	case "cast":
		p = previewPayload(c.Payload, "confirmed", "accessId", "poolId", "reactionConfirmed", "self", "effectFaces", "temporaryChoice", "metamagic", "additionalMetamagic", "freeMetamagic", "confirmMetamagic", "damageFrom", "damageTo")
		p.confirm()
		session.Cast = &StarterCastCommand{AccessID: p.str("accessId"), PoolID: p.str("poolId"), Gate: action.Gate{Eligible: true, ReactionConfirmed: p.boolean("reactionConfirmed")}}
		if p.has("self") {
			session.Cast.Self = p.boolean("self")
		}
		session.Cast.Effect = previewStarterSpellUse(p)
	case "end_spell_effect":
		p = previewPayload(c.Payload, "confirmed", "effectId")
		p.confirm()
		id := p.str("effectId")
		session.EndEffect = &id
	case "set_incapacitated":
		p = previewPayload(c.Payload, "confirmed", "enabled")
		p.confirm()
		enabled := p.boolean("enabled")
		session.Incapacitated = &enabled
	case "set_exhaustion":
		p = previewPayload(c.Payload, "confirmed", "level")
		p.confirm()
		level := p.integer("level")
		session.Exhaustion = &level
	case "set_personal_condition":
		p = previewPayload(c.Payload, "confirmed", "id", "enabled")
		p.confirm()
		session.Condition = &character.StarterPersonalConditionChange{ID: p.str("id"), Enabled: p.boolean("enabled")}
	case "damage":
		p = previewPayload(c.Payload, "confirmed", "amount", "critical", "useRelentlessEndurance", "damageType", "magicMissile", "concentrationFaces", "concentrationAdvantage", "concentrationDisadvantage", "concentrationRerollFeature", "concentrationRerollFaces", "uncannyDodge", "dexSaveHalf", "monkDefense", "monkDefenseFaces", "monkReturn", "monkReturnDistance", "monkReturnDie", "monkReturnAC", "monkReturnSave", "monkReturnAttackFaces", "monkReturnDamageFaces", "relentlessRage", "relentlessRageFaces", "relentlessRageAdvantage", "relentlessRageDisadvantage", "relentlessRageRerollFeature", "relentlessRageRerollFaces")
		p.confirm()
		input := &character.StarterDamage{Amount: p.decimal("amount"), Critical: p.boolean("critical")}
		if p.has("relentlessRage") && p.boolean("relentlessRage") {
			a := &character.StarterRelentlessRage{}
			if p.has("relentlessRageFaces") {
				a.Faces = p.faces("relentlessRageFaces")
				if len(a.Faces) == 0 {
					p.err = ErrInvalid
				}
			}
			if p.has("relentlessRageAdvantage") {
				a.Advantage = p.boolean("relentlessRageAdvantage")
			}
			if p.has("relentlessRageDisadvantage") {
				a.Disadvantage = p.boolean("relentlessRageDisadvantage")
			}
			if p.has("relentlessRageRerollFeature") {
				a.RerollFeature = p.str("relentlessRageRerollFeature")
			}
			if p.has("relentlessRageRerollFaces") {
				a.RerollFaces = p.faces("relentlessRageRerollFaces")
				if len(a.RerollFaces) == 0 || a.RerollFeature == "" {
					p.err = ErrInvalid
				}
			}
			input.RelentlessRage = a
		} else if p.has("relentlessRageFaces") || p.has("relentlessRageAdvantage") || p.has("relentlessRageDisadvantage") || p.has("relentlessRageRerollFeature") || p.has("relentlessRageRerollFaces") {
			p.err = ErrInvalid
		}
		if p.has("useRelentlessEndurance") {
			input.UseRelentlessEndurance = p.boolean("useRelentlessEndurance")
		}
		if p.has("damageType") {
			input.Type = damage.Type(p.str("damageType"))
		}
		if p.has("uncannyDodge") {
			input.UseUncannyDodge = p.boolean("uncannyDodge")
		}
		if p.has("monkDefense") {
			input.MonkDefense = p.str("monkDefense")
		}
		if p.has("monkDefenseFaces") {
			input.MonkDefenseFaces = p.faces("monkDefenseFaces")
			if len(input.MonkDefenseFaces) != 1 {
				p.err = ErrInvalid
			}
		}
		if p.has("monkReturn") {
			redirect := &character.StarterMonkReturn{Trigger: p.str("monkReturn"), Distance: p.integer("monkReturnDistance")}
			if p.has("monkReturnDie") {
				redirect.ProjectileDie = p.integer("monkReturnDie")
			}
			if p.has("monkReturnAC") {
				ac := p.integer("monkReturnAC")
				redirect.Roll.TargetAC = &ac
			}
			if p.has("monkReturnSave") {
				redirect.Roll.SaveResult = p.str("monkReturnSave")
			}
			if p.has("monkReturnAttackFaces") {
				redirect.Roll.AttackFaces = p.faces("monkReturnAttackFaces")
			}
			if p.has("monkReturnDamageFaces") {
				redirect.Roll.DamageFaces = p.faces("monkReturnDamageFaces")
			}
			input.MonkReturn = redirect
		} else if p.has("monkReturnDistance") || p.has("monkReturnDie") || p.has("monkReturnAC") ||
			p.has("monkReturnSave") || p.has("monkReturnAttackFaces") || p.has("monkReturnDamageFaces") {
			p.err = ErrInvalid
		}
		if p.has("dexSaveHalf") {
			input.DexSaveHalf = p.str("dexSaveHalf")
			if input.DexSaveHalf != "success" && input.DexSaveHalf != "failure" {
				p.err = ErrInvalid
			}
		}
		if p.has("magicMissile") {
			input.MagicMissile = p.boolean("magicMissile")
		}
		if p.has("concentrationFaces") {
			input.ConcentrationFaces = p.faces("concentrationFaces")
			if len(input.ConcentrationFaces) == 0 {
				p.err = ErrInvalid
			}
		}
		if p.has("concentrationAdvantage") {
			input.ConcentrationAdvantage = p.boolean("concentrationAdvantage")
		}
		if p.has("concentrationDisadvantage") {
			input.ConcentrationDisadvantage = p.boolean("concentrationDisadvantage")
		}
		if p.has("concentrationRerollFeature") {
			input.ConcentrationRerollFeature = p.str("concentrationRerollFeature")
			if input.ConcentrationRerollFeature != "fighter-indomitable" && input.ConcentrationRerollFeature != "monk-save-reroll" {
				p.err = ErrInvalid
			}
		}
		if p.has("concentrationRerollFaces") {
			input.ConcentrationRerollFaces = p.faces("concentrationRerollFaces")
			if len(input.ConcentrationRerollFaces) == 0 || input.ConcentrationRerollFeature == "" {
				p.err = ErrInvalid
			}
		}
		combat.Life = &character.StarterLifeChange{Damage: input}
	case "heal":
		p = previewPayload(c.Payload, "confirmed", "amount")
		p.confirm()
		n := p.decimal("amount")
		combat.Life = &character.StarterLifeChange{Healing: &n}
	case "temporary_hp":
		p = previewPayload(c.Payload, "confirmed", "amount", "replace")
		p.confirm()
		choice := health.KeepTemporary
		if p.boolean("replace") {
			choice = health.ReplaceTemporary
		}
		combat.Life = &character.StarterLifeChange{Temporary: &character.StarterTemporary{Amount: p.decimal("amount"), Choice: choice}}
	case "stabilize":
		p = previewPayload(c.Payload, "confirmed")
		p.confirm()
		combat.Life = &character.StarterLifeChange{Stabilize: true}
	case "death_save":
		p = previewPayload(c.Payload, "confirmed", "advantage", "disadvantage", "flat", "faces")
		p.confirm()
		q := roll.Request{D20: true, Advantage: p.boolean("advantage"), Disadvantage: p.boolean("disadvantage")}
		if flat := p.decimal("flat"); flat != 0 {
			q.Terms = []roll.Term{{ID: "manual-modifier", Name: "Modifier", Flat: flat}}
		}
		input := character.StarterDeathSave{Request: q}
		combat.Digital = !p.has("faces")
		if !combat.Digital {
			input.Faces.D20 = p.faces("faces")
		}
		combat.Life = &character.StarterLifeChange{DeathSave: &input}
	case "confirm_weapon_attack":
		p = previewPayload(c.Payload, "confirmed", "sequence", "hit")
		p.confirm()
		input := character.StarterWeaponConfirmation{Sequence: p.decimal("sequence"), Hit: p.boolean("hit")}
		if p.err != nil || input.Sequence < 1 {
			return Result{}, ErrInvalid
		}
		combat.ConfirmWeapon = &input
		return s.ExecuteStarterCombatForVerification(ctx, owner, id, combat)
	case "weapon_attack":
		input, digital, err := previewWeapon(c.Payload)
		if err != nil {
			return Result{}, err
		}
		combat.Weapon, combat.Digital = &input, digital
		return s.ExecuteStarterCombatForVerification(ctx, owner, id, combat)
	case "free_roll":
		q, faces, err := previewFreeRoll(c.Payload)
		if err != nil {
			return Result{}, err
		}
		return s.ExecuteStarterRollForVerification(ctx, owner, id, StarterRollCommand{OperationID: c.OperationID, ExpectedRevision: c.Revision, Profile: c.Profile, Request: q, Faces: faces})
	case "acquire_item":
		p = previewPayload(c.Payload, "confirmed", "catalogId", "itemId", "quantity", "totalCp")
		p.confirm()
		inv.Change.Acquire = &character.StarterItemAcquisition{CatalogID: p.str("catalogId"), ItemID: p.str("itemId"), Quantity: p.decimal("quantity"), TotalCP: p.decimal("totalCp")}
	case "save_custom_item":
		p = previewPayload(c.Payload, "confirmed", "instanceId", "name", "description", "requiresAttunement", "modifiers", "kind", "armorCategory", "armorBase", "shieldAC", "weaponBase", "weaponDamage", "useAttackAbility", "weaponAttacks", "charges", "actions")
		p.confirm()
		item := previewCustomItem(p)
		inv.Change.Custom = &item
	case "use_custom_item_action":
		p = previewPayload(c.Payload, "confirmed", "instanceId", "actionId", "roll")
		p.confirm()
		inv.Change.UseCustom = &character.StarterCustomActionUse{InstanceID: p.str("instanceId"), ActionID: p.str("actionId")}
		if p.has("roll") {
			inv.Change.UseCustom.Roll = previewActionRoll(p, p.f["roll"])
		}
	case "end_custom_item_effect":
		p = previewPayload(c.Payload, "confirmed", "effectId")
		p.confirm()
		id := p.str("effectId")
		inv.Change.EndCustomEffect = &id
	case "remove_item":
		p = previewPayload(c.Payload, "confirmed", "instanceId", "quantity")
		p.confirm()
		inv.Change.Remove = &character.StarterItemRemoval{InstanceID: p.str("instanceId"), Quantity: p.decimal("quantity")}
	case "attune_item", "unattune_item":
		p = previewPayload(c.Payload, "confirmed", "instanceId")
		p.confirm()
		itemID := p.str("instanceId")
		if c.Kind == "attune_item" {
			inv.Change.Attune = &itemID
		} else {
			inv.Change.Unattune = &itemID
		}
	case "spend_item_charges":
		p = previewPayload(c.Payload, "confirmed", "instanceId", "amount", "lastFace", "thiefFace", "fastHands")
		p.confirm()
		spend := character.StarterChargeSpend{InstanceID: p.str("instanceId"), Amount: p.integer("amount")}
		if p.has("lastFace") {
			face := p.integer("lastFace")
			spend.LastFace = &face
		}
		if p.has("thiefFace") {
			face := p.integer("thiefFace")
			spend.ThiefFace = &face
		}
		if p.has("fastHands") {
			spend.FastHands = p.boolean("fastHands")
		}
		inv.Change.SpendCharges = &spend
	case "item_dawn":
		p = previewPayload(c.Payload, "confirmed", "sequence", "recoveryFaces")
		p.confirm()
		dawn := character.StarterItemDawn{Sequence: p.decimal("sequence")}
		if p.has("recoveryFaces") {
			var inputs []json.RawMessage
			raw := p.f["recoveryFaces"]
			if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &inputs) != nil || len(inputs) > 10000 {
				p.err = ErrInvalid
			}
			dawn.RecoveryFaces = map[string]int{}
			for _, input := range inputs {
				f := previewPayload(input, "instanceId", "face")
				id, face := f.str("instanceId"), f.integer("face")
				if _, exists := dawn.RecoveryFaces[id]; f.err != nil || exists {
					p.err = ErrInvalid
				}
				dawn.RecoveryFaces[id] = face
			}
		}
		inv.Change.ItemDawn = &dawn
	case "restore_item_slot":
		p = previewPayload(c.Payload, "confirmed", "instanceId", "poolId", "thiefFace", "fastHands")
		p.confirm()
		inv.Change.RestoreSlot = &character.StarterSlotRestore{InstanceID: p.str("instanceId"), PoolID: p.str("poolId")}
		if p.has("thiefFace") {
			face := p.integer("thiefFace")
			inv.Change.RestoreSlot.ThiefFace = &face
		}
		if p.has("fastHands") {
			inv.Change.RestoreSlot.FastHands = p.boolean("fastHands")
		}
	case "cast_scroll":
		p = previewPayload(c.Payload, "confirmed", "instanceId", "classId", "faces", "self", "effectFaces", "temporaryChoice")
		p.confirm()
		use := character.StarterScrollUse{InstanceID: p.str("instanceId"), ClassID: p.str("classId")}
		if p.has("self") {
			use.Self = p.boolean("self")
		}
		use.Effect = previewStarterSpellUse(p)
		if p.has("faces") {
			use.Faces = p.faces("faces")
			if len(use.Faces) == 0 {
				p.err = ErrInvalid
			}
		}
		inv.Change.CastScroll = &use
	case "drink_potion":
		p = previewPayload(c.Payload, "confirmed", "instanceId", "faces")
		p.confirm()
		use := character.StarterPotionUse{InstanceID: p.str("instanceId")}
		if _, present := p.f["faces"]; present {
			use.Faces = p.faces("faces")
			if len(use.Faces) == 0 {
				p.err = ErrInvalid
			}
		}
		inv.Change.DrinkPotion = &use
	case "activate_magic_item", "deactivate_magic_item":
		p = previewPayload(c.Payload, "confirmed", "instanceId")
		p.confirm()
		itemID := p.str("instanceId")
		if c.Kind == "activate_magic_item" {
			inv.Change.ActivateMagic = &itemID
		} else {
			inv.Change.DeactivateMagic = &itemID
		}
	case "move_item":
		p = previewPayload(c.Payload, "confirmed", "instanceId", "containerId")
		p.confirm()
		inv.Change.Move = &character.StarterContainerMove{InstanceID: p.str("instanceId"), ContainerID: p.str("containerId")}
	case "equip":
		p = previewPayload(c.Payload, "confirmed", "armorId", "shieldId")
		p.confirm()
		inv.Change.Equip = &character.StarterEquipmentSelection{ArmorID: p.str("armorId"), ShieldID: p.str("shieldId")}
	default:
		return Result{}, ErrInvalid
	}
	if p.err != nil {
		return Result{}, ErrInvalid
	}
	switch {
	case v.Kind != "":
		return s.ExecuteStarterForVerification(ctx, owner, id, v)
	case combat.Life != nil:
		return s.ExecuteStarterCombatForVerification(ctx, owner, id, combat)
	case inv.Change.Acquire != nil || inv.Change.Remove != nil || inv.Change.Equip != nil || inv.Change.Attune != nil || inv.Change.Unattune != nil || inv.Change.ActivateMagic != nil || inv.Change.DeactivateMagic != nil || inv.Change.DrinkPotion != nil || inv.Change.SpendCharges != nil || inv.Change.ItemDawn != nil || inv.Change.Move != nil || inv.Change.CastScroll != nil || inv.Change.RestoreSlot != nil || inv.Change.Custom != nil || inv.Change.UseCustom != nil || inv.Change.EndCustomEffect != nil:
		return s.ExecuteStarterInventoryForVerification(ctx, owner, id, inv)
	default:
		return s.ExecuteStarterSessionForVerification(ctx, owner, id, session)
	}
}

func (h *CharacterHTTP) loadStarterPreview(w http.ResponseWriter, r *http.Request) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return
	}
	id := r.PathValue("id")
	if !apiCharacterID(id) {
		apiFailure(w, ErrInvalid)
		return
	}
	v, err := h.service.LoadStarterSheetForVerification(r.Context(), owner, id)
	if err != nil {
		apiFailure(w, err)
		return
	}
	writeStarterPreview(w, v)
}

func writeStarterPreview(w http.ResponseWriter, v character.StarterSheet) {
	b, err := json.Marshal(v)
	if err != nil {
		apiError(w, 503, "service_unavailable", "")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(b)
}

func (h *CharacterHTTP) executeStarterPreview(w http.ResponseWriter, r *http.Request) {
	owner, ok := OwnerFromContext(r.Context())
	if !ok {
		authFailure(w, ErrUnauthenticated)
		return
	}
	id := r.PathValue("id")
	if !apiCharacterID(id) {
		apiFailure(w, ErrInvalid)
		return
	}
	b, ok := readAPIBody(w, r, 64<<10)
	if !ok {
		return
	}
	c, err := decodePreviewCommand(b)
	if err != nil {
		apiFailure(w, err)
		return
	}
	out, err := h.service.executePreview(r.Context(), owner, id, c)
	if err != nil {
		apiFailure(w, err)
		return
	}
	v, err := character.ProjectStarterSheet(out.Document, out.Revision)
	if err != nil {
		apiError(w, 503, "service_unavailable", "")
		return
	}
	writeStarterPreview(w, v)
}
