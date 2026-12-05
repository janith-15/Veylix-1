package main

import (
	"os"
	"strings"
)

// ANSI styling for the control menu.
//
// The menu is the first thing an operator sees and the only part of this CLI a
// non-technical owner ever touches, so it earns the polish 3X-UI's `x-ui` script
// has. The rules below are what keep that polish from becoming a hazard:
//
//  1. Colour is applied ONLY when stdout is a terminal. Written through a pipe
//     (`vey | tee`, a CI log, a bug report) the same text must come out without
//     escape codes, or the output is unreadable and grepping it fails.
//  2. NO_COLOR is honoured (https://no-color.org), as is a dumb TERM. An
//     operator who asked for no colour gets none.
//  3. Colour NEVER carries meaning on its own. The DANGER section is red *and*
//     labelled "DANGER *"; a status that is green is also the word "running".
//     Anyone reading this in a monochrome terminal or through a screen reader
//     loses nothing.
//
// Nothing here prints a secret: the helpers take strings the caller already
// decided are safe (see redact in support.go).
type theme struct {
	enabled bool
}

// detectTheme decides whether styled output is appropriate for this process.
//
// isTTY is a dependency so tests can force both branches without a pty. The
// production callers pass stdoutIsTTY.
func detectTheme(isTTY func() bool) theme {
	if os.Getenv("NO_COLOR") != "" {
		return theme{enabled: false}
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return theme{enabled: false}
	}
	return theme{enabled: isTTY()}
}

// ANSI sequences. Kept as constants rather than inline so a typo is a build
// error instead of a stray character on screen.
const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiDim    = "\x1b[2m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiBlue   = "\x1b[34m"
	ansiCyan   = "\x1b[36m"
)

// paint wraps s in one or more ANSI codes, or returns it untouched when styling
// is off. Applying codes when enabled is false would leak escape sequences into
// piped output, which is the failure this whole type exists to prevent.
func (t theme) paint(s string, codes ...string) string {
	if !t.enabled || len(codes) == 0 {
		return s
	}
	return strings.Join(codes, "") + s + ansiReset
}

func (t theme) bold(s string) string   { return t.paint(s, ansiBold) }
func (t theme) dim(s string) string    { return t.paint(s, ansiDim) }
func (t theme) red(s string) string    { return t.paint(s, ansiRed, ansiBold) }
func (t theme) green(s string) string  { return t.paint(s, ansiGreen) }
func (t theme) yellow(s string) string { return t.paint(s, ansiYellow) }
func (t theme) cyan(s string) string   { return t.paint(s, ansiCyan) }
func (t theme) blue(s string) string   { return t.paint(s, ansiBlue) }

// plainTheme is what non-interactive callers use: every method returns its input.
var plainTheme = theme{enabled: false}
