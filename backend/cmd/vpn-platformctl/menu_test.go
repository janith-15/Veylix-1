package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestEveryMenuVerbIsDispatched is the test this file exists for.
//
// A menu entry that runs nothing is a lie to the operator: they pick "16)
// Certificate", and get "unknown command". The dispatcher's verb list is the only
// authority, so it is extracted from run() at test time and every menu item is
// asserted against it.
func TestEveryMenuVerbIsDispatched(t *testing.T) {
	for _, sec := range controlMenu {
		for _, it := range sec.items {
			if len(it.args) == 0 {
				t.Errorf("menu item %q (%s) has no args - it would run nothing", it.key, it.label)
				continue
			}
			verb := it.args[0]
			if _, ok := dispatchTable[verb]; !ok {
				t.Errorf("menu item %q (%s) runs %q, which run() does not dispatch -\n"+
					"  an operator selecting it would get \"unknown command %q\"",
					it.key, it.label, verb, verb)
			}
		}
	}
}

// TestEveryDispatchedVerbIsDocumented is the other direction: a command the
// operator can type but printUsage never mentions is a command nobody finds.
func TestEveryDispatchedVerbIsDocumented(t *testing.T) {
	var buf bytes.Buffer
	printUsageTo(&buf)
	usage := buf.String()

	for verb := range dispatchTable {
		if !strings.Contains(usage, verb) {
			t.Errorf("`vpn-platformctl %s` is dispatched but missing from the usage text", verb)
		}
	}
}

// TestMenuKeysAreUniqueAndContiguous catches the two mistakes that make a menu
// unusable: two items on one number (the later one is unreachable) and a gap that
// makes the operator wonder what they missed.
func TestMenuKeysAreUniqueAndContiguous(t *testing.T) {
	seen := map[string]string{}
	want := 1
	for _, sec := range controlMenu {
		for _, it := range sec.items {
			if prev, dup := seen[it.key]; dup {
				t.Errorf("key %q is used by both %q and %q", it.key, prev, it.label)
			}
			seen[it.key] = it.label

			if it.key != itoa(want) {
				t.Errorf("expected the next key to be %d, found %q (%s) - "+
					"keys must run 1..n with no gaps", want, it.key, it.label)
			}
			want++
		}
	}
	if want < 2 {
		t.Fatal("the menu has fewer than two items")
	}
}

// TestRenderMenuShowsEveryItem proves the rendering does not silently drop one.
func TestRenderMenuShowsEveryItem(t *testing.T) {
	var buf bytes.Buffer
	renderMenu(&buf, "control menu", plainTheme, nil)
	got := buf.String()

	if !strings.Contains(got, "VEYLIX") {
		t.Error("the header is missing")
	}
	if !strings.Contains(got, "0)") || !strings.Contains(got, "Exit") {
		t.Error("the exit option is missing")
	}
	for _, sec := range controlMenu {
		if !strings.Contains(got, sec.title) {
			t.Errorf("the section %q is missing from the rendering", sec.title)
		}
		for _, it := range sec.items {
			if !strings.Contains(got, it.label) {
				t.Errorf("menu item %q (%s) is missing from the rendering", it.key, it.label)
			}
			if !strings.Contains(got, it.hint) {
				t.Errorf("the hint for %q is missing from the rendering", it.label)
			}
		}
	}
}

// TestRenderMenuIsPlainWhenNotATerminal is the safety property for the colour
// work: piped output must contain no escape sequences at all.
//
// `sudo vey | tee /tmp/x` and a bug report pasted from a terminal are both real
// uses, and an ANSI code in either makes the text unreadable and greppable-only
// by accident.
func TestRenderMenuIsPlainWhenNotATerminal(t *testing.T) {
	var buf bytes.Buffer
	renderMenu(&buf, "control menu", plainTheme, nil)
	if strings.Contains(buf.String(), "\x1b") {
		t.Fatalf("plain rendering contains an escape sequence:\n%q", buf.String())
	}
}

// TestRenderMenuHasNoEscapeWhenTheEnvironmentForbidsColour covers NO_COLOR and
// TERM=dumb, which are the two ways an operator says "no escape codes".
func TestRenderMenuHasNoEscapeWhenTheEnvironmentForbidsColour(t *testing.T) {
	cases := []struct{ name, noColor, term string }{
		{"NO_COLOR set", "1", "xterm-256color"},
		{"TERM=dumb", "", "dumb"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", c.noColor)
			t.Setenv("TERM", c.term)
			// Even claiming a TTY must not defeat the opt-out.
			th := detectTheme(func() bool { return true })
			if th.enabled {
				t.Fatalf("colour enabled despite %s", c.name)
			}
		})
	}
}

