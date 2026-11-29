// Package research opens a Claude session about one item, in a folder that
// belongs to that item, inside the Herdr window (implementation.md, "A Claude
// session about an item").
//
// It knows nothing of HTTP and nothing of the database: it is handed a kind,
// an id, a title and the message to start with, and it answers with an error
// or nothing. Herdr is driven through its own two commands — herdr-core (hc),
// which runs the terminals and knows where each one is standing, and
// herdr-app, which arranges them into spaces and tabs — rather than through
// anything private, so a Herdr update that keeps its command line keeps this
// working.
package research

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

// Opener is the one place the two settings and the two programs meet.
type Opener struct {
	// Root is the folder every item's own folder is made in, `~` already
	// expanded (see Expand).
	Root string
	// Space is the Herdr space a new tab is opened in, by name. A space of
	// that name that does not exist yet is made, with this as its first tab.
	Space string
	// run is how a program is run, replaceable so that the tests can say what
	// Herdr would have answered without a window to answer it.
	run func(name string, args ...string) ([]byte, error)
}

// New is an Opener that runs the real programs.
func New(root, space string) *Opener {
	return &Opener{Root: root, Space: space, run: runProgram}
}

// Expand turns a leading `~/` into the home folder, which is how a settings
// file writes a path that has to work for whoever's machine it is on.
func Expand(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, strings.TrimPrefix(p, "~")), nil
	}
	return p, nil
}

// Folder is the item's own folder, made if it is not there yet.
//
// The name is `<kind>-<id>-<slug>`, and it is found again by the first two
// parts alone: a title is rewritten more often than anything else about an
// item, and a folder that moved every time it was would be a fresh folder
// every time, with the notes from last week left behind in the old one. The
// slug is there for the person reading `ls`, and it keeps the title the item
// had when the folder was made.
func (o *Opener) Folder(kind string, id int64, title string) (string, error) {
	prefix := kind + "-" + strconv.FormatInt(id, 10)
	if err := os.MkdirAll(o.Root, 0o755); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(o.Root)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() && (e.Name() == prefix || strings.HasPrefix(e.Name(), prefix+"-")) {
			return filepath.Join(o.Root, e.Name()), nil
		}
	}
	name := prefix
	if s := Slug(title); s != "" {
		name += "-" + s
	}
	dir := filepath.Join(o.Root, name)
	return dir, os.MkdirAll(dir, 0o755)
}

// Slug is a title as a folder name: lower case, letters and digits kept in
// any script — a title in Estonian or Russian is still readable in `ls` — and
// every run of anything else one hyphen. Forty runes, because past that the
// name is wider than the column it is listed in and says nothing more.
func Slug(title string) string {
	var b strings.Builder
	dash := false
	n := 0
	for _, r := range strings.ToLower(title) {
		if n >= 40 {
			break
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
				n++
			}
			b.WriteRune(r)
			n++
			dash = false
		} else {
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// TabName is what the tab is called: the title, cut to what a tab can show.
func TabName(title string) string {
	r := []rune(strings.TrimSpace(title))
	if len(r) > 32 {
		return strings.TrimSpace(string(r[:31])) + "…"
	}
	return string(r)
}

// Open brings up a Claude session about the item.
//
// A terminal already standing in the item's folder is shown rather than a
// second one started: the session that has been reading about this item for
// an hour is the one wanted, and two tabs about one item would be two
// conversations that each know half of it. The terminal is found by where it
// stands and not by its tab's name, since the name is the title and the title
// can have changed since.
func (o *Opener) Open(kind string, id int64, title, task string) error {
	dir, err := o.Folder(kind, id, title)
	if err != nil {
		return fmt.Errorf("the item's folder: %w", err)
	}
	// refreshed on every press, the one already open included: the rules are
	// the app's, and a session resumed in this folder reads them again
	if err := WriteRules(dir); err != nil {
		return fmt.Errorf("the item's CLAUDE.md: %w", err)
	}
	if t, err := o.terminalIn(dir); err != nil {
		return err
	} else if t != "" {
		return o.app("agent.focus", map[string]any{"terminal": t})
	}
	space, err := o.spaceID()
	if err != nil {
		return err
	}
	argv := []string{"claude"}
	if space == "" {
		return o.app("space.new", map[string]any{
			"name": o.Space, "folder": dir, "tab": TabName(title),
			"argv": argv, "task": task,
		})
	}
	return o.app("tab.new", map[string]any{
		"name": TabName(title), "space": space, "folder": dir,
		"argv": argv, "task": task,
	})
}

// terminalIn is the address of a live terminal whose working folder is dir,
// or "" when there is none.
func (o *Opener) terminalIn(dir string) (string, error) {
	out, err := o.run(program("herdr-core"), "ls", "--json")
	if err != nil {
		return "", fmt.Errorf("herdr-core ls: %w", err)
	}
	var ls struct {
		Terminals []struct {
			Address string `json:"address"`
			Cwd     string `json:"cwd"`
			State   string `json:"state"`
		} `json:"terminals"`
	}
	if err := json.Unmarshal(out, &ls); err != nil {
		return "", fmt.Errorf("herdr-core ls: %w", err)
	}
	for _, t := range ls.Terminals {
		if t.State == "live" && filepath.Clean(t.Cwd) == filepath.Clean(dir) {
			return t.Address, nil
		}
	}
	return "", nil
}

// spaceID is the id of the space named Space in the open window, or "" when
// there is none of that name.
func (o *Opener) spaceID() (string, error) {
	out, err := o.run(program("herdr-app"), "ls")
	if err != nil {
		return "", fmt.Errorf("herdr-app ls: %w", err)
	}
	var ls struct {
		Spaces []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"spaces"`
	}
	if err := json.Unmarshal(out, &ls); err != nil {
		return "", fmt.Errorf("herdr-app ls: %w", err)
	}
	for _, s := range ls.Spaces {
		if s.Name == o.Space {
			return s.ID, nil
		}
	}
	return "", nil
}

// app runs one window command, given as the single JSON object herdr-app
// takes — which is the form that needs no quoting of a multi-line task.
func (o *Opener) app(cmd string, args map[string]any) error {
	js, err := json.Marshal(args)
	if err != nil {
		return err
	}
	out, err := o.run(program("herdr-app"), "do", cmd, string(js))
	if err != nil {
		return fmt.Errorf("herdr-app %s: %w", cmd, err)
	}
	// the command can succeed as a process and still refuse, and says so in
	// the JSON it prints
	var res struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(out, &res) == nil && res.Error != "" {
		return fmt.Errorf("herdr-app %s: %s", cmd, res.Error)
	}
	return nil
}

// program finds a Herdr command: on the PATH if it is there, and otherwise
// where Herdr installs it. The server is often started by something whose
// PATH is not a login shell's, and a key that failed for that reason would
// fail on the one machine where it is meant to work.
func program(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if home, err := os.UserHomeDir(); err == nil {
		p := filepath.Join(home, ".local", "bin", name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return name
}

func runProgram(name string, args ...string) ([]byte, error) {
	out, err := exec.Command(name, args...).Output()
	if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) > 0 {
		return out, fmt.Errorf("%w: %s", err, strings.TrimSpace(string(ee.Stderr)))
	}
	return out, err
}
