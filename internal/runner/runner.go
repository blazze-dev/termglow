package runner

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"time"
)

// Run gives the child stdin directly. Using the same writer for both outputs
// makes os/exec serialize writes and wait for the final bytes before returning.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) (int, error) {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
	cmd.WaitDelay = 2 * time.Second
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	if ctx.Err() != nil {
		return 130, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if exit.ExitCode() < 0 {
			return 1, exit
		}
		return exit.ExitCode(), nil
	}
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
		return 127, err
	}
	return 1, err
}

// Stream limits the display copy of huge lines. The replay receives every byte.
type Stream struct {
	Replay io.Writer
	Line func(string)
	Err error
	buf []byte
	cr bool
}

func (s *Stream) Write(p []byte) (int, error) {
	if s.Replay != nil && s.Err == nil {
		_, s.Err = s.Replay.Write(p)
	}
	for _, b := range p {
		if b == '\r' || (b == '\n' && !s.cr) {
			s.emit()
		} else if b != '\n' && len(s.buf) < 64*1024 {
			s.buf = append(s.buf, b)
		}
		s.cr = b == '\r'
	}
	return len(p), nil
}

func (s *Stream) emit() {
	s.Line(string(s.buf))
	s.buf = s.buf[:0]
}

func (s *Stream) Flush() {
	if len(s.buf) > 0 {
		s.emit()
	}
}
