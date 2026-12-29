//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestFieldUndoFollowsEditingSession(t *testing.T) {
	onMain(func() {
		loadAppKit()
		w := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 400, 200), uint(0), uint(2), false)
		w.Send(sel("setReleasedWhenClosed:"), false)
		defer w.Send(selRelease)
		root := w.Send(sel("contentView"))
		s := &surface{window: w, native: root, views: make([]*view, 4), animator: driver.NewAnimator(func(driver.Event) {})}
		defer func() {
			w.Send(selMakeFirstResponer, objc.ID(0))
			for _, v := range s.views {
				if v != nil {
					s.delete(v, false)
				}
			}
		}()
		mount := func(id driver.NodeID, text string, multi bool) *input {
			v := s.create(driver.KindInput, id)
			s.views[id] = v
			root.Send(selAddSubview, v.native)
			v.native.Send(selSetFrame, apple.Rect(0, 0, 320, 40))
			v.configure(&driver.InputConfig{
				Multiline: multi,
				Style:     driver.TextStyle{Font: driver.Font{Size: 14, Weight: 400}, Color: driver.RGB(0)},
				Content:   driver.Bounds{Size: driver.Size{Width: 320, Height: 40}},
			})
			v.input.fs.Dispatch = func(driver.Event) {}
			v.input.value(text, 0)
			v.input.focus()
			return v.input
		}
		check := func(in *input, text string, start, end int, undo, redo bool) {
			t.Helper()
			e := in.editor()
			if e == 0 || w.Send(selFirstResponder) != e {
				t.Fatal("field lost focus")
			}
			u := e.Send(selUndoManager)
			if u == 0 || u == w.Send(selUndoManager) {
				t.Fatal("field has no undo history of its own")
			}
			r, ok := in.selection()
			gotUndo, gotRedo := objc.Send[bool](u, selCanUndo), objc.Send[bool](u, selCanRedo)
			if in.text() != text || !ok || r.Start != start || r.End != end || gotUndo != undo || gotRedo != redo {
				t.Fatalf("got %q %v undo=%v redo=%v, want %q %d..%d undo=%v redo=%v", in.text(), r, gotUndo, gotRedo, text, start, end, undo, redo)
			}
		}
		typeText := func(in *input, text string) {
			in.editor().Send(sel("insertText:replacementRange:"), apple.NSString(text), apple.NSRange{Location: nsNotFound})
		}
		perform := func(in *input, action string) {
			t.Helper()
			if !objc.Send[bool](in.editor(), sel("tryToPerform:with:"), sel(action), objc.ID(0)) {
				t.Fatalf("field did not handle %s", action)
			}
		}

		other := mount(1, "notes", true)
		other.setSelection(driver.TextRange{Start: 5, End: 5})
		other.insertText("!")
		otherUndo := other.editor().Send(selUndoManager)
		if !objc.Send[bool](otherUndo, selCanUndo) {
			t.Fatal("missing undo in text view")
		}

		a := mount(2, "seed", false)
		check(a, "seed", 4, 4, false, false)
		typeText(a, "abc")
		a.value("seedabc", a.fs.Count)
		typeText(a, "def")
		check(a, "seedabcdef", 10, 10, true, false)
		perform(a, "undo:")
		a.value("seed", a.fs.Count)
		check(a, "seed", 4, 4, false, true)
		perform(a, "redo:")
		check(a, "seedabcdef", 10, 10, true, false)

		a.value("0123456789", a.fs.Count)
		check(a, "0123456789", 10, 10, false, false)
		typeText(a, "!")
		check(a, "0123456789!", 11, 11, true, false)
		perform(a, "undo:")
		check(a, "0123456789", 10, 10, false, true)
		perform(a, "redo:")
		check(a, "0123456789!", 11, 11, true, false)

		a.value("next", a.fs.Count)
		check(a, "next", 4, 4, false, false)
		a.setSelection(driver.TextRange{Start: 1, End: 3})
		typeText(a, "XYZ")
		check(a, "nXYZt", 4, 4, true, false)
		perform(a, "undo:")
		check(a, "next", 1, 3, false, true)
		perform(a, "redo:")
		check(a, "nXYZt", 4, 4, true, false)
		perform(a, "undo:")
		check(a, "next", 1, 3, false, true)
		a.value("last", a.fs.Count)
		check(a, "last", 3, 3, false, false)
		typeText(a, "!")
		check(a, "las!t", 4, 4, true, false)

		b := mount(3, "B", false)
		check(b, "B", 1, 1, false, false)
		typeText(b, "2")
		check(b, "B2", 2, 2, true, false)
		perform(b, "undo:")
		check(b, "B", 1, 1, false, true)
		perform(b, "redo:")
		check(b, "B2", 2, 2, true, false)
		a.focus()
		check(a, "las!t", 5, 5, false, false)
		typeText(a, "!")
		check(a, "las!t!", 6, 6, true, false)
		s.delete(s.views[2], false)
		c := mount(2, "new", false)
		check(c, "new", 3, 3, false, false)
		other.focus()
		if b.text() != "B2" || other.text() != "notes!" || other.editor().Send(selUndoManager) != otherUndo || !objc.Send[bool](otherUndo, selCanUndo) {
			t.Fatal("another input's text or undo history changed")
		}
		perform(other, "undo:")
		if other.text() != "notes" || c.text() != "new" {
			t.Fatal("text view did not undo its own edit")
		}
	})
}
