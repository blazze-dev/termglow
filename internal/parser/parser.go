package parser

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

type Line struct {
	Text string
	Percent int // -1 when progress is unknown
	Error, Warning, Pass, Step bool
}

var (
	percent = regexp.MustCompile(`(?:^|[^0-9.-])([0-9]{1,3}(?:\.[0-9]+)?)\s*%`)
	ratio = regexp.MustCompile(`\b([0-9]{1,9})/([0-9]{1,9})\b`)
	bar = regexp.MustCompile(`\[(#+)([ .-]*)\]`)
	failure = regexp.MustCompile(`(?i)\b(error|fail|failed|failure|fatal)\b|[✗✘❌]`)
	warning = regexp.MustCompile(`(?i)\bwarn(ing)?\b|⚠`)
	pass = regexp.MustCompile(`(?i)\bpass(ed)?\b|[✓✔]`)
	step = regexp.MustCompile(`(?i)^\s*(?:(?:step|phase)\s+[0-9]+\b|\[[0-9]+/[0-9]+\])`)
)

func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, ansi.Strip(s))
}

func Parse(s string) Line {
	s = Clean(s)
	return Line{
		Text: s, Percent: progress(s),
		Error: failure.MatchString(s), Warning: warning.MatchString(s),
		Pass: pass.MatchString(s), Step: step.MatchString(s),
	}
}

func progress(s string) int {
	if m := percent.FindStringSubmatch(s); m != nil {
		n, _ := strconv.ParseFloat(m[1], 64)
		if n <= 100 {
			return int(math.Round(n))
		}
	}
	if m := ratio.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		total, _ := strconv.Atoi(m[2])
		if total > 0 && n <= total {
			return int(math.Round(100 * float64(n) / float64(total)))
		}
	}
	if m := bar.FindStringSubmatch(s); m != nil {
		return 100 * len(m[1]) / (len(m[1]) + len(m[2]))
	}
	return -1
}
