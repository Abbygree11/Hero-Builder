// Version 2 mirrors are explicit: domain additions do not silently change the wire format.
package character

import (
	"maps"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/dice"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

type wireScores struct {
	STR wireInt `json:"str"`
	DEX wireInt `json:"dex"`
	CON wireInt `json:"con"`
	INT wireInt `json:"int"`
	WIS wireInt `json:"wis"`
	CHA wireInt `json:"cha"`
}

func toWireScores(v ability.Scores) wireScores {
	return wireScores{
		STR: wireInt(v.STR),
		DEX: wireInt(v.DEX),
		CON: wireInt(v.CON),
		INT: wireInt(v.INT),
		WIS: wireInt(v.WIS),
		CHA: wireInt(v.CHA),
	}
}

func fromWireScores(v wireScores) ability.Scores {
	return ability.Scores{
		STR: int(v.STR),
		DEX: int(v.DEX),
		CON: int(v.CON),
		INT: int(v.INT),
		WIS: int(v.WIS),
		CHA: int(v.CHA),
	}
}

type wireLevel struct {
	ClassID      string  `json:"classId"`
	HitDie       wireInt `json:"hitDie"`
	Mode         string  `json:"mode"`
	Raw          wireInt `json:"raw"`
	Constitution wireInt `json:"constitution"`
}

func toWireLevel(v health.Level) wireLevel {
	return wireLevel{
		ClassID:      v.ClassID,
		HitDie:       wireInt(v.HitDie),
		Mode:         string(v.Mode),
		Raw:          wireInt(v.Raw),
		Constitution: wireInt(v.Constitution),
	}
}

func fromWireLevel(v wireLevel) health.Level {
	return health.Level{
		ClassID:      v.ClassID,
		HitDie:       int(v.HitDie),
		Mode:         health.GainMode(v.Mode),
		Raw:          int(v.Raw),
		Constitution: int(v.Constitution),
	}
}

type wireCondition struct {
	All  []string `json:"all,omitempty"`
	Any  []string `json:"any,omitempty"`
	None []string `json:"none,omitempty"`
}

func toWireCondition(v effect.FactCondition) wireCondition {
	return wireCondition{
		All:  wireSlice(v.All, func(v string) string { return v }),
		Any:  wireSlice(v.Any, func(v string) string { return v }),
		None: wireSlice(v.None, func(v string) string { return v }),
	}
}

func fromWireCondition(v wireCondition) effect.FactCondition {
	return effect.FactCondition{
		All:  wireSlice(v.All, func(v string) string { return v }),
		Any:  wireSlice(v.Any, func(v string) string { return v }),
		None: wireSlice(v.None, func(v string) string { return v }),
	}
}

type wireAbilityEffect struct {
	ID        string         `json:"id"`
	Stat      string         `json:"stat"`
	Amount    wireInt        `json:"amount"`
	Cap       *wireInt       `json:"cap,omitempty"`
	Condition string         `json:"condition,omitempty"`
	Priority  wireInt        `json:"priority,omitempty"`
	Operation string         `json:"operation,omitempty"`
	Group     string         `json:"group,omitempty"`
	When      *wireCondition `json:"when,omitempty"`
}

func toWireAbilityEffect(v effect.AbilityEffect) wireAbilityEffect {
	return wireAbilityEffect{
		ID:        v.ID,
		Stat:      string(v.Stat),
		Amount:    wireInt(v.Amount),
		Cap:       wirePointer(v.Cap, func(v int) wireInt { return wireInt(v) }),
		Condition: v.Condition,
		Priority:  wireInt(v.Priority),
		Operation: string(v.Operation),
		Group:     v.Group,
		When:      wirePointer(v.When, func(v effect.FactCondition) wireCondition { return toWireCondition(v) }),
	}
}

func fromWireAbilityEffect(v wireAbilityEffect) effect.AbilityEffect {
	return effect.AbilityEffect{
		ID:        v.ID,
		Stat:      effect.Stat(v.Stat),
		Amount:    int(v.Amount),
		Cap:       wirePointer(v.Cap, func(v wireInt) int { return int(v) }),
		Condition: v.Condition,
		Priority:  int(v.Priority),
		Operation: effect.Operation(v.Operation),
		Group:     v.Group,
		When:      wirePointer(v.When, func(v wireCondition) effect.FactCondition { return fromWireCondition(v) }),
	}
}

type wireTarget struct {
	Kind string `json:"kind"`
	ID   string `json:"id,omitempty"`
}

func toWireTarget(v effect.Target) wireTarget {
	return wireTarget{
		Kind: string(v.Kind),
		ID:   v.ID,
	}
}

func fromWireTarget(v wireTarget) effect.Target {
	return effect.Target{
		Kind: effect.TargetKind(v.Kind),
		ID:   v.ID,
	}
}

type wireNumericEffect struct {
	ID        string         `json:"id"`
	Target    wireTarget     `json:"target"`
	Fixed     wireInt        `json:"fixed,omitempty"`
	PerLevel  wireInt        `json:"perLevel,omitempty"`
	Condition string         `json:"condition,omitempty"`
	Group     string         `json:"group,omitempty"`
	When      *wireCondition `json:"when,omitempty"`
}

func toWireNumericEffect(v effect.NumericEffect) wireNumericEffect {
	return wireNumericEffect{
		ID:        v.ID,
		Target:    toWireTarget(v.Target),
		Fixed:     wireInt(v.Fixed),
		PerLevel:  wireInt(v.PerLevel),
		Condition: v.Condition,
		Group:     v.Group,
		When:      wirePointer(v.When, func(v effect.FactCondition) wireCondition { return toWireCondition(v) }),
	}
}

func fromWireNumericEffect(v wireNumericEffect) effect.NumericEffect {
	return effect.NumericEffect{
		ID:        v.ID,
		Target:    fromWireTarget(v.Target),
		Fixed:     int(v.Fixed),
		PerLevel:  int(v.PerLevel),
		Condition: v.Condition,
		Group:     v.Group,
		When:      wirePointer(v.When, func(v wireCondition) effect.FactCondition { return fromWireCondition(v) }),
	}
}

type wireSource struct {
	ID      string              `json:"id"`
	Name    string              `json:"name"`
	Kind    string              `json:"kind"`
	Effects []wireAbilityEffect `json:"effects"`
	Bonuses []wireNumericEffect `json:"bonuses,omitempty"`
}

func toWireSource(v effect.Source) wireSource {
	return wireSource{
		ID:      v.ID,
		Name:    v.Name,
		Kind:    string(v.Kind),
		Effects: wireSlice(v.Effects, func(v effect.AbilityEffect) wireAbilityEffect { return toWireAbilityEffect(v) }),
		Bonuses: wireSlice(v.Bonuses, func(v effect.NumericEffect) wireNumericEffect { return toWireNumericEffect(v) }),
	}
}

func fromWireSource(v wireSource) effect.Source {
	return effect.Source{
		ID:      v.ID,
		Name:    v.Name,
		Kind:    effect.SourceKind(v.Kind),
		Effects: wireSlice(v.Effects, func(v wireAbilityEffect) effect.AbilityEffect { return fromWireAbilityEffect(v) }),
		Bonuses: wireSlice(v.Bonuses, func(v wireNumericEffect) effect.NumericEffect { return fromWireNumericEffect(v) }),
	}
}

type wireDerivedFact struct {
	ID   string        `json:"id"`
	When wireCondition `json:"when"`
}

func toWireDerivedFact(v effect.DerivedFact) wireDerivedFact {
	return wireDerivedFact{
		ID:   v.ID,
		When: toWireCondition(v.When),
	}
}

func fromWireDerivedFact(v wireDerivedFact) effect.DerivedFact {
	return effect.DerivedFact{
		ID:   v.ID,
		When: fromWireCondition(v.When),
	}
}

type wireCheckBonus struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Value wireInt `json:"value"`
}

