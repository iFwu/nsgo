//go:build darwin && !ios

package restart

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const readyEnv = "NSGO_UPDATE_LAUNCH"

// The environment selects a receipt in the running app's own directory.
// It never supplies a path to open or remove.
var launchStage = os.Getenv(readyEnv)

// MacUpdateReady commits only a replacement of this app. With no requested
// relaunch, the next manual launch owns cleanup and has no deadline.
func MacUpdateReady() error {
	if executableErr != nil {
		return executableErr
	}
	exe, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return err
	}
	bundle := appBundle(exe)
	if bundle == "" {
		return nil
	}
	return markReady(bundle, launchStage)
}

func markReady(bundle, launch string) error {
	dir := filepath.Dir(bundle)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	prefix := "." + filepath.Base(bundle) + ".nsgo-update-pending-"
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) || launch != "" && entry.Name() != launch {
			continue
		}
		stage := filepath.Join(dir, entry.Name())
		name := "manual"
		if launch != "" {
			name = "waiting"
		}
		marker := filepath.Join(stage, name)
		hash, err := os.ReadFile(marker)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		actual, err := codeHash(context.Background(), bundle)
		if err != nil {
			return err
		}
		if actual != string(hash) {
			continue
		}
		if launch == "" {
			return os.RemoveAll(stage)
		}
		return os.Rename(marker, filepath.Join(stage, "ready"))
	}
	if launch != "" {
		return errors.New("restart: no matching launch receipt")
	}
	return nil
}

func (req request) confirm(args []string) error {
	stage := filepath.Dir(req.staged)
	marker := "manual"
	if req.relaunch {
		marker = "waiting"
	}
	err := os.WriteFile(filepath.Join(stage, marker), []byte(req.next), 0600)
	if err == nil {
		if !req.relaunch {
			return nil
		}
		err = awaitLaunch(req.bundle, stage, args, time.Minute)
		if err == nil {
			return os.RemoveAll(stage)
		}
	}
	// Never replace a third version or restore a backup changed since the swap.
	if check := req.checkHashes(req.next, req.old); check != nil {
		return errors.Join(err, check)
	}
	if check := verifyStaged(req.bundle, req.staged); check != nil {
		return errors.Join(err, check)
	}
	if swap := req.swap(); swap != nil {
		return errors.Join(err, swap)
	}
	err = errors.Join(err, os.RemoveAll(stage))
	if req.relaunch {
		program := openBundle(req.bundle, args)
		err = errors.Join(err, exec.Command(program[0], program[1:]...).Run())
	}
	return err
}

// -W lets us notice a crash before the deadline. Killing open after a
// receipt only releases the waiter, never the launched application.
func awaitLaunch(bundle, stage string, args []string, wait time.Duration) error {
	program := openBundle(bundle, args)
	program = slices.Insert(program, 1, "-W", "--env", readyEnv+"="+filepath.Base(stage))
	cmd := exec.Command(program[0], program[1:]...)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	timer := time.NewTimer(wait)
	defer timer.Stop()
	var failure error
	for failure == nil {
		select {
		case err := <-done:
			failure = errors.Join(errors.New("restart: app exited before confirming the update"), err)
		case <-timer.C:
			failure = errors.New("restart: app did not confirm the update in time")
		case <-tick.C:
			if _, err := os.Stat(filepath.Join(stage, "ready")); err == nil {
				_ = cmd.Process.Kill()
				<-done
				return nil
			}
			continue
		}
	}
	_ = cmd.Process.Kill()
	// Claim the same marker as markReady so a late receipt cannot race rollback.
	if err := os.Rename(filepath.Join(stage, "waiting"), filepath.Join(stage, "failed")); err != nil {
		if _, ready := os.Stat(filepath.Join(stage, "ready")); ready == nil {
			return nil
		}
		return fmt.Errorf("%w: claiming launch receipt: %w", failure, err)
	}
	return failure
}
