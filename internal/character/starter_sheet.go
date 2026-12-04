package character

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/origin"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/roll"
	"github.com/Abbygree11/Hero-Builder/internal/rules/weapon"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const StarterSheetVersion = 1

type SheetSpellEffect struct {
	ID             string      `json:"id"`
	SpellID        string      `json:"spellId"`
	Seconds        wireDecimal `json:"seconds,omitempty"`
	Concentration  bool        `json:"concentration,omitempty"`
	Self           bool        `json:"self,omitempty"`
	UntilDispelled bool        `json:"untilDispelled,omitempty"`
	Extended       bool        `json:"extended,omitempty"`
}

// StarterSheet is a read-only, bounded presentation contract. It is not a
// storage document, an editable builder draft, or proof of ruleset readiness.
// All int64 values use decimal strings on the wire, including revision.
type StarterSheet struct {
	MonkTranquilityDC int `json:"monkTranquilityDc,omitempty"`

	RogueElusive      bool     `json:"rogueElusive,omitempty"`
	RogueBlindsense   int      `json:"rogueBlindsense,omitempty"`
	ThiefClimbSpeed   *wireInt `json:"thiefClimbSpeed,omitempty"`
	ThiefJumpBonus    int      `json:"thiefJumpBonus,omitempty"`
	ThiefDexJump      bool     `json:"thiefDexJump,omitempty"`
	ThiefLegacyClimb  bool     `json:"thiefLegacyClimb,omitempty"`
	ThiefReflexes     bool     `json:"thiefReflexes,omitempty"`
	ThiefSupremeSneak bool     `json:"thiefSupremeSneak,omitempty"`

	ChampionCriticalMoveLimit int         `json:"championCriticalMoveLimit,omitempty"`
	ChampionCriticalSequence  wireDecimal `json:"championCriticalSequence,omitempty"`
	ChampionLongJumpBonus     int         `json:"championLongJumpBonus,omitempty"`

	HeroicInspiration bool `json:"heroicInspiration,omitempty"`
	HeroicWarrior     bool `json:"heroicWarrior,omitempty"`

	StudiedAttacksAvailable bool `json:"studiedAttacksAvailable,omitempty"`

	TacticalMindAvailable bool `json:"tacticalMindAvailable,omitempty"`

	TacticalShiftLimit int `json:"tacticalShiftLimit,omitempty"`

	RecklessAvailable bool `json:"recklessAvailable,omitempty"`
	RecklessActive    bool `json:"recklessActive,omitempty"`
	FrenzyReady       bool `json:"frenzyReady,omitempty"`

	LegacyFrenzyActive      bool `json:"legacyFrenzyActive,omitempty"`
	LegacyFrenzyAvailable   bool `json:"legacyFrenzyAvailable,omitempty"`
	LegacyRageNeedsActivity bool `json:"legacyRageNeedsActivity,omitempty"`
	RetaliationAvailable    bool `json:"retaliationAvailable,omitempty"`

	FrenzyDice          int      `json:"frenzyDice,omitempty"`
	BrutalStrikeDice    int      `json:"brutalStrikeDice,omitempty"`
	BrutalStrikeOptions []string `json:"brutalStrikeOptions,omitempty"`

	RelentlessRageDC wireDecimal `json:"relentlessRageDc,omitempty"`

	WildShape *SheetWildShape `json:"wildShape,omitempty"`

	LastMetamagic *StarterMetamagicRecord `json:"lastMetamagic,omitempty"`

	Version                   wireInt             `json:"version"`
	Revision                  wireDecimal         `json:"revision"`
	ID                        string              `json:"id"`
	Name                      string              `json:"name"`
	Profile                   ruleset.Ref         `json:"profile"`
	ProfileStatus             ruleset.Status      `json:"profileStatus"`
	Coverage                  string              `json:"coverage"`
	Level                     wireInt             `json:"level"`
	Proficiency               wireInt             `json:"proficiency"`
	Abilities                 wireScores          `json:"abilities"`
	Modifiers                 ability.Modifiers   `json:"modifiers"`
	AbilityItemChanges        []effect.Change     `json:"abilityItemChanges,omitempty"`
	Classes                   []SheetClass        `json:"classes"`
	Origin                    SheetOrigin         `json:"origin"`
	Features                  []SheetFeature      `json:"features"`
	Feats                     []string            `json:"feats,omitempty"`
	Languages                 []string            `json:"languages"`
	Checks                    []SheetCheck        `json:"checks"`
	ArmorClass                wireDecimal         `json:"armorClass"`
	Session                   wireSession         `json:"session"`
	Conditions                wireConditions      `json:"conditions"`
	Incapacitated             bool                `json:"incapacitated,omitempty"`
	CannotAct                 bool                `json:"cannotAct"`
	PersonalConditions        []string            `json:"personalConditions,omitempty"`
	SuppressedConditions      []string            `json:"suppressedConditions,omitempty"`
	ConditionImmunities       []string            `json:"conditionImmunities,omitempty"`
	ConditionSaveAdvantages   []string            `json:"conditionSaveAdvantages,omitempty"`
	Items                     []wireItem          `json:"items"`
	Equipment                 wireEquipment       `json:"equipment"`
	CoinsCP                   wireDecimal         `json:"coinsCp"`
	FocusItemID               string              `json:"focusItemId"`
	Turn                      SheetTurn           `json:"turn"`
	Lifecycle                 wireLifecycleState  `json:"lifecycle"`
	SpellEffects              []SheetSpellEffect  `json:"spellEffects,omitempty"`
	Weapons                   []SheetWeapon       `json:"weapons"`
	Spells                    []SheetSpell        `json:"spells"`
	RollHistory               []SheetRoll         `json:"rollHistory"`
	PendingWeaponConfirmation wireDecimal         `json:"pendingWeaponConfirmation,omitempty"`
	Acquisitions              []SheetAcquisition  `json:"acquisitions"`
	Development               SheetDevelopment    `json:"development"`
	Initiative                SheetCheck          `json:"initiative"`
	BaseSpeed                 *wireInt            `json:"baseSpeed,omitempty"`
	ACDetails                 []SheetContribution `json:"acDetails"`
	Training                  []SheetTraining     `json:"training"`
	TrainedTools              []SheetToolTraining `json:"trainedTools,omitempty"`
	Personal                  PersonalDetails     `json:"personal"`

	AttunedItemIDs  []string    `json:"attunedItemIds"`
	AttunementLimit wireInt     `json:"attunementLimit"`
	InventoryWeight SheetWeight `json:"inventoryWeight"`

	ArmorConsequences        StarterArmorConsequences `json:"armorConsequences"`
	EffectiveSpeed           *wireInt                 `json:"effectiveSpeed,omitempty"`
	MovementBeforeExhaustion *wireInt                 `json:"movementBeforeExhaustion,omitempty"`

	ActiveMagicItemIDs      []string `json:"activeMagicItemIds"`
	ActivatableMagicItemIDs []string `json:"activatableMagicItemIds"`

	ItemContainers      map[string]string                `json:"itemContainers"`
	CustomItemModifiers map[string][]StarterItemModifier `json:"customItemModifiers,omitempty"`
	Containers          []SheetContainer                 `json:"containers"`

	HealingPotions []SheetHealingPotion `json:"healingPotions"`

	ResistancePotions     []SheetResistancePotion `json:"resistancePotions"`
	DamageResistances     []damage.Type           `json:"damageResistances"`
	DamageImmunities      []damage.Type           `json:"damageImmunities"`
	DamageVulnerabilities []damage.Type           `json:"damageVulnerabilities"`
	MagicMissileImmune    bool                    `json:"magicMissileImmune"`

	Scrolls    []SheetScroll      `json:"scrolls"`
	LastScroll *SheetScrollResult `json:"lastScroll,omitempty"`

	CustomItemCharges map[string]StarterCustomChargeRule `json:"customItemCharges,omitempty"`
	CustomItemActions map[string][]StarterCustomAction   `json:"customItemActions,omitempty"`
	CustomEffects     []SheetCustomEffect                `json:"customEffects,omitempty"`
	PersonalAbilities []SheetPersonalAbilityGroup        `json:"personalAbilities,omitempty"`
	CatalogAbilities  []SheetCatalogAbility              `json:"catalogAbilities,omitempty"`
	CreatedSpellSlots []SheetCreatedSlot                 `json:"createdSpellSlots,omitempty"`

	ItemCharges      []SheetItemCharge `json:"itemCharges"`
	ItemDawnSequence wireDecimal       `json:"itemDawnSequence"`
}

