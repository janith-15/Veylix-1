// Command vpn-platformctl is the permanent operations CLI for a Veylix
// installation.
//
// It exists because an installer is a one-time bootstrap: once a host is running,
// every subsequent change (a new release, a new domain, a backup, a rollback)
// must be doable without re-running `install.sh`. Writing that logic in Go rather
// than shell gives three things a shell copy cannot: it is versioned with the
// binary it manages, it is covered by the same `go test` gate, and it cannot
// drift from a second implementation of the same preflight checks.
//
// Design rules (docs/INSTALLATION_DESIGN.md Â§3, Â§5-P3):
//
//   - Every destructive command takes a backup first, or refuses.
//   - `--dry-run` is honoured by every mutation, not just the top-level one.
//   - A remote/observable effect is never claimed from local state alone: the
//     only proof that the service is up is a 200 from /api/ready.
//   - No output path can print a key, a token or database content.
//
// Architecture: this lives in cmd/, the wiring layer. It holds no business
// rules and imports only the stdlib-only internal/versioning leaf (for numeric version comparison) â€” it shells out to the documented
// system tools (systemctl, caddy) and talks to the local API over HTTP.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// version is set at build time:
//
//	go build -ldflags "-X main.version=v1.4.0"
var version = "dev"

// Exit codes an operator and a script can both rely on.
const (
	exitOK         = 0
	exitFailed     = 1 // anything that failed
	exitUsage      = 2 // bad arguments
	exitIncomplete = 3 // installed but not publicly served (e.g. ACME failed)
)

// paths is the fixed layout. Every value can be overridden by an environment
// variable so the CLI can be exercised against a throwaway tree in tests; the
// defaults are the documented production layout.
type paths struct {
	BinDir    string // where veylixd lives
	ConfigDir string // /etc/veylix
	DataDir   string // /var/lib/veylix
	BackupDir string // /var/backups/veylix
	UnitPath  string // the systemd unit file
	Caddyfile string // the Caddy config
	LockPath  string
}

func defaultPaths() paths {
	return paths{
		BinDir:    envOr("VEYLIX_BIN_DIR", "/usr/local/bin"),
		ConfigDir: envOr("VEYLIX_CONFIG_DIR", "/etc/veylix"),
		DataDir:   envOr("VEYLIX_DATA_DIR", "/var/lib/veylix"),
		BackupDir: envOr("VEYLIX_BACKUP_DIR", "/var/backups/veylix"),
		UnitPath:  envOr("VEYLIX_UNIT_PATH", "/etc/systemd/system/veylixd.service"),
		Caddyfile: envOr("VEYLIX_CADDYFILE", "/etc/caddy/Caddyfile"),
		LockPath:  envOr("VEYLIX_LOCK_PATH", "/run/veylix-install.lock"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadEnvFile reads KEY=value lines from the install's veylix.env into the
// process environment.
//
// The daemon gets this file from systemd's `EnvironmentFile=`, but the CLI is
// started from a shell (or the control menu) and inherited nothing - so every
// value the installer recorded there was invisible to it. That is why
// `sudo vey versions` printed "repo: your-org/veylix" on a host whose
// veylix.env said VEYLIX_REPO=janith-15/Veylix-1, while the same binary with the
// variable exported by hand read the release feed correctly.
//
// A variable already present in the environment always wins: that keeps
// `VEYLIX_REPO=x vey versions` and the test suite able to override the file,
// and it means a deliberate one-off cannot be silently undone by the file.
//
// The file holds two secrets (VEYLIX_ENCRYPTION_KEY, VEYLIX_SESSION_KEY). They
// are loaded the same way the daemon loads them and are never printed; every
// command that reads them does so only to fingerprint them.
func loadEnvFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return // no file: every envOr falls back, which is the documented default
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		// A quoted value is unquoted; an empty value is left unset so envOr's
		// fallback still applies rather than returning "".
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if val == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue // the caller's environment wins
		}
		_ = os.Setenv(key, val)
	}
}

func (p paths) binary() string  { return p.BinDir + "/veylixd" }
func (p paths) prevBin() string { return p.BinDir + "/veylixd.prev" }
func (p paths) dbFile() string  { return p.DataDir + "/veylix.db" }
func (p paths) envFile() string { return p.ConfigDir + "/veylix.env" }
func (p paths) encKey() string  { return p.ConfigDir + "/enc.key" }
func (p paths) sessKey() string { return p.ConfigDir + "/session.key" }

