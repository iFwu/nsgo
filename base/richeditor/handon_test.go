package richeditor

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDynamicRebuildReplacesHiddenSink(t *testing.T) {
	newSplitSession := func(t *testing.T) *Session {
		t.Helper()
		exts := append(StarterKit(StarterOptions{}), Extension{
			Name: "testSplit",
			Keys: func(*Schema) map[string]Command {
				return map[string]Command{"Shift-Enter": SplitBlock}
			},
		})
		s, err := NewSession(SessionConfig{Extensions: exts})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	docLines := func(s *Session) string {
		doc := s.State().Doc
		lines := make([]string, doc.ChildCount())
		for i := range doc.ChildCount() {
			lines[i] = doc.Child(i).TextContent()
		}
		return strings.Join(lines, "\n")
	}

	t.Run("switch_A_to_B_to_A_and_no_composition_carryover", func(t *testing.T) {
		sA := newSplitSession(t)
		sB := newSplitSession(t)
		var (
			active       *core.Signal[string]
			aFocusCount  int
			bFocusCount  int
			aCompUpdates []core.Composition
			bCompUpdates []core.Composition
		)

		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			active = core.NewSignal(cx, "A")
			return core.Dynamic(func(*core.Scope) core.Node {
				if active.Get() == "A" {
					return View{
						Editor:              sA,
						TestID:              "ed",
						AutoFocus:           true,
						OnFocus:             func() { aFocusCount++ },
						OnCompositionChange: func(c core.Composition) { aCompUpdates = append(aCompUpdates, c) },
						Style:               core.Style{Width: core.Pt(320), Height: core.Pt(160)},
					}
				}
				return View{
					Editor:              sB,
					TestID:              "ed",
					AutoFocus:           true,
					OnFocus:             func() { bFocusCount++ },
					OnCompositionChange: func(c core.Composition) { bCompUpdates = append(bCompUpdates, c) },
					Style:               core.Style{Width: core.Pt(320), Height: core.Pt(160)},
				}
			})
		}, nsgotest.Size(360, 200), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

		app.Focus("id:ed >> role:textbox")
		aSinkID := app.Find("id:ed >> role:textbox").ID
		app.Type("id:ed", "a1")
		app.Compose("id:ed >> role:textbox", "ni")
		if len(aCompUpdates) == 0 || !aCompUpdates[len(aCompUpdates)-1].Composing {
			t.Fatalf("expected active composition on A before switch, got %+v", aCompUpdates)
		}

		// Switch A -> B: A ends composition cleanly, B gets a fresh sink, focuses, and handles Shift+Enter.
		app.Post(func() { active.Set("B") })
		app.Settle()

		if aCompUpdates[len(aCompUpdates)-1].Composing {
			t.Fatalf("A composition stayed active after unmount: %+v", aCompUpdates)
		}
		if len(bCompUpdates) != 0 {
			t.Fatalf("B inherited composition updates on switch: %+v", bCompUpdates)
		}
		bSinkID := app.Find("id:ed >> role:textbox").ID
		if bSinkID == aSinkID {
			t.Fatalf("B reused A's hidden sink ID %d", aSinkID)
		}
		if bFocusCount == 0 {
			t.Fatalf("B did not receive OnFocus after Dynamic switch")
		}
		if !app.Exists("id:rich-editor-caret") {
			t.Fatal("B caret missing after Dynamic switch")
		}

		app.Type("id:ed", "b1")
		app.Key("shift+enter")
		app.Type("id:ed", "b2")
		app.Key("shift+enter")
		app.Type("id:ed", "b3")
		if got := docLines(sB); got != "b1\nb2\nb3" {
			t.Fatalf("B lines = %q, want %q", got, "b1\nb2\nb3")
		}
		if got := docLines(sA); got != "a1" {
			t.Fatalf("A lines polluted by B typing: %q", got)
		}

		// Switch B -> A: A gets a fresh sink, re-focuses, and handles Shift+Enter.
		prevAFocus := aFocusCount
		app.Post(func() { active.Set("A") })
		app.Settle()
		a2SinkID := app.Find("id:ed >> role:textbox").ID
		if a2SinkID == bSinkID {
			t.Fatalf("A reused B's hidden sink ID %d", bSinkID)
		}
		if aFocusCount <= prevAFocus {
			t.Fatalf("A did not receive OnFocus after returning from B (%d -> %d)", prevAFocus, aFocusCount)
		}
		if !app.Exists("id:rich-editor-caret") {
			t.Fatal("A caret missing after returning from B")
		}
		app.Key("shift+enter")
		app.Type("id:ed", "a2")
		if got := docLines(sA); got != "a1\na2" {
			t.Fatalf("A lines after return = %q, want %q", got, "a1\na2")
		}
	})

	t.Run("same_session_remount_replaces_sink", func(t *testing.T) {
		s := newSplitSession(t)
		var (
			gen        *core.Signal[int]
			focusCount int
		)

		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			gen = core.NewSignal(cx, 0)
			return core.Dynamic(func(*core.Scope) core.Node {
				_ = gen.Get()
				return View{
					Editor:    s,
					TestID:    "ed",
					AutoFocus: true,
					OnFocus:   func() { focusCount++ },
					Style:     core.Style{Width: core.Pt(320), Height: core.Pt(160)},
				}
			})
		}, nsgotest.Size(360, 200), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

		app.Focus("id:ed >> role:textbox")
		oldID := app.Find("id:ed >> role:textbox").ID
		app.Type("id:ed", "hello")
		beforeFocus := focusCount

		app.Post(func() { gen.Set(1) })
		app.Settle()

		newID := app.Find("id:ed >> role:textbox").ID
		if newID == oldID {
			t.Fatalf("remount reused hidden sink ID %d", oldID)
		}
		if focusCount <= beforeFocus {
			t.Fatalf("remount did not fire OnFocus (%d -> %d)", beforeFocus, focusCount)
		}
		if !app.Exists("id:rich-editor-caret") {
			t.Fatal("caret missing after remount")
		}
		app.Key("shift+enter")
		app.Type("id:ed", "world")
		if got := docLines(s); got != "hello\nworld" {
			t.Fatalf("lines after remount = %q, want %q", got, "hello\nworld")
		}
	})
}
