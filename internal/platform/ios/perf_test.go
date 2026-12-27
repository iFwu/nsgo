//go:build ios && nsgotest

package ios_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Closing a surface stops its performance HUD, which would otherwise keep sampling and hold the surface.
func TestClosingASurfaceStopsItsHud(t *testing.T) {
	nsgotest.Start(t, func(*core.Scope) core.Node { return core.View{} })
	stopped, forgotten, removed := ios.HudStopsWithSurfaceForTest()
	if !stopped {
		t.Error("a closed surface's HUD still samples")
	}
	if !forgotten {
		t.Error("a closed surface's HUD stays among the traces")
	}
	if !removed {
		t.Error("a closed surface keeps its HUD's panel")
	}
}

func TestTabletScrollHud(t *testing.T) {
	nsgotest.Start(t, func(*core.Scope) core.Node { return core.View{} })
	head, timing, details, fits := ios.TabletScrollHudForTest()
	if !fits || !strings.Contains(head, "≈ 120.0 FPS") || !strings.Contains(head, "LAST") ||
		!strings.Contains(timing, "120.0 Hz") || !strings.Contains(details, "ENGINE") {
		t.Fatalf("fits %v, %q, %q, %q", fits, head, timing, details)
	}
}