// opt holds the flags every command shares.
type opt struct {
	dryRun bool
	json   bool
	base   string // the loopback origin to probe
}

func main() {
	loadEnvFile(defaultPaths().envFile())
	if err := run(os.Args[1:]); err != nil {
		var ue usageError
		if errors.As(err, &ue) {
			fmt.Fprintf(os.Stderr, "vpn-platformctl: %v\n", ue.err)
			fmt.Fprintf(os.Stderr, "\nrun 'vpn-platformctl help' for usage\n")
			os.Exit(exitUsage)
		}
		var ie incompleteError
		if errors.As(err, &ie) {
			fmt.Fprintf(os.Stderr, "vpn-platformctl: %v\n", ie.err)
			os.Exit(exitIncomplete)
		}
		fmt.Fprintf(os.Stderr, "vpn-platformctl: %v\n", err)
		os.Exit(exitFailed)
	}
	os.Exit(exitOK)
}

type usageError struct{ err error }

func (u usageError) Error() string { return u.err.Error() }

type incompleteError struct{ err error }

func (i incompleteError) Error() string { return i.err.Error() }

func usagef(format string, args ...any) error {
	return usageError{err: fmt.Errorf(format, args...)}
}

// dispatchTable maps every accepted verb to its handler.
//
// It is a map rather than a switch so the menu has something to be tested
// against: menu_test.go asserts every item in controlMenu names a key that
// exists here. A switch would make that unaskable, and a menu item pointing at a
// missing verb is exactly the failure this guards.
var dispatchTable = map[string]func(paths, []string) error{
	"status":      cmdStatus,
	"doctor":      cmdDoctor,
	"versions":    cmdVersions,
	"update":      cmdUpdate,
	"downgrade":   cmdDowngrade,
	"rollback":    cmdRollback,
	"domain-set":  cmdDomainSet,
	"ports":       cmdPorts,
	"backup":      cmdBackup,
	"restore":     cmdRestore,
	"repair":      cmdRepair,
	"logs":        cmdLogs,
	"cert":        cmdCert,
	"reset-admin": cmdResetAdmin,
	"uninstall":   cmdUninstall,
	"list":        cmdList,
}

// serviceVerbs are the systemd lifecycle verbs; each maps to cmdService with its
// own verb, so they are registered programmatically rather than four times over.
var serviceVerbs = []string{"start", "stop", "restart", "enable", "disable"}

func init() {
	for _, v := range serviceVerbs {
		verb := v // capture per iteration
		dispatchTable[verb] = func(p paths, args []string) error {
			return cmdService(p, args, verb)
		}
	}

	// `menu` is registered here, not in the map literal above, because it closes
	// the loop: dispatchTable -> cmdMenu -> showMenu -> menu -> runFromMenu ->
	// run -> dispatchTable. Go rejects that as an initialization cycle when it is
	// written in the literal. Assigning in init() breaks the cycle at the point
	// where the table already exists.
	//
	// It must still be IN the table: menu_test.go proves every menu item names a
	// dispatched verb, and "open the menu" is itself an item callers rely on.
	dispatchTable["menu"] = cmdMenu
}

// run dispatches a subcommand. Every command is explicit: an unknown word is a
// usage error, never a silent no-op.
func run(args []string) error {
	if len(args) == 0 {
		// No arguments is the operator sitting at a keyboard asking "what now?".
		// showMenu answers with the control menu, and falls back to the usage
		// text when stdin is a pipe so a script never blocks on a prompt.
		return showMenu("VEYLIX CONTROL MENU")
	}

	cmd := args[0]
	rest := args[1:]
	p := defaultPaths()

	switch cmd {
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return nil
	case "version", "--version", "-v":
		fmt.Printf("vpn-platformctl %s\n", version)
		return nil
	case "menu":
		return showMenu("VEYLIX CONTROL MENU")
	}

	if fn, ok := dispatchTable[cmd]; ok {
		return fn(p, rest)
	}

	// An unknown word is the measured failure that started all of this: the
	// operator typed `v-ui`, nothing existed, and the conclusion was "there is
	// no menu". A bare "unknown command" is technically honest and practically
	// useless, so the error names the closest real verb and points at `list`.
	return usagef("%s", unknownCommandMessage(cmd))
}

