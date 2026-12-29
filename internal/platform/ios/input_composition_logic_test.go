package ios

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestCompositionOverSelection(t *testing.T) {
	for _, clearFirst := range []bool{false, true} {
		name := "unmark"
		if clearFirst {
			name = "clear and insert"
		}
		t.Run(name, func(t *testing.T) {
			s, err := richeditor.NewSession(richeditor.SessionConfig{
				Extensions: richeditor.StarterKit(richeditor.StarterOptions{
					History: richeditor.HistoryOptions{NewGroupDelay: time.Nanosecond},
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			var ends []string
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return richeditor.View{Editor: s, AutoFocus: true, Label: "Editor",
					Style: core.Style{Width: core.Pt(500), Height: core.Pt(100)},
					OnCompositionChange: func(c core.Composition) {
						if !c.Composing {
							ends = append(ends, s.Text())
						}
					}}
			}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}))
			const fieldID = "role:textbox"
			app.Paste(fieldID, core.PasteEvent{Text: "左右原稿后缀"})
			app.Post(func() {
				st := s.State()
				s.Dispatch(st.Tr().SetSelection(richeditor.TextSelectionAt(st.Doc, 3, 5)))
			})
			app.Settle()
			v := app.Find(fieldID)
			var fs inputState
			fs.ID, fs.Events = v.ID, v.Events
			fs.Dispatch = func(e driver.Event) {
				app.Report(nsgotest.Event{Kind: e.Kind, ID: e.ID, Text: e.Text, Count: e.Count, Finished: e.Finished, Before: e.Before})
			}
			fs.observe("p", "p", nil)
			fs.observe("p in", "p in", nil)
			finish := func() { fs.finish("pin") }
			if !fs.imeReturn(true, finish) {
				t.Fatal("Return reached the keymap with marked text")
			}
			var queued bool
			if clearFirst {
				queued = fs.observe("", "", nil)
				if fs.observe("pin", "", nil) {
					t.Fatal("the same keyboard action queued a second end")
				}
			} else {
				fs.observe("pin", "pin", nil)
				queued = fs.observe("pin", "", nil)
			}
			if !queued || !fs.imeReturn(false, finish) || len(ends) != 0 {
				t.Fatal("the confirming Return escaped its keyboard action")
			}
			finish()
			if fs.imeReturn(false, finish) {
				t.Fatal("the next Return did not reach the keymap")
			}
			const want = "左右pin后缀"
			if s.Text() != want || len(ends) != 1 || ends[0] != want || s.State().Selection.Head() != 6 {
				t.Fatalf("commit = %q at %d, composition ended on %q, want %q at 6", s.Text(), s.State().Selection.Head(), ends, want)
			}
			if got := app.Find(fieldID).Text; got != want {
				t.Fatalf("input holds %q, want %q", got, want)
			}
			app.Report(nsgotest.Event{Kind: nsgotest.EventEditAction, ID: v.ID, Count: uint32(core.EditUndo)})
			if s.Text() != "左右原稿后缀" || s.State().Selection.From() != 3 || s.State().Selection.To() != 5 {
				t.Fatalf("undo = %q at %v", s.Text(), s.State().Selection)
			}
		})
	}
}

func TestIndependentReturnAfterMissedUnmark(t *testing.T) {
	var fs inputState
	var events []driver.EventKind
	fs.Events = 1 << driver.EventCompositionChange
	fs.Dispatch = func(e driver.Event) { events = append(events, e.Kind) }
	fs.observe("pin", "pin", nil)
	events = nil
	if fs.imeReturn(false, func() { fs.finish("拼") }) {
		t.Fatal("stale composition consumed an independent Return")
	}
	if len(events) != 2 || events[0] != driver.EventChangeText || events[1] != driver.EventCompositionChange || fs.Known() != "拼" || fs.Composing() {
		t.Fatalf("events %v, text %q, composing %v", events, fs.Known(), fs.Composing())
	}
}