type SheetCustomEffect struct {
	ID        string                `json:"id"`
	Name      string                `json:"name"`
	Seconds   wireDecimal           `json:"seconds"`
	Modifiers []StarterItemModifier `json:"modifiers"`
	Triggers  []SheetEffectTrigger  `json:"triggers"`
	Group     string                `json:"group,omitempty"`
	Save      *StarterEffectSave    `json:"save,omitempty"`
}

type SheetEffectTrigger struct {
	Kind      lifecycle.Kind `json:"kind"`
	Key       string         `json:"key,omitempty"`
	Remaining wireDecimal    `json:"remaining"`
}

// SheetWeight is a known subtotal, not a claim that all items have a known mass.
type SheetWeight struct {
	KnownMilliLB    wireDecimal `json:"knownMilliLb"`
	UnknownQuantity wireDecimal `json:"unknownQuantity"`
	CapacityMilliLB wireDecimal `json:"capacityMilliLb"`
	KnownOverloaded bool        `json:"knownOverloaded"`
}

// SheetTraining is a resolved grant reference, not an extra numeric bonus.
type SheetTraining struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Source string `json:"source"`
}

type SheetClass struct {
	ID         string  `json:"id"`
	Level      wireInt `json:"level"`
	SubclassID string  `json:"subclassId"`
}

// SheetOriginGrant exposes the resolved racial/background entitlements.
type SheetOriginGrant struct {
	Kind   origin.GrantKind `json:"kind"`
	Target string           `json:"target"`
	Value  int              `json:"value"`
	Source string           `json:"source"`
}

type SheetOrigin struct {
	CatalogID      string             `json:"catalogId"`
	CatalogVersion string             `json:"catalogVersion"`
	SpeciesID      string             `json:"speciesId"`
	VariantID      string             `json:"variantId"`
	BackgroundID   string             `json:"backgroundId"`
	Grants         []SheetOriginGrant `json:"grants"`
}

type SheetFeature struct {
	ClassID        string  `json:"classId"`
	SubclassID     string  `json:"subclassId"`
	ID             string  `json:"id"`
	ClassLevel     wireInt `json:"classLevel"`
	CharacterLevel wireInt `json:"characterLevel"`
}

type SheetContribution struct {
	ID    string      `json:"id"`
	Name  string      `json:"name"`
	Value wireDecimal `json:"value"`
}

type SheetCheck struct {
	Kind          check.Kind          `json:"kind"`
	ID            string              `json:"id"`
	Stat          check.Stat          `json:"stat"`
	Total         wireDecimal         `json:"total"`
	Passive       *wireDecimal        `json:"passive,omitempty"`
	Advantage     bool                `json:"advantage"`
	Disadvantage  bool                `json:"disadvantage"`
	Contributions []SheetContribution `json:"contributions"`
	ForcedFailure string              `json:"forcedFailure,omitempty"`
	MinimumD20    int                 `json:"minimumD20,omitempty"`
	MinimumTotal  int                 `json:"minimumTotal,omitempty"`
}

type SheetTurn struct {
	Mode              action.Mode `json:"mode"`
	Phase             string      `json:"phase"`
	Sequence          wireDecimal `json:"sequence"`
	MainAvailable     bool        `json:"mainAvailable"`
	SurgeAvailable    bool        `json:"surgeAvailable,omitempty"`
	FlurryRemaining   wireInt     `json:"flurryRemaining,omitempty"`
	SneakAttackUsed   bool        `json:"sneakAttackUsed,omitempty"`
	BonusAvailable    bool        `json:"bonusAvailable"`
	ReactionAvailable bool        `json:"reactionAvailable"`
	MovementRemaining wireInt     `json:"movementRemaining"`
	AttacksPerAction  wireInt     `json:"attacksPerAction"`
	AttacksRemaining  wireInt     `json:"attacksRemaining"`
}

// Weapon rows identify actual owned instances and pinned catalog entries.
// Attack mode, grip, distance, context, ammo and dice must be resolved at use.
type SheetWeapon struct {
	MartialArts    bool              `json:"martialArts,omitempty"`
	ItemID         string            `json:"itemId"`
	CatalogID      string            `json:"catalogId"`
	CatalogVersion string            `json:"catalogVersion"`
	WeaponID       string            `json:"weaponId"`
	Name           string            `json:"name"`
	Kind           weapon.Kind       `json:"kind"`
	BaseDice       wireDice          `json:"baseDice"`
	DamageType     string            `json:"damageType"`
	Mastery        weapon.Mastery    `json:"mastery"`
	AmmunitionID   string            `json:"ammunitionId"`
	Properties     []weapon.Property `json:"properties"`
	VersatileSides wireInt           `json:"versatileSides"`
	NormalRange    wireInt           `json:"normalRange"`
	LongRange      wireInt           `json:"longRange"`
}