// TestRenderMenuBoxIsAligned proves every framed line is the same width, in both
// the coloured and the plain theme. A frame that drifts is the first thing an
// operator notices and the last thing a click-through test catches.
func TestRenderMenuBoxIsAligned(t *testing.T) {
	for _, tc := range []struct {
		name  string
		th    theme
		width int
	}{
		{"plain", plainTheme, 0},
		{"styled", theme{enabled: true}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := healthLine{Installed: true, Service: "running", Ready: true,
				Reachable: true, Scheme: "https", Version: "v1.0.1"}
			var buf bytes.Buffer
			renderMenu(&buf, "control menu", tc.th, &h)

			lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
			if len(lines) < 10 {
				t.Fatalf("the menu is only %d lines; it was not rendered", len(lines))
			}
			want := runeLen(lines[0])
			for i, l := range lines {
				if strings.TrimSpace(stripANSI(l)) == "" {
					continue
				}
				if got := runeLen(l); got != want {
					t.Errorf("line %d is %d wide, want %d: %q", i+1, got, want, stripANSI(l))
				}
			}
		})
	}
}

// TestRenderMenuMarksDangerousItems: the warning must survive monochrome.
//
// The DANGER section is red on a terminal, but red is not information anyone can
// rely on - a log, a screenshot in greyscale, or a screen reader loses it. Every
// destructive item therefore also carries a " *" marker.
func TestRenderMenuMarksDangerousItems(t *testing.T) {
	var buf bytes.Buffer
	renderMenu(&buf, "control menu", plainTheme, nil)
	got := buf.String()

	for _, want := range []string{"Uninstall *", "Uninstall + purge *", "Restore *", "Reset admin *"} {
		if !strings.Contains(got, want) {
			t.Errorf("the destructive item %q is not marked in the plain rendering", want)
		}
	}
	// A non-destructive item must NOT be marked, or the marker means nothing.
	for _, notWant := range []string{"Status *", "Doctor *", "Update *"} {
		if strings.Contains(got, notWant) {
			t.Errorf("%q is marked as destructive but is not", notWant)
		}
	}
}

// TestMenuShowsHealthLine proves the summary reaches the rendered menu, since a
// status line nobody sees is the same as no status line.
func TestMenuShowsHealthLine(t *testing.T) {
	h := healthLine{Installed: true, Service: "running", Ready: true, Reachable: true,
		Scheme: "http", Version: "v1.0.1"}
	var buf bytes.Buffer
	renderMenu(&buf, "control menu", plainTheme, &h)
	got := buf.String()

	for _, want := range []string{"service", "running", "ready", "http (no TLS)", "v1.0.1"} {
		if !strings.Contains(got, want) {
			t.Errorf("the health line is missing %q; got:\n%s", want, got)
		}
	}
}

func TestFindMenuItem(t *testing.T) {
	if findMenuItem("1") == nil {
		t.Fatal("menu item 1 is missing")
	}
	if findMenuItem("999") != nil {
		t.Fatal("a non-existent key returned an item")
	}
}

// TestMenuProbesTheRealAppPort is the regression for a measured lie.
//
// On the live host the service was active and /api/ready answered 200, yet the
// menu's health line said "app unreachable", because showMenu passed "" as the
// probe origin - probeReady then built the relative URL "/api/ready", which can
// never connect. `vey status` on the same host said "readiness: ready" at the
// same moment. A summary that contradicts the command it summarises is worse
// than no summary.
func TestMenuProbesTheRealAppPort(t *testing.T) {
	// A real listener, so the probe has something to succeed against.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/ready" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"status":"ready","schema_version":29,"ui":"embedded"}`)
	}))
	defer srv.Close()

	p := newTree(t)
	write(t, p.binary(), "binary")
	write(t, p.envFile(), "VEYLIX_ADDR=127.0.0.1:8080\nVEYLIX_PUBLIC_BASE_URL=http://1.2.3.4\n")

	h := gatherHealth(p, srv.URL)
	if !h.Reachable || !h.Ready {
		t.Fatalf("gatherHealth reported reachable=%t ready=%t against a live /api/ready (%s)",
			h.Reachable, h.Ready, h.formatHealthDebug())
	}
	// And the rendered line must say ready, not unreachable.
	var buf bytes.Buffer
	renderMenu(&buf, "control menu", plainTheme, &h)
	if strings.Contains(buf.String(), "unreachable") {
		t.Errorf("the menu says unreachable against a live /api/ready:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), "ready") {
		t.Errorf("the menu does not report ready:\n%s", buf.String())
	}
}

