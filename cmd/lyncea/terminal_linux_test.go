package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// Run the real command in a child so Ctrl+C is delivered to its foreground
// process group. No terminal settings or signal handlers leak into the suite.
func TestTopTerminal(t *testing.T) {
	if os.Getenv("LYNCEA_PTY_CHILD") == "1" {
		root := newRootCommand()
		root.SetArgs([]string{"top", "--interval", "500ms"})
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, sample := range []bool{true, false} {
		t.Run(fmt.Sprintf("interruptDuringSampling=%t", sample), func(t *testing.T) {
			master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
				t.Skip("devpts unavailable")
			}
			if err != nil {
				t.Fatal(err)
			}
			defer master.Close()
			fd := int(master.Fd())
			if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0); err != nil {
				t.Fatal(err)
			}
			n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
			if err != nil {
				t.Fatal(err)
			}
			slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer slave.Close()
			resize := func(rows, cols uint16) {
				if err := unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: cols}); err != nil {
					t.Fatal(err)
				}
			}
			resize(24, 80)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(ctx, exe, "-test.run=^TestTopTerminal$")
			cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
			cmd.Env = append(os.Environ(), "LYNCEA_PTY_CHILD=1", "TERM=xterm-256color", "NO_COLOR=1")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { cancel(); _ = cmd.Wait() }()
			slave.Close()
			buf := make([]byte, 8192)
			var frames bytes.Buffer
			readTo := func(marker string) {
				frames.Reset()
				for !strings.Contains(frames.String(), marker) {
					n, err := master.Read(buf)
					frames.Write(buf[:n])
					if err != nil {
						t.Fatalf("missing %q before PTY ended: %v", marker, err)
					}
				}
			}
			readTo("sampling...")
			if !sample {
				readTo("Ctrl+C")
				if !strings.Contains(frames.String(), "PROCESS") {
					t.Fatal("missing process rows")
				}
				resize(11, 44)
				readTo("--panel")
				if !strings.Contains(frames.String(), "LIVE") {
					t.Fatal("missing refresh on resize")
				}
			}
			if _, err := io.WriteString(master, "\x03"); err != nil {
				t.Fatal(err)
			}
			readTo("\x1b[?1049l")
			if !strings.Contains(frames.String(), "\x1b[?25h") {
				t.Fatal("cursor remained hidden")
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