// unknownCommandMessage builds the correction shown for an unrecognised verb.
//
// It offers the closest match from the dispatch table AND the menu, because the
// two overlaps: `status` is a verb with no menu item, `uninstall` is both. The
// suggestion is scored conservatively - a wrong guess is worse than none,
// because the operator will run what it says.
func unknownCommandMessage(word string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "unknown command %q", word)

	if s := closestVerb(word); s != "" {
		fmt.Fprintf(&b, "\n\n  did you mean  %s", s)
	}
	b.WriteString("\n\n  `vpn-platformctl list` shows every command, grouped the way")
	b.WriteString("\n  the menu groups them. `vpn-platformctl` with no arguments")
	b.WriteString("\n  opens the numbered menu.")
	return b.String()
}

// closestVerb returns the nearest verb as a runnable command line, or "".
func closestVerb(word string) string {
	q := strings.ToLower(strings.TrimSpace(word))
	if q == "" {
		return ""
	}
	// Every accepted spelling, so an alias suggestion is usable too.
	var names []string
	for v := range dispatchTable {
		names = append(names, v)
	}
	names = append(names, "list", "help", "menu", "version")
	sort.Strings(names)

	// A real verb beats a pseudocommand of similar edit distance.
	//
	// "vers" is a prefix of both `versions` (a dispatched verb) and `version`
	// (a print-and-exit alias). Scoring alone prefers the shorter one, so the
	// operator was told to run `version` when they wanted the release list. The
	// dispatch table is the only authority on what a word actually does, so it
	// breaks the tie: verbs rank above aliases.
	best, bestScore := "", 0
	bestIsVerb := false
	for _, n := range names {
		score := similarity(q, n)
		if score == 0 {
			continue
		}
		isVerb := false
		if _, ok := dispatchTable[n]; ok {
			isVerb = true
		}
		// A verb gets a small bonus: enough to win a close call, not enough to
		// beat a clearly better match on a non-verb.
		effective := score
		if isVerb {
			effective += 10
		}
		if effective > bestScore || (effective == bestScore && isVerb && !bestIsVerb) {
			best, bestScore, bestIsVerb = n, effective, isVerb
		}
	}
	if bestScore < 60 {
		return ""
	}
	return "vpn-platformctl " + best
}

func printUsage(w *os.File) { printUsageTo(w) }

// printUsageTo renders the usage text to any writer, so a test can assert that
// every dispatched command is documented.
func printUsageTo(w io.Writer) {
	fmt.Fprint(w, strings.TrimSpace(`
vpn-platformctl - Veylix operations CLI

Usage:
  vpn-platformctl                       control menu (interactive terminal)
  vpn-platformctl menu                  the same, spelled out
  vpn-platformctl list [term]           every command, grouped; [term] narrows
  vpn-platformctl <command> [flags]

Aliases for this binary: vey, vui, v-ui, veylix (all the same program).

Service:
  start                   start veylixd and confirm it became active
  stop                    stop veylixd and confirm it is inactive
  restart                 restart veylixd and confirm it answers /api/ready
  status                  show service, readiness and database state
  logs [-f] [-n N]        show the service log (journald; -f follows)
  enable                  start veylixd on boot
  disable                 do not start veylixd on boot

Maintain:
  doctor                  re-run every preflight check on this host
  versions                list every published release and mark the one running
  update                  upgrade to the latest release (backup first)
  downgrade <ver> --restore-backup <dir>
                          install an OLDER release; migrations are forward-only,
                          so the matching backup must be restored with it
  rollback                return to the previous binary / backup (backup first;
                          pass --skip-backup only if you mean to lose the
                          state being replaced)
  backup                  take a verified backup of the database and keys
  restore <dir>           restore a backup directory over the live data
  repair                  re-render config and reload; never touches data

Domain and access:
  domain-set <domain>     change the public domain (validate, reload, verify)
  domain-set <domain> --dns-provider cloudflare --cf-token <token>
                          issue the certificate through Cloudflare DNS-01 -
                          needs no free port, so it works beside 3X-UI
  ports                   show the HTTPS / HTTP / app ports in use
  ports set [--https-port N] [--http-port N] [--app-port N]
                          move the listeners; keeps any port you do not pass
  cert [--domain <fqdn>]  report the TLS certificate the domain actually serves
  reset-admin [--email <address>]
                          set a new Super Admin password (prompts, not echoed)
                          and revoke every session - the recovery path

Danger:
  uninstall [--purge-data] remove the service; data preserved by default,
                          --purge-data removes data, keys, backups, the Caddy
                          block and the service account too

Shared flags:
  --dry-run               print what would happen; change nothing
  --json                  machine-readable output where supported
  --base <url>            loopback origin to probe (default: the app port
                          recorded in veylix.env, normally http://127.0.0.1:8080)

Exit codes:
  0  success
  1  failed
  2  bad arguments
  3  installed but not publicly served (e.g. certificate issuance failed)

Nothing here prints a key, a token or database content.
`))
	fmt.Fprintln(w)
}