func toWireCheckBonus(v check.Bonus) wireCheckBonus {
	return wireCheckBonus{
		ID:    v.ID,
		Name:  v.Name,
		Value: wireInt(v.Value),
	}
}

func fromWireCheckBonus(v wireCheckBonus) check.Bonus {
	return check.Bonus{
		ID:    v.ID,
		Name:  v.Name,
		Value: int(v.Value),
	}
}

type wireCheck struct {
	Kind         string           `json:"kind"`
	Skill        string           `json:"skill,omitempty"`
	Stat         string           `json:"stat,omitempty"`
	Rank         string           `json:"rank,omitempty"`
	ToolTrained  bool             `json:"toolTrained,omitempty"`
	Advantage    bool             `json:"advantage,omitempty"`
	Disadvantage bool             `json:"disadvantage,omitempty"`
	Bonuses      []wireCheckBonus `json:"bonuses,omitempty"`
}

func toWireCheck(v check.Request) wireCheck {
	return wireCheck{
		Kind:         string(v.Kind),
		Skill:        string(v.Skill),
		Stat:         string(v.Stat),
		Rank:         string(v.Rank),
		ToolTrained:  v.ToolTrained,
		Advantage:    v.Advantage,
		Disadvantage: v.Disadvantage,
		Bonuses:      wireSlice(v.Bonuses, func(v check.Bonus) wireCheckBonus { return toWireCheckBonus(v) }),
	}
}