// TestHealthLineIsHonestWhenTheAppIsDown is the negative control: the same code
// path must still say unreachable when nothing answers, or the fix above would
// have replaced a false negative with a false positive.
func TestHealthLineIsHonestWhenTheAppIsDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	addr := srv.URL
	srv.Close() // nothing is listening now

	p := newTree(t)
	write(t, p.binary(), "binary")
	write(t, p.envFile(), "VEYLIX_ADDR=127.0.0.1:8080\n")

	h := gatherHealth(p, addr)
	if h.Reachable {
		t.Fatalf("gatherHealth claimed a reachable app with nothing listening: %s", h.formatHealthDebug())
	}
	var buf bytes.Buffer
	renderMenu(&buf, "control menu", plainTheme, &h)
	if !strings.Contains(buf.String(), "unreachable") {
		t.Errorf("the menu does not say unreachable when the app is down:\n%s", buf.String())
	}
}

// TestHealthLineStoppedServiceAdvisesFirst: when the service is stopped, every
// other symptom is a consequence, so the advice names that and nothing else.
func TestHealthLineStoppedServiceAdvisesFirst(t *testing.T) {
	h := healthLine{Installed: true, Service: "stopped", Reachable: false,
		Scheme: "http", Version: "v1.0.1"}
	got := h.render(plainTheme)
	if !strings.Contains(got, "stopped") || !strings.Contains(got, "1) Start") {
		t.Errorf("a stopped service must point at Start; got:\n%s", got)
	}
	// The Doctor advice must NOT compete with it.
	if strings.Contains(got, "13) Doctor") {
		t.Errorf("a stopped service should give one instruction, not two:\n%s", got)
	}
}

// TestHealthLineHealthySaysNothing: a healthy host gets no advice line at all.
func TestHealthLineHealthySaysNothing(t *testing.T) {
	h := healthLine{Installed: true, Service: "running", Ready: true, Reachable: true,
		Scheme: "https", Version: "v1.0.1"}
	got := h.render(plainTheme)
	if strings.Contains(got, "!") {
		t.Errorf("a healthy host produced advice:\n%s", got)
	}
	if strings.Count(got, "\n") != 0 {
		t.Errorf("a healthy host produced more than one line:\n%s", got)
	}
}

// TestHealthLineNotInstalled covers the one state where nothing else is probed.
func TestHealthLineNotInstalled(t *testing.T) {
	h := healthLine{Installed: false}
	got := h.render(plainTheme)
	if !strings.Contains(got, "not installed") {
		t.Errorf("an uninstalled host is not reported as such:\n%s", got)
	}
}

// TestTruncateVisibleKeepsTheFrameIntact covers the overflow measured live: a
// 13-character version string pushed the closing bar two columns past the box.
func TestTruncateVisibleKeepsTheFrameIntact(t *testing.T) {
	cases := []struct {
		in                 string
		width, wantVisible int
	}{
		{"short", 10, 5},
		{"exactly10!", 10, 10},
		{"this is much longer than the width", 10, 10},
		// A styled string keeps its codes and still fits.
		{ansiCyan + "a long styled string" + ansiReset, 10, 10},
	}
	for _, c := range cases {
		got := truncateVisible(c.in, c.width)
		if n := runeLen(got); n > c.width {
			t.Errorf("truncateVisible(%q, %d) is %d visible chars wide, want <= %d",
				c.in, c.width, n, c.width)
		}
	}

	// A short string is returned untouched, not ellipsised.
	if got := truncateVisible("abc", 10); got != "abc" {
		t.Errorf("truncateVisible shortened a string that already fit: %q", got)
	}
	// A truncated string is marked, and the marker is the visible ellipsis, not
	// a mojibake sequence that merely looks like one in a terminal.
	cut := truncateVisible("abcdefghij", 5)
	if !strings.Contains(cut, "…") {
		t.Errorf("a truncated string is not marked: %q", cut)
	}
	if strings.Contains(cut, "\u00c3\u00a2") || strings.Contains(cut, "\u0393") {
		t.Errorf("the truncation marker is mojibake, not U+2026: %q", cut)
	}
}

