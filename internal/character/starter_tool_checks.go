package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/rules/check"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
)

type SheetToolTraining struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Expertise bool   `json:"expertise,omitempty"`
}

// Only resolved proficiencies are offered, never an arbitrary client bonus.
func starterTrainedTools(p StarterChoicePreview) []SheetToolTraining {
	calc := p.Starter.Preview
	ids := append(starterOriginToolIDs(calc.Origin), p.FeatTools...)
	for _, grant := range progression.ClassToolTraining(calc.Progression) {
		ids = append(ids, grant.Target)
	}
	for _, grant := range p.ClassTools {
		ids = append(ids, grant.Target)
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	idx, err := equipmentIndex(calc.Progression.Profile)
	if err != nil {
		return nil
	}
	var out []SheetToolTraining
	for _, id := range ids {
		for _, row := range idx.rows {
			if row.ID == id && row.Kind == inventory.Tool && !row.Family {
				out = append(out, SheetToolTraining{ID: id, Name: row.Name, Expertise: slices.Contains(p.ExpertTools, id)})
				break
			}
		}
	}
	return out
}

func starterApplyToolProficiency(r check.Result, pb int, id string, skillAdvantage bool) check.Result {
	r.Contributions = slices.Clone(r.Contributions)
	for i, c := range r.Contributions {
		if c.ID != "proficiency" {
			continue
		}
		if c.Value >= int64(pb) {
			if skillAdvantage {
				r.Advantage = true
			}
		} else {
			r.Total += int64(pb) - c.Value
			r.Contributions[i].Value = int64(pb)
		}
		break
	}
	// A zero-valued term records the actual tool without adding a second PB.
	r.Contributions = append(r.Contributions, check.Contribution{ID: "tool:" + id, Name: id})
	return r
}
