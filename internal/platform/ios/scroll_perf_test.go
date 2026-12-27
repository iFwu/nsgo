package ios

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func checkScroll(t *testing.T, m *scrollMeter, rate, link, gap float64, state string) {
	t.Helper()
	head, timing, _ := m.readings(engine.PerfSnapshot{})
	if strings.Join(strings.Fields(head), " ") != fmt.Sprintf("SCROLL ≈ %.1f FPS %s", rate, state) ||
		strings.Join(strings.Fields(timing), " ") != fmt.Sprintf("LINK %.1f Hz MAX GAP %.1f ms", link, gap) {
		t.Fatalf("got %q, %q, want %.1f FPS %s, %.1f Hz, %.1f ms", head, timing, rate, state, link, gap)
	}
}

func TestScrollMeterNativeMotion(t *testing.T) {
	for _, every := range []int{0, 3, 1} {
		var m scrollMeter
		monitor := engine.NewPerfMonitor()
		start := time.Now().Add(-time.Second)
		m.tick(start)
		m.begin(1, driver.Point{})
		for i := 1; i <= 60; i++ {
			now := start.Add(time.Second * time.Duration(i) / 60)
			if every != 0 && i%every == 0 {
				monitor.RecordWork(time.Millisecond, true)
			}
			monitor.Vsync(now, time.Second/120)
			if i == 16 {
				m.lifted(1, true)
			}
			m.offset(1, driver.Point{Y: driver.Points(i) - 0.5}, false)
			m.offset(1, driver.Point{Y: driver.Points(i)}, false)
			m.tick(now)
			if i == 15 {
				checkScroll(t, &m, 60, 60, 16.7, "LIVE")
			}
		}
		m.end(1)
		checkScroll(t, &m, 60, 60, 16.7, "LAST")
		s := monitor.Snapshot()
		if (s.FPS == 0) != (every == 0) {
			t.Fatalf("dirty every %d callbacks, engine %v", every, s.FPS)
		}
		_, _, body := m.readings(s)
		if !strings.HasPrefix(body, fmt.Sprintf("ENGINE %3.0f FPS", s.FPS)) {
			t.Fatal(body)
		}
		for _, text := range []string{"MAIN", " over ", "APP", "CORE", "HOP", "CPU", "MEM"} {
			if !strings.Contains(body, text) {
				t.Errorf("missing %s in %q", text, body)
			}
		}
		t.Logf("engine dirty every %d ticks: %.1f FPS, scroll 60 FPS", every, s.FPS)
	}
}

func TestScrollMeterNetMotion(t *testing.T) {
	var m scrollMeter
	start := time.Now()
	m.tick(start)
	m.begin(1, driver.Point{})
	for i := 1; i <= 60; i++ {
		at := driver.Point{X: driver.Points(min(i, 15))}
		m.offset(2, driver.Point{Y: driver.Points(i)}, false)
		m.offset(1, driver.Point{X: 40}, false)
		m.offset(1, at, false)
		m.tick(start.Add(time.Second * time.Duration(i) / 60))
	}
	checkScroll(t, &m, 15, 60, 16.7, "LIVE")
	m.offset(1, driver.Point{X: 50}, true)
	m.tick(start.Add(2 * time.Second))
	checkScroll(t, &m, 0, 1, 1000, "LIVE")
}

func TestScrollMeterChangingCadence(t *testing.T) {
	var m scrollMeter
	start := time.Now()
	m.tick(start)
	m.begin(1, driver.Point{})
	for i := 1; i <= 90; i++ {
		m.offset(1, driver.Point{Y: driver.Points(i)}, false)
		m.tick(start.Add(time.Second * time.Duration(i+max(i-60, 0)) / 120))
	}
	checkScroll(t, &m, 90, 90, 16.7, "LIVE")
	start = start.Add(time.Second + time.Second*13/60)
	m.offset(1, driver.Point{Y: 91}, false)
	m.tick(start)
	// 34 intervals at 120 Hz, 30 at 60 Hz and one long interval.
	checkScroll(t, &m, 65, 65, 216.7, "LIVE")
	for i := 1; i <= 60; i++ {
		m.tick(start.Add(time.Second * time.Duration(i) / 60))
	}
	m.end(1)
	m.tick(start.Add(time.Minute))
	checkScroll(t, &m, 0, 60, 216.7, "LAST")
}

