// Package inventory models owned items independently of the catalog.
package inventory

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Abbygree11/Hero-Builder/internal/rules/damage"
)

type Kind string

const (
	Weapon       Kind = "weapon"
	Armor        Kind = "armor"
	Shield       Kind = "shield"
	Accessory    Kind = "accessory"
	Tool         Kind = "tool"
	Consumable   Kind = "consumable"
	Container    Kind = "container"
	Other        Kind = "other"
	MaxQuantity       = 1000000
	MaxUnitValue      = 1000000000
)

type OriginKind string

const (
	Official   OriginKind = "official"
	ThirdParty OriginKind = "third_party"
	Homebrew   OriginKind = "homebrew"
)

// Reference pins the original catalog entry, not a live dependency.
type Reference struct {
	ID       string     `json:"id"`
	Version  string     `json:"version"`
	SourceID string     `json:"sourceId"`
	Origin   OriginKind `json:"origin"`
}

func validText(s string, limit int) bool {
	return s != "" && strings.TrimSpace(s) == s && len(s) <= limit
}
func (r Reference) Validate() error {
	if !validText(r.ID, 256) || !validText(r.Version, 128) || !validText(r.SourceID, 256) {
		return fmt.Errorf("invalid template reference")
	}
	switch r.Origin {
	case Official, ThirdParty, Homebrew:
		return nil
	default:
		return fmt.Errorf("invalid origin: %q", r.Origin)
	}
}

// Details is a snapshot of editable properties. Nil unit weight/value means unknown.
// Damage is an optional base formula; attacks can inherit or override it.
type Details struct {
	Name               string         `json:"name"`
	Kind               Kind           `json:"kind"`
	Description        string         `json:"description"`
	WeightMilliLB      *int64         `json:"weightMilliLb,omitempty"`
	ValueCP            *int64         `json:"valueCp,omitempty"`
	Rarity             string         `json:"rarity,omitempty"`
	RequiresAttunement bool           `json:"requiresAttunement"`
	Tags               []string       `json:"tags,omitempty"`
	Damage             damage.Formula `json:"damage,omitempty"`
	Attacks            []Attack       `json:"attacks,omitempty"`
	Armor              *ArmorSpec     `json:"armor,omitempty"`
	ShieldAC           *int           `json:"shieldAc,omitempty"`
}

func (d Details) Validate() error {
	if !validText(d.Name, 512) || len(d.Description) > 65536 || len(d.Rarity) > 128 {
		return fmt.Errorf("invalid item text")
	}
	switch d.Kind {
	case Weapon, Armor, Shield, Accessory, Tool, Consumable, Container, Other:
	default:
		return fmt.Errorf("invalid item kind: %q", d.Kind)
	}
	for _, v := range []*int64{d.WeightMilliLB, d.ValueCP} {
		if v != nil && (*v < 0 || *v > MaxUnitValue) {
			return fmt.Errorf("unit weight or value out of range")
		}
	}
	if len(d.Tags) > 100 {
		return fmt.Errorf("too many tags")
	}
	seen := map[string]bool{}
	for _, tag := range d.Tags {
		if !validText(tag, 128) || seen[tag] {
			return fmt.Errorf("invalid or duplicate tag: %q", tag)
		}
		seen[tag] = true
	}
	if len(d.Damage) > 0 {
		if err := d.Damage.Validate(); err != nil {
			return err
		}
	}
	if err := d.validateDefense(); err != nil {
		return err
	}
	return validateAttacks(d.Attacks, d.Damage)
}
func cloneNumber(v *int64) *int64 {
	if v == nil {
		return nil
	}
	n := *v
	return &n
}
func (d Details) Clone() Details {
	d = d.cloneDefense()
	d.WeightMilliLB = cloneNumber(d.WeightMilliLB)
	d.ValueCP = cloneNumber(d.ValueCP)
	d.Tags = slices.Clone(d.Tags)
	d.Damage = cloneDamage(d.Damage)
	d.Attacks = slices.Clone(d.Attacks)
	for i := range d.Attacks {
		d.Attacks[i].Damage = cloneDamage(d.Attacks[i].Damage)
		d.Attacks[i].Spec = d.Attacks[i].Spec.clone()
	}
	if len(d.Tags) == 0 {
		d.Tags = nil
	}
	if len(d.Attacks) == 0 {
		d.Attacks = nil
	}
	return d
}

type Template struct {
	Ref     Reference `json:"ref"`
	Details Details   `json:"details"`
}

func (t Template) Validate() error {
	if err := t.Ref.Validate(); err != nil {
		return err
	}
	return t.Details.Validate()
}

// Instance owns a snapshot. Customized is sticky once edited; original
// provenance is retained. A custom item has no catalog reference.
type Instance struct {
	ID         string     `json:"id"`
	Origin     *Reference `json:"origin,omitempty"`
	Customized bool       `json:"customized"`
	Quantity   int64      `json:"quantity"`
	Details    Details    `json:"details"`
}

func (i Instance) Validate() error {
	if !validText(i.ID, 256) || i.Quantity < 1 || i.Quantity > MaxQuantity {
		return fmt.Errorf("invalid item ID or quantity")
	}
	if i.Origin != nil {
		if err := i.Origin.Validate(); err != nil {
			return err
		}
	} else if !i.Customized {
		return fmt.Errorf("missing catalog origin")
	}
	return i.Details.Validate()
}
func (i Instance) clone() Instance {
	i.Details = i.Details.Clone()
	if i.Origin != nil {
		r := *i.Origin
		i.Origin = &r
	}
	return i
}
func FromTemplate(id string, t Template, quantity int64) (Instance, error) {
	if err := t.Validate(); err != nil {
		return Instance{}, err
	}
	i := Instance{ID: id, Origin: &t.Ref, Quantity: quantity, Details: t.Details}
	if err := i.Validate(); err != nil {
		return Instance{}, err
	}
	return i.clone(), nil
}
func NewCustom(id string, d Details, quantity int64) (Instance, error) {
	i := Instance{ID: id, Customized: true, Quantity: quantity, Details: d}
	if err := i.Validate(); err != nil {
		return Instance{}, err
	}
	return i.clone(), nil
}

// Edit replaces editable properties without changing identity or provenance.
func (i Instance) Edit(d Details) (Instance, error) {
	if err := i.Validate(); err != nil {
		return Instance{}, err
	}
	if err := d.Validate(); err != nil {
		return Instance{}, err
	}
	d = d.Clone()
	i.Customized = i.Customized || !reflect.DeepEqual(i.Details.Clone(), d)
	i.Details = d
	return i.clone(), nil
}
func (i Instance) WithQuantity(q int64) (Instance, error) {
	if err := i.Validate(); err != nil {
		return Instance{}, err
	}
	i.Quantity = q
	if err := i.Validate(); err != nil {
		return Instance{}, err
	}
	return i.clone(), nil
}
func (i Instance) Copy(id string, q int64) (Instance, error) {
	if id == i.ID {
		return Instance{}, fmt.Errorf("copy requires a new ID")
	}
	if err := i.Validate(); err != nil {
		return Instance{}, err
	}
	i.ID = id
	i.Quantity = q
	if err := i.Validate(); err != nil {
		return Instance{}, err
	}
	return i.clone(), nil
}
