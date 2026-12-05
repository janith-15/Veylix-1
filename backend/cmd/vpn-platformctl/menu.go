package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// cmdMenu is the `menu` subcommand: open the control menu explicitly.
//
// It exists because `vpn-platformctl` with no arguments already opens the menu,
// but a launcher script, a systemd ExecStart and a human all need a form that
// cannot be confused with "run the default command". It also makes the menu
// reachable when stdin is not a terminal while a controlling terminal exists -
// the same /dev/tty distinction the installer had to learn (D-124).
func cmdMenu(_ paths, args []string) error {
	fs := newFlagSet("menu")
	rest, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(rest) > 0 {
		return usagef("menu takes no arguments")
	}
	return showMenu("VEYLIX CONTROL MENU")
}

// menuItem is one line of the control menu.
//
// The menu is DATA, not a switch inside a print loop, for one reason: a test can
// then assert that every item points at a command that actually exists. A menu
// entry that runs nothing is a lie to the operator, and it is the failure mode
// this file exists to make impossible.
type menuItem struct {
	key   string   // the number typed to choose it
	label string   // what the operator reads
	hint  string   // what it does
	args  []string // passed to run() exactly as if typed on the command line
	// needsTTY marks an item that prompts for input. It is refused when the
	// menu is not attached to a terminal, because the prompt would hang.
	needsTTY bool
}

// menuSection groups items under a heading.
type menuSection struct {
	title string
	items []menuItem
}

// controlMenu is the whole thing. Keep it in sync with printUsage: both describe
// the same commands, and menu_test.go asserts every item's verb is one the
// dispatcher accepts.
var controlMenu = []menuSection{
	{
		title: "Service",
		items: []menuItem{
			{key: "1", label: "Start", hint: "start veylixd", args: []string{"start"}},
			{key: "2", label: "Stop", hint: "stop veylixd", args: []string{"stop"}},
			{key: "3", label: "Restart", hint: "restart veylixd", args: []string{"restart"}},
			{key: "4", label: "Status", hint: "full health report", args: []string{"status"}},
			{key: "5", label: "Logs", hint: "end of the service log", args: []string{"logs"}},
			{key: "6", label: "Enable autostart", hint: "start on boot", args: []string{"enable"}},
			{key: "7", label: "Disable autostart", hint: "do not start on boot", args: []string{"disable"}},
		},
	},
	{
		title: "Maintain",
		items: []menuItem{
			{key: "8", label: "Update", hint: "latest release", args: []string{"update"}},
			{key: "9", label: "Versions", hint: "list releases", args: []string{"versions"}},
			{key: "10", label: "Downgrade", hint: "older release", args: []string{"downgrade"}, needsTTY: true},
			{key: "11", label: "Backup", hint: "take one now", args: []string{"backup"}},
			{key: "12", label: "Restore", hint: "from a backup", args: []string{"restore"}, needsTTY: true},
			{key: "13", label: "Doctor", hint: "diagnose this host", args: []string{"doctor"}},
			{key: "14", label: "Repair", hint: "re-render and reload", args: []string{"repair"}},
		},
	},
	{
		title: "Domain & access",
		items: []menuItem{
			{key: "15", label: "Change domain", hint: "new domain, new TLS", args: []string{"domain-set"}, needsTTY: true},
			{key: "16", label: "Change ports", hint: "https / http / app", args: []string{"ports", "set"}, needsTTY: true},
			{key: "17", label: "Certificate", hint: "check the TLS cert", args: []string{"cert"}},
			{key: "18", label: "Reset admin", hint: "new owner password", args: []string{"reset-admin"}, needsTTY: true},
		},
	},
	{
		title: "Danger",
		items: []menuItem{
			{key: "19", label: "Uninstall", hint: "remove, keep data", args: []string{"uninstall"}, needsTTY: true},
			{key: "20", label: "Uninstall + purge", hint: "remove EVERYTHING", args: []string{"uninstall", "--purge-data"}, needsTTY: true},
		},
	},
}

// menuWidth is the column the hint text starts at.
const menuWidth = 24

