package richeditor

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestWordDragKeepsTheInitialWord(t *testing.T) {
	s, err := NewSession(SessionConfig{Extensions: StarterKit(StarterOptions{}), Markdown: "foo:bar baz\n"})
	if err != nil {
		t.Fatal(err)
	}
	var ref Ref
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return View{Editor: s, Ref: &ref, Style: core.Style{Width: core.Pt(500), Height: core.Pt(300)}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()
	point := func(pos int, dx float64) core.Point {
		t.Helper()
		c, ok := s.CoordsAtPos(pos)
		if !ok {
			t.Fatalf("no coords at %d", pos)
		}
		return core.Point{X: core.Points(c.X + dx), Y: core.Points(c.Y + c.Height/2)}
	}
	checkSelection := func(want string) {
		t.Helper()
		st := s.State()
		if got := st.Doc.TextBetween(st.Selection.From(), st.Selection.To(), "\n", ""); got != want {
			t.Fatalf("selected %q, want %q", got, want)
		}
	}
	bar, colon := point(7, 1), point(5, -1)
	ref.v.pressDown(bar, 2, core.Modifiers{})
	checkSelection("bar")
	ref.v.extendTo(colon)
	checkSelection(":bar")
	ref.v.extendTo(bar)
	checkSelection("bar")
}

func TestSinkViewKeepsVisibleCaretColor(t *testing.T) {
	accent := core.RGB(0x4e5397)
	customCaret := core.RGB(0x1f6feb)

	newTheme := func(a core.Color) *core.Theme {
		th := core.DefaultTheme().Clone()
		th.Light.Accent = a
		th.Dark.Accent = a
		return th
	}

	findSink := func(t *testing.T, app *nsgotest.App) *nsgotest.View {
		t.Helper()
		parent := app.Find("id:rich-editor-scroll").Parent
		for _, ch := range parent.Children {
			if ch.Kind == nsgotest.KindInput {
				return ch
			}
		}
		t.Fatal("missing hidden sink input")
		return nil
	}

	t.Run("falls back to theme accent without custom caret style", func(t *testing.T) {
		s, err := NewSession(SessionConfig{Extensions: StarterKit(StarterOptions{}), Markdown: "hello\n"})
		if err != nil {
			t.Fatal(err)
		}
		nextAccent := core.RGB(0x306bb7)
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			cx.SetTheme(newTheme(accent))
			return core.View{Children: []core.Node{
				View{Editor: s, Label: "Composer", Style: core.Style{Width: core.Pt(300), Height: core.Pt(100)}},
				core.View{TestID: "swap", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20)}, OnPress: func(core.PressEvent) {
					cx.SetTheme(newTheme(nextAccent))
				}},
			}}
		}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}))
		app.Settle()

		sink := findSink(t, app)
		if !sink.Input.HideCaret {
			t.Fatal("expected sink HideCaret=true")
		}
		if sink.Input.SelectionColor != core.RGBA(0xffffff, 0) {
			t.Fatalf("sink SelectionColor = %08x, want transparent %08x", uint32(sink.Input.SelectionColor), uint32(core.RGBA(0xffffff, 0)))
		}
		if got := sink.Input.Caret(); got != accent {
			t.Fatalf("sink Caret() = %08x, want theme accent %08x", uint32(got), uint32(accent))
		}

		app.Press("id:swap")
		app.Settle()
		sink = findSink(t, app)
		if got := sink.Input.Caret(); got != nextAccent {
			t.Fatalf("after theme change, sink Caret() = %08x, want %08x", uint32(got), uint32(nextAccent))
		}
	})

	t.Run("uses explicit Caret background when visible", func(t *testing.T) {
		s, err := NewSession(SessionConfig{Extensions: StarterKit(StarterOptions{}), Markdown: "hello\n"})
		if err != nil {
			t.Fatal(err)
		}
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			cx.SetTheme(newTheme(accent))
			return View{
				Editor: s,
				Label:  "Composer",
				Styles: Styles{Caret: core.Style{Background: customCaret}},
				Style:  core.Style{Width: core.Pt(300), Height: core.Pt(100)},
			}
		}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}))
		app.Settle()

		sink := findSink(t, app)
		if got := sink.Input.Caret(); got != customCaret {
			t.Fatalf("sink Caret() = %08x, want custom caret %08x", uint32(got), uint32(customCaret))
		}
	})
}
