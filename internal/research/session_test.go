package research

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Every press writes the rules into the folder, over whatever is there, and
// only the rules: the item itself is the first message, never a file
// (implementation.md, "A Claude session about an item").
func TestOpenWritesTheRulesAndNotTheItem(t *testing.T) {
	f := &fake{terminals: `{"terminals":[]}`, spaces: `{"spaces":[{"id":"sp2","name":"todoistik"}]}`}
	o := opener(t, f)
	dir, err := o.Folder("action", 302, "Tyre deflator")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("an old copy"), 0o644)
	os.WriteFile(filepath.Join(dir, "notes.md"), []byte("mine"), 0o644)

	if err := o.Open("action", 302, "Tyre deflator", "the item, as Markdown"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil || string(got) != Rules {
		t.Fatalf("CLAUDE.md is not the rules: %q %v", got, err)
	}
	for _, want := range []string{"todoistik_session", "todoistik_edit", "todoistik_capture", "todoistik_end_session"} {
		if !strings.Contains(Rules, want) {
			t.Errorf("the rules do not mention %s", want)
		}
	}
	if strings.Contains(string(got), "Tyre deflator") {
		t.Error("the item was written into the folder")
	}
	if notes, _ := os.ReadFile(filepath.Join(dir, "notes.md")); string(notes) != "mine" {
		t.Error("a file of the user's was touched")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("the folder holds %d files", len(entries))
	}
}

// The folder an MCP server was started in names the session: its first part
// under the root, read the way Folder writes it.
func TestItemReadsAFolderBack(t *testing.T) {
	root := "/Users/me/todoistik"
	for folder, want := range map[string]string{
		root + "/action-302-устройство-для-шин": "action 302",
		root + "/project-7":                 "project 7",
		root + "/inbox-12-heat-pumps/notes": "inbox 12",
		root + "/someday-3-sail/":           "someday 3",
		root:                                "",
		root + "/schedule-4-x":              "",
		root + "/action-x-y":                "",
		"/Users/me/projects/action-302-x":   "",
		root + "/../action-302":             "",
	} {
		kind, id, ok := Item(root, folder)
		got := ""
		if ok {
			got = kind + " " + itoa(id)
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", folder, got, want)
		}
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
