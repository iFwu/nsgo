package ios

import (
	"fmt"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// scrollMeter lives on the main thread. Only the most recent native drag
// and its glide own the reading, independent of the engine's dirty frames.
type scrollMeter struct {
	view             driver.NodeID
	gliding, pending bool
	last             time.Time
	from, at         driver.Point
	window           []scrollInterval
	span, longest    time.Duration
	moves            int
}

type scrollInterval struct {
	gap   time.Duration
	moved bool
}

func (m *scrollMeter) begin(view driver.NodeID, at driver.Point) {
	*m = scrollMeter{view: view, from: at, at: at, last: m.last, window: m.window[:0]}
}

func (m *scrollMeter) offset(view driver.NodeID, at driver.Point, mounting bool) {
	if view != m.view {
		return
	}
	// A layout correction moves the origin, not the finger.
	if mounting {
		m.from.X += at.X - m.at.X
		m.from.Y += at.Y - m.at.Y
	}
	m.at = at
}

func (m *scrollMeter) lifted(view driver.NodeID, decelerate bool) {
	if m.view != view {
		return
	}
	if decelerate {
		m.gliding = true
	} else {
		m.end(view)
	}
}

func (m *scrollMeter) end(view driver.NodeID) {
	if m.view == view {
		m.pending = m.span == 0 || m.from != m.at
		m.view = 0
		m.gliding = false
	}
}

// reset keeps the last readings, but no interval can span a suspension.
func (m *scrollMeter) reset() {
	m.view = 0
	m.gliding, m.pending = false, false
	m.last = time.Time{}
	m.from = m.at
}

func (m *scrollMeter) tick(now time.Time) {
	prev := m.last
	m.last = now
	if prev.IsZero() {
		m.from = m.at
		m.pending = false
		return
	}
	if !now.After(prev) {
		return
	}
	// The final offset may arrive after the last tick, even for a drag
	// that began and ended between two callbacks.
	if m.view == 0 && !m.pending {
		return
	}
	m.pending = false
	gap := now.Sub(prev)
	m.longest = max(m.longest, gap)
	m.span += gap
	moved := m.at != m.from
	m.window = append(m.window, scrollInterval{gap, moved})
	if moved {
		m.moves++
	}
	m.from = m.at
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
		if m.view != 0 {
			state = "LIVE"
		}
		headline = fmt.Sprintf("SCROLL ≈ %5.1f FPS  %s", float64(m.moves)/m.span.Seconds(), state)
		timing = fmt.Sprintf("LINK %5.1f Hz   MAX GAP %5.1f ms", float64(len(m.window))/m.span.Seconds(), float64(m.longest)/float64(time.Millisecond))
	} else if m.view != 0 {
		headline = "SCROLL   —"
	}
	_, diagnostics, _ := strings.Cut(s.Readings(), "\n")
	details = fmt.Sprintf("ENGINE %3.0f FPS   LIVE\n%s", s.FPS, strings.Replace(diagnostics, " drop ", " over ", 1))
	return
}
