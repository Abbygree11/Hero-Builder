package progression

import (
	"fmt"
	"slices"

	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

type MetamagicState struct {
	Known   []string
	Missing int
}

func MetamagicOptions(profile ruleset.Ref) []string {
	out := []string{"careful", "distant", "empowered", "extended", "heightened", "quickened", "subtle", "twinned"}
	if profile.Edition == ruleset.DnD2024 {
		out = append(out, "seeking", "transmuted")
		slices.Sort(out)
	}
	return out
}

func MetamagicAdditions(profile ruleset.Ref, level int) int {
	if profile.Edition == ruleset.DnD2024 {
		if level == 2 || level == 10 || level == 17 {
			return 2
		}
	} else if profile.Edition == ruleset.DnD2014 {
		switch level {
		case 3:
			return 2
		case 10, 17:
			return 1
		}
	}
	return 0
}

func applyMetamagic(r *Result, step Step, level int) error {
	if step.ClassID != "sorcerer" {
		if len(step.Metamagic) != 0 || step.ReplaceMetamagic != "" || step.NewMetamagic != "" {
			return fmt.Errorf("metamagic requires a sorcerer level")
		}
		return nil
	}
	state := &r.Metamagic
	count := MetamagicAdditions(r.Profile, level)
	if len(step.Metamagic) > count {
		return fmt.Errorf("too many new metamagic choices")
	}
	state.Missing += count - len(step.Metamagic)
	options := MetamagicOptions(r.Profile)
	if step.ReplaceMetamagic != "" || step.NewMetamagic != "" {
		i := slices.Index(state.Known, step.ReplaceMetamagic)
		if r.Profile.Edition != ruleset.DnD2024 || i < 0 || !slices.Contains(options, step.NewMetamagic) ||
			slices.Contains(state.Known, step.NewMetamagic) || slices.Contains(step.Metamagic, step.ReplaceMetamagic) {
			return fmt.Errorf("invalid metamagic replacement")
		}
		state.Known[i] = step.NewMetamagic
	}
	for _, id := range step.Metamagic {
		if !slices.Contains(options, id) || slices.Contains(state.Known, id) {
			return fmt.Errorf("invalid or duplicate metamagic option")
		}
		state.Known = append(state.Known, id)
	}
	return nil
}
