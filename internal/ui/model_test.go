package ui

import (
	"strings"
	"testing"
	"time"
)

func TestDisplay(t *testing.T) {
	theme, ok := Lookup("minimal")
	if !ok {
		t.Fatal("missing minimal")
	}
	m := New(theme, "example", nil)
	m.Add("Step 1/2 prepare")
	m.Add("warning: retry")
	m.Add("Step 2/2 compile")
	for i := 0; i < 9; i++ {
		m.Add("working")
	}
	m.Add("ERROR 45%")
	view := m.View()
	if strings.Contains(view, "prepare") || !strings.Contains(view, "45%") || len(m.recent) != 10 {
		t.Fatal(view)
	}
	summary := m.Summary(7, time.Second)
	for _, want := range []string{"exit 7", "lines 13", "errors 1", "warnings 1", "prepare", "compile", "#"} {
		if !strings.Contains(summary, want) {
			t.Errorf("missing %q in %s", want, summary)
		}
	}
}
