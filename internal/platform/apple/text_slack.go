package apple

import "github.com/nsgo-dev/nsgo/internal/driver"

// wrapSlack is how much wider than its box Layout wraps a text, so that a box sized to a measured width rounding left a hair short still holds the lines measured. Measure wraps a bounded width there too, or a line only the slack fits would measure on two lines and draw on one.
const wrapSlack = 0.5

// wrapSlackShift is how far widening a CoreText frame by wrapSlack shifts lines
// horizontally for st's alignment. Subtracting it keeps centered and end-aligned
// lines aligned to the box's actual width while preserving wrapSlack for line
// breaking.
func wrapSlackShift(st driver.TextStyle) float64 {
	switch st.Align {
	case driver.TextAlignCenter:
		return 0.5 * wrapSlack
	case driver.TextAlignJustify:
		return 0
	case driver.TextAlignEnd:
		if !st.RTL {
			return wrapSlack
		}
	default:
		if st.RTL {
			return wrapSlack
		}
	}
	return 0
}