// newFlagSet returns a FlagSet that never prints its own error text: the caller
// turns a parse failure into a usageError so the help hint is consistent.
func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}

// addCommonFlags registers the shared flags. It deliberately does NOT parse:
// a command registers its own flags first, then calls parseArgs once. Parsing
// twice is how `flag provided but not defined` happens - the first parse runs
// before the command's own flags exist.
func addCommonFlags(fs *flag.FlagSet) *opt {
	o := &opt{}
	fs.BoolVar(&o.dryRun, "dry-run", false, "print what would happen; change nothing")
	fs.BoolVar(&o.json, "json", false, "machine-readable output where supported")
	// The default probe origin follows the port the daemon actually binds.
	// A hardcoded :8080 would call a healthy service DOWN on any host installed
	// with --app-port (D-123).
	fs.StringVar(&o.base, "base", envOr("VEYLIX_BASE_URL", defaultBaseURL(defaultPaths().envFile())),
		"loopback origin to probe (default: http://127.0.0.1:<app-port from veylix.env>)")
	return o
}

// parseArgs parses once and returns the positional arguments.
//
// Go's flag package STOPS at the first non-flag argument and leaves the rest as
// positionals. That breaks the documented form of every command that takes a
// positional AND a flag after it:
//
//	vey downgrade v1.0.1 --restore-backup /var/backups/veylix/...
//
// was parsed as FOUR positionals ("v1.0.1", "--restore-backup", "/var/...", ...)
// and refused with "downgrade takes exactly one version, got 4" - for the exact
// command its own usage text prints. Measured on a live host.
//
// GNU-style interleaving is what operators expect from a CLI of this shape, so
// the arguments are reordered: every flag (and the value it consumes, when the
// flag is not boolean) moves to the front, positionals keep their order. A `--`
// terminator still works: everything after it is positional and is not examined.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	flags, positionals := splitFlags(args, fs)
	if err := fs.Parse(flags); err != nil {
		return nil, usagef("%v", err)
	}
	return append(fs.Args(), positionals...), nil
}

// splitFlags separates flag tokens from positional tokens without interpreting
// them, so flag.Parse still does the real parsing and error reporting.
// A token is treated as taking a value when it is a known flag that is not a
// bool, or when it is written as `--flag=value` (self-contained). An unknown
// flag is passed through alone so flag.Parse reports it rather than this
// function silently swallowing the next argument.
func splitFlags(args []string, fs *flag.FlagSet) (flags, positionals []string) {
	bools := map[string]bool{}
	known := map[string]bool{}
	fs.VisitAll(func(f *flag.Flag) {
		known[f.Name] = true
		if bv, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bv.IsBoolFlag() {
			bools[f.Name] = true
		}
	})

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			// Everything after `--` is positional, verbatim.
			positionals = append(positionals, args[i+1:]...)
			return flags, positionals

		case strings.HasPrefix(a, "-") && a != "-":
			name := strings.TrimLeft(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				// --flag=value carries its own value.
				flags = append(flags, a)
				continue
			}
			flags = append(flags, a)
			// A non-bool flag consumes the next token, whatever it looks like:
			// `--restore-backup -weird-dir` is a directory, not a flag.
			if known[name] && !bools[name] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}

		default:
			positionals = append(positionals, a)
		}
	}
	return flags, positionals
}
