//go:build darwin && !ios

package restart

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// Only one helper can own the next exit. The ordinary pending slot is never
// armed by a MacUpdate, including when an attempted handoff fails.
var handedOff atomic.Bool

type MacUpdate struct {
	mu        sync.Mutex
	req       request
	helper    *exec.Cmd
	cancelled bool
}

func NewMacUpdate(ctx context.Context, bundle, staged string) (*MacUpdate, error) {
	if err := checkStaged(bundle, staged); err != nil {
		return nil, err
	}
	old, err := codeHash(ctx, bundle)
	if err != nil {
		return nil, err
	}
	next, err := codeHash(ctx, staged)
	if err != nil {
		return nil, err
	}
	return &MacUpdate{req: request{bundle: bundle, staged: staged, pid: os.Getpid(), old: old, next: next}}, nil
}

func (u *MacUpdate) Handoff(ctx context.Context, relaunch bool, args []string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.cancelled || UpdatePending() || !handedOff.CompareAndSwap(false, true) {
		return errors.New("restart: update cancelled or already handed off")
	}
	u.req.relaunch = relaunch
	cmd, err := acceptUpdate(ctx, u.req, args)
	if err != nil {
		handedOff.Store(false)
		return err
	}
	u.helper = cmd
	return nil
}

func (u *MacUpdate) Cancel() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.cancelled = true
	if u.helper != nil {
		if err := stopHelper(u.helper); err != nil {
			return err
		}
		u.helper = nil
		handedOff.Store(false)
	}
	return os.RemoveAll(filepath.Dir(u.req.staged))
}

// The helper cannot swap until this process exits. Reap it before returning
// ownership of the stage, even when the acknowledgement raced cancellation.
func stopHelper(cmd *exec.Cmd) error {
	if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	err := cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil
	}
	return err
}

func acceptUpdate(ctx context.Context, req request, args []string) (*exec.Cmd, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	cmd, err := launchHelper(req, args, w)
	w.Close()
	if err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() {
		var b [1]byte
		_, err := io.ReadFull(r, b[:])
		if err == nil && b[0] != 1 {
			err = errors.New("invalid acknowledgement")
		}
		done <- err
	}()
	select {
	case err = <-done:
		if err == nil {
			err = ctx.Err()
		}
	case <-ctx.Done():
		err = ctx.Err()
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("restart: helper did not accept update: %w", err), stopHelper(cmd))
	}
	return cmd, nil
}

// The signed code directory seals the executable, Info.plist and resource
// manifest. Bind both sides, including the app-specific checks made at stage.
func (req request) verify() error {
	if err := verifyStaged(req.bundle, req.staged); err != nil {
		return err
	}
	if req.next == "" {
		return nil
	}
	return req.checkHashes(req.old, req.next)
}

func (req request) checkHashes(installed, staged string) error {
	for path, want := range map[string]string{req.bundle: installed, req.staged: staged} {
		got, err := codeHash(context.Background(), path)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("restart: %s changed since staging", path)
		}
	}
	return nil
}

func (req request) acknowledge() error {
	if req.pid != os.Getppid() {
		return errors.New("restart: the requesting app has exited")
	}
	if err := req.verify(); err != nil {
		return err
	}
	f := os.NewFile(applyFD+1, "update acknowledgement")
	defer f.Close()
	_, err := f.Write([]byte{1})
	return err
}