func fromWireCheck(v wireCheck) check.Request {
	return check.Request{
		Kind:         check.Kind(v.Kind),
		Skill:        check.Skill(v.Skill),
		Stat:         check.Stat(v.Stat),
		Rank:         check.Rank(v.Rank),
		ToolTrained:  v.ToolTrained,
		Advantage:    v.Advantage,
		Disadvantage: v.Disadvantage,
		Bonuses:      wireSlice(v.Bonuses, func(v wireCheckBonus) check.Bonus { return fromWireCheckBonus(v) }),
	}
}

type wireArmorTerm struct {
	Stat string   `json:"stat"`
	Cap  *wireInt `json:"cap,omitempty"`
}

func toWireArmorTerm(v armor.Term) wireArmorTerm {
	return wireArmorTerm{
		Stat: string(v.Stat),
		Cap:  wirePointer(v.Cap, func(v int) wireInt { return wireInt(v) }),
	}
}

func fromWireArmorTerm(v wireArmorTerm) armor.Term {
	return armor.Term{
		Stat: armor.Stat(v.Stat),
		Cap:  wirePointer(v.Cap, func(v wireInt) int { return int(v) }),
	}
}

type wireArmorFormula struct {
	Base  wireInt         `json:"base"`
	Terms []wireArmorTerm `json:"terms,omitempty"`
}

func toWireArmorFormula(v armor.Formula) wireArmorFormula {
	return wireArmorFormula{
		Base:  wireInt(v.Base),
		Terms: wireSlice(v.Terms, func(v armor.Term) wireArmorTerm { return toWireArmorTerm(v) }),
	}
}

func fromWireArmorFormula(v wireArmorFormula) armor.Formula {
	return armor.Formula{
		Base:  int(v.Base),
		Terms: wireSlice(v.Terms, func(v wireArmorTerm) armor.Term { return fromWireArmorTerm(v) }),
	}
}

type wireArmorBase struct {
	ID          string           `json:"id"`
	Formula     wireArmorFormula `json:"formula"`
	Requirement string           `json:"requirement"`
	NoShield    bool             `json:"noShield"`
}

func toWireArmorBase(v armor.Base) wireArmorBase {
	return wireArmorBase{
		ID:          v.ID,
		Formula:     toWireArmorFormula(v.Formula),
		Requirement: string(v.Requirement),
		NoShield:    v.NoShield,
	}
}

func fromWireArmorBase(v wireArmorBase) armor.Base {
	return armor.Base{
		ID:          v.ID,
		Formula:     fromWireArmorFormula(v.Formula),
		Requirement: armor.Requirement(v.Requirement),
		NoShield:    v.NoShield,
	}
}

type wireArmorBonus struct {
	ID          string  `json:"id"`
	Value       wireInt `json:"value"`
	Requirement string  `json:"requirement"`
	NoShield    bool    `json:"noShield"`
}

func toWireArmorBonus(v armor.Bonus) wireArmorBonus {
	return wireArmorBonus{
		ID:          v.ID,
		Value:       wireInt(v.Value),
		Requirement: string(v.Requirement),
		NoShield:    v.NoShield,
	}
}

func fromWireArmorBonus(v wireArmorBonus) armor.Bonus {
	return armor.Bonus{
		ID:          v.ID,
		Value:       int(v.Value),
		Requirement: armor.Requirement(v.Requirement),
		NoShield:    v.NoShield,
	}
}

type wireArmorSpec struct {
	Category string           `json:"category"`
	Formula  wireArmorFormula `json:"formula"`
}

func toWireArmorSpec(v inventory.ArmorSpec) wireArmorSpec {
	return wireArmorSpec{
		Category: string(v.Category),
		Formula:  toWireArmorFormula(v.Formula),
	}
}

func fromWireArmorSpec(v wireArmorSpec) inventory.ArmorSpec {
	return inventory.ArmorSpec{
		Category: inventory.ArmorCategory(v.Category),
		Formula:  fromWireArmorFormula(v.Formula),
	}
}

type wireEquipment struct {
	ArmorID       string `json:"armorId,omitempty"`
	ShieldID      string `json:"shieldId,omitempty"`
	ShieldTrained bool   `json:"shieldTrained"`
}

