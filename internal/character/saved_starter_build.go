package character

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"unicode/utf8"

	"github.com/Abbygree11/Hero-Builder/internal/rules/ability"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
	"github.com/Abbygree11/Hero-Builder/internal/rules/effect"
	"github.com/Abbygree11/Hero-Builder/internal/rules/health"
	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
)

const (
	SavedStarterBuildVersion  = 1
	MaxSavedStarterBuildBytes = 128 << 10
)

// SavedStarterBuild is a bounded integration checkpoint, not an enabled
// gameplay Document. Maxima, definitions and grants are derived on restore.
type SavedStarterBuild struct {
	Version          int
	Draft            BuilderDraft
	CurrentHP        int64
	Temporary        int64
	Remaining        map[string]int64
	Conditions       Conditions
	itemSources      []effect.Source // derived from active items by the document
	itemDamage       starterItemDamage
	weaponProperties map[string]starterWeaponProperties
	raging           bool
	createdSlots     map[int]int64
}

type SavedStarterView struct {
	Preview    StarterChoicePreview
	Conditions Conditions
}

// CaptureStarterBuild accepts an already trusted build and session. A
// successful capture does not establish entitlement to play or authorize
// a client to write balances. Draft and session inputs are not mutated.
func CaptureStarterBuild(d BuilderDraft, current rest.State, conditions Conditions) (SavedStarterBuild, error) {
	return (SavedStarterBuild{}).capture(d, current, conditions)
}

// capture retains trusted runtime item sources across gameplay transitions.
func (runtime SavedStarterBuild) capture(d BuilderDraft, current rest.State, conditions Conditions) (SavedStarterBuild, error) {
	b, err := EncodeBuilderDraft(d)
	if err != nil {
		return SavedStarterBuild{}, err
	}
	draft, err := DecodeBuilderDraft(b)
	if err != nil {
		return SavedStarterBuild{}, err
	}
	preview, err := PreviewBuilderDraft(draft)
	if err != nil {
		return SavedStarterBuild{}, err
	}
	if err := applyStarterRuntimeItemEffects(&preview.Starter, runtime.itemSources); err != nil {
		return SavedStarterBuild{}, err
	}
	if err := applyStarterExhaustion(&preview.Starter, conditions); err != nil {
		return SavedStarterBuild{}, err
	}
	if err := validateStarterSession(current, preview.Starter.Session); err != nil {
		return SavedStarterBuild{}, err
	}
	if err := validateSavedConditions(conditions, current); err != nil {
		return SavedStarterBuild{}, err
	}
	saved := SavedStarterBuild{
		Version:          SavedStarterBuildVersion,
		Draft:            draft,
		CurrentHP:        current.HP.Current,
		Temporary:        current.HP.Temporary,
		Remaining:        make(map[string]int64, len(current.HitDice)+len(current.Resources)),
		Conditions:       conditions,
		itemSources:      runtime.itemSources,
		itemDamage:       runtime.itemDamage,
		weaponProperties: runtime.weaponProperties,
		raging:           runtime.raging,
		createdSlots:     maps.Clone(runtime.createdSlots),
	}
	for _, p := range current.HitDice {
		saved.Remaining[p.Pool.Definition.ID] = p.Pool.State.Remaining
	}
	for _, p := range current.Resources {
		saved.Remaining[p.Pool.Definition.ID] = p.Pool.State.Remaining
	}
	return saved, nil
}

func validateSavedConditions(c Conditions, s rest.State) error {
	if c.Exhaustion == 6 && c.Status != health.TerminalLife {
		return fmt.Errorf("terminal exhaustion requires terminal life state")
	}
	return c.Validate(s.HP)
}

