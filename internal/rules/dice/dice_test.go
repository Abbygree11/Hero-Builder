package dice

import "testing"

func TestBounds(t *testing.T) {
	for _, tc := range []struct {
		p    Pool
		want Bounds
	}{
		{Pool{2, 8}, Bounds{2, 16, 18}}, {Pool{2, 4}, Bounds{2, 8, 10}}, {Pool{1, 100}, Bounds{1, 100, 101}}, {Pool{1000, 1000}, Bounds{1000, 1000000, 1001000}},
	} {
		got, err := tc.p.Bounds()
		if err != nil || got != tc.want {
			t.Errorf("%+v: got %+v, %v; want %+v", tc.p, got, err, tc.want)
		}
	}
}
func TestInvalidPool(t *testing.T) {
	for _, p := range []Pool{{0, 6}, {-1, 6}, {1, 0}, {1, 1}, {1001, 6}, {1, 1001}} {
		if _, err := p.Bounds(); err == nil {
			t.Errorf("accepted %+v", p)
		}
	}
}
