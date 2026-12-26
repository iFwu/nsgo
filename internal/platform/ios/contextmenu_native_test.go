//go:build ios && nsgotest

package ios

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// The simulator's digitizer sends fingers. Give the mounted views a
// pointer's button mask and locations, including the release with no mask.
func TestNativeContextClick(t *testing.T) {
	if onTV() {
		t.Skip("iPad pointer")
	}
	var menus []core.ContextMenuEvent
	var presses int
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		press := func(core.PressEvent) { presses++ }
		return core.View{TestID: "area", Selectable: true,
			SelectionActions: []core.SelectionAction{{Name: "quote", Label: "Quote"}},
			Style:            core.Style{Padding: core.All(20)}, Children: []core.Node{
				core.View{TestID: "outer", Style: core.Style{Padding: core.All(8)},
					OnContextMenu: func(e core.ContextMenuEvent) { menus = append(menus, e) },
					Children: []core.Node{core.View{TestID: "child", Style: core.Style{Height: core.Pt(40)},
						OnPressDown: press, OnPressUp: press, OnPress: press}}},
				core.Text{TestID: "text", Content: "Select this"},
			}}
	})
	child, area := app.Find("id:child").ID, app.Find("id:area").ID
	outer := app.Find("id:outer").ID
	var consumed, copyable, automatic, blocked, restored bool
	scriptedMainSync(func() {
		hit := runner.views[child].native
		at := apple.CGPoint{X: 6, Y: 12}
		var buttons, flags uint
		class := register("NsgoContextClickForTest", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: selView, Fn: func(objc.ID, objc.SEL) objc.ID { return hit }},
			{Cmd: selType, Fn: func(objc.ID, objc.SEL) int { return 0 }},
			{Cmd: sel("tapCount"), Fn: func(objc.ID, objc.SEL) int { return 1 }},
			{Cmd: sel("buttonMask"), Fn: func(objc.ID, objc.SEL) uint { return buttons }},
			{Cmd: sel("modifierFlags"), Fn: func(objc.ID, objc.SEL) uint { return flags }},
			{Cmd: selLocationInView, Fn: func(_ objc.ID, _ objc.SEL, dst objc.ID) apple.CGPoint {
				return objc.Send[apple.CGPoint](hit, sel("convertPoint:toView:"), at, dst)
			}},
		})
		click := objc.ID(class).Send(selNew)
		defer click.Send(selRelease)
		touches := objc.ID(apple.Class("NSSet")).Send(sel("setWithObject:"), click)
		for _, buttons = range []uint{2, 1} {
			if buttons == 1 {
				flags = 1 << 18 // UIKeyModifierControl
			}
			if isContextClick(click) {
				runner.contextMenu(click, click)
			}
			hit.Send(sel("touchesBegan:withEvent:"), touches, click)
			buttons, flags = 0, 0
			hit.Send(sel("touchesEnded:withEvent:"), touches, click)
		}
		sl := &selection{area: runner.views[area]}
		// A nested hold wins before the enclosing area's selection timer fires.
		r := sl.area.longPress
		runner.blockNative(runner.views[outer])
		blocked = !objc.Send[bool](r, sel("isEnabled"))
		runner.blockNative(nil)
		restored = objc.Send[bool](r, sel("isEnabled"))
		runner.selecting = sl
		sl.list()
		sl.model.SelectAll(sl)
		hit = sl.texts[0].native
		box := sl.texts[0].rangeRects(0, 6)[0]
		at = apple.CGPoint{X: box.Origin.X + 1, Y: box.Origin.Y + 1}
		buttons, flags = 1, 1<<18
		consumed = runner.contextMenu(click, click) && sl.menu != 0
		copyable = controllerCanPerform(runner.controller, 0, sel("copy:"), 0) && selectEditMenu(0, 0, sl.menu, 0, 0) != 0
		buttons, flags = 2, 0
		automatic = !runner.contextMenu(click, click)
	})
	app.Settle()
	if presses != 0 || len(menus) != 2 || menus[0].Modifiers.Control || !menus[1].Modifiers.Control {
		t.Fatalf("presses = %d, menus = %+v", presses, menus)
	}
	for _, e := range menus {
		if e.Position != (core.Point{X: 14, Y: 20}) || e.PagePosition != (core.Point{X: 34, Y: 40}) {
			t.Errorf("menu position = %v, page = %v", e.Position, e.PagePosition)
		}
	}
	if !blocked || !restored {
		t.Errorf("enclosing word selection blocked during hold = %v, restored on release = %v", blocked, restored)
	}
	if !consumed || !copyable || !automatic {
		t.Errorf("Control-click menu = %v, copy and custom actions = %v, secondary click left to UIKit = %v", consumed, copyable, automatic)
	}
}
