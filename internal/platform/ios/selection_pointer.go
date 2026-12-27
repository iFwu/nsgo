//go:build ios

package ios

import (
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/textselect"
)

var classPointerSelection objc.Class

type selectionDrag struct {
	pointerPress
	source *view
	press  driver.Event
	page   driver.Point
	last   time.Duration
}

// UIScrollView delays a view's touchesBegan until after the first moves.
// Take the primary button here so both an area and a custom editor have
// their anchor before a drag, leaving fingers and scroll events to UIKit.
func registerPointerSelection() {
	classPointerSelection = register("NsgoPointerSelection", apple.Class("UIGestureRecognizer"), nil, []objc.MethodDef{
		{Cmd: sel("shouldReceiveEvent:"), Fn: func(_ objc.ID, _ objc.SEL, event objc.ID) bool {
			if objc.Send[int](event, selType) != 0 { // UIEventTypeTouches
				return false
			}
			mods := apple.Modifiers(objc.Send[uint](event, sel("modifierFlags")))
			return selectsWithPointer(objc.Send[uint](event, sel("buttonMask")), mods.Control)
		}},
		{Cmd: sel("touchesBegan:withEvent:"), Fn: selectionBegan},
		{Cmd: sel("touchesMoved:withEvent:"), Fn: selectionMoved},
		{Cmd: sel("touchesEnded:withEvent:"), Fn: func(r objc.ID, _ objc.SEL, touches, _ objc.ID) {
			selectionLifted(r, touches, stateEnded)
		}},
		{Cmd: sel("touchesCancelled:withEvent:"), Fn: func(r objc.ID, _ objc.SEL, _, _ objc.ID) {
			selectionLifted(r, 0, stateCancelled)
		}},
		{Cmd: sel("reset"), Fn: func(r objc.ID, cmd objc.SEL) {
			if v := views[r.Send(selView)]; v != nil {
				v.endSelectionDrag()
			}
			apple.Super(r, cmd)
		}},
		{Cmd: sel("canPreventGestureRecognizer:"), Fn: func(r objc.ID, cmd objc.SEL, other objc.ID) bool {
			return !objc.Send[bool](other, selIsKindOf, classWatcher) &&
				!objc.Send[bool](other, selIsKindOf, classTracker) && apple.SendSuper[bool](r, cmd, other)
		}},
		{Cmd: sel("shouldBeRequiredToFailByGestureRecognizer:"), Fn: func(r objc.ID, cmd objc.SEL, other objc.ID) bool {
			v := views[r.Send(selView)]
			return v != nil && (other == v.longPress || other == v.selTap || gateHoldsBack(r, cmd, other))
		}},
	})
}

func (v *view) setPointerSelection() {
	want := (v.area || v.viewProps().PointerSelection) && !onTV()
	if want && v.selectionPointer == 0 {
		r := objc.ID(classPointerSelection).Send(selAlloc).Send(sel("initWithTarget:action:"), objc.ID(0), objc.SEL(0))
		v.selectionPointer = r
		v.native.Send(sel("addGestureRecognizer:"), r)
		r.Send(selRelease)
	} else if !want && v.selectionPointer != 0 {
		v.endSelectionDrag()
		v.native.Send(sel("removeGestureRecognizer:"), v.selectionPointer)
		v.selectionPointer = 0
	}
}

// A control in the editor keeps its click. In an area a link or button
// keeps it only until it drags. Fields and nested gestures keep both.
func (v *view) selectionHit(touch objc.ID) (source *view, pressable bool) {
	if v.area && outermost(v) != v {
		return nil, false
	}
	for n := touch.Send(selView); n != 0; n = n.Send(selSuperview) {
		p := views[n]
		if p == nil || p.native != n {
			continue
		}
		if source == nil {
			source = p
		}
		if p != v && (p.kind == driver.KindInput || p.kind == driver.KindWeb || p.kind == driver.KindNative || p.pan != 0 ||
			v.area && (p.viewProps().TouchResponder || p.kind == driver.KindImage || p.selectable == driver.SelectableOff)) {
			return nil, false
		}
		if p.pressable() && (p.kind != driver.KindText || driver.PressesAt(p.spans, p.indexAt(objc.Send[apple.CGPoint](touch, selLocationInView, n)))) {
			if !v.area && p != v {
				return nil, false
			}
			pressable = true
		}
		if p == v {
			return source, pressable
		}
	}
	return nil, false
}

