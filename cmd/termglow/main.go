package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/blazze-dev/termglow/internal/runner"
	"github.com/blazze-dev/termglow/internal/ui"
)

func main() {
	os.Exit(run())
}

func run() int {
	style := flag.String("style", "minimal", "display theme (minimal)")
	raw := flag.Bool("raw", false, "pass stdin, stdout and stderr directly through")
	replay := flag.Bool("raw-on-error", true, "replay full output on failure")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: termglow [flags] -- command [args...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		return 2
	}
	if *raw {
		code, err := runner.Run(context.Background(), args, os.Stdout, os.Stderr)
		report(err)
		return code
	}
	theme, ok := ui.Lookup(*style)
	if !ok {
		fmt.Fprintf(os.Stderr, "termglow: unknown style %q (available: minimal)\n", *style)
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	done := make(chan struct{})
	model := ui.New(theme, args[0], done)
	stream := &runner.Stream{Line: model.Add}
	var logFile *os.File
	if *replay {
		f, err := os.CreateTemp("", "termglow-*.log")
		if err != nil {
			report(err)
			code, err := runner.Run(ctx, args, os.Stdout, os.Stderr)
			report(err)
			return code
		}
		defer os.Remove(f.Name())
		defer f.Close()
		stream.Replay = f
		logFile = f
	}

	var code int
	var commandErr error
	var elapsed time.Duration
	go func() {
		defer close(done)
		start := time.Now()
		code, commandErr = runner.Run(ctx, args, stream, stream)
		stream.Flush()
		elapsed = time.Since(start)
	}()

	if info, err := os.Stdout.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		p := tea.NewProgram(model, tea.WithInput(nil), tea.WithoutSignalHandler(), tea.WithAltScreen())
		_, err := p.Run()
		report(err)
	}
	<-done
	fmt.Println(model.Summary(code, elapsed))
	report(commandErr)
	report(stream.Err)
	if code != 0 && logFile != nil {
		if _, err := logFile.Seek(0, io.SeekStart); err != nil {
			report(err)
		} else {
			_, err := io.Copy(os.Stderr, logFile)
			report(err)
		}
	}
	return code
}

func report(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "termglow:", err)
	}
}