// findMenuItem returns the item for a key, or nil.
func findMenuItem(key string) *menuItem {
	for _, sec := range controlMenu {
		for i := range sec.items {
			if sec.items[i].key == key {
				return &sec.items[i]
			}
		}
	}
	return nil
}

// renderMenu writes the menu to w. It is separate from showMenu so a test can
// assert the rendering without a terminal.
//
// The frame is box-drawing, matching what an operator already recognises from
// 3X-UI's `x-ui` script: the shape is doing real work there, because "the panel
// script" and "a wall of shell output" must not look alike. Colour is applied
// only through theme, which is a no-op when stdout is not a terminal.
//
// Two things a test can rely on, both asserted in menu_test.go:
//
//   - Every label and hint appears, so an item cannot be silently dropped.
//   - Widths are computed from rune counts, not bytes, so a hint containing a
//     non-ASCII character cannot push the frame out of alignment.
func renderMenu(w io.Writer, header string, t theme, health *healthLine) {
	const inner = 66 // characters between the vertical bars
	// labelCol is where the hint starts, measured from the leading space. It is
	// wide enough for the longest label plus its " *" dangerous marker (20
	// characters: "Uninstall + purge *"), so a hint never runs past the frame.
	const labelCol = 24
	bar := t.dim("│")

	rule := func(left, mid, right string) {
		fmt.Fprintln(w, t.dim(left+strings.Repeat("─", inner)+right))
	}
	// row prints one line of the frame with the text left-aligned inside it.
	// Padding is computed from the VISIBLE width, so a styled row and a plain row
	// are the same width.
	row := func(s string) {
		pad := inner - 1 - runeLen(s)
		if pad < 0 {
			pad = 0
		}
		fmt.Fprintf(w, "%s%s%s\n", bar, " "+s+strings.Repeat(" ", pad), bar)
	}
	// rowLines is row for content that may span lines: the health summary adds a
	// second, indented advice line and both must stay inside the frame.
	//
	// Each line is TRUNCATED to the frame rather than allowed to spill. A version
	// string or a long host can be arbitrarily long, and a line that overruns the
	// border is the first thing an operator sees - measured live: a 13-character
	// version pushed the closing bar two columns past the box.
	rowLines := func(s string) {
		for _, line := range strings.Split(s, "\n") {
			row(truncateVisible(line, inner-1))
		}
	}

	rule("┌", "─", "┐")
	title := t.bold("VEYLIX") + "  " + t.dim(header)
	row(padTo(title, "", inner-1))
	rule("├", "─", "┤")
	if health != nil {
		rowLines(health.render(t))
		rule("├", "─", "┤")
	}

	for _, sec := range controlMenu {
		row(t.cyan(sec.title))
		for _, it := range sec.items {
			// A destructive item is red AND carries a marker, so the warning
			// survives a monochrome terminal or a copied log.
			text := it.label
			if isDangerous(it) {
				text = t.red(it.label) + " *"
			}
			// Width is measured on the UNSTYLED text plus the marker: the ANSI
			// codes must not count, or a coloured menu would drift.
			visible := runeLen(it.label) + boolLen(isDangerous(it))*2
			pad := labelCol - visible
			if pad < 2 {
				pad = 2
			}
			row(fmt.Sprintf("%s %s%s%s", t.bold(fmt.Sprintf("%2s)", it.key)),
				text, strings.Repeat(" ", pad), t.dim(it.hint)))
		}
		rule("├", "─", "┤")
	}
	row(fmt.Sprintf("%s %s%s%s", t.bold(" 0)"), "Exit",
		strings.Repeat(" ", labelCol-4), t.dim("leave the menu")))
	rule("└", "─", "┘")
}

// isDangerous marks the items that destroy something or lock an operator out.
//
// It is derived from the args rather than a field so it cannot drift: an item is
// dangerous exactly when it runs uninstall, or when it can leave a host
// unreachable (restore, reset-admin). A new dangerous verb must be added here,
// which is a deliberate one-line review point.
func isDangerous(it menuItem) bool {
	if len(it.args) == 0 {
		return false
	}
	switch it.args[0] {
	case "uninstall", "restore", "reset-admin":
		return true
	}
	return false
}

