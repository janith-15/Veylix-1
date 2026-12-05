package main

import (
	"fmt"
	"strings"
)

// healthLine is the one-line summary the menu shows above the options.
//
// 3X-UI's script prints "Panel state: Running / Start automatically: Yes /
// xray state: Running" before its menu, and that single line is most of why the
// script feels usable: an operator opening it to *find out what is wrong* sees
// the answer immediately instead of choosing "Check Status" to discover it.
//
// Veylix has more to summarise than a panel does, so this collapses the four
// facts that actually decide what the operator should do next:
//
//	service   is veylixd running at all
//	ready     does /api/ready answer 200 (the only proof the app works)
//	scheme    https or http - decides whether "Change domain" is urgent
//	version   which release is installed
//
// It is READ-ONLY. It starts nothing, writes nothing and takes no lock, so
// printing it can never be the reason a menu fails to open. Every probe is
// already bounded by the HTTP timeout in probeReady; a hung or absent daemon
// produces "down", not a hang.
type healthLine struct {
	Installed bool
	Service   string // "running" / "stopped" / "unknown"
	Ready     bool
	Reachable bool
	Scheme    string // "https" / "http" / ""
	Version   string
	Host      string // the public host, for the "customers go to" hint
}

// gatherHealth builds the summary from the same sources `status` uses, so the
// menu line and `vey status` can never disagree.
//
// A missing binary short-circuits: there is nothing else to probe, and running
// `systemctl is-active` against a unit that does not exist invites a misleading
// answer.
func gatherHealth(p paths, base string) healthLine {
	h := healthLine{Installed: fileExists(p.binary()), Service: "unknown"}
	if !h.Installed {
		return h
	}

	if have("systemctl") {
		if serviceActive(runner{}, "veylixd") {
			h.Service = "running"
		} else {
			h.Service = "stopped"
		}
	}

	if rep, err := probeReady(base); err == nil {
		h.Reachable = true
		h.Ready = rep.Status == "ready"
	}

	// Scheme comes from what the install serves, not from a port number -
	// D-144. An empty env file (installed by hand) reports "" rather than
	// guessing "https".
	if data, ok := readEnvKey(p.envFile(), "VEYLIX_PUBLIC_BASE_URL"); ok {
		if strings.HasPrefix(data, "http://") {
			h.Scheme = "http"
		} else {
			h.Scheme = "https"
		}
	}
	h.Host = configuredDomain(p.envFile())
	h.Version = version
	return h
}

// render writes the summary. It is deliberately one line plus one optional
// warning: the menu below it must stay on one screen in an 80x24 terminal even
// with the 20 items and two headings.
func (h healthLine) render(t theme) string {
	if !h.Installed {
		return t.red("* veylixd is not installed") +
			t.dim("  -  run install.sh, or set VEYLIX_BIN_DIR")
	}

	var b strings.Builder
	b.WriteString("  ")
	b.WriteString(t.dim("service "))
	b.WriteString(h.serviceWord(t))
	b.WriteString(t.dim("  ·  app "))
	b.WriteString(h.appWord(t))
	b.WriteString(t.dim("  ·  "))
	b.WriteString(h.schemeWord(t))
	if h.Version != "" {
		b.WriteString(t.dim("  ·  "))
		b.WriteString(t.cyan(h.Version))
	}

	// The second line exists only when it changes what the operator should do.
	// A green summary gets no advice; silence is the correct output when
	// nothing is wrong.
	if warn := h.advice(t); warn != "" {
		b.WriteString("\n  ")
		b.WriteString(warn)
	}
	return b.String()
}

func (h healthLine) serviceWord(t theme) string {
	switch h.Service {
	case "running":
		return t.green("running")
	case "stopped":
		return t.red("stopped")
	default:
		return t.yellow("unknown")
	}
}

func (h healthLine) appWord(t theme) string {
	switch {
	case h.Ready:
		return t.green("ready")
	case h.Reachable:
		return t.yellow("not ready")
	default:
		return t.red("unreachable")
	}
}

func (h healthLine) schemeWord(t theme) string {
	switch h.Scheme {
	case "https":
		return t.green("https")
	case "http":
		return t.yellow("http (no TLS)")
	default:
		return t.dim("scheme unknown")
	}
}

// advice returns the single most useful sentence, or "" when nothing is wrong.
//
// Priority is deliberate: a stopped service explains every other symptom, so it
// is named first and nothing else is said - two problems on screen make the
// operator fix the wrong one.
func (h healthLine) advice(t theme) string {
	switch {
	case h.Service == "stopped":
		return t.yellow("! veylixd is stopped - run 1) Start") +
			t.dim(" (nothing else works until it runs)")
	case !h.Ready && h.Reachable:
		return t.yellow("! running but not ready - run 13) Doctor") +
			t.dim(" for the failing check")
	case !h.Reachable:
		return t.yellow("! /api/ready did not answer - run 13) Doctor") +
			t.dim(" for the reason")
	case h.Scheme == "http":
		return t.dim("no TLS - plain HTTP. Run 15) Change domain to fix")
	}
	return ""
}

// String is for tests and --json style callers: it is the plain, uncoloured
// form, so a test never has to strip ANSI to assert on it.
func (h healthLine) String() string {
	return h.render(plainTheme)
}

// formatHealthDebug is used by the `menu --health` escape hatch and by tests: one
// field per line, no colour, no prose.
func (h healthLine) formatHealthDebug() string {
	return fmt.Sprintf("installed=%t service=%s ready=%t reachable=%t scheme=%s version=%s host=%s",
		h.Installed, h.Service, h.Ready, h.Reachable, h.Scheme, h.Version, h.Host)
}
