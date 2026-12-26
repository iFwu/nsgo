//go:build ios && nsgotest

package ios

import (
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// The simulator's digitizer sends fingers. Supply the recognizer a pointer
// over mounted text, including the last location with no buttons down.
func TestNativePointerSelection(t *testing.T) {
	if onTV() {
		t.Skip("iPad pointer")
	}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{core.Scroll{TestID: "port", Style: core.Style{Height: core.Pt(100)}, Children: []core.Node{
			core.View{TestID: "area", Selectable: true, Children: []core.Node{
				core.Text{TestID: "body", Content: strings.Repeat("quick brown fox\n", 50)},
			}},
		}}}}
	})
	area, body, port := app.Find("id:area").ID, app.Find("id:body").ID, app.Find("id:port").ID
	var word string
	var copyable, scrolled, stopped, handles bool
	scriptedMainSync(func() {
		v, text, scroll := runner.views[area], runner.views[body], runner.views[port]
		r := v.selectionPointer
		box := text.rangeRects(6, 11)[0]
		at := apple.CGPoint{X: box.Origin.X + box.Size.Width/2, Y: box.Origin.Y + box.Size.Height/2}
		buttons := uint(1)
		class := register("NsgoSelectionClickForTest", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: selView, Fn: func(objc.ID, objc.SEL) objc.ID { return text.native }},
			{Cmd: selType, Fn: func(objc.ID, objc.SEL) int { return 0 }},
			{Cmd: sel("tapCount"), Fn: func(objc.ID, objc.SEL) int { return 2 }},
			{Cmd: sel("buttonMask"), Fn: func(objc.ID, objc.SEL) uint { return buttons }},
			{Cmd: sel("modifierFlags"), Fn: func(objc.ID, objc.SEL) uint { return 0 }},
			{Cmd: selLocationInView, Fn: func(_ objc.ID, _ objc.SEL, dst objc.ID) apple.CGPoint {
				return objc.Send[apple.CGPoint](text.native, sel("convertPoint:toView:"), at, dst)
			}},
		})
		click := objc.ID(class).Send(selNew)
		defer click.Send(selRelease)
		touches := objc.ID(apple.Class("NSSet")).Send(sel("setWithObject:"), click)
		if !objc.Send[bool](r, sel("shouldReceiveEvent:"), click) {
			return
		}
		r.Send(sel("touchesBegan:withEvent:"), touches, click)
		sl := runner.selecting
		if sl == nil {
			return
		}
		word = sl.model.Text(sl)
		copyable = controllerCanPerform(runner.controller, 0, sel("copy:"), 0)
		at.Y = 99
		r.Send(sel("touchesMoved:withEvent:"), touches, click)
		before := sl.model.Text(sl)
		scrolled = runner.scrollSelection(runner.clock()+32*time.Millisecond) && objc.Send[apple.CGPoint](scroll.native, selContentOffset).Y > 0 && len(sl.model.Text(sl)) > len(before)
		buttons = 0
		r.Send(sel("touchesEnded:withEvent:"), touches, click)
		handles = sl.handles != [2]objc.ID{} || sl.menu != 0
		stopped = !runner.scrollSelection(runner.clock() + 64*time.Millisecond)
	})
	if word != "brown" || !copyable || !scrolled || !stopped || handles {
		t.Fatalf("word=%q copyable=%v scrolled=%v stopped=%v handles or menu=%v", word, copyable, scrolled, stopped, handles)
	}
}
