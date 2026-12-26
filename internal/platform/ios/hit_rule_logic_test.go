package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestHitTestNeedsRule(t *testing.T) {
	none := driver.Edges{}
	cases := []struct {
		name      string
		pe        driver.PointerEvents
		slop      driver.Edges
		overflow  driver.Bounds
		transform bool
		glass     bool
		area      bool
		selectabl driver.Selectable
		want      bool
	}{
		{"plain view", driver.PointerEventsAuto, none, driver.Bounds{}, false, false, false, driver.SelectableOff, false},
		{"pointer-events none", driver.PointerEventsNone, none, driver.Bounds{}, false, false, false, driver.SelectableOff, true},
		{"pointer-events box-none", driver.PointerEventsBoxNone, none, driver.Bounds{}, false, false, false, driver.SelectableOff, true},
		{"pointer-events box-only", driver.PointerEventsBoxOnly, none, driver.Bounds{}, false, false, false, driver.SelectableOff, true},
		{"touch backdrop", driver.PointerEventsTouchBackdrop, none, driver.Bounds{}, false, false, false, driver.SelectableOff, true},
		{"hit slop", driver.PointerEventsAuto, driver.Edges{Top: 8}, driver.Bounds{}, false, false, false, driver.SelectableOff, true},
		{"overflow", driver.PointerEventsAuto, none, driver.Bounds{Size: driver.Size{Width: 20, Height: 20}}, false, false, false, driver.SelectableOff, true},
		{"transformed children", driver.PointerEventsAuto, none, driver.Bounds{}, true, false, false, driver.SelectableOff, true},
		{"interactive glass", driver.PointerEventsAuto, none, driver.Bounds{}, false, true, false, driver.SelectableOff, true},
		{"selection area", driver.PointerEventsAuto, none, driver.Bounds{}, false, false, true, driver.SelectableOff, true},
		{"selectable text", driver.PointerEventsAuto, none, driver.Bounds{}, false, false, false, driver.SelectableOn, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hitTestNeedsRule(tc.pe, tc.slop, tc.overflow, tc.transform, tc.glass, tc.area, tc.selectabl); got != tc.want {
				t.Fatalf("hitTestNeedsRule = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTouchBackdropClick(t *testing.T) {
	for _, tc := range []struct {
		name      string
		buttons   uint
		touchType int
		pass      bool
	}{
		{"finger", 0, 0, false},
		{"pencil", 0, 2, false},
		{"indirect pointer", 0, 3, true},
		{"primary button without an indirect touch", 1, 0, true},
	} {
		if got := driver.ClicksThroughBackdrop(pressPointerKind(tc.buttons, tc.touchType)); got != tc.pass {
			t.Errorf("%s: pass = %v, want %v", tc.name, got, tc.pass)
		}
	}
}
