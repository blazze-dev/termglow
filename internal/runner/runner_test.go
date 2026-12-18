package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestStream(t *testing.T) {
	var raw bytes.Buffer
	var lines []string
	s := &Stream{Replay: &raw, Line: func(l string) { lines = append(lines, l) }}
	large := strings.Repeat("x", 100000)
	s.Write([]byte("a\r"))
	s.Write([]byte("\nb\rc\n\n" + large + "\ntail"))
	s.Flush()
	if !reflect.DeepEqual(lines, []string{"a", "b", "c", "", large[:65536], "tail"}) ||
		raw.String() != "a\r\nb\rc\n\n"+large+"\ntail" {
		t.Fatal("stream framing or replay lost data")
	}
}

func TestChild(t *testing.T) {
	if os.Getenv("TERMGLOW_TEST_CHILD") == "1" {
		fmt.Fprintln(os.Stdout, "stdout")
		fmt.Fprint(os.Stderr, "stderr")
		os.Exit(7)
	}
	t.Setenv("TERMGLOW_TEST_CHILD", "1")
	var raw bytes.Buffer
	code, err := Run(context.Background(), []string{os.Args[0], "-test.run=^TestChild$"}, &raw, &raw)
	if err != nil || code != 7 || raw.String() != "stdout\nstderr" {
		t.Fatalf("%d %v %q", code, err, raw.String())
	}
}
