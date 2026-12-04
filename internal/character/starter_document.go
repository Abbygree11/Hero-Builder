package character

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/action"
	"github.com/Abbygree11/Hero-Builder/internal/rules/armor"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/rules/shape"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

const StarterStateVersion = 1

// StarterState owns only actual session balances and inventory. The authoritative
// choices remain in Document.Draft. No derived maximum, AC, proficiency, pool
// definition or initial equipment entitlement is stored a second time.
type StarterState struct {
	HeroicInspiration       bool  `json:"heroicInspiration,omitempty"`
	ChampionCriticalPending int64 `json:"championCriticalPending,omitempty"`

	RecklessAttackActive bool `json:"recklessAttackActive,omitempty"`
	FirstAttackRolled    bool `json:"firstAttackRolled,omitempty"`
	FrenzyReady          bool `json:"frenzyReady,omitempty"`
	BrutalStrikeUsed     bool `json:"brutalStrikeUsed,omitempty"`

	LegacyFrenzyActive bool  `json:"legacyFrenzyActive,omitempty"`
	LegacyFrenzyStart  int64 `json:"legacyFrenzyStart,omitempty"`

	FeatureAttackPending int64 `json:"featureAttackPending,omitempty"`

	RelentlessRageDC int64 `json:"relentlessRageDc,omitempty"`

	Version            int                     `json:"version"`
	CurrentHP          int64                   `json:"currentHp"`
	TemporaryHP        int64                   `json:"temporaryHp"`
	Remaining          map[string]int64        `json:"remaining"`
	Conditions         Conditions              `json:"conditions"`
	Incapacitated      bool                    `json:"incapacitated,omitempty"`
	PersonalConditions []string                `json:"personalConditions,omitempty"`
	Movement           *StarterMovement        `json:"movement,omitempty"`
	Items              []inventory.Instance    `json:"items"`
	CoinsCP            int64                   `json:"coinsCp"`
	ArmorID            string                  `json:"armorId"`
	ShieldID           string                  `json:"shieldId"`
	FocusItemID        string                  `json:"focusItemId"`
	AttunedItemIDs     []string                `json:"attunedItemIds,omitempty"`
	Turn               action.State            `json:"turn"`
	Lifecycle          lifecycle.State         `json:"lifecycle"`
	LastDeathSave      *StarterDeathSaveRecord `json:"lastDeathSave,omitempty"`
	DeathSaveTurn      int64                   `json:"deathSaveTurn,omitempty"`
	LastWeaponAttack   *StarterAttackRecord    `json:"lastWeaponAttack,omitempty"`

	ActiveMagicItemIDs  []string                         `json:"activeMagicItemIds,omitempty"`
	CustomItemModifiers map[string][]StarterItemModifier `json:"customItemModifiers,omitempty"`

	CustomItemCharges map[string]StarterCustomChargeRule     `json:"customItemCharges,omitempty"`
	CustomItemActions map[string][]StarterCustomAction       `json:"customItemActions,omitempty"`
	CustomEffects     map[string]StarterCustomEffect         `json:"customEffects,omitempty"`
	PersonalAbilities map[string]StarterPersonalAbilityGroup `json:"personalAbilities,omitempty"`

	ItemCharges      map[string]int `json:"itemCharges,omitempty"`
	ItemDawnSequence int64          `json:"itemDawnSequence,omitempty"`

	ItemContainers map[string]string `json:"itemContainers,omitempty"`

	LastScroll *StarterScrollRecord `json:"lastScroll,omitempty"`

	LastMetamagic *StarterMetamagicRecord `json:"lastMetamagic,omitempty"`
	WildShape     shape.State             `json:"wildShape,omitzero"`

	CreatedSpellSlots map[int]int64      `json:"createdSpellSlots,omitempty"`
	RollHistory       []StarterRollEntry `json:"rollHistory,omitempty"`
	Personal          *PersonalDetails   `json:"personal,omitempty"`
}

type StarterDocumentView struct {
	Build     SavedStarterView
	Equipment inventory.Equipment
	AC        armor.Result
	Armor     StarterArmorConsequences
}

