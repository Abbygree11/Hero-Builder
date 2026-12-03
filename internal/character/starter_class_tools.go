package character

import (
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/inventory"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

// Class training is separate from item ownership. The 2014 catalog has a
// flat tools category, so its instrument/artisan membership is explicit.
func starterClassToolOptions(profile ruleset.Ref, classID string, first bool, classLevel int) ([]string, int, error) {
	if classLevel != 1 {
		return nil, 0, nil
	}
	kind, count := "", 0
	switch classID {
	case "bard":
		kind, count = "instrument", 1
		if first {
			count = 3
		}
	case "monk":
		if first {
			kind, count = "monk-tool", 1
		}
	}
	if count == 0 {
		return nil, 0, nil
	}
	if profile.Edition == ruleset.DnD2024 {
		rows, err := modernEquipmentChoices(profile, kind)
		if err != nil {
			return nil, 0, err
		}
		var ids []string
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		slices.Sort(ids)
		return slices.Compact(ids), count, nil
	}
	idx, err := equipmentIndex(profile)
	if err != nil {
		return nil, 0, err
	}
	instruments := []string{"bagpipes", "drum", "dulcimer", "flute", "horn", "lute", "lyre", "pan-flute", "shawm", "viol"}
	artisan := []string{"alchemists-supplies", "brewers-supplies", "calligraphers-supplies", "carpenters-tools", "cartographers-tools", "cobblers-tools", "cooks-utensils", "glassblowers-tools", "jewelers-tools", "leatherworkers-tools", "masons-tools", "painters-supplies", "potters-tools", "smiths-tools", "tinkers-tools", "weavers-tools", "woodcarvers-tools"}
	var ids []string
	for _, row := range idx.rows {
		if row.Kind == inventory.Tool && !row.Family && (slices.Contains(instruments, row.ID) || kind == "monk-tool" && slices.Contains(artisan, row.ID)) {
			ids = append(ids, row.ID)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids), count, nil
}