func toWireEquipment(v inventory.Equipment) wireEquipment {
	return wireEquipment{
		ArmorID:       v.ArmorID,
		ShieldID:      v.ShieldID,
		ShieldTrained: v.ShieldTrained,
	}
}

func fromWireEquipment(v wireEquipment) inventory.Equipment {
	return inventory.Equipment{
		ArmorID:       v.ArmorID,
		ShieldID:      v.ShieldID,
		ShieldTrained: v.ShieldTrained,
	}
}

type wireDice struct {
	Count wireInt `json:"count"`
	Sides wireInt `json:"sides"`
}

func toWireDice(v dice.Pool) wireDice {
	return wireDice{
		Count: wireInt(v.Count),
		Sides: wireInt(v.Sides),
	}
}

func fromWireDice(v wireDice) dice.Pool {
	return dice.Pool{
		Count: int(v.Count),
		Sides: int(v.Sides),
	}
}

type wireAbilityTerm struct {
	Stat        string  `json:"stat"`
	Coefficient wireInt `json:"coefficient"`
}

func toWireAbilityTerm(v damage.AbilityTerm) wireAbilityTerm {
	return wireAbilityTerm{
		Stat:        string(v.Stat),
		Coefficient: wireInt(v.Coefficient),
	}
}

func fromWireAbilityTerm(v wireAbilityTerm) damage.AbilityTerm {
	return damage.AbilityTerm{
		Stat:        damage.Stat(v.Stat),
		Coefficient: int(v.Coefficient),
	}
}

type wireDamageComponent struct {
	Type    string           `json:"type"`
	Dice    *wireDice        `json:"dice,omitempty"`
	Flat    wireInt          `json:"flat"`
	Ability *wireAbilityTerm `json:"ability,omitempty"`
}

func toWireDamageComponent(v damage.Component) wireDamageComponent {
	return wireDamageComponent{
		Type:    string(v.Type),
		Dice:    wirePointer(v.Dice, func(v dice.Pool) wireDice { return toWireDice(v) }),
		Flat:    wireInt(v.Flat),
		Ability: wirePointer(v.Ability, func(v damage.AbilityTerm) wireAbilityTerm { return toWireAbilityTerm(v) }),
	}
}

func fromWireDamageComponent(v wireDamageComponent) damage.Component {
	return damage.Component{
		Type:    damage.Type(v.Type),
		Dice:    wirePointer(v.Dice, func(v wireDice) dice.Pool { return fromWireDice(v) }),
		Flat:    int(v.Flat),
		Ability: wirePointer(v.Ability, func(v wireAbilityTerm) damage.AbilityTerm { return fromWireAbilityTerm(v) }),
	}
}

type wireResourceCost struct {
	PoolID string      `json:"poolId"`
	Amount wireDecimal `json:"amount"`
}

func toWireResourceCost(v inventory.ResourceCost) wireResourceCost {
	return wireResourceCost{
		PoolID: v.PoolID,
		Amount: wireDecimal(v.Amount),
	}
}

func fromWireResourceCost(v wireResourceCost) inventory.ResourceCost {
	return inventory.ResourceCost{
		PoolID: v.PoolID,
		Amount: int64(v.Amount),
	}
}

type wireRequirements struct {
	RequiredFacts  []string           `json:"requiredFacts,omitempty"`
	ForbiddenFacts []string           `json:"forbiddenFacts,omitempty"`
	Properties     []string           `json:"properties,omitempty"`
	Costs          []wireResourceCost `json:"costs,omitempty"`
}

func toWireRequirements(v inventory.ActionRequirements) wireRequirements {
	return wireRequirements{
		RequiredFacts:  wireSlice(v.RequiredFacts, func(v string) string { return v }),
		ForbiddenFacts: wireSlice(v.ForbiddenFacts, func(v string) string { return v }),
		Properties:     wireSlice(v.Properties, func(v string) string { return v }),
		Costs:          wireSlice(v.Costs, func(v inventory.ResourceCost) wireResourceCost { return toWireResourceCost(v) }),
	}
}

func fromWireRequirements(v wireRequirements) inventory.ActionRequirements {
	return inventory.ActionRequirements{
		RequiredFacts:  wireSlice(v.RequiredFacts, func(v string) string { return v }),
		ForbiddenFacts: wireSlice(v.ForbiddenFacts, func(v string) string { return v }),
		Properties:     wireSlice(v.Properties, func(v string) string { return v }),
		Costs:          wireSlice(v.Costs, func(v wireResourceCost) inventory.ResourceCost { return fromWireResourceCost(v) }),
	}
}

