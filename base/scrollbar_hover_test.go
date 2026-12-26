package base_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A hidden scrollbar in hover mode takes no presses: with nothing to
// scroll it must not stand between the pointer and what is under it.
func TestHoverScrollbarWithoutContentTakesNoPresses(t *testing.T) {
	var presses string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		fill := core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)}
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, Children: []core.Node{
			core.View{TestID: "under", Style: fill, OnPress: func(core.PressEvent) { presses += "under" }},
			base.Scrollbar{TestID: "bar", Mode: func() base.ScrollbarMode { return base.ScrollbarHover }, Style: fill},
		}}
	}, nsgotest.Size(200, 200), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.PressAt("id:bar", core.Point{X: 100, Y: 100})
	if presses != "under" {
		t.Fatalf("presses = %q, want under", presses)
	}
	if p := app.Find("id:bar").Props.PointerEvents; p != core.PointerEventsNone {
		t.Fatalf("the hidden bar takes pointer input: %v", p)
	}
}

// A hidden hover scrollbar still takes the pointer while its content
// scrolls, so hovering can reveal it.
func TestHoverScrollbarTakesPointerWhenContentScrolls(t *testing.T) {
	scroll := new(core.Ref)
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		fill := core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)}
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, Children: []core.Node{
			core.Scroll{Ref: scroll, Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)},
				Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(1000)}}}},
			base.Scrollbar{TestID: "bar", Scroll: func() *core.Ref { return scroll },
				Mode: func() base.ScrollbarMode { return base.ScrollbarHover }, Style: fill},
		}}
	}, nsgotest.Size(200, 200), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()
	if p := app.Find("id:bar").Props.PointerEvents; p == core.PointerEventsNone {
		t.Fatal("the hover bar takes no pointer input while its content scrolls")
	}
}

func TestHoverScrollbarOnTablet(t *testing.T) {
	scroll := new(core.Ref)
	var taps int
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, Children: []core.Node{
			core.Scroll{Ref: scroll, TestID: "list", Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)},
				Children: []core.Node{core.View{TestID: "row", Style: core.Style{Height: core.Pt(1000)}, OnPress: func(core.PressEvent) { taps++ }}}},
			base.Scrollbar{TestID: "bar", Scroll: func() *core.Ref { return scroll },
				Mode:  func() base.ScrollbarMode { return base.ScrollbarHover },
				Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(16)}},
		}}
	}, nsgotest.Size(200, 200), nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet}))
	app.Settle()
	opacity := func() float32 { return app.Animated("id:bar").Opacity }
	app.PressAt("id:row", core.Point{X: 192, Y: 100})
	if taps != 1 || opacity() != 0 {
		t.Fatalf("hidden track intercepted a press: taps=%d opacity=%v", taps, opacity())
	}
	app.HoverAt("id:bar", core.Point{X: 8, Y: 100})
	if opacity() != 1 {
		t.Fatalf("hover left track at opacity %v", opacity())
	}
	app.DragAt("id:bar", core.Point{X: 8, Y: 10}, core.Point{Y: 60})
	if y := app.Find("id:list").Offset.Y; y <= 0 {
		t.Fatalf("dragging the revealed thumb left the target at %v", y)
	}
	app.HoverOut()
	app.Advance(3 * time.Second)
	if opacity() != 0 {
		t.Fatal("track stayed visible after the pointer left")
	}
}
