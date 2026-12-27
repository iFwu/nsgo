//go:build ios && nsgotest

package ios

import (
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// HudStopsWithSurfaceForTest shows a performance HUD over a surface of its own, closes the surface and reports whether the HUD stopped sampling, left the traces and let its panel go.
func HudStopsWithSurfaceForTest() (stopped, forgotten, removed bool) {
	onMainSync(func() {
		s := newSurface(nil, Options{})
		s.native = objc.ID(apple.Class("UIView")).Send(selAlloc).Send(sel("initWithFrame:"), apple.Rect(0, 0, 200, 100))
		defer s.native.Send(selRelease)
		s.perf = engine.NewPerfMonitor()
		s.hud = newHud(s, s.perf)
		h := s.hud
		h.panel.Send(sel("retain"))
		defer h.panel.Send(selRelease)
		s.close()
		select {
		case <-h.done:
			stopped = s.hud == nil && s.perf == nil
		default:
		}
		_, kept := perfTraces[h.trace]
		forgotten = !kept
		removed = h.panel.Send(sel("superview")) == 0
	})
	return stopped, forgotten, removed
}

// TabletScrollHudForTest measures the native labels after a short drag.
func TabletScrollHudForTest() (head, timing, details string, fits bool) {
	onMainSync(func() {
		s := newSurface(nil, Options{})
		s.env.Idiom = driver.IdiomTablet
		s.native = objc.ID(apple.Class("UIView")).Send(selAlloc).Send(sel("initWithFrame:"), apple.Rect(0, 0, 320, 640))
		defer s.native.Send(selRelease)
		defer s.close()
		s.perf = engine.NewPerfMonitor()
		s.hud = newHud(s, s.perf)
		h := s.hud
		v := s.create(driver.KindScroll, 1)
		s.views = []*view{nil, v}
		v.native.Send(selSetFrame, apple.Rect(0, 0, 320, 640))
		v.native.Send(sel("setContentSize:"), apple.CGSize{Width: 320, Height: 2000})
		start := time.Now()
		h.scroll.tick(start)
		scrollWillDrag(v.native, 0, v.native)
		v.native.Send(sel("setContentOffset:"), apple.CGPoint{Y: 20})
		scrollDidEndDrag(v.native, 0, v.native, false)
		h.scroll.tick(start.Add(time.Second / 120))
		h.update()
		head = apple.GoString(h.headline.Send(sel("text")))
		timing = apple.GoString(h.timing.Send(sel("text")))
		details = apple.GoString(h.label.Send(sel("text")))
		panel := objc.Send[apple.CGRect](h.panel, selBounds)
		var bottom float64
		for _, part := range []objc.ID{h.headline, h.timing, h.trace, h.label} {
			frame := objc.Send[apple.CGRect](part, sel("frame"))
			if frame.Origin.Y < bottom || frame.Origin.X+frame.Size.Width > panel.Size.Width {
				return
			}
			if part != h.trace {
				fit := objc.Send[apple.CGSize](part, sel("sizeThatFits:"), apple.CGSize{Width: 1e4, Height: 1e4})
				if fit.Width > frame.Size.Width || fit.Height > frame.Size.Height {
					return
				}
			}
			bottom = frame.Origin.Y + frame.Size.Height
		}
		fits = bottom <= panel.Size.Height && !objc.Send[bool](h.panel, sel("isUserInteractionEnabled"))
	})
	return
}
