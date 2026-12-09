//go:build darwin && !ios

package macos

import (
	"strings"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestScrolledOutCanvasReleasesItsContentsAndDrawsAgain(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2
		s.EnableCanvas()
		scroll := s.create(driver.KindScroll, 1)
		v := s.create(driver.KindCanvas, 2)
		s.views, s.root = []*view{nil, scroll, v}, 1
		defer s.delete(scroll, false)
		defer s.delete(v, false)
		v.up = scroll
		scroll.childHost().Send(selAddSubview, v.native)
		scroll.frame.Size = driver.Size{Width: 40, Height: 40}
		v.frame.Size = driver.Size{Width: 20, Height: 20}
		canvases.Load().apply(s, v, driver.NewDrawing(nil).FillRect(0, 0, 20, 20))
		layer := v.contentLayer
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("the visible canvas did not draw")
		}

		scroll.sc.at.Y = 40
		s.revisit()
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("the offscreen canvas kept its backing store")
		}
		v.frame.Size.Height = 25
		v.sizeContent()
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("resizing redrew an offscreen canvas")
		}

		scroll.sc.at.Y = 0
		s.revisit()
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("the canvas did not redraw on returning to the viewport")
		}
	})
}

func TestTextContentLayerUsesRGBA8Format(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2

		v := s.create(driver.KindText, 1)
		s.views, s.root = []*view{nil, v}, 1
		defer s.delete(v, false)
		prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{
			Text:  "rgba8 text",
			Style: driver.TextStyle{Font: driver.Font{Size: 14}, Color: driver.RGB(0)},
		})
		size := prepared.Measure(driver.Auto)
		v.layout = prepared.Layout(size).(*apple.Layout)
		prepared.Release()
		v.box = driver.Bounds{Size: size}
		v.frame.Size = size
		v.display()
		got := apple.GoString(v.contentLayer.Send(sel("contentsFormat")))
		want := apple.GoString(apple.Global("/System/Library/Frameworks/QuartzCore.framework/QuartzCore", "kCAContentsFormatRGBA8Uint"))
		if want == "" || got != want {
			t.Fatalf("text contentLayer contentsFormat = %q, want %q", got, want)
		}
	})
}

func TestLargeTextClipsBackingStoreAndFollowsScroll(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2

		scroll := s.create(driver.KindScroll, 1)
		v := s.create(driver.KindText, 2)
		s.views, s.root = []*view{nil, scroll, v}, 1
		defer s.delete(scroll, false)
		defer s.delete(v, false)
		v.up = scroll
		scroll.childHost().Send(selAddSubview, v.native)
		scroll.frame.Size = driver.Size{Width: 680, Height: 320}

		longLine := strings.Repeat("abcdefghij", 90)
		text := strings.Repeat(longLine+"\n", 45)
		prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{
			Text:  text,
			Style: driver.TextStyle{Font: driver.Font{Family: driver.FontMonospace, Size: 12}, Color: driver.RGB(0)},
		})
		size := prepared.Measure(driver.Auto)
		v.layout = prepared.Layout(size).(*apple.Layout)
		prepared.Release()
		v.box = driver.Bounds{Size: size}
		v.frame.Size = size
		if !apple.NeedsClippedContent(driver.Bounds{Size: size}, 2) {
			t.Fatalf("test fixture size %+v did not exceed clipping threshold", size)
		}

		v.display()
		layer := v.contentLayer
		layer.Send(sel("displayIfNeeded"))
		if !v.clippedContent {
			t.Fatal("oversized text view did not enter clippedContent mode")
		}
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("clipped large text did not draw")
		}
		f0 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f0.Size.Width >= float64(size.Width) || f0.Size.Width > 680+apple.TextContentClipMargin+2 {
			t.Fatalf("initial clipped width = %v (full %v)", f0.Size.Width, size.Width)
		}

		// Scroll within the 128pt margin: frame and display stay untouched.
		scroll.sc.at.X = 60
		s.revisit()
		if objc.Send[bool](layer, sel("needsDisplay")) {
			t.Fatal("within-margin scroll dirtied clipped text layer")
		}
		if f1 := objc.Send[apple.CGRect](layer, sel("frame")); f1 != f0 {
			t.Fatalf("within-margin scroll moved frame from %+v to %+v", f0, f1)
		}

		// Scroll past the margin: layer shifts to cover the new visible slice and redraws.
		scroll.sc.at.X = 1000
		s.revisit()
		f2 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f2.Origin.X > 1000 || f2.Origin.X+f2.Size.Width < 1680 {
			t.Fatalf("scrolled clipped frame %+v does not cover [1000, 1680]", f2)
		}
		if !objc.Send[bool](layer, sel("needsDisplay")) {
			t.Fatal("crossing clip margin did not schedule redraw")
		}
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("shifted clipped text did not draw")
		}

		// Scroll offscreen: backing store is discarded.
		scroll.sc.at.Y = size.Height + 200
		s.revisit()
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("offscreen clipped text kept its backing store")
		}

		// Return onscreen at a different horizontal offset: immediately targets new slice.
		scroll.sc.at = driver.Point{X: 2000, Y: 0}
		s.revisit()
		f3 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f3.Origin.X > 2000 || f3.Origin.X+f3.Size.Width < 2680 {
			t.Fatalf("returned clipped frame %+v does not cover [2000, 2680]", f3)
		}
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("returned clipped text did not draw")
		}
	})
}
