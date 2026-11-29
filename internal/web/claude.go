package web

import (
	"fmt"
	"net/http"
	"strings"

	"todoistik/internal/app"
)

// opener is what `q` hands an item to: internal/research in the running app,
// and a recorder in the tests, which have no Herdr window to open a tab in.
type opener interface {
	Open(kind string, id int64, title, task string) error
}

// claudeOpen is `q` on an item's own screen: a Claude session about the item,
// in its own folder, in the Herdr window (implementation.md, "A Claude session
// about an item"), with the right to change it. It answers 204 and nothing
// else, because nothing on this screen has changed — the press is fetched
// rather than submitted, so that a half-edited form is still half-edited when
// you come back to it.
func (s *Server) claudeOpen(w http.ResponseWriter, r *http.Request) {
	if s.research == nil {
		http.Error(w, "no Claude sessions here: claude.root is not set", http.StatusServiceUnavailable)
		return
	}
	kind, id := r.PathValue("kind"), idParam(r)
	title, task, err := s.claudeBrief(kind, id)
	if err != nil {
		httpError(w, err)
		return
	}
	if err := s.research.Open(kind, id, title, task); err != nil {
		// the item was fine and Herdr was not, which is the other side's
		// failure and not the request's
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	// The press is also the grant: the session it opened may change the item
	// (design.md, "A session can change what it was opened about"). After the
	// window rather than before, so that a press Herdr refused leaves no
	// session behind; Claude takes far longer to start than this takes.
	if _, err := s.app.StartSession(kind, id); err != nil {
		httpError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// claudeBrief is the item as Claude is first told about it: its title, which
// names the tab, and everything the item's own screen says about it, as
// Markdown. It is a snapshot taken at the press — the item lives in the app,
// and the session reads it again through the app's MCP tools when it needs it
// fresh, rather than from a copy in the folder that would go stale.
func (s *Server) claudeBrief(kind string, id int64) (title, task string, err error) {
	var b strings.Builder
	line := func(label, v string) {
		if v = strings.TrimSpace(v); v != "" {
			fmt.Fprintf(&b, "%s: %s\n", label, v)
		}
	}
	noun := kind
	switch kind {
	case "inbox":
		it, e := s.app.InboxItem(id)
		if e != nil {
			return "", "", e
		}
		head, body := app.SplitCapture(it.Text)
		title = head
		noun = "inbox capture, not processed yet"
		fmt.Fprintf(&b, "# %s\n\n", head)
		line("captured via", it.Source)
		if body != "" {
			fmt.Fprintf(&b, "\n%s\n", body)
		}
	case "action":
		a, e := s.app.Action(id)
		if e != nil {
			return "", "", e
		}
		title = a.Title
		if a.ProjectID == 0 {
			noun = "task"
		}
		fmt.Fprintf(&b, "# %s\n\n", a.Title)
		line("project", a.ProjectTitle)
		line("meta", a.Meta())
		if a.CompletedAt != nil {
			line("completed", a.CompletedAt.Format("2 Jan 2006"))
		}
		if a.Description != "" {
			fmt.Fprintf(&b, "\n%s\n", a.Description)
		}
	case "project":
		p, e := s.app.Project(id)
		if e != nil {
			return "", "", e
		}
		title = p.Title
		fmt.Fprintf(&b, "# %s\n\n", p.Title)
		line("done when", p.DOD)
		if len(p.Tags) > 0 {
			line("tags", "#"+strings.Join(p.Tags, " #"))
		}
		if p.CompletedAt != nil {
			line("completed", p.CompletedAt.Format("2 Jan 2006"))
		}
		if open := p.OpenActions(); len(open) > 0 {
			b.WriteString("\nOpen actions, in order:\n")
			for _, a := range open {
				fmt.Fprintf(&b, "- %s\n", a.Title)
			}
		}
	case "someday", "reference":
		var text, meta string
		if kind == "someday" {
			it, e := s.app.SomedayItem(id)
			if e != nil {
				return "", "", e
			}
			text, meta = it.Text, it.Meta()
			noun = "someday/maybe item"
		} else {
			it, e := s.app.ReferenceItem(id)
			if e != nil {
				return "", "", e
			}
			text, meta = it.Text, it.Meta()
			noun = "reference item"
		}
		head, body := app.SplitCapture(text)
		title = head
		fmt.Fprintf(&b, "# %s\n\n", head)
		line("meta", meta)
		if body != "" {
			fmt.Fprintf(&b, "\n%s\n", body)
		}
	default:
		return "", "", fmt.Errorf("%q is not a kind of item with a folder", kind)
	}
	task = fmt.Sprintf("This folder belongs to todoistik %s %d. It is shown below as it reads now.\n\n%s",
		noun, id, strings.TrimRight(b.String(), "\n"))
	return title, task, nil
}
