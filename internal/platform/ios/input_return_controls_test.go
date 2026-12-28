//go:build ios && nsgotest

package ios

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type returnEvents struct{ bound, submits, blurs atomic.Int32 }

func startReturnControl(t *testing.T, multiline bool, when core.KeyWhen) (*nsgotest.App, *returnEvents) {
	t.Helper()
	if onTV() {
		t.Skip("the iPhone and iPad software keyboard")
	}
	e := new(returnEvents)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.OnKeyWith("enter", core.KeyOptions{When: when, Repeat: true}, func() { e.bound.Add(1) })
		// The keyboard's own capitalization of the typed text follows the simulator's Auto-Capitalization setting, which these checks are not about.
		return core.Input{TestID: "return", Multiline: multiline, AutoCapitalize: core.AutoCapitalizeNone,
			Style:    core.Style{Width: core.Pt(240), Height: core.Pt(100)},
			OnSubmit: func(string) { e.submits.Add(1) }, OnBlur: func() { e.blurs.Add(1) }}
	})
	app.Type("id:return", "draft")
	return app, e
}

// Native state is read on UIKit's main thread, independently of the test model.
func returnInput() *input {
	for _, v := range runner.views {
		if v != nil && v.input != nil && v.viewProps().TestID == "return" {
			return v.input
		}
	}
	return nil
}

func TestSoftwareReturnAutoKeepsSubmit(t *testing.T) {
	app, e := startReturnControl(t, false, core.KeyAuto)
	app.Key("enter")
	if e.bound.Load() != 0 || e.submits.Load() != 1 || e.blurs.Load() != 1 {
		t.Fatalf("bound=%d submits=%d blurs=%d; want 0,1,1", e.bound.Load(), e.submits.Load(), e.blurs.Load())
	}
}

func TestSoftwareReturnNotEditingKeepsNewline(t *testing.T) {
	app, e := startReturnControl(t, true, core.KeyNotEditing)
	app.Key("enter")
	var text string
	onMainSync(func() { text = returnInput().text() })
	if text != "draft\n" || e.bound.Load() != 0 || e.submits.Load() != 0 || e.blurs.Load() != 0 {
		t.Fatalf("text=%q bound=%d submits=%d blurs=%d; want newline,0,0,0", text, e.bound.Load(), e.submits.Load(), e.blurs.Load())
	}
}

func TestSoftwareReturnCompositionKeepsItsCandidates(t *testing.T) {
	app, e := startReturnControl(t, false, core.KeyAlways)
	app.Compose("id:return", "拼")
	var composing bool
	onMainSync(func() {
		in := returnInput()
		_, composing = in.markedText()
		views[in.field].native.Send(sel("textFieldShouldReturn:"), in.field)
	})
	app.Settle()
	if !composing || e.bound.Load() != 0 || e.submits.Load() != 0 || e.blurs.Load() != 0 {
		t.Fatalf("composing=%v bound=%d submits=%d blurs=%d", composing, e.bound.Load(), e.submits.Load(), e.blurs.Load())
	}
	app.Commit("id:return", "拼")
	app.Key("enter")
	if e.bound.Load() != 1 || e.submits.Load() != 0 || e.blurs.Load() != 0 {
		t.Fatal("Return after composition did not reach only the binding")
	}
}

func TestSoftwareReturnAfterUnmark(t *testing.T) {
	app, e := startReturnControl(t, false, core.KeyAlways)
	app.Compose("id:return", "pin")
	type state struct {
		mode, text, marked, known             string
		focused, responder, composing, ending bool
		bound, submits, blurs                 int32
	}
	read := func() state {
		in := returnInput()
		marked, _ := in.markedText()
		return state{
			mode: apple.GoString(in.field.Send(sel("textInputMode")).Send(sel("primaryLanguage"))),
			text: in.text(), marked: marked, known: in.fs.Known(),
			focused: in.focused, responder: objc.Send[bool](in.field, sel("isFirstResponder")),
			composing: in.fs.Composing(), ending: in.fs.ending,
			bound: e.bound.Load(), submits: e.submits.Load(), blurs: e.blurs.Load(),
		}
	}
	// Keep the unmark and delegate call in the same keyboard action.
	var before, unmarked, delegated, settled, next state
	onMainSync(func() {
		f := returnInput().field
		before = read()
		f.Send(sel("unmarkText"))
		unmarked = read()
		f.Send(sel("delegate")).Send(sel("textFieldShouldReturn:"), f)
		delegated = read()
	})
	app.Settle()
	onMainSync(func() { settled = read() })
	t.Logf("before unmark %#v", before)
	t.Logf("after unmark %#v", unmarked)
	t.Logf("after delegate %#v", delegated)
	t.Logf("settled %#v", settled)
	if before.marked != "pin" || unmarked.marked != "" {
		t.Fatalf("unmark changed marked text from %q to %q, want pin to empty", before.marked, unmarked.marked)
	}
	if settled.bound != 0 || settled.submits != 0 || settled.blurs != 0 {
		t.Fatalf("confirming Return got bound=%d submits=%d blurs=%d, want 0,0,0", settled.bound, settled.submits, settled.blurs)
	}
	app.Key("enter")
	onMainSync(func() { next = read() })
	t.Logf("independent Return %#v", next)
	if next.bound != 1 || next.submits != 0 || next.blurs != 0 {
		t.Fatalf("independent Return got bound=%d submits=%d blurs=%d, want 1,0,0", next.bound, next.submits, next.blurs)
	}
}

