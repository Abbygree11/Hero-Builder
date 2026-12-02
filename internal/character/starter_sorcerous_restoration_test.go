package character

import (
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/magic"
	"github.com/Abbygree11/Hero-Builder/internal/rules/progression"
	"github.com/Abbygree11/Hero-Builder/internal/rules/resource"
	"github.com/Abbygree11/Hero-Builder/internal/rules/rest"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestSorcerousRestorationLimits(t *testing.T) {
	for _, tc := range []struct {
		edition ruleset.EditionID
		level   int
		event   resource.Event
		points  int64
		daily   int64
		want    int64
		ok      bool
	}{
		{ruleset.DnD2024, 5, resource.ShortRest, 0, 1, 2, true},
		{ruleset.DnD2024, 5, resource.ShortRest, 4, 1, 5, true},
		{ruleset.DnD2024, 5, resource.ShortRest, 5, 1, 5, false},
		{ruleset.DnD2024, 5, resource.ShortRest, 0, 0, 0, false},
		{ruleset.DnD2024, 7, resource.ShortRest, 0, 1, 3, true},
		{ruleset.DnD2024, 4, resource.ShortRest, 0, 1, 0, false},
		{ruleset.DnD2024, 5, resource.LongRest, 0, 1, 0, false},
		{ruleset.DnD2014, 20, resource.ShortRest, 0, 1, 0, false},
	} {
		p := ProgressionPreview{Progression: progression.Result{Profile: ruleset.Ref{Edition: tc.edition}, Classes: []magic.ClassLevel{{ClassID: "sorcerer", Level: tc.level}}}}
		state := rest.State{Resources: []resource.Recoverable{
			{Pool: resource.Pool{Definition: resource.Definition{ID: starterSorceryPointPool}, State: resource.State{Capacity: int64(tc.level), Remaining: tc.points}}},
			{Pool: resource.Pool{Definition: resource.Definition{ID: starterSorcerousRestorationPool}, State: resource.State{Capacity: 1, Remaining: tc.daily}}},
		}}
		view := rest.View{Resources: []resource.RecoveryChange{
			{ID: starterSorceryPointPool, Before: state.Resources[0].Pool.State, After: state.Resources[0].Pool.State},
			{ID: starterSorcerousRestorationPool, Before: state.Resources[1].Pool.State, After: state.Resources[1].Pool.State},
		}}
		err := applyStarterSorcerousRestoration(p, tc.event, &state, &view)
		if (err == nil) != tc.ok || state.Resources[0].Pool.State.Remaining != tc.want {
			t.Fatal(tc, state.Resources, err)
		}
		wantDaily := tc.daily
		if tc.ok {
			wantDaily--
		}
		if state.Resources[1].Pool.State.Remaining != wantDaily || view.Resources[0].After != state.Resources[0].Pool.State ||
			view.Resources[1].After != state.Resources[1].Pool.State {
			t.Fatal("inconsistent rest preview", tc, view)
		}
	}
}