type wireRange struct {
	Normal wireInt `json:"normal"`
	Long   wireInt `json:"long,omitempty"`
}

func toWireRange(v inventory.ActionRange) wireRange {
	return wireRange{
		Normal: wireInt(v.Normal),
		Long:   wireInt(v.Long),
	}
}

func fromWireRange(v wireRange) inventory.ActionRange {
	return inventory.ActionRange{
		Normal: int(v.Normal),
		Long:   int(v.Long),
	}
}

type wireActionSpec struct {
	Resolution   string            `json:"resolution"`
	Cost         string            `json:"cost"`
	Origin       string            `json:"origin"`
	Stat         string            `json:"stat,omitempty"`
	SaveStat     string            `json:"saveStat,omitempty"`
	DCBase       wireInt           `json:"dcBase,omitempty"`
	Range        *wireRange        `json:"range,omitempty"`
	Requirements *wireRequirements `json:"requirements,omitempty"`
}

func toWireActionSpec(v inventory.ActionSpec) wireActionSpec {
	return wireActionSpec{
		Resolution:   string(v.Resolution),
		Cost:         string(v.Cost),
		Origin:       string(v.Origin),
		Stat:         string(v.Stat),
		SaveStat:     string(v.SaveStat),
		DCBase:       wireInt(v.DCBase),
		Range:        wirePointer(v.Range, func(v inventory.ActionRange) wireRange { return toWireRange(v) }),
		Requirements: wirePointer(v.Requirements, func(v inventory.ActionRequirements) wireRequirements { return toWireRequirements(v) }),
	}
}

func fromWireActionSpec(v wireActionSpec) inventory.ActionSpec {
	return inventory.ActionSpec{
		Resolution:   inventory.Resolution(v.Resolution),
		Cost:         inventory.ActionCost(v.Cost),
		Origin:       inventory.ActionOrigin(v.Origin),
		Stat:         check.Stat(v.Stat),
		SaveStat:     check.Stat(v.SaveStat),
		DCBase:       int(v.DCBase),
		Range:        wirePointer(v.Range, func(v wireRange) inventory.ActionRange { return fromWireRange(v) }),
		Requirements: wirePointer(v.Requirements, func(v wireRequirements) inventory.ActionRequirements { return fromWireRequirements(v) }),
	}
}

type wireAttack struct {
	ID                 string                `json:"id"`
	Name               string                `json:"name"`
	Mode               string                `json:"damageMode"`
	Damage             []wireDamageComponent `json:"damage,omitempty"`
	Description        string                `json:"description,omitempty"`
	Notes              string                `json:"notes,omitempty"`
	InheritDescription bool                  `json:"inheritDescription,omitempty"`
	Spec               *wireActionSpec       `json:"spec,omitempty"`
}

func toWireAttack(v inventory.Attack) wireAttack {
	return wireAttack{
		ID:                 v.ID,
		Name:               v.Name,
		Mode:               string(v.Mode),
		Damage:             wireSlice(v.Damage, func(v damage.Component) wireDamageComponent { return toWireDamageComponent(v) }),
		Description:        v.Description,
		Notes:              v.Notes,
		InheritDescription: v.InheritDescription,
		Spec:               wirePointer(v.Spec, func(v inventory.ActionSpec) wireActionSpec { return toWireActionSpec(v) }),
	}
}

func fromWireAttack(v wireAttack) inventory.Attack {
	return inventory.Attack{
		ID:                 v.ID,
		Name:               v.Name,
		Mode:               inventory.DamageMode(v.Mode),
		Damage:             wireSlice(v.Damage, func(v wireDamageComponent) damage.Component { return fromWireDamageComponent(v) }),
		Description:        v.Description,
		Notes:              v.Notes,
		InheritDescription: v.InheritDescription,
		Spec:               wirePointer(v.Spec, func(v wireActionSpec) inventory.ActionSpec { return fromWireActionSpec(v) }),
	}
}

type wireItemReference struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	SourceID string `json:"sourceId"`
	Origin   string `json:"origin"`
}

func toWireItemReference(v inventory.Reference) wireItemReference {
	return wireItemReference{
		ID:       v.ID,
		Version:  v.Version,
		SourceID: v.SourceID,
		Origin:   string(v.Origin),
	}
}

func fromWireItemReference(v wireItemReference) inventory.Reference {
	return inventory.Reference{
		ID:       v.ID,
		Version:  v.Version,
		SourceID: v.SourceID,
		Origin:   inventory.OriginKind(v.Origin),
	}
}

