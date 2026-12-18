package parser

import "testing"

func TestProgress(t *testing.T) {
	for input, want := range map[string]int{
		"fetch 45%": 45, "0%": 0, "99.7%": 100,
		"3/10 files": 30, "[###   ]": 50, "[####]": 100,
		"7/10 65%": 65, "3/0": -1, "11/10": -1,
		"101%": -1, "1000%": -1, "waiting": -1,
	} {
		if got := Parse(input).Percent; got != want {
			t.Errorf("%q: got %d, want %d", input, got, want)
		}
	}
}

func TestSignals(t *testing.T) {
	for _, s := range []string{"FAIL", "Error: missing", "✗ broken"} {
		if !Parse(s).Error {
			t.Error(s)
		}
	}
	l := Parse("\x1b[33mwarning\x1b[0m: bypass errorless")
	if l.Text != "warning: bypass errorless" || !l.Warning || l.Pass || l.Error {
		t.Fatalf("%+v", l)
	}
	if !Parse("✓").Pass || !Parse("PASS").Pass || !Parse("Step 1/3").Step || !Parse("[2/3] link").Step {
		t.Fatal("missing pass or phase marker")
	}
}