func selectionBegan(r objc.ID, _ objc.SEL, touches, event objc.ID) {
	v, touch := views[r.Send(selView)], touches.Send(selAnyObject)
	if v == nil || v.surface.engine == nil || !iosInputAllowed(v.surface.window, event) {
		r.Send(selSetState, stateFailed)
		return
	}
	source, pressable := v.selectionHit(touch)
	if source == nil {
		r.Send(selSetState, stateFailed)
		return
	}
	s := v.surface
	s.keyMatcher.Reset()
	e := v.pointer(driver.EventPressDown, touch, event)
	e.Pointer = driver.PointerMouse
	e.Count = uint32(max(objc.Send[int](touch, sel("tapCount")), 1))
	d := &selectionDrag{source: source, press: e, page: selectionPage(touch, s)}
	v.selectionDrag = d
	if !v.area {
		// The surface tracker sends moves to the editor's responder.
		v.report(e)
	} else {
		if s.selecting == nil || s.selecting.area != v {
			s.clearSelection()
			s.selecting = &selection{area: v}
		}
		sl := s.selecting
		sl.hideMenu()
		sl.list()
		if sl.Len() == 0 {
			r.Send(selSetState, stateFailed)
			return
		}
		sl.pointer = true
		d.start(&sl.model, sl, e.Point, d.page, int(e.Count), e.Modifiers.Shift, pressable)
		sl.show()
		if d.waiting {
			return
		}
		s.viewController().Send(selBecomeFirst)
	}
	r.Send(selSetState, stateBegan)
}

func selectionPage(touch objc.ID, s *surface) driver.Point {
	p := objc.Send[apple.CGPoint](touch, selLocationInView, s.native)
	return driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)}
}

func selectionMoved(r objc.ID, _ objc.SEL, touches, _ objc.ID) {
	v := views[r.Send(selView)]
	if v == nil || v.selectionDrag == nil || !v.area {
		return
	}
	d, s := v.selectionDrag, v.surface
	sl := s.selecting
	if sl == nil || sl.area != v || !sl.pointer {
		return
	}
	touch := touches.Send(selAnyObject)
	page := selectionPage(touch, s)
	if page == d.page || !d.move(page) {
		return
	}
	if objc.Send[int](r, selState) == statePossible {
		s.viewController().Send(selBecomeFirst)
		r.Send(selSetState, stateBegan)
	}
	sl.dragTo(sl.point(touch))
	d.page = page
	if d.last == 0 {
		d.last = s.clock()
		s.startTicking()
	}
}

func selectionLifted(r, touches objc.ID, state int) {
	if v := views[r.Send(selView)]; v != nil {
		if state == stateEnded && v.selectionDrag != nil && v.area {
			selectionMoved(r, 0, touches, 0)
		}
		v.endSelectionDrag()
	}
	if objc.Send[int](r, selState) == statePossible {
		state = stateFailed
	}
	r.Send(selSetState, state)
}

func (v *view) endSelectionDrag() {
	if d := v.selectionDrag; d != nil {
		v.selectionDrag = nil
		if !v.area && v.surface.engine != nil {
			e := d.press
			e.Kind = driver.EventPressUp
			v.report(e)
		}
	}
}

func (sl *selection) dragTo(at driver.Point) {
	sl.list()
	if sl.model.Drag(sl, at) || !sl.sameApplied() {
		sl.show()
	}
}

// Keep the pointer in surface coordinates while scrolling the text under it.
func (s *surface) scrollSelection(now time.Duration) bool {
	sl := s.selecting
	if sl == nil || !sl.pointer {
		return false
	}
	d := sl.area.selectionDrag
	if d == nil || d.last == 0 {
		return false
	}
	tree := textselect.ScrollTree[*view]{
		Parent:   func(v *view) (*view, bool) { p := v.parent(); return p, p != nil },
		Deleted:  func(v *view) bool { return s.viewOf(v.id) != v },
		IsScroll: func(v *view) bool { return v.sc != nil },
		Style:    (*view).viewStyle,
		Config:   func(v *view) *driver.ScrollConfig { return &v.sc.config },
		Offset: func(v *view) driver.Point {
			p := objc.Send[apple.CGPoint](v.native, selContentOffset)
			return driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)}
		},
		ClampOffset: func(v *view, p driver.Point) driver.Point {
			lo, hi := scrollLimits(v.native)
			return driver.Point{X: max(driver.Points(lo.X), min(p.X, driver.Points(hi.X))), Y: max(driver.Points(lo.Y), min(p.Y, driver.Points(hi.Y)))}
		},
		SurfaceBounds: func(v *view) (driver.Bounds, bool) {
			b := objc.Send[apple.CGRect](v.native, selBounds)
			return apple.RectToBounds(objc.Send[apple.CGRect](s.native, sel("convertRect:fromView:"), b, v.native)), true
		},
	}
	v, to := tree.ScrollTarget(d.source, d.page, min(now-d.last, textselect.AutoScrollMaxDelta))
	if v == nil {
		d.last = 0
		return false
	}
	d.last = now
	if n := v.sc.follow.Cancel(); n > 0 {
		v.sc.applied += n
		delete(s.scrollFollows, v)
	}
	v.native.Send(sel("setContentOffset:"), apple.CGPoint{X: float64(to.X), Y: float64(to.Y)})
	at := objc.Send[apple.CGPoint](sl.area.native, sel("convertPoint:fromView:"), apple.CGPoint{X: float64(d.page.X), Y: float64(d.page.Y)}, s.native)
	sl.dragTo(driver.Point{X: driver.Points(at.X), Y: driver.Points(at.Y)})
	return true
}