type wireItemDetails struct {
	Name               string                `json:"name"`
	Kind               string                `json:"kind"`
	Description        string                `json:"description"`
	WeightMilliLB      *wireDecimal          `json:"weightMilliLb,omitempty"`
	ValueCP            *wireDecimal          `json:"valueCp,omitempty"`
	Rarity             string                `json:"rarity,omitempty"`
	RequiresAttunement bool                  `json:"requiresAttunement"`
	Tags               []string              `json:"tags,omitempty"`
	Damage             []wireDamageComponent `json:"damage,omitempty"`
	Attacks            []wireAttack          `json:"attacks,omitempty"`
	Armor              *wireArmorSpec        `json:"armor,omitempty"`
	ShieldAC           *wireInt              `json:"shieldAc,omitempty"`
}

func toWireItemDetails(v inventory.Details) wireItemDetails {
	return wireItemDetails{
		Name:               v.Name,
		Kind:               string(v.Kind),
		Description:        v.Description,
		WeightMilliLB:      wirePointer(v.WeightMilliLB, func(v int64) wireDecimal { return wireDecimal(v) }),
		ValueCP:            wirePointer(v.ValueCP, func(v int64) wireDecimal { return wireDecimal(v) }),
		Rarity:             v.Rarity,
		RequiresAttunement: v.RequiresAttunement,
		Tags:               wireSlice(v.Tags, func(v string) string { return v }),
		Damage:             wireSlice(v.Damage, func(v damage.Component) wireDamageComponent { return toWireDamageComponent(v) }),
		Attacks:            wireSlice(v.Attacks, func(v inventory.Attack) wireAttack { return toWireAttack(v) }),
		Armor:              wirePointer(v.Armor, func(v inventory.ArmorSpec) wireArmorSpec { return toWireArmorSpec(v) }),
		ShieldAC:           wirePointer(v.ShieldAC, func(v int) wireInt { return wireInt(v) }),
	}
}

func fromWireItemDetails(v wireItemDetails) inventory.Details {
	return inventory.Details{
		Name:               v.Name,
		Kind:               inventory.Kind(v.Kind),
		Description:        v.Description,
		WeightMilliLB:      wirePointer(v.WeightMilliLB, func(v wireDecimal) int64 { return int64(v) }),
		ValueCP:            wirePointer(v.ValueCP, func(v wireDecimal) int64 { return int64(v) }),
		Rarity:             v.Rarity,
		RequiresAttunement: v.RequiresAttunement,
		Tags:               wireSlice(v.Tags, func(v string) string { return v }),
		Damage:             wireSlice(v.Damage, func(v wireDamageComponent) damage.Component { return fromWireDamageComponent(v) }),
		Attacks:            wireSlice(v.Attacks, func(v wireAttack) inventory.Attack { return fromWireAttack(v) }),
		Armor:              wirePointer(v.Armor, func(v wireArmorSpec) inventory.ArmorSpec { return fromWireArmorSpec(v) }),
		ShieldAC:           wirePointer(v.ShieldAC, func(v wireInt) int { return int(v) }),
	}
}

type wireItem struct {
	ID         string             `json:"id"`
	Origin     *wireItemReference `json:"origin,omitempty"`
	Customized bool               `json:"customized"`
	Quantity   wireDecimal        `json:"quantity"`
	Details    wireItemDetails    `json:"details"`
}

func toWireItem(v inventory.Instance) wireItem {
	return wireItem{
		ID:         v.ID,
		Origin:     wirePointer(v.Origin, func(v inventory.Reference) wireItemReference { return toWireItemReference(v) }),
		Customized: v.Customized,
		Quantity:   wireDecimal(v.Quantity),
		Details:    toWireItemDetails(v.Details),
	}
}

func fromWireItem(v wireItem) inventory.Instance {
	return inventory.Instance{
		ID:         v.ID,
		Origin:     wirePointer(v.Origin, func(v wireItemReference) inventory.Reference { return fromWireItemReference(v) }),
		Customized: v.Customized,
		Quantity:   int64(v.Quantity),
		Details:    fromWireItemDetails(v.Details),
	}
}

