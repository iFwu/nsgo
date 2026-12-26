//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func pointerButtons(event objc.ID) uint {
	if event == 0 || onTV() {
		return 0
	}
	return objc.Send[uint](event, sel("buttonMask"))
}

func isContextClick(event objc.ID) bool {
	buttons := pointerButtons(event)
	return buttons != 0 && contextClick(buttons, apple.Modifiers(objc.Send[uint](event, sel("modifierFlags"))).Control)
}

// The button mask on a recognizer still belongs to the previous event
// when UIKit asks whether it should receive this one.
func receivePrimaryTouch(_ objc.ID, _ objc.SEL, event objc.ID) bool {
	return !isContextClick(event)
}

// contextMenu routes the click before a scroll view delays delivery to
// the pressed view. A pressable child need not own its context menu.
func (s *surface) contextMenu(touch, event objc.ID) bool {
	sl := s.selecting
	hit := touch.Send(selView)
	for n := hit; n != 0 && n != s.native; n = n.Send(selSuperview) {
		v := views[n]
		if v == nil || v.native != n {
			continue
		}
		if v.surface != s || v.kind == driver.KindInput || v.kind == driver.KindWeb || v.kind == driver.KindNative {
			return false // UIKit and hosted controls have their own menus.
		}
		if v.events.Has(driver.EventContextMenu) {
			ev := v.pointer(driver.EventContextMenu, touch, event)
			if v.kind == driver.KindText {
				ev.Index = v.indexAt(objc.Send[apple.CGPoint](touch, selLocationInView, n))
				if !driver.ContextMenuAt(v.spans, ev.Index) {
					continue
				}
			}
			if sl != nil {
				sl.hideMenu()
			}
			v.report(ev)
			return true
		}
		if v.kind == driver.KindModal {
			break
		}
	}
	if sl == nil || sl.model.IsEmpty() || !objc.Send[bool](hit, selIsDescendant, sl.area.native) {
		return false
	}
	sl.list()
	if sl.onSelection(sl.point(touch)) {
		// An installed UIEditMenuInteraction presents its own secondary
		// click menu. Control-click and a first menu need an explicit show.
		if sl.menu != 0 && pointerButtons(event)&buttonSecondary != 0 {
			return false
		}
		sl.showMenu()
	}
	return true
}
