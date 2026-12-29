package core

import (
	"context"
	"errors"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// MacCandidate describes updater.MacCandidate's authenticated archive.
type MacCandidate struct {
	SHA256, Build, TeamID, BundleID string
	Size                            int64
	Verify                          func(stagedApp string) error
}

// MacUpdate is the platform's handle for updater.MacUpdate.
type MacUpdate interface {
	Handoff(context.Context, bool, []string) error
	Cancel() error
}

// StageMacUpdate is the core's part of updater.StageMacUpdate.
func StageMacUpdate(ctx context.Context, path string, c MacCandidate) (MacUpdate, error) {
	r, ok := driver.AppRestarter.(interface {
		StageMacUpdate(context.Context, string, MacCandidate) (MacUpdate, error)
	})
	if !ok {
		return nil, errors.ErrUnsupported
	}
	return r.StageMacUpdate(ctx, path, c)
}

// MacUpdateReady is the core's part of updater.MacUpdateReady.
func MacUpdateReady() error {
	if r, ok := driver.AppRestarter.(interface{ MacUpdateReady() error }); ok {
		return r.MacUpdateReady()
	}
	return nil
}