type wireResourceDefinition struct {
	ID       string `json:"id"`
	SourceID string `json:"sourceId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
}

func toWireResourceDefinition(v resource.Definition) wireResourceDefinition {
	return wireResourceDefinition{
		ID:       v.ID,
		SourceID: v.SourceID,
		Name:     v.Name,
		Kind:     string(v.Kind),
	}
}

func fromWireResourceDefinition(v wireResourceDefinition) resource.Definition {
	return resource.Definition{
		ID:       v.ID,
		SourceID: v.SourceID,
		Name:     v.Name,
		Kind:     resource.Kind(v.Kind),
	}
}

type wireResourceState struct {
	Capacity  wireDecimal `json:"capacity"`
	Remaining wireDecimal `json:"remaining"`
}

func toWireResourceState(v resource.State) wireResourceState {
	return wireResourceState{
		Capacity:  wireDecimal(v.Capacity),
		Remaining: wireDecimal(v.Remaining),
	}
}

func fromWireResourceState(v wireResourceState) resource.State {
	return resource.State{
		Capacity:  int64(v.Capacity),
		Remaining: int64(v.Remaining),
	}
}

type wirePool struct {
	Definition wireResourceDefinition `json:"definition"`
	State      wireResourceState      `json:"state"`
}

func toWirePool(v resource.Pool) wirePool {
	return wirePool{
		Definition: toWireResourceDefinition(v.Definition),
		State:      toWireResourceState(v.State),
	}
}

func fromWirePool(v wirePool) resource.Pool {
	return resource.Pool{
		Definition: fromWireResourceDefinition(v.Definition),
		State:      fromWireResourceState(v.State),
	}
}

type wireRecoveryRule struct {
	Event  string      `json:"event"`
	Mode   string      `json:"mode"`
	Amount wireDecimal `json:"amount,omitempty"`
	Dice   wireDice    `json:"dice"`
	Bonus  wireDecimal `json:"bonus,omitempty"`
}

func toWireRecoveryRule(v resource.RecoveryRule) wireRecoveryRule {
	return wireRecoveryRule{
		Event:  string(v.Event),
		Mode:   string(v.Mode),
		Amount: wireDecimal(v.Amount),
		Dice:   toWireDice(v.Dice),
		Bonus:  wireDecimal(v.Bonus),
	}
}

func fromWireRecoveryRule(v wireRecoveryRule) resource.RecoveryRule {
	return resource.RecoveryRule{
		Event:  resource.Event(v.Event),
		Mode:   resource.RecoveryMode(v.Mode),
		Amount: int64(v.Amount),
		Dice:   fromWireDice(v.Dice),
		Bonus:  int64(v.Bonus),
	}
}

type wireRecoverable struct {
	Pool  wirePool           `json:"pool"`
	Rules []wireRecoveryRule `json:"rules"`
}

func toWireRecoverable(v resource.Recoverable) wireRecoverable {
	return wireRecoverable{
		Pool:  toWirePool(v.Pool),
		Rules: wireSlice(v.Rules, func(v resource.RecoveryRule) wireRecoveryRule { return toWireRecoveryRule(v) }),
	}
}

func fromWireRecoverable(v wireRecoverable) resource.Recoverable {
	return resource.Recoverable{
		Pool:  fromWirePool(v.Pool),
		Rules: wireSlice(v.Rules, func(v wireRecoveryRule) resource.RecoveryRule { return fromWireRecoveryRule(v) }),
	}
}

type wireHitDice struct {
	Pool  wirePool `json:"pool"`
	Sides wireInt  `json:"sides"`
}

func toWireHitDice(v rest.HitDicePool) wireHitDice {
	return wireHitDice{
		Pool:  toWirePool(v.Pool),
		Sides: wireInt(v.Sides),
	}
}

func fromWireHitDice(v wireHitDice) rest.HitDicePool {
	return rest.HitDicePool{
		Pool:  fromWirePool(v.Pool),
		Sides: int(v.Sides),
	}
}

type wireHP struct {
	Maximum   wireDecimal `json:"maximum"`
	Current   wireDecimal `json:"current"`
	Temporary wireDecimal `json:"temporary"`
}

func toWireHP(v health.State) wireHP {
	return wireHP{
		Maximum:   wireDecimal(v.Maximum),
		Current:   wireDecimal(v.Current),
		Temporary: wireDecimal(v.Temporary),
	}
}

func fromWireHP(v wireHP) health.State {
	return health.State{
		Maximum:   int64(v.Maximum),
		Current:   int64(v.Current),
		Temporary: int64(v.Temporary),
	}
}

type wireSession struct {
	HP                   wireHP            `json:"hp"`
	ConstitutionModifier wireDecimal       `json:"constitutionModifier"`
	HitDice              []wireHitDice     `json:"hitDice"`
	Resources            []wireRecoverable `json:"resources"`
}

func toWireSession(v rest.State) wireSession {
	return wireSession{
		HP:                   toWireHP(v.HP),
		ConstitutionModifier: wireDecimal(v.ConstitutionModifier),
		HitDice:              wireSlice(v.HitDice, func(v rest.HitDicePool) wireHitDice { return toWireHitDice(v) }),
		Resources:            wireSlice(v.Resources, func(v resource.Recoverable) wireRecoverable { return toWireRecoverable(v) }),
	}
}

func fromWireSession(v wireSession) rest.State {
	return rest.State{
		HP:                   fromWireHP(v.HP),
		ConstitutionModifier: int64(v.ConstitutionModifier),
		HitDice:              wireSlice(v.HitDice, func(v wireHitDice) rest.HitDicePool { return fromWireHitDice(v) }),
		Resources:            wireSlice(v.Resources, func(v wireRecoverable) resource.Recoverable { return fromWireRecoverable(v) }),
	}
}

type wireConfig struct {
	Base           wireScores             `json:"base"`
	Policy         string                 `json:"policy"`
	History        []wireLevel            `json:"history"`
	HPAdjustment   wireInt                `json:"hpAdjustment"`
	Sources        []wireSource           `json:"sources"`
	External       map[string]bool        `json:"external"`
	Derived        []wireDerivedFact      `json:"derived"`
	Items          []wireItem             `json:"items"`
	Equipment      wireEquipment          `json:"equipment"`
	ACBases        []wireArmorBase        `json:"acBases"`
	SelectedAC     string                 `json:"selectedAc"`
	ACBonuses      []wireArmorBonus       `json:"acBonuses"`
	Checks         []wireCheck            `json:"checks"`
	BaseCapacities map[string]wireDecimal `json:"baseCapacities"`
}

func toWireConfig(v Input) wireConfig {
	return wireConfig{
		Base:           toWireScores(v.Base),
		Policy:         encodePolicy(v.Policy),
		History:        wireSlice(v.History, func(v health.Level) wireLevel { return toWireLevel(v) }),
		HPAdjustment:   wireInt(v.HPAdjustment),
		Sources:        wireSlice(v.Sources, func(v effect.Source) wireSource { return toWireSource(v) }),
		External:       maps.Clone(v.External),
		Derived:        wireSlice(v.Derived, func(v effect.DerivedFact) wireDerivedFact { return toWireDerivedFact(v) }),
		Items:          wireSlice(v.Items, func(v inventory.Instance) wireItem { return toWireItem(v) }),
		Equipment:      toWireEquipment(v.Equipment),
		ACBases:        wireSlice(v.ACBases, func(v armor.Base) wireArmorBase { return toWireArmorBase(v) }),
		SelectedAC:     v.SelectedAC,
		ACBonuses:      wireSlice(v.ACBonuses, func(v armor.Bonus) wireArmorBonus { return toWireArmorBonus(v) }),
		Checks:         wireSlice(v.Checks, func(v check.Request) wireCheck { return toWireCheck(v) }),
		BaseCapacities: wireMap(v.BaseCapacities, func(v int64) wireDecimal { return wireDecimal(v) }),
	}
}

func fromWireConfig(v wireConfig) Input {
	return Input{
		Base:           fromWireScores(v.Base),
		Policy:         decodePolicy(v.Policy),
		History:        wireSlice(v.History, func(v wireLevel) health.Level { return fromWireLevel(v) }),
		HPAdjustment:   int(v.HPAdjustment),
		Sources:        wireSlice(v.Sources, func(v wireSource) effect.Source { return fromWireSource(v) }),
		External:       maps.Clone(v.External),
		Derived:        wireSlice(v.Derived, func(v wireDerivedFact) effect.DerivedFact { return fromWireDerivedFact(v) }),
		Items:          wireSlice(v.Items, func(v wireItem) inventory.Instance { return fromWireItem(v) }),
		Equipment:      fromWireEquipment(v.Equipment),
		ACBases:        wireSlice(v.ACBases, func(v wireArmorBase) armor.Base { return fromWireArmorBase(v) }),
		SelectedAC:     v.SelectedAC,
		ACBonuses:      wireSlice(v.ACBonuses, func(v wireArmorBonus) armor.Bonus { return fromWireArmorBonus(v) }),
		Checks:         wireSlice(v.Checks, func(v wireCheck) check.Request { return fromWireCheck(v) }),
		BaseCapacities: wireMap(v.BaseCapacities, func(v wireDecimal) int64 { return int64(v) }),
	}
}