func boolLen(b bool) int {
	if b {
		return 1
	}
	return 0
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// padTo places right at the far end of a line of the given inner width.
func padTo(left, right string, inner int) string {
	const gap = 3
	pad := inner - runeLen(left) - runeLen(right) - gap
	if pad < 1 {
		pad = 1
	}
	return left + strings.Repeat(" ", pad) + right
}

// runeLen counts display characters. len() would count bytes and mis-align a
// frame that contains a multi-byte character.
func runeLen(s string) int { return len([]rune(stripANSI(s))) }

// truncateVisible shortens a styled string to at most width visible characters,
// keeping its escape sequences intact and closing with a reset.
//
// Truncation is measured on visible characters, so the result cannot be wider
// than the frame however long the input was. An ellipsis marks the cut so the
// operator can see that something was removed rather than reading a truncated
// word as complete.
func truncateVisible(s string, width int) string {
	if runeLen(s) <= width {
		return s
	}
	if width < 2 {
		return ""
	}
	var b strings.Builder
	visible, esc := 0, false
	for _, r := range s {
		switch {
		case esc:
			b.WriteRune(r)
			if r == 'm' {
				esc = false
			}
			continue
		case r == '\x1b':
			esc = true
			b.WriteRune(r)
			continue
		}
		if visible >= width-1 {
			break
		}
		b.WriteRune(r)
		visible++
	}
	// Only close the style if one was opened, so plain output stays plain.
	out := b.String() + "…"
	if strings.ContainsRune(s, '\x1b') {
		out += ansiReset
	}
	return out
}

// stripANSI removes escape sequences so widths are measured on visible text.
func stripANSI(s string) string {
	var b strings.Builder
	esc := false
	for _, r := range s {
		switch {
		case esc:
			if r == 'm' {
				esc = false
			}
		case r == '\x1b':
			esc = true
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// runFromMenu executes one selection.
//
// Every item delegates to run(), the same function main() uses. That is the
// point: the menu cannot do anything the command line cannot, so there is no
// second implementation to drift, and every --dry-run guarantee still applies.
func runFromMenu(item *menuItem, interactive bool, w io.Writer) error {
	if item.needsTTY && !interactive {
		fmt.Fprintf(w, "\n  %s needs a terminal to ask you a question; run `vpn-platformctl %s` directly.\n",
			item.label, strings.Join(item.args, " "))
		return nil
	}
	return run(item.args)
}

// menu is the interactive loop over stdin/stdout.
//
// health is probed ONCE per refresh rather than held for the session: an
// operator who starts the service from item 1 must see the line go green when
// they come back, otherwise the summary contradicts the action they just took.
func menu(in io.Reader, outW io.Writer, p paths, base string, t theme) error {
	scanner := bufio.NewScanner(in)

	for {
		h := gatherHealth(p, base)
		fmt.Fprintln(outW)
		renderMenu(outW, "control menu", t, &h)
		fmt.Fprint(outW, "\n"+t.bold("Select an option [0-19]: "))

		if !scanner.Scan() {
			// EOF (Ctrl-D or a closed pipe): leave cleanly rather than loop.
			fmt.Fprintln(outW)
			return nil
		}
		choice := strings.TrimSpace(scanner.Text())

		if choice == "0" || strings.EqualFold(choice, "q") || strings.EqualFold(choice, "exit") {
			fmt.Fprintln(outW, "bye.")
			return nil
		}

		item := findMenuItem(choice)
		if item == nil {
			fmt.Fprintln(outW)
			if suggest := suggestCommand(choice); suggest != "" {
				fmt.Fprintf(outW, "  %s is not an option. Did you mean %s?\n",
					t.yellow(fmt.Sprintf("%q", choice)), t.bold(suggest))
				fmt.Fprintln(outW, t.dim("  Type a number from the list, or 0 to exit."))
			} else {
				fmt.Fprintf(outW, "  %s is not an option. Type a number from the list, or 0 to exit.\n",
					t.yellow(fmt.Sprintf("%q", choice)))
			}
			continue
		}

		fmt.Fprintln(outW)
		if err := runFromMenu(item, isInteractive(), outW); err != nil {
			// Report and return to the menu: one failed action must not close
			// the session and make the operator type their way back in.
			fmt.Fprintf(outW, "\n%s %v\n", t.red("vpn-platformctl:"), err)
			fmt.Fprintln(outW, t.dim("  (back at the menu)"))
		}
		fmt.Fprint(outW, "\n"+t.dim("Press Enter to return to the menu..."))
		if !scanner.Scan() {
			return nil
		}
	}
}

// suggestCommand offers the closest real choice for a mistyped menu selection.
//
// It exists because the measured failure that brought an operator here was
// typing a name that does not exist and getting nothing useful back. In the menu
// the equivalent is typing "start" instead of "1", so a word is resolved against
// both the item labels and the verbs they run - "start" finds 1) Start, and
// "uninstall" finds 19). It is deliberately conservative: a poor match returns ""
// rather than guessing.
func suggestCommand(choice string) string {
	q := strings.ToLower(strings.TrimSpace(choice))
	if q == "" {
		return ""
	}
	type cand struct {
		key   string
		score int
	}
	var best cand
	consider := func(key, text string, base int) {
		s := similarity(q, strings.ToLower(text))
		if s < 60 {
			return
		}
		if s+base > best.score {
			best = cand{key: key, score: s + base}
		}
	}
	for _, sec := range controlMenu {
		for _, it := range sec.items {
			// A label match is the more likely intent, so it scores slightly
			// higher than a verb match of the same quality.
			consider(it.key, it.label, 10)
			if len(it.args) > 0 {
				consider(it.key, it.args[0], 0)
			}
		}
	}
	if best.key == "" {
		return ""
	}
	if it := findMenuItem(best.key); it != nil {
		return fmt.Sprintf("%s) %s", it.key, it.label)
	}
	return ""
}

// similarity is a small, dependency-free prefix/substring/Levenshtein blend.
// A full fuzzy library would be a new dependency for one hint line; this is
// enough to map "start" -> Start and "uninstal" -> Uninstall.
//
// Prefix matches are ranked by how much of the candidate was typed, so the
// CLOSEST length wins: "vers" prefixes both "version" and "versions", and the
// operator meant the verb whose remaining tail is shorter. Scoring them equally
// picked `version` - which is not the command they wanted.
func similarity(q, text string) int {
	switch {
	case text == q:
		return 100
	case strings.HasPrefix(text, q):
		// 90 when the whole candidate was typed as a prefix; tapering as the
		// unmatched tail grows.
		score := 90 - (len(text)-len(q))*3
		if score < 61 {
			score = 61
		}
		return score
	case strings.Contains(text, q):
		return 70
	}
	d := levenshtein(q, text)
	if d <= 2 {
		return 60
	}
	return 0
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = minInt(minInt(cur[j-1]+1, prev[j]+1), prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// showMenu is what `vpn-platformctl` with no arguments runs.
//
// It refuses to start the loop when there is no terminal to read a choice from:
// a menu that cannot read would block forever under a pipe, and
// `vpn-platformctl | grep status` hanging is a worse bug than printing help.
func showMenu(header string) error {
	if !isInteractive() {
		printUsage(os.Stdout)
		return nil
	}
	p := defaultPaths()
	// The probe origin must be resolved the same way every command resolves it.
	// Passing "" here made gatherHealth probe the relative URL "/api/ready",
	// which cannot connect - so a healthy host rendered "app unreachable" on the
	// menu while `vey status` on the same host said "readiness: ready". Measured
	// live: service running, /api/ready 200, menu showing unreachable.
	base := defaultBaseURL(p.envFile())
	return menu(os.Stdin, os.Stdout, p, base, detectTheme(stdoutIsTTY))
}

// isInteractive reports whether stdin is a terminal. stdout is deliberately not
// checked: `vpn-platformctl > file` at a keyboard should still work.
//
// It is a variable so tests can force each branch without a pty; production
// never assigns to it.
var isInteractive = stdinIsTTY
