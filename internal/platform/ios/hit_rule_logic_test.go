package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestHitSlopByInput(t *testing.T) {
	slop := driver.Edges{Left: 10, Right: 10}
	none := driver.Edges{}
	handle := driver.ViewProps{HitSlop: slop, TouchOnlyHitSlop: true}
	button := driver.ViewProps{HitSlop: slop}
	for _, tc := range []struct {
		name       string
		event      int
		buttons    uint
		touch      int
		wantHandle driver.Edges
	}{
		{"finger", uiEventTouches, 0, touchTypeDirect, slop},
		{"hover", uiEventHover, 0, 0, none},
		{"scroll", uiEventScroll, 0, 0, none},
		{"transform", uiEventTransform, 0, 0, none},
		{"click", uiEventTouches, 0, 3, none},
		{"click reported as direct", uiEventTouches, 1, touchTypeDirect, none},
		{"secondary click", uiEventTouches, 2, touchTypeDirect, none},
		{"Pencil", uiEventTouches, 0, 2, none},
	} {
		kind := hitPointerKind(tc.event, tc.buttons, tc.touch)
		if got := handle.HitSlopFor(kind); got != tc.wantHandle {
			t.Errorf("%s on handle: slop %v, want %v", tc.name, got, tc.wantHandle)
		}
		if got := button.HitSlopFor(kind); got != slop {
			t.Errorf("%s on button: slop %v, want %v", tc.name, got, slop)
		}
	}
}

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
		{"hover only", driver.PointerEventsHoverOnly, none, driver.Bounds{}, false, false, false, driver.SelectableOff, true},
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
		{"indirect", 0, 1, true},
		{"indirect pointer", 0, 3, true},
		{"primary button without an indirect touch", 1, 0, true},
	} {
		if got := driver.ClicksThroughBackdrop(hitPointerKind(uiEventTouches, tc.buttons, tc.touchType)); got != tc.pass {
			t.Errorf("%s: pass = %v, want %v", tc.name, got, tc.pass)
		}
	}
}
