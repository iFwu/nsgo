//go:build ios && !tvos && nsgotest

package ios

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestRichEditorNativeIMEHistory(t *testing.T) {
	s, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: richeditor.StarterKit(richeditor.StarterOptions{})})
	if err != nil {
		t.Fatal(err)
	}
	empty := s.State()
	type snapshot struct {
		text         string
		anchor, head int
	}
	var doc atomic.Value
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		s.Subscribe(func(st *richeditor.State, _ []*richeditor.Transaction) {
			doc.Store(snapshot{s.Text(), st.Selection.Anchor(), st.Selection.Head()})
		})
		return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(60)}, Children: []core.Node{
			richeditor.View{Editor: s, Label: "Editor", Style: core.Style{Height: core.Pt(200)}},
		}}
	})
	app.Press("id:rich-editor-content")
	field := func(fn func(objc.ID)) {
		t.Helper()
		found := false
		onMainSync(func() {
			for _, v := range runner.views {
				if v != nil && v.input != nil && v.input.focused {
					found = true
					fn(v.input.field)
					return
				}
			}
		})
		if !found {
			t.Fatal("the rich editor lost focus")
		}
	}
	check := func(want snapshot, undo, redo bool) {
		t.Helper()
		app.WaitUntil(5*time.Second, func() bool {
			ready := false
			field(func(f objc.ID) {
				manager := f.Send(sel("undoManager"))
				ready = manager != 0 && objc.Send[bool](manager, sel("canUndo")) == undo && objc.Send[bool](manager, sel("canRedo")) == redo
			})
			return ready && doc.Load() == want
		})
	}
	field(func(f objc.ID) { f.Send(sel("insertText:"), apple.NSString("左右原稿后缀")) })
	check(snapshot{"左右原稿后缀", 7, 7}, true, false)
	app.Post(func() {
		st := s.State()
		s.Dispatch(st.Tr().SetSelection(richeditor.TextSelectionAt(st.Doc, 3, 5)))
	})
	original := snapshot{"左右原稿后缀", 3, 5}
	check(original, true, false)
	app.Compose("role:textbox", "pin")
	field(func(f objc.ID) {
		f.Send(sel("setMarkedText:selectedRange:"), apple.NSString(""), apple.NSRange{})
		f.Send(sel("unmarkText"))
		f.Send(sel("insertText:"), apple.NSString("拼"))
		f.Send(sel("delegate")).Send(sel("textFieldShouldReturn:"), f)
	})
	committed := snapshot{"左右拼后缀", 4, 4}
	check(committed, true, false)
	for _, step := range []struct {
		command    string
		want       snapshot
		undo, redo bool
	}{
		{"undo", original, true, true},
		{"undo", snapshot{"", 1, 1}, false, true},
		{"redo", original, true, true},
		{"redo", committed, true, false},
	} {
		field(func(f objc.ID) { f.Send(sel("undoManager")).Send(sel(step.command)) })
		check(step.want, step.undo, step.redo)
	}
	app.Post(func() { s.UpdateState(empty) })
	check(snapshot{"", 1, 1}, false, false)
}
