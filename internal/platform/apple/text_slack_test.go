package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWrapSlackShift(t *testing.T) {
	cases := []struct {
		name  string
		align driver.TextAlign
		rtl   bool
		want  float64
	}{
		{"start-ltr", driver.TextAlignStart, false, 0},
		{"start-rtl", driver.TextAlignStart, true, wrapSlack},
		{"center-ltr", driver.TextAlignCenter, false, 0.5 * wrapSlack},
		{"center-rtl", driver.TextAlignCenter, true, 0.5 * wrapSlack},
		{"end-ltr", driver.TextAlignEnd, false, wrapSlack},
		{"end-rtl", driver.TextAlignEnd, true, 0},
		{"justify-ltr", driver.TextAlignJustify, false, 0},
		{"justify-rtl", driver.TextAlignJustify, true, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := wrapSlackShift(driver.TextStyle{Align: tc.align, RTL: tc.rtl})
			if got != tc.want {
				t.Errorf("wrapSlackShift(%v, rtl=%v) = %v, want %v", tc.align, tc.rtl, got, tc.want)
			}
		})
	}
}
