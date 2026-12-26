package apple

import "github.com/nsgo-dev/nsgo/internal/driver"

// wrapSlack is how much wider than its box Layout wraps a text, so that a box sized to a measured width rounding left a hair short still holds the lines measured. Measure wraps a bounded width there too, or a line only the slack fits would measure on two lines and draw on one.
const wrapSlack = 0.5

// flushOf is where a paragraph of st aligns a line: 0 at the left, 1 at
// the right.
func flushOf(st driver.TextStyle) float64 {
	start, end := 0.0, 1.0
	if st.RTL {
		start, end = 1, 0
	}
	switch st.Align {
	case driver.TextAlignCenter:
		return 0.5
	case driver.TextAlignEnd:
		return end
	}
	return start
}

// A justified frame uses the extra width for spacing, not alignment.
func wrapSlackShift(st driver.TextStyle) float64 {
	if st.Align == driver.TextAlignJustify {
		return 0
	}
	return wrapSlack * flushOf(st)
}