func TestScrollMeterInterruptions(t *testing.T) {
	var m scrollMeter
	start := time.Now()
	m.tick(start)
	if head, _, _ := m.readings(engine.PerfSnapshot{}); !strings.Contains(head, "Idle") {
		t.Fatal(head)
	}
	m.begin(1, driver.Point{})
	m.offset(1, driver.Point{Y: 15}, false)
	m.lifted(1, false)
	m.tick(start.Add(20 * time.Millisecond))
	checkScroll(t, &m, 50, 50, 20, "LAST")
	m.begin(1, driver.Point{})
	m.lifted(1, true)
	m.tick(start.Add(220 * time.Millisecond))
	checkScroll(t, &m, 0, 5, 200, "LIVE")
	m.begin(2, driver.Point{})
	m.end(1)
	m.offset(1, driver.Point{Y: 20}, false)
	m.tick(start.Add(230 * time.Millisecond))
	checkScroll(t, &m, 0, 100, 10, "LIVE")
	m.reset()
	m.tick(start.Add(time.Hour))
	checkScroll(t, &m, 0, 100, 10, "LAST")
	m.begin(2, driver.Point{})
	m.offset(2, driver.Point{X: 10}, false)
	m.tick(start.Add(time.Hour + 25*time.Millisecond))
	checkScroll(t, &m, 40, 40, 25, "LIVE")
}

func TestScrollMeterResume(t *testing.T) {
	var m scrollMeter
	start := time.Now()
	m.tick(start)
	m.begin(1, driver.Point{})
	m.offset(1, driver.Point{Y: 1}, false)
	m.reset()
	m.begin(1, driver.Point{})
	m.tick(start.Add(time.Hour))
	if head, _, _ := m.readings(engine.PerfSnapshot{}); strings.Contains(head, "FPS") {
		t.Fatalf("rate before two callbacks: %s", head)
	}
	m.tick(start.Add(time.Hour + 2*time.Second))
	m.lifted(1, false)
	checkScroll(t, &m, 0, 0.5, 2000, "LAST")
}

func TestScrollMeterHorizontalHandoff(t *testing.T) {
	var m scrollMeter
	start := time.Now()
	m.tick(start)
	inner, outer := driver.Points(390), driver.Points(100)
	m.begin(1, driver.Point{X: inner})
	h := driver.NewScrollHandoff(inner, outer)
	step := func(i int, by driver.Points) {
		inner += by
		m.offset(1, driver.Point{X: inner}, false)
		if move, ok := h.Moved(inner, by, by, driver.NewScrollRange(0, 400), outer, driver.NewScrollRange(0, 800)); ok {
			if move.OuterBegan {
				m.join(1, 2, driver.Point{X: outer})
			}
			inner, outer = move.Inner, move.Outer
			m.offset(1, driver.Point{X: inner}, false)
			m.offset(2, driver.Point{X: outer}, false)
		}
		m.tick(start.Add(time.Second * time.Duration(i) / 60))
	}
	for i := 1; i <= 60; i++ {
		step(i, 5)
	}
	if inner != 400 || outer != 390 {
		t.Fatalf("after crossing: %v, %v", inner, outer)
	}
	checkScroll(t, &m, 60, 60, 16.7, "LIVE")
	for i := 61; i <= 120; i++ {
		step(i, -5)
	}
	if inner != 390 || outer != 100 {
		t.Fatalf("after reversing: %v, %v", inner, outer)
	}
	checkScroll(t, &m, 60, 60, 16.7, "LIVE")
	m.endHand(1, 2)
	m.lifted(1, true)
	m.offset(1, driver.Point{X: 385}, false)
	m.offset(2, driver.Point{X: 400}, false)
	m.tick(start.Add(2*time.Second + time.Second/60))
	checkScroll(t, &m, 60, 60, 16.7, "LIVE")
	m.end(1)
	checkScroll(t, &m, 60, 60, 16.7, "LAST")
}