// TestParseArgsAcceptsFlagsAfterPositional is the regression test for a defect
// measured on a live host: `vey downgrade v1.0.1 --restore-backup <dir>` - the
// exact command the command's own usage text prints - was refused with
// "downgrade takes exactly one version, got 4".
//
// Cause: Go's flag package stops at the first non-flag argument, so the version
// became positional and the flag plus its value were counted as two more. Every
// command with a positional followed by a flag was affected (downgrade,
// restore, domain-set), which is most of the documented surface.
func TestParseArgsAcceptsFlagsAfterPositional(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "flag after positional", args: []string{"v1.0.1", "--restore-backup", "/backups/x"}},
		{name: "two flags after positional", args: []string{"v1.0.1", "--restore-backup", "/backups/x", "--dry-run"}},
		{name: "positional last", args: []string{"--restore-backup", "/backups/x", "v1.0.1"}},
		{name: "flag=value form", args: []string{"v1.0.1", "--restore-backup=/backups/x"}},
		{name: "value that looks like a flag", args: []string{"v1.0.1", "--restore-backup", "-odd-name"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs := newFlagSet("downgrade")
			o := addCommonFlags(fs)
			rb := fs.String("restore-backup", "", "backup dir")
			rest, err := parseArgs(fs, c.args)
			if err != nil {
				t.Fatalf("parseArgs(%q) failed: %v", c.args, err)
			}
			if len(rest) != 1 || rest[0] != "v1.0.1" {
				t.Fatalf("parseArgs(%q) positionals = %q, want exactly [v1.0.1]", c.args, rest)
			}
			if *rb != "/backups/x" && *rb != "-odd-name" {
				t.Errorf("parseArgs(%q) --restore-backup = %q, want the value to survive", c.args, *rb)
			}
			if strings.Contains(c.name, "dry-run") && !o.dryRun {
				t.Errorf("parseArgs(%q) dropped --dry-run", c.args)
			}
		})
	}
}

// TestParseArgsKeepsTheDoubleDashTerminator pins the escape hatch: everything
// after `--` is positional, even if it starts with a dash.
func TestParseArgsKeepsTheDoubleDashTerminator(t *testing.T) {
	fs := newFlagSet("restore")
	_ = addCommonFlags(fs)
	fs.String("restore-backup", "", "")
	rest, err := parseArgs(fs, []string{"--", "--not-a-flag"})
	if err != nil {
		t.Fatalf("parseArgs failed: %v", err)
	}
	if len(rest) != 1 || rest[0] != "--not-a-flag" {
		t.Fatalf("positionals = %q, want [--not-a-flag]", rest)
	}
}

// TestRenderMenuSurvivesALongVersion is the integration form of the same bug: a
// long version must not break the frame.
func TestRenderMenuSurvivesALongVersion(t *testing.T) {
	h := healthLine{Installed: true, Service: "running", Ready: true, Reachable: true,
		Scheme: "https", Version: "v1.0.2-beta.3+build.20261111.abcdef0123456789"}
	var buf bytes.Buffer
	renderMenu(&buf, "control menu", plainTheme, &h)

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	want := runeLen(lines[0])
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if got := runeLen(l); got != want {
			t.Errorf("a long version broke line %d: %d wide, want %d: %q",
				i+1, got, want, l)
		}
	}
}

// TestUnknownCommandSuggestsTheRealOne is the regression for the failure that
// started this work: the operator typed `v-ui`, got "not found", and concluded
// there was no menu. A correction costs one line and prevents that.
func TestUnknownCommandSuggestsTheRealOne(t *testing.T) {
	cases := []struct{ typed, wantSubstring string }{
		{"v-ui", "vpn-platformctl"}, // no close verb: still points at `list`
		{"statuz", "status"},        // one transposition
		{"restor", "restore"},       // truncated
		{"vers", "versions"},        // prefix
		{"uninstal", "uninstall"},   // missing letter
		{"docotr", "doctor"},        // transposition
	}
	for _, c := range cases {
		t.Run(c.typed, func(t *testing.T) {
			msg := unknownCommandMessage(c.typed)
			if !strings.Contains(msg, "unknown command") {
				t.Errorf("the message does not name the command: %q", msg)
			}
			if !strings.Contains(msg, c.wantSubstring) {
				t.Errorf("unknownCommandMessage(%q) = %q, want it to mention %q",
					c.typed, msg, c.wantSubstring)
			}
			// Every miss must teach the operator where the list is.
			if !strings.Contains(msg, "list") {
				t.Errorf("the message does not point at `list`: %q", msg)
			}
		})
	}
}

