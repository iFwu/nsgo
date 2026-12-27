package ios

import (
	"fmt"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// scrollMeter lives on the main thread. Only the most recent drag
// and its glide own the reading, independent of the engine's dirty frames.
type scrollMeter struct {
	native, handed        scrollMotion
	source                driver.NodeID // pan driving the handed-off view, zero during a UIKit animation
	decelerating, pending bool
	last                  time.Time
	window                []scrollInterval
	span, longest         time.Duration
	moves                 int
}

type scrollInterval struct {
	gap   time.Duration
	moved bool
}

type scrollMotion struct {
	view     driver.NodeID
	from, at driver.Point
}

func (m *scrollMeter) begin(view driver.NodeID, at driver.Point) {
	*m = scrollMeter{native: scrollMotion{view, at, at}, last: m.last, window: m.window[:0]}
}

func (m *scrollMeter) beginTarget(source, target driver.NodeID, at driver.Point) {
	*m = scrollMeter{handed: scrollMotion{target, at, at}, source: source, last: m.last, window: m.window[:0]}
}

// A nested pan can move both views in one interval and return to the
// inner one. Keep both baselines until their respective motions end.
func (m *scrollMeter) join(inner, outer driver.NodeID, at driver.Point) {
	if m.native.view == inner {
		m.handed = scrollMotion{outer, at, at}
		m.source = inner
	}
}

func (m *scrollMeter) active() bool {
	return m.native.view != 0 || m.handed.view != 0
}

func (m *scrollMeter) moved() bool {
	return m.native.at != m.native.from || m.handed.at != m.handed.from
}

func (m *scrollMeter) offset(view driver.NodeID, at driver.Point, mounting bool) {
	var motion *scrollMotion
	switch view {
	case m.native.view:
		motion = &m.native
	case m.handed.view:
		motion = &m.handed
	default:
		return
	}
	// A layout correction moves the origin, not the finger.
	if mounting {
		motion.from.X += at.X - motion.at.X
		motion.from.Y += at.Y - motion.at.Y
	}
	motion.at = at
}

func (m *scrollMeter) lifted(view driver.NodeID, decelerate bool) {
	if m.native.view != view {
		return
	}
	if decelerate {
		m.decelerating = true
	} else {
		m.end(view)
	}
}

// Once UIKit takes over, only scrollViewDidEndScrollingAnimation ends
// the handoff, even if the source of the pan has gone away.
func (m *scrollMeter) animateHand(source, view driver.NodeID) {
	if m.source == source && m.handed.view == view {
		m.source = 0
	}
}

func (m *scrollMeter) endHand(source, view driver.NodeID) {
	if m.source == source && m.handed.view == view {
		m.end(view)
	}
}

func (m *scrollMeter) end(view driver.NodeID) {
	switch view {
	case m.native.view:
		m.native.view = 0
		m.decelerating = false
	case m.handed.view:
		m.handed.view = 0
		m.source = 0
	default:
		return
	}
	m.pending = !m.active() && (m.span == 0 || m.moved())
}

// reset keeps the last readings, but no interval can span a suspension.
func (m *scrollMeter) reset() {
	m.native, m.handed = scrollMotion{}, scrollMotion{}
	m.source = 0
	m.decelerating, m.pending = false, false
	m.last = time.Time{}
}

func (m *scrollMeter) tick(now time.Time) {
	prev := m.last
	m.last = now
	if prev.IsZero() {
		m.native.from, m.handed.from = m.native.at, m.handed.at
		m.pending = false
		return
	}
	if !now.After(prev) {
		return
	}
	// The final offset may arrive after the last tick, even for a drag
	// that began and ended between two callbacks.
	if !m.active() && !m.pending {
		return
	}
	m.pending = false
	gap := now.Sub(prev)
	m.longest = max(m.longest, gap)
	m.span += gap
	moved := m.moved()
	m.window = append(m.window, scrollInterval{gap, moved})
	if moved {
		m.moves++
	}
	m.native.from, m.handed.from = m.native.at, m.handed.at
	// Keep whole callback intervals covering the last second. Even a
	// single interval longer than a second remains measurable.
	for m.span-m.window[0].gap >= time.Second {
		old := m.window[0]
		m.window = m.window[1:]
		m.span -= old.gap
		if old.moved {
			m.moves--
		}
	}
}

func (m *scrollMeter) readings(s engine.PerfSnapshot) (headline, timing, details string) {
	headline, timing = "SCROLL   Idle", "LINK  —         MAX GAP  —"
	if m.span > 0 {
		state := "LAST"
		if m.active() {
			state = "LIVE"
		}
		headline = fmt.Sprintf("SCROLL ≈ %5.1f FPS  %s", float64(m.moves)/m.span.Seconds(), state)
		timing = fmt.Sprintf("LINK %5.1f Hz   MAX GAP %5.1f ms", float64(len(m.window))/m.span.Seconds(), float64(m.longest)/float64(time.Millisecond))
	} else if m.active() {
		headline = "SCROLL   —"
	}
	_, diagnostics, _ := strings.Cut(s.Readings(), "\n")
	details = fmt.Sprintf("ENGINE %3.0f FPS   LIVE\n%s", s.FPS, strings.Replace(diagnostics, " drop ", " over ", 1))
	return
}
