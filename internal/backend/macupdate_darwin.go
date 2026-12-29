//go:build darwin && !ios && !nsgoembed && !nsgotui && !nsgo_noupdates && !nsgo_steam

package backend

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
	"github.com/nsgo-dev/nsgo/internal/restart"
)

func (restarter) StageMacUpdate(ctx context.Context, path string, c core.MacCandidate) (core.MacUpdate, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	config := updateConfig()
	if config.Development || config.Channel != "" && config.Channel != "direct" || config.ReadsManifest() || restart.UpdatePending() {
		return nil, errors.New("updater: a direct release without a managed feed is required")
	}
	in := updates.MacOrigin(exe)
	if in.Kind != driver.UpdateOriginBundle || !in.Writable || core.UpdaterActionFor(in) != driver.UpdateActionReplace {
		return nil, errors.New("updater: the update policy does not replace this copy")
	}
	want := updates.MacIdentity{TeamID: c.TeamID, BundleID: c.BundleID, Build: c.Build}
	staged, err := updates.StageMacCandidate(ctx, path, in.Path, want, c.Size, c.SHA256)
	if err != nil {
		return nil, err
	}
	u, err := restart.NewMacUpdate(ctx, in.Path, staged)
	if err == nil && c.Verify != nil {
		err = c.Verify(staged)
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(filepath.Dir(staged)))
	}
	return u, nil
}

func (restarter) MacUpdateReady() error { return restart.MacUpdateReady() }
