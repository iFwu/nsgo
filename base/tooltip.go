package base

import (
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// Tooltip shows a hint beside its trigger while the pointer rests on it,
// at once when the keyboard moves focus onto or inside it (Tab, an arrow,
// a shortcut, the app's Focus after a key), or while the app opens it.
// A hint shown by focus hides when focus leaves or Escape is pressed.
// A press that focuses the trigger leaves it to the pointer, as
// focus-visible: does. A View's Tooltip is the shorter form, with the
// defaults. Neither takes the pointer.
type Tooltip struct {
	Open         func() bool
	DefaultOpen  bool
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()

	// Placement defaults to above the trigger.
	Placement core.Placement
	Align     core.Align
	// Offset and Margin are 4 when 0.
	Offset, Margin core.Points
	// Delay before it opens on hover; half a second when 0.
	Delay    time.Duration
	Disabled bool

	Class          string // the trigger's
	Style          core.Style
	StyleFunc      func() core.Style
	PopupClass     string
	PopupStyle     core.Style
	PopupStyleFunc func() core.Style
	// StartingStyle and EndingStyle are the popup's, as Popover's.
	StartingClass string
	StartingStyle core.Style
	EndingClass   string
	EndingStyle   core.Style
	Trigger       core.Node
	Children      []core.Node
	TestID        string
}

// Render implements core.Node.
func (t Tooltip) Render(cx *core.Scope) core.Node {
	hint := t
	hint.Class, hint.Style, hint.StyleFunc, hint.TestID, hint.Trigger = "", core.Style{}, nil, "", nil
	return core.View{Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc, TestID: t.TestID,
		Tooltip: hint, Children: []core.Node{t.Trigger}}
}

// Hint implements core.HintTooltip: given as a view's Tooltip, the
// tooltip shows against that view, Trigger left out.
func (t Tooltip) Hint(cx *core.Scope, anchor *core.Ref) (core.Node, func(core.HintChange)) {
	st := newPopup(cx, t.Open, t.DefaultOpen && !t.Disabled, t.OnOpenChange, t.OnOpen, t.OnClose)
	if t.Disabled {
		// A disabled tooltip never shows.
		st.open = func() bool { return false }
	}
	m := newPopupMotion(cx, st.open, parts.Part{Class: t.StartingClass, Style: t.StartingStyle},
		parts.Part{Class: t.EndingClass, Style: t.EndingStyle})
	st.lifecycle(cx, m.shown.Get)
	delay := t.Delay
	if delay == 0 {
		delay = 500 * time.Millisecond
	}
	place := t.Placement
	if place == core.PlaceDefault {
		place = core.PlaceTop
	}
	offset, margin := t.Offset, t.Margin
	if offset == 0 {
		offset = 4
	}
	if margin == 0 {
		margin = 4
	}
	var stop func() bool
	hovered, focused := false, core.NewSignal(cx, false)
	change := func(c core.HintChange) {
		if stop != nil {
			stop()
			stop = nil
		}
		switch c {
		case core.HintHover:
			hovered = true
			if !t.Disabled && !focused.GetUntracked() {
				stop = cx.AfterFunc(delay, func() { stop = nil; st.set(true, ReasonHover) })
			}
		case core.HintLeave:
			hovered = false
			if !focused.GetUntracked() {
				st.set(false, ReasonHover)
			}
		case core.HintFocus:
			focused.Set(true)
			if !t.Disabled {
				st.set(true, ReasonFocus)
			}
		case core.HintBlur:
			focused.Set(false)
			if !hovered {
				st.set(false, ReasonFocus)
			}
		}
	}
	// An element's tooltip has no trigger of its own: Class and Style
	// style the popup, under PopupClass and PopupStyle.
	class, style, fn := parts.JoinClasses(t.Class, t.PopupClass), t.Style.Merge(t.PopupStyle), t.PopupStyleFunc
	if t.StyleFunc != nil {
		fn = func() core.Style {
			s := t.StyleFunc()
			if t.PopupStyleFunc != nil {
				s = s.Merge(t.PopupStyleFunc())
			}
			return s
		}
	}
	bubble := m.overlay(core.Overlay{Anchor: anchor, Placement: place, Align: t.Align, Offset: offset, Margin: margin,
		Children: t.Children, PointerEvents: core.PointerEventsNone}, parts.Of(class, style, fn))
	// The closed bubble stays mounted, hidden, so its text describes the trigger. It waits in its starting part, as a newly mounted popup starts: showing it then changes its display alone, and its transition runs from the starting style rather than from the shown or ending one.
	look, phase := bubble.StyleFunc, bubble.ClassFunc
	bubble.StyleFunc = func() core.Style {
		s := look()
		if !m.shown.Get() {
			s = s.Merge(m.starting.Style)
			s.Display = core.DisplayNone
		}
		return s
	}
	bubble.ClassFunc = func() string {
		if !m.shown.Get() {
			return m.startingClass
		}
		return phase()
	}
	var shown core.Node = bubble
	if t.Disabled {
		// A disabled tooltip never shows, so it describes nothing either: assistive technology hears what sighted users see.
		shown = nil
	}
	return core.Group{
		shown,
		// Escape hides what the keyboard's focus shows (WAI-ARIA's
		// tooltip pattern), while it shows.
		core.Show{When: func() bool { return st.open() && focused.Get() }, Then: func(cx *core.Scope) core.Node {
			cx.OnKey("escape", func() {
				focused.Set(false)
				st.set(false, ReasonCancel)
			})
			return nil
		}},
	}, change
}