type SheetSpell struct {
	CatalogID      string           `json:"catalogId"`
	CatalogVersion string           `json:"catalogVersion"`
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Level          wireInt          `json:"level"`
	Timing         magic.Timing     `json:"timing"`
	School         string           `json:"school"`
	Range          string           `json:"range"`
	Components     string           `json:"components"`
	Modes          []SheetSpellMode `json:"modes"`
	CastingTime    string           `json:"castingTime,omitempty"`
	Duration       string           `json:"duration,omitempty"`
	Concentration  bool             `json:"concentration,omitempty"`
	Ritual         bool             `json:"ritual,omitempty"`
	SelectSelf     bool             `json:"selectSelf,omitempty"`
	SaveStat       check.Stat       `json:"saveStat,omitempty"`
	Description    string           `json:"description,omitempty"`
	HigherLevel    string           `json:"higherLevel,omitempty"`
}

type SheetSpellMode struct {
	AccessID        string             `json:"accessId"`
	Source          magic.SourceKind   `json:"source"`
	SourceID        string             `json:"sourceId"`
	Ability         check.Stat         `json:"ability"`
	AttackBonus     *wireInt           `json:"attackBonus,omitempty"`
	AttackAdvantage bool               `json:"attackAdvantage,omitempty"`
	SaveDC          *wireInt           `json:"saveDc,omitempty"`
	Options         []SheetSpellOption `json:"options"`
}

type SheetSpellOption struct {
	PoolID           string              `json:"poolId"`
	Level            wireInt             `json:"level"`
	Remaining        wireDecimal         `json:"remaining"`
	Effects          []SheetSpellFormula `json:"effects"`
	DurationOverride *SheetSpellDuration `json:"durationOverride,omitempty"`
	TemporaryHP      *SheetTemporaryHP   `json:"temporaryHp,omitempty"`
	Metamagic        []string            `json:"metamagic,omitempty"`
	MetamagicCosts   map[string]int64    `json:"metamagicCosts,omitempty"`
	FreeMetamagic    bool                `json:"freeMetamagic,omitempty"`
}

type SheetSpellDuration struct {
	Seconds        wireDecimal `json:"seconds,omitempty"`
	Concentration  bool        `json:"concentration"`
	UntilDispelled bool        `json:"untilDispelled,omitempty"`
}

type SheetSpellFormula struct {
	Kind    magic.EffectKind `json:"kind"`
	Type    string           `json:"type"`
	Count   wireInt          `json:"count"`
	Sides   wireInt          `json:"sides"`
	Flat    wireInt          `json:"flat"`
	RuleRef string           `json:"ruleRef"`
}

type SheetRoll struct {
	MagicalDamage bool `json:"magicalDamage,omitempty"`

	StudiedAttack bool `json:"studiedAttack,omitempty"`

	TacticalMindDC int `json:"tacticalMindDc,omitempty"`

	BrutalStrikes []string `json:"brutalStrikes,omitempty"`

	Sequence         wireDecimal              `json:"sequence"`
	Kind             string                   `json:"kind"`
	Source           roll.Source              `json:"source"`
	WeaponID         string                   `json:"weaponId,omitempty"`
	WeaponName       string                   `json:"weaponName,omitempty"`
	AttackName       string                   `json:"attackName,omitempty"`
	ActionName       string                   `json:"actionName,omitempty"`
	CatalogAbilityID string                   `json:"catalogAbilityId,omitempty"`
	ActionPhase      string                   `json:"actionPhase,omitempty"`
	ActionOutcome    string                   `json:"actionOutcome,omitempty"`
	Outcome          string                   `json:"outcome,omitempty"`
	D20              []int                    `json:"d20"`
	Selected         wireInt                  `json:"selected"`
	Natural          wireInt                  `json:"natural"`
	EffectiveD20     wireInt                  `json:"effectiveD20,omitempty"`
	Total            wireDecimal              `json:"total"`
	Advantage        bool                     `json:"advantage"`
	Disadvantage     bool                     `json:"disadvantage"`
	Terms            []SheetRollTerm          `json:"terms"`
	Damage           *SheetRollDamage         `json:"damage,omitempty"`
	CunningStrikes   []CunningStrikeCandidate `json:"cunningStrikes,omitempty"`

	MinimumTotalAdjustment wireDecimal `json:"minimumTotalAdjustment,omitempty"`

	RelentlessRageDC wireDecimal `json:"relentlessRageDc,omitempty"`

	CheckKind       check.Kind                 `json:"checkKind,omitempty"`
	CheckID         string                     `json:"checkId,omitempty"`
	ConcentrationDC wireDecimal                `json:"concentrationDc,omitempty"`
	ConditionReason string                     `json:"conditionReason,omitempty"`
	EffectSave      *StarterEffectSaveEvidence `json:"effectSave,omitempty"`
	RerollOf        wireDecimal                `json:"rerollOf,omitempty"`
	RerollFeature   string                     `json:"rerollFeature,omitempty"`
	DefyDeath       bool                       `json:"defyDeath,omitempty"`
}

type SheetRollTerm struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Flat     wireDecimal `json:"flat"`
	Sides    wireInt     `json:"sides"`
	Faces    []int       `json:"faces"`
	Subtract bool        `json:"subtract"`
	Value    wireDecimal `json:"value"`
}

type SheetRollDamage struct {
	Initial   []int                       `json:"initial"`
	Rerolls   []int                       `json:"rerolls"`
	Effective []int                       `json:"effective"`
	Flat      wireInt                     `json:"flat"`
	Type      string                      `json:"type"`
	Total     wireDecimal                 `json:"total"`
	ByType    map[damage.Type]wireDecimal `json:"byType,omitempty"`
}

func sheetTurn(s action.State) SheetTurn {
	phase := "untracked"
	if s.Mode == action.Tracked {
		switch {
		case s.TurnOwner == s.Actor:
			phase = "own_turn"
		case s.Sequence == 0:
			phase = "not_started"
		default:
			phase = "between_turns"
		}
	}
	return SheetTurn{
		Mode: s.Mode, Phase: phase, Sequence: wireDecimal(s.Sequence),
		MainAvailable: s.MainAvailable, SurgeAvailable: s.SurgeAvailable, FlurryRemaining: wireInt(s.FlurryRemaining), SneakAttackUsed: s.SneakAttackUsed, BonusAvailable: s.BonusAvailable,
		ReactionAvailable: s.ReactionAvailable, MovementRemaining: wireInt(s.MovementRemaining),
		AttacksPerAction: wireInt(s.AttacksPerAction), AttacksRemaining: wireInt(s.AttacksRemaining),
	}
}