// RestoreStarterBuild reconstructs all metadata using pinned catalogs, then
// overlays only the exact saved balances. An absent balance is an error, not
// a request to refill. Spell views use restored pools including empty ones.
func RestoreStarterBuild(saved SavedStarterBuild) (SavedStarterView, error) {
	if saved.Version != SavedStarterBuildVersion {
		return SavedStarterView{}, fmt.Errorf("unsupported saved starter build version")
	}
	preview, err := PreviewBuilderDraft(saved.Draft)
	if err != nil {
		return SavedStarterView{}, err
	}
	if err := applyStarterRuntimeItemEffects(&preview.Starter, saved.itemSources); err != nil {
		return SavedStarterView{}, err
	}
	if err := applyStarterExhaustion(&preview.Starter, saved.Conditions); err != nil {
		return SavedStarterView{}, err
	}
	session := copySession(preview.Starter.Session)
	session.HP.Current = saved.CurrentHP
	session.HP.Temporary = saved.Temporary
	if err := validateSavedConditions(saved.Conditions, session); err != nil {
		return SavedStarterView{}, err
	}
	if len(saved.Remaining) != len(session.HitDice)+len(session.Resources) {
		return SavedStarterView{}, fmt.Errorf("saved pool set differs from build")
	}
	set := func(p *resource.Pool) error {
		n, ok := saved.Remaining[p.Definition.ID]
		if !ok {
			return fmt.Errorf("missing saved balance: %s", p.Definition.ID)
		}
		state, err := p.State.SetRemaining(n)
		if err != nil {
			return err
		}
		p.State = state
		return nil
	}
	for i := range session.HitDice {
		if err := set(&session.HitDice[i].Pool); err != nil {
			return SavedStarterView{}, err
		}
	}
	var spellPools []resource.Recoverable
	for i := range session.Resources {
		p := &session.Resources[i]
		if err := set(&p.Pool); err != nil {
			return SavedStarterView{}, err
		}
		if p.Pool.Definition.Kind == resource.SpellSlot || p.Pool.Definition.Kind == resource.PactSlot {
			spellPools = append(spellPools, *p)
		}
	}
	if err := validateStarterSession(session, preview.Starter.Session); err != nil {
		return SavedStarterView{}, err
	}
	if err := validateStarterCreatedSlots(preview.Starter.Preview, saved.createdSlots); err != nil {
		return SavedStarterView{}, err
	}
	preview.createdSlots = maps.Clone(saved.createdSlots)
	preview.Starter.Session = session
	spellPools = appendStarterCreatedPools(spellPools, saved.createdSlots)
	snapshot := &preview.Starter.Preview.Snapshot
	for _, pair := range []struct {
		formula damage.Formula
		output  *damage.Formula
	}{
		{saved.itemDamage.Weapon, &snapshot.itemDamage.Weapon}, {saved.itemDamage.Spell, &snapshot.itemDamage.Spell},
	} {
		if len(pair.formula) != 0 {
			*pair.output, err = pair.formula.Resolve(&snapshot.Abilities.Scores, ability.Standard)
			if err != nil {
				return SavedStarterView{}, err
			}
		}
	}
	if len(snapshot.itemDamage.Weapon) > 0 {
		if len(snapshot.itemDamage.Weapon) >= damage.MaxComponents {
			return SavedStarterView{}, fmt.Errorf("too many active weapon damage properties")
		}
		if _, err := damage.NewRollPlan(snapshot.itemDamage.Weapon, true); err != nil {
			return SavedStarterView{}, err
		}
	}
	if preview.Wizard != nil {
		mod, err := ability.Modifier(preview.Starter.Preview.Snapshot.Abilities.Scores.INT)
		if err != nil {
			return SavedStarterView{}, err
		}
		preview.Spells, err = magic.PreviewSpellListAllSlots(preview.Wizard.Selection, preview.Starter.Preview.Progression.Classes, "", spellPools, map[check.Stat]int{check.INT: mod})
		if err != nil {
			return SavedStarterView{}, err
		}
	}
	if err := refreshOrdinaryClassSpells(&preview); err != nil {
		return SavedStarterView{}, err
	}
	if err := refreshOriginSpells(&preview); err != nil {
		return SavedStarterView{}, err
	}
	for _, views := range [][]magic.SpellView{preview.Spells, preview.ClassSpellViews, preview.OriginSpells} {
		applyStarterSpellItemEffects(views, snapshot.Numeric, snapshot.itemDamage.Spell)
	}
	return SavedStarterView{Preview: preview, Conditions: saved.Conditions}, nil
}

// The separate wire form preserves int64 exactly even in a JavaScript client.
type savedStarterWire struct {
	Version      wireInt                `json:"version"`
	Draft        BuilderDraft           `json:"draft"`
	CurrentHP    wireDecimal            `json:"currentHp"`
	Temporary    wireDecimal            `json:"temporaryHp"`
	Remaining    map[string]wireDecimal `json:"remaining"`
	Conditions   wireConditions         `json:"conditions"`
	CreatedSlots map[int]wireDecimal    `json:"createdSpellSlots,omitempty"`
}

func toSavedStarterWire(s SavedStarterBuild) savedStarterWire {
	return savedStarterWire{
		Version:      wireInt(s.Version),
		Draft:        s.Draft,
		CurrentHP:    wireDecimal(s.CurrentHP),
		Temporary:    wireDecimal(s.Temporary),
		Remaining:    wireMap(s.Remaining, func(v int64) wireDecimal { return wireDecimal(v) }),
		Conditions:   toWireConditions(s.Conditions),
		CreatedSlots: wireMap(s.createdSlots, func(v int64) wireDecimal { return wireDecimal(v) }),
	}
}

func fromSavedStarterWire(w savedStarterWire) SavedStarterBuild {
	return SavedStarterBuild{
		Version:      int(w.Version),
		Draft:        w.Draft,
		CurrentHP:    int64(w.CurrentHP),
		Temporary:    int64(w.Temporary),
		Remaining:    wireMap(w.Remaining, func(v wireDecimal) int64 { return int64(v) }),
		Conditions:   fromWireConditions(w.Conditions),
		createdSlots: wireMap(w.CreatedSlots, func(v wireDecimal) int64 { return int64(v) }),
	}
}

func EncodeSavedStarterBuild(s SavedStarterBuild) ([]byte, error) {
	if _, err := EncodeBuilderDraft(s.Draft); err != nil {
		return nil, err
	}
	if _, err := RestoreStarterBuild(s); err != nil {
		return nil, err
	}
	b, err := json.Marshal(toSavedStarterWire(s))
	if err != nil {
		return nil, err
	}
	if len(b) > MaxSavedStarterBuildBytes {
		return nil, fmt.Errorf("saved starter build too large")
	}
	return b, nil
}

func DecodeSavedStarterBuild(b []byte) (SavedStarterBuild, error) {
	if len(b) == 0 || len(b) > MaxSavedStarterBuildBytes || !utf8.Valid(b) {
		return SavedStarterBuild{}, fmt.Errorf("invalid saved starter build bytes")
	}
	scan := json.NewDecoder(bytes.NewReader(b))
	scan.UseNumber()
	if err := inspectJSON(scan, 0); err != nil {
		return SavedStarterBuild{}, err
	}
	if _, err := scan.Token(); err != io.EOF {
		return SavedStarterBuild{}, fmt.Errorf("trailing saved starter build content")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var w savedStarterWire
	if err := dec.Decode(&w); err != nil {
		return SavedStarterBuild{}, err
	}
	s := fromSavedStarterWire(w)
	canonical, err := EncodeSavedStarterBuild(s)
	if err != nil {
		return SavedStarterBuild{}, err
	}
	if !sameShape(b, canonical) {
		return SavedStarterBuild{}, fmt.Errorf("noncanonical saved starter build fields")
	}
	return s, nil
}