func TestSoftwareReturnTextViewKeepsCompositionAndProgrammaticEdits(t *testing.T) {
	app, e := startReturnControl(t, true, core.KeyAlways)
	app.Compose("id:return", "拼")
	var composing, allowed bool
	onMainSync(func() {
		in := returnInput()
		_, composing = in.markedText()
		allowed = in.shouldChange(apple.NSRange{}, "\n")
	})
	app.Settle()
	if !composing || !allowed || e.bound.Load() != 0 {
		t.Fatal("composition newline was intercepted")
	}
	app.Commit("id:return", "拼")
	onMainSync(func() {
		in := returnInput()
		in.applying = true
		in.field.Send(sel("insertText:"), apple.NSString("\n"))
		in.applying = false
	})
	app.Settle()
	if e.bound.Load() != 0 {
		t.Fatal("programmatic newline fired a shortcut")
	}
}

func TestHardwareReturnConfirmsMarkedText(t *testing.T) {
	app, e := startReturnControl(t, false, core.KeyAlways)
	app.Compose("id:return", "pin")
	var before, after, text string
	onMainSync(func() {
		// Stand in for the system input method at the controller's superclass.
		// A synthetic mark has no keyboard candidate that UIKit could accept.
		began := sel("pressesBegan:withEvent:")
		parent := register("NsgoReturnTestResponder", apple.Class("UIResponder"), nil, []objc.MethodDef{
			{Cmd: began, Fn: func(objc.ID, objc.SEL, objc.ID, objc.ID) {
				f := returnInput().field
				f.Send(sel("unmarkText"))
				f.Send(sel("delegate")).Send(sel("textFieldShouldReturn:"), f)
			}},
		})
		controller := register("NsgoReturnTestController", parent, nil, []objc.MethodDef{{Cmd: began, Fn: pressesBegan}})
		press := register("NsgoReturnTestPress", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("key"), Fn: func(self objc.ID, _ objc.SEL) objc.ID { return self }},
			{Cmd: sel("keyCode"), Fn: func(objc.ID, objc.SEL) int { return 40 }},
			{Cmd: sel("modifierFlags"), Fn: func(objc.ID, objc.SEL) uint { return 0 }},
		})
		c, p := objc.ID(controller).Send(selNew), objc.ID(press).Send(selNew)
		defer c.Send(selRelease)
		defer p.Send(selRelease)
		before, _ = returnInput().markedText()
		c.Send(began, objc.ID(apple.Class("NSSet")).Send(sel("setWithObject:"), p), objc.ID(0))
	})
	app.Settle()
	onMainSync(func() {
		after, _ = returnInput().markedText()
		text = returnInput().text()
	})
	if before != "pin" || after != "" || text != "draftpin" || e.bound.Load() != 0 || e.submits.Load() != 0 || e.blurs.Load() != 0 {
		t.Fatalf("confirmation marked=%q -> %q text=%q bound=%d submits=%d blurs=%d", before, after, text, e.bound.Load(), e.submits.Load(), e.blurs.Load())
	}
	app.KeyDown("enter")
	app.KeyUp("enter")
	if e.bound.Load() != 1 || e.submits.Load() != 0 || e.blurs.Load() != 0 {
		t.Fatalf("next Return bound=%d submits=%d blurs=%d, want 1,0,0", e.bound.Load(), e.submits.Load(), e.blurs.Load())
	}
}

func TestHardwareReturnKeepsModifiersAndMatchesOnce(t *testing.T) {
	app, e := startReturnControl(t, false, core.KeyAlways)
	app.KeyDown("enter")
	app.KeyUp("enter")
	if e.bound.Load() != 1 || e.submits.Load() != 0 || e.blurs.Load() != 0 {
		t.Fatalf("hardware Return: bound=%d submits=%d blurs=%d", e.bound.Load(), e.submits.Load(), e.blurs.Load())
	}
	app.Key("ctrl+enter")
	if e.bound.Load() != 1 {
		t.Fatalf("Control+Return matched plain Return: %d", e.bound.Load())
	}
}

func TestSoftwareReturnDeviceFallbackDoesNotLeaveAKeyHeld(t *testing.T) {
	app, e := startReturnControl(t, false, core.KeyAlways)
	var held bool

	for range 2 {
		if err := (&testSurface{s: runner}).keyDevice(runner.window, "enter"); err != nil {
			t.Fatal(err)
		}
		app.Settle()
	}
	app.Advance(650 * time.Millisecond)
	onMainSync(func() { held = runner.held != 0 || runner.heldStop != nil || len(runner.keysHeld) != 0 })
	if e.bound.Load() != 2 || e.submits.Load() != 0 || e.blurs.Load() != 0 || held {
		t.Fatalf("bound=%d submits=%d blurs=%d held=%v", e.bound.Load(), e.submits.Load(), e.blurs.Load(), held)
	}
	var focused bool
	onMainSync(func() { focused = objc.Send[bool](returnInput().field, sel("isFirstResponder")) })
	if !focused {
		t.Fatal("software Return blurred the native editor")
	}
}