func sheetCheck(q check.Request, r check.Result) SheetCheck {
	id := string(q.Stat)
	if q.Skill != "" {
		id = string(q.Skill)
	}
	return SheetCheck{
		Kind: q.Kind, ID: id, Stat: r.Stat, Total: wireDecimal(r.Total),
		Passive:   wirePointer(r.Passive, func(v int64) wireDecimal { return wireDecimal(v) }),
		Advantage: r.Advantage, Disadvantage: r.Disadvantage,
		Contributions: wireSlice(r.Contributions, func(v check.Contribution) SheetContribution {
			return SheetContribution{ID: v.ID, Name: v.Name, Value: wireDecimal(v.Value)}
		}),
	}
}

// A d20 penalty changes the displayed roll modifier, not the passive score.
func sheetExhaustionCheck(row SheetCheck, penalty int64) SheetCheck {
	if penalty != 0 {
		row.Total += wireDecimal(penalty)
		row.Contributions = append(row.Contributions, SheetContribution{ID: "exhaustion", Name: "Exhaustion", Value: wireDecimal(penalty)})
	}
	return row
}

func sheetSpell(p ruleset.Ref, v magic.SpellView, selection magic.SpellSelection) SheetSpell {
	d := v.Definition
	catalogID, version := selection.CatalogID, selection.Version
	if catalogID == magic.STDSCombinedCatalogID {
		catalogID, version = "srd-spells", "v4"
		if strings.HasPrefix(d.ID, "stds-") {
			catalogID, version = magic.STDSCatalogID, magic.STDSCatalogVersion
		}
	}
	return SheetSpell{
		CatalogID: catalogID, CatalogVersion: version,
		ID: d.ID, Name: d.Name, Level: wireInt(d.Level), Timing: d.Timing,
		Description: d.Description, HigherLevel: d.HigherLevel, SaveStat: d.Save,
		CastingTime: d.CastingTime, Duration: d.Duration, Concentration: d.Concentration, Ritual: d.Ritual,
		SelectSelf: supportsStarterSelfSpell(d.ID) && !starterRequiredSelfSpell(d.ID) && d.ID != "false-life",
		School:     d.School, Range: d.Range, Components: d.Components,
		Modes: wireSlice(v.Modes, func(m magic.SpellMode) SheetSpellMode {
			return SheetSpellMode{
				AccessID: m.AccessID, Source: m.Source, SourceID: m.SourceID, Ability: m.Ability,
				AttackBonus: wirePointer(m.AttackBonus, func(v int) wireInt { return wireInt(v) }),
				SaveDC:      wirePointer(m.SaveDC, func(v int) wireInt { return wireInt(v) }),
				Options: wireSlice(m.Options, func(o magic.SpellOption) SheetSpellOption {
					var override *SheetSpellDuration
					if duration, concentration := starterCastDuration(p, d, max(d.Level, o.Level)); duration != d.Duration || concentration != d.Concentration {
						override = &SheetSpellDuration{Seconds: wireDecimal(starterSpellSeconds(duration)), Concentration: concentration, UntilDispelled: duration == untilDispelled}
					}
					return SheetSpellOption{
						PoolID: o.PoolID, Level: wireInt(o.Level), Remaining: wireDecimal(o.Remaining),
						DurationOverride: override,
						TemporaryHP:      sheetTemporaryHP(p, d.ID, max(d.Level, o.Level)),
						Effects: wireSlice(o.Effects, func(f magic.Formula) SheetSpellFormula {
							return SheetSpellFormula{Kind: f.Kind, Type: f.Type, Count: wireInt(f.Count), Sides: wireInt(f.Sides), Flat: wireInt(f.Flat), RuleRef: f.RuleRef}
						}),
					}
				}),
			}
		}),
	}
}

func sheetRoll(e StarterRollEntry) SheetRoll {
	out := SheetRoll{Sequence: wireDecimal(e.Sequence), EffectSave: e.EffectSave}
	var r roll.Result
	switch {
	case e.Free != nil:
		out.Kind, r = "free", e.Free.Result
		out.MagicalDamage = e.Free.MagicalDamage
		out.StudiedAttack = e.Free.StudiedAttack
		out.ActionName, out.ActionPhase, out.ActionOutcome = e.Free.ActionName, e.Free.ActionPhase, e.Free.ActionOutcome
		if e.Free.ActionOutcome == "hit" || e.Free.ActionOutcome == "critical" {
			out.BrutalStrikes = e.Free.BrutalStrikes
		}
		out.CatalogAbilityID = e.Free.CatalogAbilityID
		if e.Free.HeroicReroll != nil {
			out.RerollOf, out.RerollFeature = wireDecimal(e.Free.HeroicReroll.Sequence), "heroic-inspiration"
		}
		if e.Free.TacticalMind != nil {
			out.TacticalMindDC = e.Free.TacticalMind.DC
			out.RerollOf, out.RerollFeature = wireDecimal(e.Free.TacticalMind.Sequence), "fighter-tactical-mind"
		}
		if e.Free.SaveReroll != nil {
			out.RerollOf, out.RerollFeature = wireDecimal(e.Free.SaveReroll.Sequence), e.Free.SaveReroll.Feature
		}
		if out.ActionPhase == "damage" {
			out.Damage = &SheetRollDamage{ByType: make(map[damage.Type]wireDecimal)}
			for kind, total := range starterActionDamageTotals(r, out.ActionOutcome == "half") {
				out.Damage.ByType[kind] = wireDecimal(total)
				out.Damage.Total += wireDecimal(total)
			}
		}
		if e.Free.CheckKind != "" {
			out.Kind, out.CheckKind, out.CheckID = "check", e.Free.CheckKind, e.Free.CheckID
		}
		if e.Free.RelentlessRageDC != 0 {
			out.Kind = "relentless_rage"
			out.RelentlessRageDC = wireDecimal(e.Free.RelentlessRageDC)
			out.Outcome = "relentless_rage_success"
			if r.Total < e.Free.RelentlessRageDC {
				out.Outcome = "relentless_rage_failure"
			}
		}
		if e.Free.ConcentrationDC != 0 {
			out.Kind = "concentration"
			out.ConcentrationDC = wireDecimal(e.Free.ConcentrationDC)
			out.Outcome = "concentration_held"
			if r.Total < e.Free.ConcentrationDC {
				out.Outcome = "concentration_lost"
			}
		}
	case e.Forced != nil:
		out.Kind, out.CheckKind, out.CheckID = "check", e.Forced.Kind, e.Forced.ID
		out.Outcome, out.ConditionReason = "automatic_failure", e.Forced.Reason
		return out
	case e.Weapon != nil:
		w := e.Weapon
		out.StudiedAttack = w.Input.StudiedAttack
		out.Kind, out.WeaponID, out.Outcome, r = "weapon", w.Evidence.WeaponID, string(w.Outcome.Kind), w.Outcome.Roll
		out.WeaponName = w.Evidence.WeaponName
		out.AttackName = w.Evidence.AttackName
		out.CunningStrikes = w.Outcome.CunningStrikes
		if w.ConfirmedOutcome != "" {
			out.Outcome = string(w.ConfirmedOutcome)
			if w.ConfirmedOutcome == inventory.AttackHit && w.Outcome.Damage != nil {
				out.CunningStrikes = w.ConfirmedCunningStrikes
			}
		}
		if out.Outcome == string(inventory.AttackHit) || out.Outcome == string(inventory.AttackCritical) {
			out.BrutalStrikes = w.Input.BrutalStrikes
		}
		if d := w.Outcome.Damage; d != nil && w.ConfirmedOutcome != inventory.AttackMiss {
			out.Damage = &SheetRollDamage{Initial: d.Initial, Rerolls: d.Rerolls, Effective: d.Effective, Flat: wireInt(d.Flat), Type: string(d.Type), Total: wireDecimal(d.Total)}
			if len(d.ByType) != 0 {
				out.Damage.ByType = make(map[damage.Type]wireDecimal, len(d.ByType))
				for kind, total := range d.ByType {
					out.Damage.ByType[kind] = wireDecimal(total)
				}
			}
		}
	case e.DeathSave != nil:
		out.Kind, r = "death_save", e.DeathSave.Result
		out.DefyDeath = e.DeathSave.DefyDeath
	}
	out.Source, out.D20, out.Selected, out.Natural, out.Total = r.Source, r.D20, wireInt(r.Selected), wireInt(r.Natural), wireDecimal(r.Total)
	out.EffectiveD20 = wireInt(r.EffectiveD20)
	out.MinimumTotalAdjustment = wireDecimal(r.MinimumTotalAdjustment)
	out.Advantage, out.Disadvantage = r.Advantage, r.Disadvantage
	out.Terms = wireSlice(r.Terms, func(t roll.TermResult) SheetRollTerm {
		return SheetRollTerm{ID: t.ID, Name: t.Name, Flat: wireDecimal(t.Flat), Sides: wireInt(t.Sides), Faces: t.Faces, Subtract: t.Subtract, Value: wireDecimal(t.Value)}
	})
	return out
}