// StarterCreationGaps covers the supported level-one constructor only.
// An empty result is NOT full rules coverage or gameplay authorization.
func StarterCreationGaps(d Document) ([]string, error) {
	if d.Schema != BuilderDocumentSchema || d.Starter != nil {
		return nil, fmt.Errorf("uninitialized builder document required")
	}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	p, err := PreviewBuilderDraft(*d.Draft)
	if err != nil {
		return nil, err
	}
	r := p.Starter.Preview.Progression
	var gaps []string
	if len(d.Draft.Progression.Steps) != 1 {
		gaps = append(gaps, "initial-level-one")
	}
	if p.MissingSkills != 0 {
		gaps = append(gaps, "class-skills")
	}
	if p.MissingTools != 0 {
		gaps = append(gaps, "class-tools")
	}
	if p.MissingExpertise != 0 {
		gaps = append(gaps, "expertise")
	}
	if p.MissingLanguages != 0 {
		gaps = append(gaps, "languages")
	}
	if d.Profile.Edition == ruleset.DnD2024 && d.Draft.Origin.Selection.CatalogVersion != "v2" {
		gaps = append(gaps, "origin-v2")
	}
	if p.MissingMagicInitiate {
		gaps = append(gaps, "magic-initiate")
	}
	if len(r.FightingStyles.MissingLevels) != 0 {
		gaps = append(gaps, "fighting-style")
	}
	if len(r.WeaponMastery.Missing) != 0 {
		gaps = append(gaps, "weapon-mastery")
	}
	if r.MissingScholar {
		gaps = append(gaps, "scholar")
	}
	if r.Metamagic.Missing != 0 {
		gaps = append(gaps, "metamagic")
	}
	if p.ClassMagic.Missing != 0 {
		gaps = append(gaps, "class-spells")
	}
	if p.Wizard != nil && len(p.Wizard.Missing) != 0 {
		gaps = append(gaps, "wizard-spells")
	}
	for _, m := range p.CreationEquipment.Missing {
		gaps = append(gaps, "equipment:"+m)
	}
	for _, item := range p.CreationEquipment.Pending {
		gaps = append(gaps, "equipment-pending:"+item.Source+":"+item.ItemID)
	}
	return gaps, nil
}

// InitializeStarterDocument is for trusted internal verification only. It
// derives initial grants once from the existing draft and never accepts
// arbitrary client balances. Public gameplay remains blocked by ruleset.
func InitializeStarterDocument(d Document) (Document, error) {
	gaps, err := StarterCreationGaps(d)
	if err != nil {
		return Document{}, err
	}
	if len(gaps) != 0 {
		return Document{}, fmt.Errorf("incomplete starter choices: %v", gaps)
	}
	p, err := PreviewBuilderDraft(*d.Draft)
	if err != nil {
		return Document{}, err
	}
	s, err := CaptureStarterBuild(*d.Draft, p.Starter.Session, Conditions{Status: health.ActiveLife})
	if err != nil {
		return Document{}, err
	}
	turn, err := action.NewState(d.Profile, action.Untracked, d.ID)
	if err != nil {
		return Document{}, err
	}
	d.Draft = &s.Draft
	d.Starter = &StarterState{
		Version:     StarterStateVersion,
		CurrentHP:   s.CurrentHP,
		TemporaryHP: s.Temporary,
		Remaining:   s.Remaining,
		Conditions:  s.Conditions,
		Items:       p.CreationEquipment.Items,
		CoinsCP:     p.CreationEquipment.GoldGP * 100,
		FocusItemID: p.CreationEquipment.FocusItemID,
		Turn:        turn,
	}
	for _, item := range d.Starter.Items {
		initializeStarterItemCharges(d.Profile, d.Starter, item)
	}
	if err := d.Validate(); err != nil {
		return Document{}, err
	}
	return d, nil
}

