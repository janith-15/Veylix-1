package main

import (
	"fmt"
	"strings"
)

// cmdList prints every verb grouped the way the menu groups them, with when to
// reach for each.
//
// The measured failure this answers: an operator could type `v-ui`, get nothing,
// and conclude the tool had no menu at all. The menu existed the whole time. A
// 40-verb usage dump does not solve that - it assumes the operator already knows
// the word to look for. `vey list` answers "what can this thing do" in one
// screen, and `vey list <term>` narrows it when 40 lines is still too many.
//
// It delegates nothing: it prints, and every entry names the exact command, so
// copying a line from it works.
func cmdList(_ paths, args []string) error {
	fs := newFlagSet("list")
	o := addCommonFlags(fs)
	rest, err := parseArgs(fs, args)
	if err != nil {
		return err
	}

	filter := strings.ToLower(strings.TrimSpace(strings.Join(rest, " ")))
	t := detectTheme(stdoutIsTTY)

	if o.json {
		return printJSON(listDoc(filter))
	}

	shown := 0
	for _, sec := range controlMenu {
		var lines []string
		for _, it := range sec.items {
			cmd := "vey " + strings.Join(it.args, " ")
			if filter != "" && !matchesFilter(filter, it.label, it.hint, cmd) {
				continue
			}
			lines = append(lines, fmt.Sprintf("  %-28s %s", t.bold(cmd), t.dim(it.hint)))
		}
		if len(lines) == 0 {
			continue
		}
		shown += len(lines)
		fmt.Printf("\n%s\n", t.cyan(sec.title))
		for _, l := range lines {
			fmt.Println(l)
		}
	}

	// The verbs that are not menu items still exist and must not be hidden: a
	// command nobody can find is a command nobody uses.
	extra := [][2]string{
		{"vey menu", "the numbered menu (same as bare `vey`)"},
		{"vey list [term]", "this list, optionally narrowed"},
		{"vey help", "full usage with every flag"},
		{"vey backup | restore <dir>", "database and keys"},
	}
	var extraLines []string
	for _, e := range extra {
		if filter == "" || matchesFilter(filter, e[0], e[1], e[0]) {
			extraLines = append(extraLines,
				fmt.Sprintf("  %-28s %s", t.bold(e[0]), t.dim(e[1])))
		}
	}
	if len(extraLines) > 0 {
		shown += len(extraLines)
		fmt.Printf("\n%s\n", t.cyan("Also"))
		for _, l := range extraLines {
			fmt.Println(l)
		}
	}

	if shown == 0 {
		fmt.Printf("\n  nothing matches %q.\n", filter)
		fmt.Println(t.dim("  run `vey list` with no term to see everything"))
		return nil
	}
	fmt.Printf("\n%s\n", t.dim("Run any command as root: prefix it with sudo."))
	return nil
}

func matchesFilter(filter string, fields ...string) bool {
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), filter) {
			return true
		}
	}
	return false
}

// listDoc is the machine-readable form, so a shell completion script or a
// wrapper can enumerate the verbs without scraping the human output.
func listDoc(filter string) map[string]any {
	type entry struct {
		Name     string   `json:"name"`
		Command  string   `json:"command"`
		Args     []string `json:"args"`
		Hint     string   `json:"hint"`
		Section  string   `json:"section"`
		Danger   bool     `json:"dangerous"`
		NeedsTTY bool     `json:"needs_tty"`
	}
	var sections []map[string]any
	var all []entry
	for _, sec := range controlMenu {
		var items []entry
		for _, it := range sec.items {
			cmd := "vey " + strings.Join(it.args, " ")
			if filter != "" && !matchesFilter(filter, it.label, it.hint, cmd) {
				continue
			}
			e := entry{
				Name: it.label, Command: cmd, Args: it.args, Hint: it.hint,
				Section: sec.title, Danger: isDangerous(it), NeedsTTY: it.needsTTY,
			}
			items = append(items, e)
			all = append(all, e)
		}
		if len(items) > 0 {
			sections = append(sections, map[string]any{"title": sec.title, "items": items})
		}
	}
	// The section order is authored in controlMenu and must be preserved, so the
	// sections slice is returned as built - no sorting pass.
	return map[string]any{"sections": sections, "count": len(all)}
}
