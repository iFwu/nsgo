//go:build darwin && !ios

package restart

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func handoffApps(t *testing.T) (string, string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id := fmt.Sprintf("dev.nsgo.test.handoff.%d", time.Now().UnixNano())
	bundle := signedApp(t, dir, id, "old")
	staged := signedApp(t, filepath.Join(dir, ".Hello.app.nsgo-update-pending-test"), id, "new")
	return bundle, staged
}

func TestMacHandoffCancel(t *testing.T) {
	bundle, staged := handoffApps(t)
	u, err := NewMacUpdate(t.Context(), bundle, staged)
	if err != nil {
		t.Fatal(err)
	}
	if err := u.Handoff(t.Context(), false, nil); err != nil {
		t.Fatal(err)
	}
	if err := u.Handoff(t.Context(), true, nil); err == nil {
		t.Fatal("accepted twice")
	}
	if err := u.Cancel(); err != nil {
		t.Fatal(err)
	}
	if err := u.Cancel(); err != nil {
		t.Fatal(err)
	}
	if err := u.Handoff(t.Context(), false, nil); err == nil {
		t.Fatal("accepted after cancellation")
	}
	if !marked(bundle, "old") || has(staged) || UpdatePending() {
		t.Fatal("cancel did not preserve only the installed version")
	}
}

func TestMacHandoffRejectsChangedCode(t *testing.T) {
	bundle, staged := handoffApps(t)
	u, err := NewMacUpdate(t.Context(), bundle, staged)
	if err != nil {
		t.Fatal(err)
	}
	defer u.Cancel()
	id, err := bundleID(bundle)
	if err != nil {
		t.Fatal(err)
	}
	signedApp(t, filepath.Dir(staged), id, "different")
	if err := u.Handoff(t.Context(), false, nil); err == nil {
		t.Fatal("accepted a different signed build")
	}
	if !marked(bundle, "old") || UpdatePending() {
		t.Fatal("failed handoff armed a quit")
	}
}

func TestMacHandoffTimeoutAndConcurrentCancel(t *testing.T) {
	bundle, staged := handoffApps(t)
	u, err := NewMacUpdate(t.Context(), bundle, staged)
	if err != nil {
		t.Fatal(err)
	}
	old := executable
	executable = "/bin/sleep"
	defer func() { executable = old }()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- u.Handoff(ctx, true, []string{"5"}) }()
	<-ctx.Done()
	if err := u.Cancel(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("handoff: %v", err)
	}
	if !marked(bundle, "old") || has(staged) || UpdatePending() {
		t.Fatal("timeout armed a quit")
	}
}

func TestMacHandoffProcess(t *testing.T) {
	if len(os.Args) < 3 || os.Args[len(os.Args)-3] != "--handoff" {
		return
	}
	mode, report := os.Args[len(os.Args)-2], os.Args[len(os.Args)-1]
	bundle := appBundle(executable)
	if mode == "start" {
		staged := filepath.Join(filepath.Dir(bundle), ".Hello.app.nsgo-update-pending-test", "Hello.app")
		u, err := NewMacUpdate(t.Context(), bundle, staged)
		if err != nil {
			t.Fatal(err)
		}
		action := filepath.Base(report)
		args := []string{"-test.run=^TestMacHandoffProcess$", "--", "--handoff", action, report}
		if err := u.Handoff(t.Context(), action != "manual", args); err != nil {
			t.Fatal(err)
		}
		return
	}
	result := "old"
	if marked(bundle, "new") {
		if mode == "fail" {
			os.Exit(1)
		}
		if err := MacUpdateReady(); err != nil {
			t.Fatal(err)
		}
		result = "new"
	}
	if err := os.WriteFile(report, []byte(result), 0600); err != nil {
		t.Fatal(err)
	}
}

// Run the actual helper from a complete temporary bundle and have Launch
// Services open the replacement, a background-only copy of this test.
func TestMacHandoffLaunch(t *testing.T) {
	for _, mode := range []string{"ready", "fail", "manual"} {
		t.Run(mode, func(t *testing.T) {
			bundle, staged := handoffApps(t)
			stage, dir := filepath.Dir(staged), filepath.Dir(bundle)
			exe := func(app string) string { return filepath.Join(app, "Contents", "MacOS", "Hello") }
			for _, app := range []string{bundle, staged} {
				if err := copyExecutable(executable, exe(app)); err != nil {
					t.Fatal(err)
				}
				plist := filepath.Join(app, "Contents", "Info.plist")
				if out, err := exec.Command("/usr/bin/plutil", "-insert", "LSBackgroundOnly", "-bool", "true", plist).CombinedOutput(); err != nil {
					t.Fatalf("plist: %v %s", err, out)
				}
				if out, err := exec.Command("/usr/bin/codesign", "--force", "--sign", "-", app).CombinedOutput(); err != nil {
					t.Fatalf("codesign: %v %s", err, out)
				}
			}
			report := filepath.Join(dir, mode)
			cmd := exec.Command(exe(bundle), "-test.run=^TestMacHandoffProcess$", "--", "--handoff", "start", report)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("host: %v %s", err, out)
			}
			deadline := time.Now().Add(15 * time.Second)
			for time.Now().Before(deadline) {
				if mode == "manual" && has(filepath.Join(stage, "manual")) {
					if !marked(staged, "old") || has(report) {
						t.Fatal("quit relaunched or lost backup")
					}
					if err := markReady(bundle, "other"); err == nil || !marked(staged, "old") {
						t.Fatal("another transaction confirmed the update")
					}
					if err := markReady(bundle, ""); err != nil || has(stage) || !marked(bundle, "new") {
						t.Fatalf("manual confirmation: %v", err)
					}
					return
				}
				if data, err := os.ReadFile(report); err == nil && !has(stage) {
					want := "new"
					if mode == "fail" {
						want = "old"
					}
					if strings.TrimSpace(string(data)) != want || !marked(bundle, want) {
						t.Fatalf("launched %q, want %q", data, want)
					}
					return
				}
				time.Sleep(50 * time.Millisecond)
			}
			files, _ := os.ReadDir(stage)
			t.Fatalf("no %s receipt, stage %v, old installed %t", mode, files, marked(bundle, "old"))
		})
	}
}

func TestMacHandoffKeepsBundleQuarantine(t *testing.T) {
	bundle, staged := handoffApps(t)
	q := "com.apple.quarantine"
	if err := unix.Setxattr(staged, q, []byte("0081;00000000;Hello;"), 0); err != nil {
		t.Fatal(err)
	}
	u, err := NewMacUpdate(t.Context(), bundle, staged)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{bundle, staged} {
		if err := u.req.swap(); err != nil {
			t.Fatal(err)
		}
		if n, err := unix.Lgetxattr(target, q, nil); err != nil || n == 0 || !marked(target, "new") {
			t.Fatalf("quarantine lost on %s: %v", target, err)
		}
	}
}
