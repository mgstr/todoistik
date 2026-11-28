package research

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fake answers for Herdr: what each `ls` prints, and a record of every window
// command it was asked to run.
type fake struct {
	terminals string
	spaces    string
	did       []string
	args      []map[string]any
}

func (f *fake) run(name string, args ...string) ([]byte, error) {
	switch {
	case strings.HasSuffix(name, "herdr-core") && args[0] == "ls":
		return []byte(f.terminals), nil
	case strings.HasSuffix(name, "herdr-app") && args[0] == "ls":
		return []byte(f.spaces), nil
	case strings.HasSuffix(name, "herdr-app") && args[0] == "do":
		f.did = append(f.did, args[1])
		var m map[string]any
		_ = json.Unmarshal([]byte(args[2]), &m)
		f.args = append(f.args, m)
		return []byte(`{}`), nil
	}
	return nil, nil
}

func opener(t *testing.T, f *fake) *Opener {
	return &Opener{Root: t.TempDir(), Space: "todoistik", run: f.run}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Renew passport":             "renew-passport",
		"  Call: dentist (crown)!  ": "call-dentist-crown",
		"Osta õunu":                  "osta-õunu",
		"Позвонить маме":             "позвонить-маме",
		"???":                        "",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Slug(strings.Repeat("abcd ", 20)); len([]rune(got)) > 41 {
		t.Errorf("a long title is cut, got %d runes", len([]rune(got)))
	}
}

// The folder is found again by kind and id after the title has changed: the
// notes from last week are in the folder made last week.
func TestFolderSurvivesARetitle(t *testing.T) {
	o := opener(t, &fake{})
	first, err := o.Folder("action", 12, "Renew passport")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(first) != "action-12-renew-passport" {
		t.Fatalf("folder %q", first)
	}
	again, _ := o.Folder("action", 12, "Renew passport before May")
	if again != first {
		t.Errorf("retitled item got %q, want %q", again, first)
	}
	// and id 1 is not id 12's prefix
	one, _ := o.Folder("action", 1, "Renew passport")
	if one == first {
		t.Error("action 1 found action 12's folder")
	}
	other, _ := o.Folder("project", 12, "Renew passport")
	if other == first {
		t.Error("project 12 found action 12's folder")
	}
}

func TestOpenNewTabInTheSpace(t *testing.T) {
	f := &fake{
		terminals: `{"terminals":[{"address":"t4","cwd":"/elsewhere","state":"live"}]}`,
		spaces:    `{"spaces":[{"id":"sp1","name":"other"},{"id":"sp2","name":"todoistik"}]}`,
	}
	o := opener(t, f)
	if err := o.Open("inbox", 7, "Look into heat pumps", "the task"); err != nil {
		t.Fatal(err)
	}
	if len(f.did) != 1 || f.did[0] != "tab.new" {
		t.Fatalf("did %v", f.did)
	}
	a := f.args[0]
	if a["space"] != "sp2" || a["name"] != "Look into heat pumps" || a["task"] != "the task" {
		t.Errorf("tab.new %v", a)
	}
	if a["folder"] != filepath.Join(o.Root, "inbox-7-look-into-heat-pumps") {
		t.Errorf("folder %v", a["folder"])
	}
	if _, err := os.Stat(a["folder"].(string)); err != nil {
		t.Errorf("folder not made: %v", err)
	}
}

// A terminal already standing in the item's folder is shown, not doubled.
func TestOpenShowsTheSessionAlreadyThere(t *testing.T) {
	f := &fake{spaces: `{"spaces":[{"id":"sp2","name":"todoistik"}]}`}
	o := opener(t, f)
	dir, _ := o.Folder("project", 3, "Kitchen")
	f.terminals = `{"terminals":[{"address":"t9","cwd":"` + dir + `","state":"finished"},{"address":"t1v","cwd":"` + dir + `","state":"live"}]}`
	if err := o.Open("project", 3, "Kitchen renovation", "task"); err != nil {
		t.Fatal(err)
	}
	if len(f.did) != 1 || f.did[0] != "agent.focus" || f.args[0]["terminal"] != "t1v" {
		t.Errorf("did %v %v", f.did, f.args)
	}
}

func TestOpenMakesTheSpaceWhenThereIsNone(t *testing.T) {
	f := &fake{terminals: `{"terminals":[]}`, spaces: `{"spaces":[]}`}
	o := opener(t, f)
	if err := o.Open("someday", 2, "Learn to sail", "task"); err != nil {
		t.Fatal(err)
	}
	if len(f.did) != 1 || f.did[0] != "space.new" || f.args[0]["name"] != "todoistik" || f.args[0]["tab"] != "Learn to sail" ||
		f.args[0]["folder"] != filepath.Join(o.Root, "someday-2-learn-to-sail") {
		t.Errorf("did %v %v", f.did, f.args)
	}
}

func TestTabName(t *testing.T) {
	if got := TabName(strings.Repeat("x", 40)); len([]rune(got)) != 32 || !strings.HasSuffix(got, "…") {
		t.Errorf("TabName = %q", got)
	}
	if got := TabName("Short"); got != "Short" {
		t.Errorf("TabName = %q", got)
	}
}
