package character

import (
	"reflect"
	"testing"

	"github.com/Abbygree11/Hero-Builder/internal/rules/lifecycle"
	"github.com/Abbygree11/Hero-Builder/internal/ruleset"
)

func TestOriginDraftBackgroundLimit(t *testing.T) {
	in := fixture(t)
	d := starterDraft(ruleset.DnD2024)
	in.Base.INT = 19
	if out, err := PreviewOriginDraft(d, in, lifecycle.State{}, nil); err == nil || !reflect.DeepEqual(out, OriginSnapshot{}) {
		t.Fatal("accepted background increase beyond 20", out, err)
	}
	in.Base.INT = 18
	out, err := PreviewOriginDraft(d, in, lifecycle.State{}, nil)
	if err != nil || out.Snapshot.Abilities.Scores.INT != 20 {
		t.Fatal(out, err)
	}
}
