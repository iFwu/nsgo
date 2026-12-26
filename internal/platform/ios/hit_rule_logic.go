package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// hitTestNeedsRule reports whether a view needs UIKit's Go hitTest: override:
// pointer-events other than auto, hit slop, overflow or transformed children,
// interactive glass, or a selection area or selectable text. Other views keep
// UIKit's own hitTest, which stays in C.
func hitTestNeedsRule(pe driver.PointerEvents, slop driver.Edges, overflow driver.Bounds, transformed, glassInteractive, area bool, selectable driver.Selectable) bool {
	switch pe {
	case driver.PointerEventsNone, driver.PointerEventsBoxNone, driver.PointerEventsBoxOnly, driver.PointerEventsTouchBackdrop:
		return true
	}
	return slop != (driver.Edges{}) || overflow != (driver.Bounds{}) || transformed ||
		glassInteractive || area || selectable == driver.SelectableOn
}

// UIKit can deliver a click as a direct touch in compatibility mode.
func pressPointerKind(buttons uint, touchType int) driver.PointerKind {
	if buttons != 0 {
		return driver.PointerMouse
	}
	return touchPointerKind(touchType)
}

// touchPointerKind maps UIKit's UITouchType to driver.PointerKind.
func touchPointerKind(kind int) driver.PointerKind {
	switch kind {
	case 0: // UITouchTypeDirect
		return driver.PointerTouch
	case 1: // UITouchTypeIndirect
		return driver.PointerTouchpad
	case 2: // UITouchTypePencil
		return driver.PointerPen
	case 3: // UITouchTypeIndirectPointer
		return driver.PointerMouse
	default:
		return driver.PointerTouch
	}
}
