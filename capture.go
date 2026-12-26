// Package testutils provides utilities for testing Go applications
package testutils

import (
	"bytes"
	"io"
	"os"
	"sync"
	"testing"
)

// CaptureStdout captures os.Stdout output from the provided function.
func CaptureStdout(t *testing.T, f func()) string {
	t.Helper()
	out := startCapture(t, &os.Stdout, "stdout")
	defer out.stop()
	f()
	_ = out.w.Close()
	return out.output()
}

// CaptureStderr captures os.Stderr output from the provided function.
func CaptureStderr(t *testing.T, f func()) string {
	t.Helper()
	out := startCapture(t, &os.Stderr, "stderr")
	defer out.stop()
	f()
	_ = out.w.Close()
	return out.output()
}

// CaptureStdoutAndStderr captures os.Stdout and os.Stderr output from the provided function.
func CaptureStdoutAndStderr(t *testing.T, f func()) (stdout, stderr string) {
	t.Helper()
	out := startCapture(t, &os.Stdout, "stdout")
	defer out.stop()
	errOut := startCapture(t, &os.Stderr, "stderr")
	defer errOut.stop()
	f()
	_ = out.w.Close() // both before output, as a process can write to one stream until the other is closed
	_ = errOut.w.Close()
	return out.output(), errOut.output()
}

// capture reads what is written to a stream through a pipe
type capture struct {
	stream **os.File
	old    *os.File
	w      *os.File
	buf    bytes.Buffer
	wg     sync.WaitGroup
}

func startCapture(t *testing.T, stream **os.File, name string) *capture {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	c := &capture{stream: stream, old: *stream, w: w}
	c.wg.Go(func() {
		defer r.Close()
		if _, err := io.Copy(&c.buf, r); err != nil {
			t.Errorf("failed to read captured %s: %v", name, err)
		}
	})
	*stream = w
	return c
}

// stop restores the stream and closes the pipe. It doesn't wait for the reader: after a panic, a child process can
// still have the pipe open.
func (c *capture) stop() {
	*c.stream = c.old
	_ = c.w.Close()
}

// output waits until the pipe is closed everywhere and returns what was written
func (c *capture) output() string {
	c.wg.Wait()
	return c.buf.String()
}
