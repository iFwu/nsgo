package nsgotest

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestReturnBelongsToMarkedText(t *testing.T) {
	for _, os := range []core.OS{core.OSIOS, core.OSMacOS} {
		t.Run(string(os), func(t *testing.T) {
			var keys, submits int
			a := Start(t, func(cx *core.Scope) core.Node {
				cx.OnKeyWith("enter", core.KeyOptions{When: core.KeyAlways}, func() { keys++ })
				return core.Input{TestID: "field", OnSubmit: func(string) { submits++ }}
			}, Environment(core.Environment{OS: os}))
			a.Type("field", "draft")
			a.Compose("field", "ni")
			a.Key("enter")
			a.Submit("field")
			if keys != 0 || submits != 0 || !a.Find("field").Focused {
				t.Fatalf("during composition: keys=%d submits=%d focused=%v", keys, submits, a.Find("field").Focused)
			}
			a.Commit("field", "你")
			a.Key("enter")
			if keys != 1 || submits != 0 {
				t.Fatalf("independent Return: keys=%d submits=%d", keys, submits)
			}
		})
	}
}

// A focused input passes Tab and the function keys to the views around it
// that hear keys, nearest first, and keeps the keys it edits with.
func TestInputPassesTabAndFunctionKeysToTheViewsAroundIt(t *testing.T) {
	for _, os := range []driver.OS{driver.OSMacOS, driver.OSWindows, driver.OSLinux, driver.OSWeb} {
		t.Run(string(os), func(t *testing.T) {
			var outer, inner, ups []string
			takeTab := false
			var text string
			a := Start(t, func(cx *core.Scope) core.Node {
				return core.View{
					OnKeyDown: func(e core.KeyEvent) bool { outer = append(outer, e.Key); return false },
					Children: []core.Node{
						core.View{
							OnKeyDown: func(e core.KeyEvent) bool {
								inner = append(inner, e.Key)
								return e.Key == "f6" || e.Key == "tab" && takeTab
							},
							OnKeyUp: func(e core.KeyEvent) { ups = append(ups, e.Key) },
							Children: []core.Node{
								core.Input{TestID: "line", OnChange: func(s string) { text = s }},
								core.Input{TestID: "lines", Multiline: true},
							},
						},
						core.Input{TestID: "after"},
					},
				}
			}, Environment(driver.Environment{OS: os, Idiom: driver.IdiomDesktop}))
			a.Focus("id:line")
			a.Key("a")
			a.Key("f5")
			a.Key("f6")
			if text != "a" || !slices.Equal(inner, []string{"f5", "f6"}) || !slices.Equal(outer, []string{"f5"}) {
				t.Fatalf("text %q, inner heard %q, outer %q; want a, [f5 f6], [f5]", text, inner, outer)
			}
			if !slices.Equal(ups, []string{"f5", "f6"}) {
				t.Fatalf("ups %q, want [f5 f6]", ups)
			}
			takeTab = true
			a.Key("tab")
			if !a.Find("id:line").Focused {
				t.Fatal("a consumed Tab moved the focus")
			}
			takeTab = false
			a.Key("shift+tab")
			if a.Find("id:line").Focused {
				t.Fatal("a Shift+Tab nothing consumed left the focus in the field")
			}
			if want := []string{"f5", "f6", "tab", "tab"}; !slices.Equal(inner, want) {
				t.Fatalf("inner heard %q, want %q", inner, want)
			}
			inner, outer = nil, nil
			a.Focus("id:lines")
			a.Key("f5")
			a.Key("tab")
			if !slices.Equal(inner, []string{"f5"}) {
				t.Fatalf("around a multiline field, heard %q, want only f5", inner)
			}
			inner = nil
			a.Focus("id:line")
			a.Compose("id:line", "ni")
			a.Key("f5")
			if len(inner) != 0 {
				t.Fatalf("during a composition, heard %q", inner)
			}
		})
	}
}