// ProjectStarterSheet builds a deterministic detached view from the same
// validated saved state used by commands. No RNG, rest or refill occurs.
func ProjectStarterSheet(d Document, revision int64) (StarterSheet, error) {
	if revision < 1 {
		return StarterSheet{}, fmt.Errorf("invalid sheet revision")
	}
	next, err := copyInitializedStarter(d)
	if err != nil {
		return StarterSheet{}, err
	}
	v, err := ProjectStarterDocument(next)
	if err != nil {
		return StarterSheet{}, err
	}
	profile, err := ruleset.Resolve(next.Profile)
	if err != nil {
		return StarterSheet{}, err
	}
	s := next.Starter
	x, err := starterExhaustion(next.Profile, s.Conditions)
	if err != nil {
		return StarterSheet{}, err
	}
	p := v.Build.Preview
	calc := p.Starter.Preview
	snap := calc.Snapshot
	selectedOrigin := next.Draft.Origin.Selection
	mods, err := snap.Abilities.Scores.Modifiers(ability.Standard)
	if err != nil {
		return StarterSheet{}, err
	}
	out := StarterSheet{
		Version: StarterSheetVersion, Revision: wireDecimal(revision), ID: next.ID, Name: next.Name,
		Profile: next.Profile, ProfileStatus: profile.Status, Coverage: "starter_partial",
		Level: wireInt(snap.Level), Proficiency: wireInt(snap.Proficiency),
		Abilities: toWireScores(snap.Abilities.Scores), Modifiers: mods,
		Origin:    SheetOrigin{CatalogID: selectedOrigin.CatalogID, CatalogVersion: selectedOrigin.CatalogVersion, SpeciesID: selectedOrigin.SpeciesID, VariantID: selectedOrigin.VariantID, BackgroundID: selectedOrigin.BackgroundID},
		Languages: p.Languages, ArmorClass: wireDecimal(v.AC.AC), Session: toWireSession(p.Starter.Session),
		Conditions: toWireConditions(s.Conditions), Items: wireSlice(s.Items, toWireItem),
		Incapacitated:      s.Incapacitated,
		CannotAct:          !starterCanAct(s),
		PersonalConditions: slices.Clone(s.PersonalConditions),
		Equipment:          toWireEquipment(v.Equipment), CoinsCP: wireDecimal(s.CoinsCP), FocusItemID: s.FocusItemID,
		Turn: sheetTurn(s.Turn), Lifecycle: toWireLifecycle(LifecycleData{State: s.Lifecycle}).State,
		RollHistory: wireSlice(s.RollHistory, sheetRoll), PendingWeaponConfirmation: wireDecimal(pendingStarterWeaponSequence(s)),
	}
	out.RogueElusive = starterClassLevels(calc)["rogue"] >= 18 && starterCanAct(s)
	if next.Profile.Edition == ruleset.DnD2014 && starterClassLevels(calc)["rogue"] >= 14 && !starterHasCondition(s, "deafened") {
		out.RogueBlindsense = 10
	}
	if starterCatalogSubclass(calc, "rogue", "thief", 3) {
		if next.Profile.Edition == ruleset.DnD2014 {
			out.ThiefJumpBonus, out.ThiefLegacyClimb = mods.DEX, true
		} else {
			out.ThiefDexJump = true
		}
	}
	out.ThiefReflexes = starterCatalogSubclass(calc, "rogue", "thief", 17)
	_, out.ThiefSupremeSneak = starterSupremeSneakLimit(next, v)
	if starterTranquilityActive(s) {
		out.MonkTranquilityDC = 8 + snap.Proficiency + mods.WIS
	}
	out.ChampionCriticalMoveLimit = starterChampionCriticalMoveLimit(next, v)
	out.ChampionCriticalSequence = wireDecimal(s.ChampionCriticalPending)
	if next.Profile.Edition == ruleset.DnD2014 && starterCatalogSubclass(calc, "fighter", "champion", 7) {
		out.ChampionLongJumpBonus = mods.STR
	}
	out.HeroicInspiration = s.HeroicInspiration
	out.HeroicWarrior = starterHeroicWarrior(calc)
	out.StudiedAttacksAvailable = starterStudiedAttacksAcquired(calc)
	out.TacticalMindAvailable = starterTacticalMindAvailable(next.Profile, calc, s)
	out.TacticalShiftLimit = starterTacticalShiftLimit(next, v)
	out.RecklessAvailable = starterRecklessAvailable(calc, s)
	out.RecklessActive = s.RecklessAttackActive
	out.LegacyFrenzyActive = s.LegacyFrenzyActive
	out.LegacyFrenzyAvailable = starterLegacyFrenzyAvailable(s)
	out.LegacyRageNeedsActivity = starterLegacyRageNeedsActivity(next)
	out.RetaliationAvailable = starterRetaliationAvailable(calc, s)
	out.FrenzyReady = s.FrenzyReady
	out.FrenzyDice = starterFrenzyPotential(calc, s)
	if level := starterBrutalStrikePotential(calc, s); level > 0 {
		out.BrutalStrikeDice = starterBrutalStrikeDice(level)
		out.BrutalStrikeOptions = starterBrutalStrikeOptions(d.Profile, level)
	}
	if starterClassLevels(calc)["barbarian"] >= 11 && starterRageBenefits(s) {
		out.RelentlessRageDC = wireDecimal(starterRelentlessRageDC(s))
	}
	for i := 1; i < len(out.RollHistory); i++ {
		current, previous := out.RollHistory[i], &out.RollHistory[i-1]
		if (current.ConcentrationDC != 0 || current.RelentlessRageDC != 0) && current.RerollOf == previous.Sequence {
			previous.Outcome = ""
		}
	}
	for _, id := range s.PersonalConditions {
		if starterLegacyRageSuppresses(s, id) {
			out.SuppressedConditions = append(out.SuppressedConditions, id)
		}
	}
	out.ConditionImmunities = starterConditionProtections(s, "condition_immunity")
	for _, id := range []string{"charmed", "frightened", "poisoned"} {
		if starterCatalogConditionImmune(calc, s, id) && !slices.Contains(out.ConditionImmunities, id) {
			out.ConditionImmunities = append(out.ConditionImmunities, id)
		}
	}
	slices.Sort(out.ConditionImmunities)
	out.ConditionSaveAdvantages = starterCatalogSaveAdvantages(calc, s)
	out.ItemContainers = s.ItemContainers
	out.CustomItemModifiers = s.CustomItemModifiers
	out.CustomItemCharges = s.CustomItemCharges
	out.CustomItemActions = s.CustomItemActions
	out.PersonalAbilities = sheetPersonalAbilities(s, snap.Level, snap.Proficiency, starterClassLevels(calc))
	for level := 1; level <= 5; level++ {
		if count := s.CreatedSpellSlots[level]; count > 0 {
			out.CreatedSpellSlots = append(out.CreatedSpellSlots, SheetCreatedSlot{Level: level, Count: wireDecimal(count)})
		}
	}
	out.CatalogAbilities = starterCatalogAbilities(calc, appendStarterCreatedPools(p.Starter.Session.Resources, s.CreatedSpellSlots))
	for i := range out.CatalogAbilities {
		a := &out.CatalogAbilities[i]
		starterAdjustUnarmed(calc, s, a)
		a.UsedThisTurn = starterRogueActionBlocked(s, a.ID) || starterMonkActionBlocked(calc, s, a.ID) || starterClericMagicBlocked(s.Turn, a.ID) || starterWildShapeCatalogBlocked(s, a.ID)
		if s.Movement != nil && s.Movement.AttackReplacementUsed && a.ID == "dragonborn-breath" && a.Action.Cost == action.AttackPart {
			a.UsedThisTurn = true
		}
		switch a.ID {
		case "sorcerer-innate", "sorcerer-incarnate":
			a.UsedThisTurn = starterInnateSorceryActive(s)
		case "druid-slot-to-shape":
			a.UsedThisTurn = starterWildResurgenceBlocked(s.Turn)
		case "fighter-action-surge":
			a.UsedThisTurn = s.Turn.Mode == action.Tracked && (s.Turn.TurnOwner != s.Turn.Actor || s.Turn.SurgeGranted)
		case "barbarian-rage-end":
			a.UsedThisTurn = !starterRageActive(s)
		case "barbarian-frenzy-unarmed":
			a.UsedThisTurn = !starterLegacyFrenzyAvailable(s)
		case "barbarian-rage":
			a.PounceLimit = starterInstinctivePounceLimit(next, v)
			a.UsedThisTurn = starterRageActive(s) || next.Profile.Edition == ruleset.DnD2024 && starterHeavyArmor(s)
		case "barbarian-rage-maintain", "barbarian-rage-confirm":
			a.UsedThisTurn = true
			if s.Turn.Mode == action.Tracked && s.Turn.TurnOwner == s.Turn.Actor {
				for _, e := range s.Lifecycle.Active {
					if e.ID == starterRageEffectID {
						for _, tr := range e.Triggers {
							if tr.Kind == lifecycle.TurnEnd && tr.Remaining == 1 {
								a.UsedThisTurn = false
							}
						}
					}
				}
			}
		}
	}
	for _, e := range s.Lifecycle.Active {
		if def, ok := s.CustomEffects[e.ID]; ok {
			row := SheetCustomEffect{ID: e.ID, Name: def.Name, Modifiers: def.Modifiers, Group: def.Group}
			for _, t := range e.Triggers {
				row.Triggers = append(row.Triggers, SheetEffectTrigger{Kind: t.Kind, Key: t.Key, Remaining: wireDecimal(t.Remaining)})
				if t.Kind == lifecycle.GameSeconds {
					row.Seconds = wireDecimal(t.Remaining)
				}
			}
			if def.Expiration != nil {
				row.Save = def.Expiration.Save
			}
			out.CustomEffects = append(out.CustomEffects, row)
		}
	}
	for _, change := range snap.Abilities.Changes {
		if strings.HasPrefix(change.SourceID, "magic-item:") {
			out.AbilityItemChanges = append(out.AbilityItemChanges, change)
		}
	}
	for _, e := range s.Lifecycle.Active {
		id, self := starterSpellEffectID(e.ID)
		if e.ID == starterInnateSorceryEffectID {
			id, self = "sorcerer-innate", true
		}
		if id == "" {
			continue
		}
		row := SheetSpellEffect{ID: e.ID, SpellID: id, Self: self, UntilDispelled: len(e.Triggers) == 0, Extended: strings.HasSuffix(e.SourceID, ":extended")}
		for _, t := range e.Triggers {
			switch t.Kind {
			case lifecycle.GameSeconds:
				row.Seconds = wireDecimal(t.Remaining)
			case lifecycle.ConcentrationLost:
				row.Concentration = true
			}
		}
		out.SpellEffects = append(out.SpellEffects, row)
	}
	out.Turn.MovementRemaining = wireInt(starterRemainingMovement(next))
	out.Containers, err = projectStarterContainers(next.Profile, s)
	if err != nil {
		return StarterSheet{}, err
	}
	out.AttunedItemIDs = append([]string(nil), s.AttunedItemIDs...)
	out.AttunementLimit = wireInt(starterAttunementLimitFor(calc))
	out.DamageResistances, out.MagicMissileImmune = starterDamageResistances(next.Profile, s, calc)
	out.DamageImmunities = starterDamageImmunities(s, calc)
	out.DamageVulnerabilities = starterCustomDefenseTypes(s, damage.Vulnerability)
	out.ItemDawnSequence = wireDecimal(s.ItemDawnSequence)
	out.ActiveMagicItemIDs = append([]string(nil), s.ActiveMagicItemIDs...)
	if s.LastScroll != nil {
		result := sheetScrollResult(next.Profile, *s.LastScroll)
		out.LastScroll = &result
	}
	for _, item := range s.Items {
		if spell, ok := ownedStarterScroll(next.Profile, item); ok {
			row, err := projectStarterScroll(next, v, item.ID, spell)
			if err != nil {
				return StarterSheet{}, err
			}
			out.Scrolls = append(out.Scrolls, row)
		}
		if rule, ok := ownedStarterChargeRule(next.Profile, s, item); ok {
			row := SheetItemCharge{ItemID: item.ID, Remaining: wireInt(s.ItemCharges[item.ID]), Capacity: wireInt(rule.capacity), MaxSpend: wireInt(rule.maxSpend), RecoverySides: wireInt(rule.recoverySides), RecoveryFlat: wireInt(rule.recoveryFlat), DestroyOnEmpty: rule.destroyOnEmpty, Cost: starterChargeCost(s, item), RecoveryEvent: starterChargeRecovery(s, item)}
			if item.Origin != nil && item.Origin.ID == "pearl-of-power" {
				row.SlotRestorer = true
				row.RestoreSlots = starterPearlSlots(s, calc)
			}
			out.ItemCharges = append(out.ItemCharges, row)
		}
		if kind, ok := starterResistancePotion(next.Profile, item); ok {
			out.ResistancePotions = append(out.ResistancePotions, SheetResistancePotion{ItemID: item.ID, Type: kind, Cost: starterPotionCost(next.Profile)})
		}
		if formula, ok := starterPotionFormula(next.Profile, item); ok {
			out.HealingPotions = append(out.HealingPotions, SheetHealingPotion{ItemID: item.ID, Count: wireInt(formula.count), Flat: wireInt(formula.flat), Cost: formula.cost})
		}
		if starterItemActivatable(next.Profile, s, item) {
			out.ActivatableMagicItemIDs = append(out.ActivatableMagicItemIDs, item.ID)
		}
	}
	for _, item := range s.Items {
		if item.Details.WeightMilliLB == nil {
			out.InventoryWeight.UnknownQuantity += wireDecimal(item.Quantity)
		} else {
			weight := wireDecimal(*item.Details.WeightMilliLB * item.Quantity)
			if weight > math.MaxInt64-out.InventoryWeight.KnownMilliLB {
				return StarterSheet{}, fmt.Errorf("inventory weight overflow")
			}
			out.InventoryWeight.KnownMilliLB += weight
		}
	}
	out.InventoryWeight.CapacityMilliLB = wireDecimal(starterCarryCapacity(calc))
	out.InventoryWeight.KnownOverloaded = out.InventoryWeight.KnownMilliLB > out.InventoryWeight.CapacityMilliLB
	if s.Personal != nil {
		out.Personal = *s.Personal
	}
	out.ACDetails = append(out.ACDetails, SheetContribution{ID: v.AC.Base.ID, Value: wireDecimal(v.AC.Base.Value)})
	for _, b := range v.AC.Bonuses {
		out.ACDetails = append(out.ACDetails, SheetContribution{ID: b.ID, Value: wireDecimal(b.Value)})
	}
	for _, grant := range calc.Progression.Capabilities.Training {
		out.Training = append(out.Training, SheetTraining{Kind: string(grant.Kind), Target: grant.Target, Source: grant.ClassID})
	}
	for _, grant := range progression.ClassToolTraining(calc.Progression) {
		out.Training = append(out.Training, SheetTraining{Kind: string(grant.Kind), Target: grant.Target, Source: grant.ClassID})
	}
	for _, grant := range p.ClassTools {
		out.Training = append(out.Training, SheetTraining{Kind: string(grant.Kind), Target: grant.Target, Source: grant.ClassID})
	}
	for _, id := range p.FeatTools {
		out.Training = append(out.Training, SheetTraining{Kind: "tool", Target: id, Source: "feat:skilled"})
	}
	for _, entitlement := range calc.Origin.Entitlements {
		g := entitlement.Grant
		out.Origin.Grants = append(out.Origin.Grants, SheetOriginGrant{Kind: g.Kind, Target: g.Target, Value: g.Value, Source: entitlement.SourceID})
		switch g.Kind {
		case origin.Tool, origin.Proficiency:
			out.Training = append(out.Training, SheetTraining{Kind: string(g.Kind), Target: g.Target, Source: entitlement.SourceID})
		}
	}
	out.TrainedTools = starterTrainedTools(p)
	out.ArmorConsequences = v.Armor
	if walking, ok := starterWalkingSpeed(calc); ok {
		base := wireInt(walking)
		out.BaseSpeed = &base
		speed := max(0, max(0, walking-v.Armor.SpeedPenalty)+starterMovementBonus(next))
		if starterSpeedBlocked(s) {
			speed = 0
		}
		before := wireInt(speed)
		out.MovementBeforeExhaustion = &before
		effective := wireInt(starterExhaustedSpeed(next, speed))
		out.EffectiveSpeed = &effective
		if out.ThiefDexJump {
			out.ThiefClimbSpeed = &effective
		}
	}
	out.Acquisitions, err = starterAcquisitionRows(next.Profile)
	if err != nil {
		return StarterSheet{}, err
	}
	out.Development, err = sheetDevelopment(*next.Draft, p)
	if err != nil {
		return StarterSheet{}, err
	}
	out.WildShape, err = projectStarterWildShape(next.Profile, s, starterClassLevels(calc)["druid"])
	if err != nil {
		return StarterSheet{}, err
	}
	if out.WildShape != nil && out.WildShape.Active != nil {
		b := out.WildShape.Active
		scores := snap.Abilities.Scores
		scores.STR, scores.DEX, scores.CON = b.Scores[0], b.Scores[1], b.Scores[2]
		out.Abilities = toWireScores(scores)
		out.Modifiers, err = scores.Modifiers(ability.Standard)
		if err != nil {
			return StarterSheet{}, err
		}
		base, speed := wireInt(b.Speeds["walk"]), wireInt(b.Speeds["walk"])
		if starterSpeedBlocked(s) {
			speed = 0
		}
		before := speed
		speed = wireInt(starterExhaustedSpeed(next, int(speed)))
		out.BaseSpeed, out.EffectiveSpeed, out.MovementBeforeExhaustion = &base, &speed, &before
	}
	out.Classes = wireSlice(calc.Progression.Classes, func(c magic.ClassLevel) SheetClass {
		return SheetClass{ID: c.ClassID, Level: wireInt(c.Level), SubclassID: c.SubclassID}
	})
	out.Feats = slices.Clone(calc.Progression.Feats)
	for _, e := range calc.Origin.Entitlements {
		if e.Grant.Kind == origin.Feat && !slices.Contains(out.Feats, e.Grant.Target) {
			out.Feats = append(out.Feats, e.Grant.Target)
		}
	}
	for _, f := range calc.Progression.Features {
		out.Features = append(out.Features, SheetFeature{ClassID: f.ClassID, SubclassID: f.SubclassID, ID: f.ID, ClassLevel: wireInt(f.ClassLevel), CharacterLevel: wireInt(f.CharacterLevel)})
	}
	requests := builderInput(next.Draft.Base).Checks
	if len(requests) != len(snap.Checks) {
		return StarterSheet{}, fmt.Errorf("sheet check layout differs from calculated snapshot")
	}
	for i, q := range requests {
		result := applyStarterMagicCheck(next.Profile, s, q, snap.Checks[i], snap.Numeric)
		result = starterWildShapeCheck(next.Profile, s, q, result)
		result = starterCatalogCheck(calc, s, q, result)
		stat := q.Stat
		if q.Skill != "" {
			stat, err = check.DefaultStat(q.Skill)
			if err != nil {
				return StarterSheet{}, err
			}
		}
		if result.Stat != stat {
			return StarterSheet{}, fmt.Errorf("sheet check identity differs from calculated snapshot")
		}
		conditionDisadvantage := starterConditionCheckDisadvantage(s, q) || starterExhaustionCheckDisadvantage(x, q.Kind)
		adv, dis := starterCustomCheckModes(s, q, result.Stat, false)
		adv = adv || starterCatalogCheckAdvantage(calc, s, q, false)
		row := sheetExhaustionCheck(sheetCheck(q, applyStarterArmorCheck(v.Armor, q, result, adv, conditionDisadvantage || dis)), x.Impact.D20Penalty)
		row.ForcedFailure = starterConditionForcedFailure(s, q, "")
		row.MinimumD20 = starterCatalogCheckMinimum(calc, q, result, false)
		if row.ForcedFailure == "" {
			row.MinimumTotal = starterCatalogCheckTotalMinimum(calc, s, q, result, false)
		}
		out.Checks = append(out.Checks, row)
		if q.Kind == check.AbilityCheck && q.Stat == check.DEX {
			adv, dis := starterCustomCheckModes(s, q, result.Stat, true)
			adv = adv || starterCatalogCheckAdvantage(calc, s, q, true) || next.Profile.Edition == ruleset.DnD2024 && starterHasCondition(s, "invisible")
			row = sheetExhaustionCheck(sheetCheck(q, applyStarterArmorCheck(v.Armor, q, starterInitiativeResult(calc, result), adv, dis || conditionDisadvantage || starterHasCondition(s, "incapacitated") && next.Profile.Edition == ruleset.DnD2024)), x.Impact.D20Penalty)
			row.Kind, row.ID, row.Passive = starterInitiativeKind, "initiative", nil
			out.Initiative = row
		}
	}
	for _, item := range s.Items {
		if item.Details.Kind != inventory.Weapon {
			continue
		}
		w, err := ownedStarterWeapon(next.Profile, item)
		if err != nil {
			// A partial catalog can contain a visible but unsupported weapon.
			// Keep it in Items rather than claiming an executable attack row.
			continue
		}
		var mastery weapon.Mastery
		for _, id := range calc.Progression.WeaponMastery.Weapons {
			if id == w.ID {
				mastery = w.Mastery
			}
		}
		name := w.Name
		if item.Origin == nil {
			name = item.Details.Name
			if starterCustomWeaponDamageMode(item.Details) != "" {
				w.Dice, w.DamageType = *item.Details.Damage[0].Dice, item.Details.Damage[0].Type
				if w.Has(weapon.Versatile) {
					w.VersatileSides = w.Dice.Sides
				}
			}
		}
		out.Weapons = append(out.Weapons, SheetWeapon{
			ItemID: item.ID, CatalogID: weapon.StarterCatalogID, CatalogVersion: weapon.StarterVersion,
			WeaponID: w.ID, Name: name, Kind: w.Kind, BaseDice: toWireDice(w.Dice), MartialArts: starterMonkWeapon(calc, w, s.ArmorID, s.ShieldID),
			DamageType: string(w.DamageType), Mastery: mastery, AmmunitionID: ammunitionKind(w),
			Properties: w.Properties, VersatileSides: wireInt(w.VersatileSides), NormalRange: wireInt(w.NormalRange), LongRange: wireInt(w.LongRange),
		})
	}
	if p.Wizard != nil {
		for _, spell := range p.Spells {
			out.Spells = append(out.Spells, sheetSpell(next.Profile, spell, p.Wizard.Selection))
		}
	}
	for _, spell := range p.ClassSpellViews {
		out.Spells = append(out.Spells, sheetSpell(next.Profile, spell, p.ClassMagic.Selection))
	}
	for _, spell := range p.OriginSpells {
		if len(spell.Modes) != 0 {
			if a, ok := starterMagicInitiateForAccess(p, spell.Modes[0].AccessID); ok {
				out.Spells = append(out.Spells, sheetSpell(next.Profile, spell, a.Selection))
			}
		}
	}
	if starterInnateSorceryActive(s) {
		applySheetInnateSorcery(out.Spells)
	}
	applySheetMetamagic(next, calc, out.Spells)
	out.LastMetamagic = s.LastMetamagic
	if s.WildShape.Active != "" {
		out.Weapons = nil
		out.ArmorConsequences.SpellcastingBlocked = out.ArmorConsequences.SpellcastingBlocked || starterClassLevels(calc)["druid"] < 18
	}
	return out, nil
}

func EncodeStarterSheet(d Document, revision int64) ([]byte, error) {
	v, err := ProjectStarterSheet(d, revision)
	if err != nil {
		return nil, err
	}
	return json.Marshal(v)
}
