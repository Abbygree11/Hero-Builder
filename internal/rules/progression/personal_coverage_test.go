package progression

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// The matrix is an audit inventory, not a declaration that all mechanics work.
// An evidence row covers only the named tested component, and every row has
// an owner in Notion for any outstanding personal behavior.
func TestPersonalFeatureCoverageMatrix(t *testing.T) {
	f, err := os.Open("testdata/personal_feature_coverage.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || len(rows[0]) != 9 || rows[0][0] != "edition" || rows[0][3] != "feature_id" {
		t.Fatal("invalid coverage matrix header")
	}
	key := func(edition, class, subclass, id string, level int) string {
		if subclass == "" {
			subclass = "-"
		}
		return fmt.Sprintf("%s/%s/%s/%s/%d", edition, class, subclass, id, level)
	}
	expected := map[string]bool{}
	for edition, schedule := range map[string][]featureAt{"2014": schedule2014, "2024": schedule2024} {
		for _, feature := range schedule {
			k := key(edition, feature.classID, feature.subclassID, feature.id, feature.level)
			if expected[k] {
				t.Fatal("duplicate scheduled feature", k)
			}
			expected[k] = true
		}
	}
	owners := map[string]bool{"HB-CLS-01": true, "HB-CLS-02": true, "HB-CLS-03": true, "HB-CLS-04": true, "HB-CLS-05": true, "HB-CLS-06": true, "HB-CLS-07": true, "HB-CLS-08": true, "HB-CLS-09": true, "HB-CLS-10": true, "HB-CLS-11": true, "HB-CLS-12": true, "HB-MAG-01": true, "HB-MAG-02": true, "HB-MAG-03": true}
	for _, row := range rows[1:] {
		level, err := strconv.Atoi(row[4])
		k := key(row[0], row[1], row[2], row[3], level)
		if err != nil || !expected[k] || !owners[row[7]] || row[8] == "" {
			t.Fatal("unexpected, duplicate or unassigned coverage row", row)
		}
		switch row[5] {
		case "review", "partial-evidence", "confirmed-gap", "reference-only", "personal-reviewed":
		default:
			t.Fatal("unknown coverage status", row)
		}
		if _, err := os.Stat(filepath.Join("..", "..", "..", row[6])); err != nil {
			t.Fatal("missing evidence file", row[6], err)
		}
		delete(expected, k)
	}
	if len(expected) != 0 {
		t.Fatal("unclassified scheduled features", expected)
	}
}

// SRD 5.2.1 / 2024 Basic Rules: Deflect Attacks is acquired at level 3,
// Stunning Strike at level 5. The 2014 Deflect Missiles entry is distinct.
func TestMonkDeflectAndStunningFeatureLevels(t *testing.T) {
	for _, tc := range []struct {
		features []featureAt
		deflect  string
	}{
		{schedule2014, "manual-monk-deflect-missiles"},
		{schedule2024, "manual-monk-deflect-attacks"},
	} {
		counts := map[string]int{}
		for _, f := range tc.features {
			if f.classID != "monk" {
				continue
			}
			if f.id == tc.deflect || f.id == "manual-monk-stunning-strike" {
				want := 5
				if f.id == tc.deflect {
					want = 3
				}
				if f.level != want {
					t.Fatalf("%s: level %d, want %d", f.id, f.level, want)
				}
				counts[f.id]++
			}
		}
		if counts[tc.deflect] != 1 || counts["manual-monk-stunning-strike"] != 1 {
			t.Fatalf("missing or duplicate monk feature: %v", counts)
		}
	}
}
