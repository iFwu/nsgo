package ios

import "testing"

func TestContextClick(t *testing.T) {
	for _, c := range []struct {
		buttons uint
		control bool
		want    bool
	}{
		{0, false, false}, {0, true, false},
		{1, false, false}, {1, true, true},
		{2, false, true}, {2, true, true},
		{4, true, false},
	} {
		if got := contextClick(c.buttons, c.control); got != c.want {
			t.Errorf("buttonMask %d, Control %v: context click = %v, want %v", c.buttons, c.control, got, c.want)
		}
	}
}