func (d Document) savedStarter() SavedStarterBuild {
	s := d.Starter
	return SavedStarterBuild{
		Version: SavedStarterBuildVersion, Draft: *d.Draft, CurrentHP: s.CurrentHP, Temporary: s.TemporaryHP,
		Remaining: s.Remaining, Conditions: s.Conditions, createdSlots: s.CreatedSpellSlots, itemSources: starterItemSources(d.Profile, s), itemDamage: activeStarterItemDamage(s), weaponProperties: starterWeaponItemProperties(s), raging: starterRageBenefits(s),
	}
}

// ProjectStarterDocument reconstructs the trusted session and actual AC from
// current owned items. Initial grants are used only to validate provenance
// for issued items; acquired items use their exact profile template. Never refills.
func ProjectStarterDocument(d Document) (StarterDocumentView, error) {
	if d.Schema != BuilderDocumentSchema || d.Starter == nil {
		return StarterDocumentView{}, fmt.Errorf("initialized starter document required")
	}
	if err := d.Validate(); err != nil {
		return StarterDocumentView{}, err
	}
	return projectStarterDocument(d)
}

func projectStarterDocument(d Document) (StarterDocumentView, error) {
	s := d.Starter
	if s.Version != StarterStateVersion || s.CoinsCP < 0 || len(s.Items) > 10000 || s.Turn.Profile != d.Profile || s.Turn.Actor != d.ID {
		return StarterDocumentView{}, fmt.Errorf("invalid starter state")
	}
	v, err := RestoreStarterBuild(d.savedStarter())
	if err != nil {
		return StarterDocumentView{}, err
	}
	if err := s.Turn.Validate(); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterMetamagic(d); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterDeathSave(s); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterAttack(d.Profile, d.ID, s.LastWeaponAttack); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validatePersonalDetails(s.Personal); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterRollHistory(d.Profile, d.ID, s.RollHistory); err != nil {
		return StarterDocumentView{}, err
	}
	if v.Preview.MissingExpertise != 0 || v.Preview.MissingSkills != 0 || v.Preview.MissingTools != 0 {
		return StarterDocumentView{}, fmt.Errorf("incomplete skill features")
	}
	p := v.Preview.Starter.Preview
	if s.ChampionCriticalPending != 0 && (!starterRemarkableAthleteModern(p) || !validStarterChampionCriticalPending(s)) {
		return StarterDocumentView{}, fmt.Errorf("invalid Champion critical movement state")
	}
	if s.HeroicInspiration && d.Profile.Edition != ruleset.DnD2024 {
		return StarterDocumentView{}, fmt.Errorf("Heroic Inspiration requires 2024 profile")
	}
	if s.FirstAttackRolled && !starterOwnTrackedTurn(s) || s.RecklessAttackActive && (s.Turn.Mode != action.Tracked || s.Turn.Sequence < 1 || starterClassLevels(p)["barbarian"] < 2) {
		return StarterDocumentView{}, fmt.Errorf("invalid Reckless Attack state")
	}
	if s.LegacyFrenzyActive && (d.Profile.Edition != ruleset.DnD2014 || !starterCatalogSubclass(p, "barbarian", "berserker", 3) || !starterRageActive(s) || s.Conditions.Status == health.TerminalLife) || s.LegacyFrenzyStart < 0 || s.LegacyFrenzyStart > s.Turn.Sequence || !s.LegacyFrenzyActive && s.LegacyFrenzyStart != 0 {
		return StarterDocumentView{}, fmt.Errorf("invalid legacy Frenzy state")
	}
	if s.FrenzyReady && (d.Profile.Edition != ruleset.DnD2024 || !starterOwnTrackedTurn(s) || !s.RecklessAttackActive || !starterCatalogSubclass(p, "barbarian", "berserker", 3)) {
		return StarterDocumentView{}, fmt.Errorf("invalid Frenzy state")
	}
	if s.BrutalStrikeUsed && (d.Profile.Edition != ruleset.DnD2024 || !starterOwnTrackedTurn(s) || !s.RecklessAttackActive || starterClassLevels(p)["barbarian"] < 9) {
		return StarterDocumentView{}, fmt.Errorf("invalid Brutal Strike state")
	}
	if s.FeatureAttackPending != 0 && !validStarterFeaturePending(p, s) {
		return StarterDocumentView{}, fmt.Errorf("invalid pending feature attack")
	}
	if s.RelentlessRageDC != 0 && (starterClassLevels(p)["barbarian"] < 11 || !validRelentlessRageDC(s.RelentlessRageDC) || s.RelentlessRageDC < 15) {
		return StarterDocumentView{}, fmt.Errorf("invalid Relentless Rage DC")
	}
	if err := s.WildShape.Validate(d.Profile, starterClassLevels(p)["druid"]); err != nil {
		return StarterDocumentView{}, err
	}
	if s.WildShape.Active != "" && starterWildShapeForcedEnd(s) {
		return StarterDocumentView{}, fmt.Errorf("wild shape must end")
	}
	monkLevel := starterClassLevels(p)["monk"]
	if s.Turn.MonkStepUsed && monkLevel < 2 || s.Turn.MonkSuperiorDefenseUsed && monkLevel < 18 || s.Turn.MonkOpenHandReady && !starterCatalogSubclass(p, "monk", "open-hand", 3) || s.Turn.MonkPalmReady && !starterCatalogSubclass(p, "monk", "open-hand", 17) {
		return StarterDocumentView{}, fmt.Errorf("monk feature not acquired")
	}
	if s.Turn.MonkMartialAttackUsed && monkLevel < 1 {
		return StarterDocumentView{}, fmt.Errorf("Martial Arts not acquired")
	}
	if s.Turn.StunningStrikeUsed && monkLevel < 5 {
		return StarterDocumentView{}, fmt.Errorf("stunning strike not acquired")
	}
	if s.Turn.FlurryRemaining > 0 && (monkLevel < 2 || s.Turn.FlurryRemaining > starterFlurryCount(d.Profile.Edition == ruleset.DnD2024, monkLevel)) {
		return StarterDocumentView{}, fmt.Errorf("flurry not acquired")
	}
	if s.Turn.FreeMetamagicUsed && starterClassLevels(p)["sorcerer"] < 20 {
		return StarterDocumentView{}, fmt.Errorf("arcane apotheosis not acquired")
	}
	if s.Turn.WildResurgenceUsed && starterClassLevels(p)["druid"] < 5 {
		return StarterDocumentView{}, fmt.Errorf("wild resurgence not acquired")
	}
	if s.Movement != nil && s.Movement.SupremeSneakLimit != nil && !starterCatalogSubclass(p, "rogue", "thief", 9) {
		return StarterDocumentView{}, fmt.Errorf("Supreme Sneak not acquired")
	}
	if s.Movement != nil && s.Movement.SteadyAimLocked && starterClassLevels(p)["rogue"] < 3 {
		return StarterDocumentView{}, fmt.Errorf("Steady Aim not acquired")
	}
	if s.Turn.SneakAttackUsed && starterClassLevels(p)["rogue"] < 1 {
		return StarterDocumentView{}, fmt.Errorf("sneak attack not acquired")
	}
	if s.Turn.SurgeGranted && starterClassLevels(p)["fighter"] < 2 {
		return StarterDocumentView{}, fmt.Errorf("action surge not acquired")
	}
	if s.Turn.Mode == action.Tracked && s.Turn.TurnOwner == d.ID && s.Turn.AttacksPerAction != p.Progression.AttacksPerAction {
		return StarterDocumentView{}, fmt.Errorf("turn allowance differs from progression")
	}
	if err := s.Lifecycle.Validate(); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterPersonalConditions(s.PersonalConditions); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterMovement(d); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterCustomEffects(s); err != nil {
		return StarterDocumentView{}, err
	}
	concentrating := 0
	for _, e := range s.Lifecycle.Active {
		if e.ID == starterTranquilityID {
			if d.Profile.Edition != ruleset.DnD2014 || !starterCatalogSubclass(p, "monk", "open-hand", 11) || s.Conditions.Status == health.TerminalLife || !validStarterTranquility(e) {
				return StarterDocumentView{}, fmt.Errorf("invalid Tranquility state")
			}
			continue
		}
		if e.ID == starterQuiveringPalmID {
			if !starterCatalogSubclass(p, "monk", "open-hand", 17) || s.Conditions.Status == health.TerminalLife || !validStarterQuiveringPalm(e, monkLevel) {
				return StarterDocumentView{}, fmt.Errorf("invalid Quivering Palm state")
			}
			continue
		}
		if e.ID == starterInnateSorceryEffectID {
			if err := validateStarterInnateSorcery(p, s, e); err != nil {
				return StarterDocumentView{}, err
			}
			continue
		}
		if e.ID == starterFalseLifeID && s.TemporaryHP <= 0 || e.ID == starterMageArmorID && s.ArmorID != "" {
			return StarterDocumentView{}, fmt.Errorf("self spell effect disagrees with character state")
		}
		if spell, _ := starterSpellEffectID(e.ID); spell != "" {
			if err := validateStarterSpellEffect(d, e); err != nil {
				return StarterDocumentView{}, err
			}
			for _, trigger := range e.Triggers {
				if trigger.Kind == lifecycle.ConcentrationLost {
					concentrating++
				}
			}
			continue
		}
		if _, ok := s.CustomEffects[e.ID]; ok {
			for _, trigger := range e.Triggers {
				if trigger.Kind == lifecycle.ConcentrationLost {
					concentrating++
				}
			}
			continue
		}
		if e.ID != StonecunningEffectID {
			if _, ok := starterResistanceEffect(d.Profile, e); !ok {
				return StarterDocumentView{}, fmt.Errorf("unsupported persisted starter effect")
			}
			continue
		}
		if _, err := StonecunningRange(d.savedStarter(), s.Lifecycle, false); err != nil {
			return StarterDocumentView{}, err
		}
	}
	if concentrating > 1 || concentrating == 1 && !starterCanAct(s) {
		return StarterDocumentView{}, fmt.Errorf("invalid starter concentration")
	}
	issued := map[string]inventory.Instance{}
	for _, item := range v.Preview.CreationEquipment.Items {
		issued[item.ID] = item
	}
	owned := map[string]bool{}
	customCount := 0
	for _, item := range s.Items {
		if err := item.Validate(); err != nil || owned[item.ID] {
			return StarterDocumentView{}, fmt.Errorf("invalid or duplicate starter item")
		}
		original, ok := issued[item.ID]
		if ok {
			if item.Quantity > original.Quantity || !reflect.DeepEqual(item.Origin, original.Origin) || item.Customized || !reflect.DeepEqual(item.Details, original.Details) {
				return StarterDocumentView{}, fmt.Errorf("invalid issued starter item")
			}
		} else if item.Origin == nil {
			rows, exists := s.CustomItemModifiers[item.ID]
			if !exists || !acquiredStarterID(item.ID) || item.Quantity != 1 || validateStarterCustomItemDetails(d.Profile, item.Details) != nil {
				return StarterDocumentView{}, fmt.Errorf("invalid custom item")
			}
			if err := validateStarterItemModifiers(rows); err != nil {
				return StarterDocumentView{}, err
			}
			customCount++
		} else if err := validateAcquiredStarterItem(d.Profile, item); err != nil {
			return StarterDocumentView{}, err
		}
		owned[item.ID] = true
	}
	if customCount != len(s.CustomItemModifiers) {
		return StarterDocumentView{}, fmt.Errorf("custom item modifier ownership mismatch")
	}
	if err := validateStarterAttunement(s, starterAttunementLimitFor(p)); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateActiveStarterMagic(d.Profile, s); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterScrollRecord(d.Profile, s.LastScroll); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterPersonalAbilities(s, p.Snapshot.Level, p.Snapshot.Proficiency, starterClassLevels(p)); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterCustomActions(s); err != nil {
		return StarterDocumentView{}, err
	}
	if err := validateStarterItemCharges(d.Profile, s); err != nil {
		return StarterDocumentView{}, err
	}
	if _, err := projectStarterContainers(d.Profile, s); err != nil {
		return StarterDocumentView{}, err
	}
	if s.FocusItemID != "" && (!owned[s.FocusItemID] || s.FocusItemID != v.Preview.CreationEquipment.FocusItemID) {
		return StarterDocumentView{}, fmt.Errorf("focus not owned")
	}
	e := inventory.Equipment{ArmorID: s.ArmorID, ShieldID: s.ShieldID, ShieldTrained: s.ShieldID != "" && trainedArmor(p, "shield")}
	in := Input{Items: s.Items, Equipment: e}
	var bonuses []armor.Bonus
	itemBonusIndex := map[string]int{}
	for _, row := range p.Snapshot.Numeric.Contributions {
		if row.Target.Kind == effect.ArmorClass && strings.HasPrefix(row.SourceID, "magic-item:") {
			if at, ok := itemBonusIndex[row.SourceID]; ok {
				bonuses[at].Value += int(row.Value)
			} else {
				itemBonusIndex[row.SourceID] = len(bonuses)
				bonuses = append(bonuses, armor.Bonus{ID: row.SourceID, Value: int(row.Value), Requirement: armor.AnyArmor})
			}
		}
	}
	if starterSelfSpellActive(s, "shield") {
		bonuses = append(bonuses, armor.Bonus{ID: "spell:shield", Value: 5, Requirement: armor.AnyArmor})
	}
	if starterSelfSpellActive(s, "shield-of-faith") {
		bonuses = append(bonuses, armor.Bonus{ID: "spell:shield-of-faith", Value: 2, Requirement: armor.AnyArmor})
	}
	if p.Progression.FightingStyles.Has("defense") && defenseArmorEligible(in, d.Profile) {
		bonuses = append(bonuses, armor.Bonus{ID: "progression:fighting-style:defense", Value: 1, Requirement: armor.WearingArmor})
	}
	selected := "equipment:armor"
	alternatives := starterCatalogACBases(p.Progression)
	if e.ArmorID == "" {
		if starterSelfSpellActive(s, "mage-armor") {
			alternatives = append(alternatives, armor.Base{ID: "spell:mage-armor", Formula: armor.Formula{Base: 13, Terms: []armor.Term{{Stat: armor.DEX}}}, Requirement: armor.NoArmor})
		}
		selected, err = starterBestUnarmoredBase(p.Snapshot.Abilities.Scores, e.ShieldID != "", alternatives)
		if err != nil {
			return StarterDocumentView{}, err
		}
	}
	ac, err := starterACEquipment(d.Profile, e).CalculateAC(s.Items, p.Snapshot.Abilities.Scores, ability.Standard, alternatives, selected, bonuses)
	if err != nil {
		return StarterDocumentView{}, err
	}
	consequences := starterArmorConsequences(d, p)
	if s.WildShape.Active != "" {
		b, err := starterActiveBeast(d.Profile, s)
		if err != nil {
			return StarterDocumentView{}, err
		}
		// In the first supported shape mode equipment is merged. Natural
		// armor replaces worn armor; retain independently active AC spells.
		ac = armor.Result{Base: armor.Contribution{ID: "class:druid:wild-shape", Value: int64(b.AC)}, AC: int64(b.AC)}
		for _, bonus := range bonuses {
			if strings.HasPrefix(bonus.ID, "spell:") {
				ac.Bonuses = append(ac.Bonuses, armor.Contribution{ID: bonus.ID, Value: int64(bonus.Value)})
				ac.AC += int64(bonus.Value)
			}
		}
		consequences = StarterArmorConsequences{SpellcastingBlocked: starterRageActive(s) || starterClassLevels(p)["druid"] < 18}
	}
	if bonus, maximum := starterDeflectBonus(s); bonus > 0 {
		ac, err = ac.WithCappedBonus("spell:stds-deflect", bonus, maximum)
		if err != nil {
			return StarterDocumentView{}, err
		}
	}
	return StarterDocumentView{Build: v, Equipment: e, AC: ac, Armor: consequences}, nil
}
