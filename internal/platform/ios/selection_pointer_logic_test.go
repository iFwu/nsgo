package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type selectionLines []string

func (l selectionLines) Len() int             { return len(l) }
func (l selectionLines) Content(i int) string { return l[i] }
func (selectionLines) Key(i int) uint64       { return uint64(i + 1) }
func (l selectionLines) Frame(i int) driver.Bounds {
	return driver.Bounds{Origin: driver.Point{Y: driver.Points(i * 20)}, Size: driver.Size{Width: driver.Points(len(l[i]) * 10), Height: 20}}
}
func (selectionLines) OffsetAt(_ int, p driver.Point) int { return int(p.X / 10) }

func TestPointerSelection(t *testing.T) {
	if !selectsWithPointer(1, false) || selectsWithPointer(0, false) || selectsWithPointer(2, false) || selectsWithPointer(1, true) || selectsWithPointer(3, false) {
		t.Fatal("only a primary click without Control selects")
	}
	lines := selectionLines{"quick brown fox", "another line"}
	var m driver.SelectionModel
	var p pointerPress
	start := driver.Point{X: 80, Y: 10}
	press := func(clicks int, shift, link bool) {
		p.start(&m, lines, start, start, clicks, shift, link)
	}
	drag := func(x, y driver.Points) {
		at := driver.Point{X: x, Y: y}
		if p.move(at) {
			m.Drag(lines, at)
		}
	}
	check := func(want string) {
		t.Helper()
		if got := m.Text(lines); got != want {
			t.Fatalf("selected %q, want %q", got, want)
		}
	}
	press(1, false, false)
	drag(90, 10)
	check("o")
	drag(30, 30)
	check("own fox\nano")
	press(1, false, true)
	drag(90, 10)
	check("")
	drag(120, 10)
	check("own ")
	drag(90, 10)
	check("o")
	start.X = 10
	press(1, true, true)
	check("uick br")
	start.X = 80
	press(2, false, true)
	check("brown")
	drag(40, 30)
	check("brown fox\nanother")
	press(3, false, false)
	check(lines[0])
}