func TestScrollMeterHandoffGlide(t *testing.T) {
	var m scrollMeter
	start := time.Now()
	m.tick(start)
	m.begin(1, driver.Point{})
	m.offset(1, driver.Point{X: 10}, false)
	m.tick(start.Add(200 * time.Millisecond))
	m.join(1, 2, driver.Point{X: 100})
	m.offset(1, driver.Point{X: 12}, false)
	m.offset(2, driver.Point{X: 103}, false)
	m.tick(start.Add(220 * time.Millisecond))
	m.lifted(1, false)
	m.animateHand(1, 2)
	m.offset(2, driver.Point{X: 113}, true)
	m.offset(2, driver.Point{X: 115}, false)
	m.offset(2, driver.Point{X: 113}, false)
	m.offset(1, driver.Point{X: 13}, false)
	m.tick(start.Add(240 * time.Millisecond))
	checkScroll(t, &m, 8.3, 12.5, 200, "LIVE")
	m.offset(2, driver.Point{X: 116}, false)
	m.endHand(0, 2)
	m.tick(start.Add(260 * time.Millisecond))
	m.tick(start.Add(time.Minute))
	checkScroll(t, &m, 11.5, 15.4, 200, "LAST")
}

func TestScrollMeterScrollTarget(t *testing.T) {
	var m scrollMeter
	start := time.Now()
	m.tick(start)
	m.beginTarget(1, 2, driver.Point{})
	m.offset(2, driver.Point{Y: 10}, false)
	m.tick(start.Add(20 * time.Millisecond))
	checkScroll(t, &m, 50, 50, 20, "LIVE")
	y, speed := 10.0, 300.0
	for i := 2; i <= 20; i++ {
		next, velocity, step, done := handGlideStep(y, speed, 0.02, 0, 50)
		if !step {
			t.Fatal("expected a glide step")
		}
		m.offset(2, driver.Point{Y: driver.Points(next)}, false)
		if done {
			m.endHand(1, 2)
		}
		m.tick(start.Add(time.Duration(i) * 20 * time.Millisecond))
		if done {
			m.tick(start.Add(time.Minute))
			checkScroll(t, &m, 50, 50, 20, "LAST")
			return
		}
		checkScroll(t, &m, 50, 50, 20, "LIVE")
		y, speed = next, velocity
	}
	t.Fatal("glide never reached the edge")
}

func TestScrollMeterScrollTargetInterruption(t *testing.T) {
	var m scrollMeter
	start := time.Now()
	m.tick(start)
	m.beginTarget(1, 2, driver.Point{})
	m.beginTarget(3, 2, driver.Point{})
	m.endHand(1, 2)
	m.endHand(0, 2)
	m.offset(2, driver.Point{Y: -1}, false)
	m.tick(start.Add(20 * time.Millisecond))
	checkScroll(t, &m, 50, 50, 20, "LIVE")
	m.animateHand(3, 2)
	m.endHand(3, 2)
	m.offset(2, driver.Point{}, false)
	m.tick(start.Add(40 * time.Millisecond))
	checkScroll(t, &m, 50, 50, 20, "LIVE")
	m.endHand(0, 2)
	checkScroll(t, &m, 50, 50, 20, "LAST")
	m.beginTarget(1, 2, driver.Point{})
	m.begin(2, driver.Point{})
	m.endHand(1, 2)
	m.tick(start.Add(60 * time.Millisecond))
	checkScroll(t, &m, 0, 50, 20, "LIVE")
}
