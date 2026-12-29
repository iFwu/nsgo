package updater

import (
	"context"

	"github.com/nsgo-dev/nsgo/core"
)

// MacCandidate pins a local zip to a release the app authenticated independently.
// SHA256 is hexadecimal, Size counts bytes, Build is the exact CFBundleVersion
// and both IDs are required. Verify may read additional signed metadata from
// the staged .app after the native checks. It must not change the bundle.
type MacCandidate core.MacCandidate

// MacUpdate owns one staged replacement until cancellation or exit.
type MacUpdate struct{ update core.MacUpdate }

// StageMacUpdate checks and stages a MacCandidate off the UI goroutine during
// nsgo.Run. It needs a writable, team-signed direct release and no configured
// feed. The caller owns zipPath and may remove it when this returns. Staging
// alone never installs anything on quit.
func StageMacUpdate(ctx context.Context, zipPath string, c MacCandidate) (*MacUpdate, error) {
	u, err := core.StageMacUpdate(ctx, zipPath, core.MacCandidate(c))
	if err != nil {
		return nil, err
	}
	return &MacUpdate{u}, nil
}

// Handoff waits for the helper to accept this update. Call it after approving
// the quit. On success quit promptly without requesting another restart, or
// Cancel before exiting. Only relaunch opens the app again with args. The
// context bounds handoff alone. On failure keep running and cancel the stage.
func (u *MacUpdate) Handoff(ctx context.Context, relaunch bool, args []string) error {
	return u.update.Handoff(ctx, relaunch, args)
}

// Cancel revokes even an accepted handoff while the app still runs and
// removes the stage. It serializes with Handoff and is safe to repeat.
func (u *MacUpdate) Cancel() error { return u.update.Cancel() }

// MacUpdateReady confirms a replacement once the app is usable during nsgo.Run.
// Call it on every launch. A requested relaunch has a minute to confirm.
// An ordinary quit keeps the backup until the next successful launch.
func MacUpdateReady() error { return core.MacUpdateReady() }