// TestUnknownCommandNeverInventsAVerb: a guess is only useful if it is real. A
// suggestion that is not in the dispatch table would send the operator in a
// circle.
func TestUnknownCommandNeverInventsAVerb(t *testing.T) {
	for _, typed := range []string{"v-ui", "veylix", "xyzzy", "q", "vpn", "admin"} {
		got := closestVerb(typed)
		if got == "" {
			continue // no suggestion is a valid answer
		}
		verb := strings.TrimPrefix(got, "vpn-platformctl ")
		_, dispatched := dispatchTable[verb]
		switch verb {
		case "list", "help", "menu", "version":
			continue // handled in run(), not the table
		}
		if !dispatched {
			t.Errorf("closestVerb(%q) = %q, which is not a real command", typed, got)
		}
	}
}

// TestSuggestCommandResolvesMenuWords: in the menu, typing a word instead of a
// number is the same mistake in a different place.
func TestSuggestCommandResolvesMenuWords(t *testing.T) {
	cases := []struct{ typed, wantPrefix string }{
		{"start", "1)"},
		{"status", "4)"},
		{"uninstall", "19)"},
		{"backup", "11)"},
		{"doctor", "13)"},
	}
	for _, c := range cases {
		t.Run(c.typed, func(t *testing.T) {
			got := suggestCommand(c.typed)
			if !strings.HasPrefix(got, c.wantPrefix) {
				t.Errorf("suggestCommand(%q) = %q, want it to start with %q",
					c.typed, got, c.wantPrefix)
			}
		})
	}

	// Gibberish must produce no suggestion rather than a random one.
	for _, junk := range []string{"", "   ", "zzzzzz", "!!!!"} {
		if got := suggestCommand(junk); got != "" {
			t.Errorf("suggestCommand(%q) = %q, want no suggestion", junk, got)
		}
	}
}

// TestListShowsEveryMenuVerb proves `vey list` cannot hide a command: it is the
// discovery surface, so a missing entry is exactly the bug it exists to fix.
func TestListShowsEveryMenuVerb(t *testing.T) {
	got := captureStdout(func() {
		if err := cmdList(newTree(t), []string{}); err != nil {
			t.Fatalf("cmdList: %v", err)
		}
	})
	for _, sec := range controlMenu {
		if !strings.Contains(got, sec.title) {
			t.Errorf("the section %q is missing from `list`", sec.title)
		}
		for _, it := range sec.items {
			cmd := "vey " + strings.Join(it.args, " ")
			if !strings.Contains(got, cmd) {
				t.Errorf("`%s` is missing from `list`", cmd)
			}
		}
	}
	// The commands that are not menu items must be listed too.
	for _, want := range []string{"vey menu", "vey list", "vey help"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing from `list`", want)
		}
	}
}

// TestListFilterNarrowsOutput: 24 lines is still a lot when the operator knows
// roughly what they want.
func TestListFilterNarrowsOutput(t *testing.T) {
	got := captureStdout(func() {
		if err := cmdList(newTree(t), []string{"cert"}); err != nil {
			t.Fatalf("cmdList: %v", err)
		}
	})
	if !strings.Contains(got, "vey cert") {
		t.Errorf("filtering for \"cert\" lost the Certificate command:\n%s", got)
	}
	if strings.Contains(got, "start veylixd") {
		t.Errorf("filtering for \"cert\" still showed Start:\n%s", got)
	}

	// A term that matches nothing must say so rather than print an empty page.
	none := captureStdout(func() {
		if err := cmdList(newTree(t), []string{"zzzz"}); err != nil {
			t.Fatalf("cmdList: %v", err)
		}
	})
	if !strings.Contains(none, "nothing matches") {
		t.Errorf("an empty filter result printed nothing useful:\n%s", none)
	}
}

// itoa avoids importing strconv for one call in a test helper.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
