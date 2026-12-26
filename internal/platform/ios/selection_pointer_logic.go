package ios

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/textselect"
)

// A click can arrive as a direct touch in UIKit's compatibility mode.
// The button mask distinguishes it from a finger in either mode.
func selectsWithPointer(buttons uint, control bool) bool {
	return buttons == 1 && !control
}

type pointerPress struct {
	from    driver.Point
	waiting bool
}

func (p *pointerPress) start(m *driver.SelectionModel, texts driver.SelectionTexts, at, page driver.Point, clicks int, shift, pressable bool) {
	m.Press(texts, at, clicks, shift)
	p.from, p.waiting = page, pressable && m.IsEmpty()
}

func (p *pointerPress) move(page driver.Point) bool {
	if p.waiting && math.Hypot(float64(page.X-p.from.X), float64(page.Y-p.from.Y)) <= textselect.PressSlop {
		return false
	}
	p.waiting = false
	return true
}
