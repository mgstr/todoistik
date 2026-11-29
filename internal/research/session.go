package research

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Rules is the CLAUDE.md written into every item's folder on every q
// (implementation.md, "A Claude session about an item"). It is the same text
// for every session, and holds the rules only — never the item: the item
// arrives as the session's first message, and a copy here would be stale the
// first time the item was edited, which is why no item.md is written either.
// The app owns the file and overwrites it; what is worth keeping goes in other
// files in the folder.
const Rules = `# todoistik session

This folder belongs to one item in todoistik, and pressing q on that item is
what started this session. Until the session ends, it may change that item —
or, for a project, the project and every action linked to it — with no further
confirmation. Everything else in todoistik stays read-only here.

- Call todoistik_session first: it says what this session may change, with
  each item's id and version.
- Change items in scope with todoistik_edit, and read them fresh before you do
  (todoistik_session, or the read tools). Send the version you read; a change
  against an older version is refused with the item as it reads now.
- Anything about an item outside the scope — a suggestion, a reminder, a
  finding — goes to the inbox with todoistik_capture, as plain words.
- Nothing is deleted from a session, and contexts and tags are not added: use
  the ones todoistik already has.
- When the user says they are done with the item ("done", "that's it", "close
  the session"), call todoistik_end_session with a one-line summary. Do not end
  the session on your own because the work looks finished; you may ask first.

This file is written by todoistik and replaced each time q is pressed. Keep
your own notes in other files.
`

// rulesFile is the file's name in the folder.
const rulesFile = "CLAUDE.md"

// WriteRules writes the rules into an item's folder, replacing whatever was
// there.
func WriteRules(dir string) error {
	return os.WriteFile(filepath.Join(dir, rulesFile), []byte(Rules), 0o644)
}

// Item is the item a folder belongs to: the first part of its path under
// root, read as `<kind>-<id>[-<slug>]`. A folder inside an item's folder is
// that item's too, because a session started in a subfolder of the item's
// folder is still about the item. ok is false for a folder outside root, or
// one whose name is not an item's.
func Item(root, folder string) (kind string, id int64, ok bool) {
	if root == "" || folder == "" {
		return "", 0, false
	}
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(folder))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", 0, false
	}
	first := strings.Split(rel, string(filepath.Separator))[0]
	parts := strings.SplitN(first, "-", 3)
	if len(parts) < 2 {
		return "", 0, false
	}
	n, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || n <= 0 {
		return "", 0, false
	}
	switch parts[0] {
	case "inbox", "action", "project", "someday", "reference":
		return parts[0], n, true
	}
	return "", 0, false
}
