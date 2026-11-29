package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"todoistik/internal/app"
	"todoistik/internal/research"
)

// The session endpoints: what a Claude session that q opened may change, the
// changes, and its end (implementation.md, "API authentication"). The MCP
// server sends the folder it was started in with every call; the folder names
// the item, and the item's grant is the whole of the permission. The check is
// internal/app's — these only turn a folder into a kind and an id.

// sessionItem reads the folder a call names into the item it belongs to. A
// folder that is not an item's folder under claude.root is a refusal in the
// session's own terms, not a bad request: the session is working, it just
// cannot write.
func (s *Server) sessionItem(folder string) (string, int64, error) {
	kind, id, ok := research.Item(s.claudeRoot, folder)
	if !ok {
		if strings.TrimSpace(folder) == "" {
			return "", 0, &app.Refusal{Msg: "No folder was sent, so todoistik cannot tell which session this is. " +
				"It can only read."}
		}
		return "", 0, &app.Refusal{Msg: fmt.Sprintf("%s is not an item's folder in todoistik, so this session can "+
			"only read. Sessions that can change an item are started with q on the item, in its own folder.", folder)}
	}
	return kind, id, nil
}

// sessionError answers a refusal as 403 with its sentence, and anything else
// as the failure it is.
func sessionError(w http.ResponseWriter, err error) {
	var r *app.Refusal
	if errors.As(err, &r) {
		jsonError(w, http.StatusForbidden, r.Msg)
		return
	}
	jsonError(w, http.StatusInternalServerError, err.Error())
}

type sessionItemJSON struct {
	Kind      string `json:"kind"`
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Version   int64  `json:"version"`
	Completed bool   `json:"completed,omitempty"`
}

type sessionJSON struct {
	Kind       string            `json:"kind"`
	ID         int64             `json:"id"`
	Title      string            `json:"title"`
	StartedAt  string            `json:"startedAt"`
	LastUsedAt string            `json:"lastUsedAt"`
	Items      []sessionItemJSON `json:"items"`
}

// apiSession is the scope of the session the folder names.
func (s *Server) apiSession(w http.ResponseWriter, r *http.Request) {
	format, ok := apiFormat(w, r)
	if !ok {
		return
	}
	kind, id, err := s.sessionItem(r.URL.Query().Get("folder"))
	if err != nil {
		sessionError(w, err)
		return
	}
	sc, err := s.app.Session(kind, id)
	if err != nil {
		sessionError(w, err)
		return
	}
	if format == "text" {
		writePlain(w, s.scopeText(sc))
		return
	}
	out := sessionJSON{Kind: sc.Kind, ID: sc.ItemID, Title: sc.Title,
		StartedAt:  moment(sc.Grant.StartedAt, s.app.Loc()),
		LastUsedAt: moment(sc.Grant.LastUsedAt, s.app.Loc())}
	for _, it := range sc.Items {
		out.Items = append(out.Items, sessionItemJSON{it.Kind, it.ID, it.Title, it.Version, it.Completed})
	}
	writeJSON(w, out)
}

// scopeText is the scope as the session reads it: what it is about, and every
// item it may change with the version a change to it has to name.
func (s *Server) scopeText(sc *app.Scope) string {
	var b strings.Builder
	loc := s.app.Loc()
	fmt.Fprintf(&b, "session: %s ::%d %s\n", sc.Kind, sc.ItemID, sc.Title)
	fmt.Fprintf(&b, "started: %s\nlast used: %s\n", moment(sc.Grant.StartedAt, loc), moment(sc.Grant.LastUsedAt, loc))
	if sc.Grant.Kind != sc.Kind {
		fmt.Fprintf(&b, "opened on: %s ::%d, which became this project\n", sc.Grant.Kind, sc.Grant.ItemID)
	}
	b.WriteString("can change: " + sc.Describe() + "\n")
	if sc.Gone {
		return b.String()
	}
	b.WriteString("\n")
	for _, it := range sc.Items {
		state := ""
		if it.Completed {
			state = "  completed"
		}
		fmt.Fprintf(&b, "%s ::%d  %s  version:%d%s\n", it.Kind, it.ID, it.Line, it.Version, state)
	}
	return b.String()
}

// apiSessionEdit applies a batch of changes from the session the folder
// names: all of them or none.
func (s *Server) apiSessionEdit(w http.ResponseWriter, r *http.Request) {
	format, ok := apiFormat(w, r)
	if !ok {
		return
	}
	var in struct {
		Folder  string       `json:"folder"`
		Changes []app.Change `json:"changes"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		jsonError(w, http.StatusBadRequest, "the body is JSON: {\"folder\": ..., \"changes\": [...]}: "+err.Error())
		return
	}
	kind, id, err := s.sessionItem(in.Folder)
	if err != nil {
		sessionError(w, err)
		return
	}
	edited, err := s.app.SessionEdit(kind, id, in.Changes)
	if err != nil {
		sessionError(w, err)
		return
	}
	if format == "text" {
		var b strings.Builder
		b.WriteString("Applied.\n\n")
		for _, e := range edited {
			switch {
			case e.Became != 0:
				fmt.Fprintf(&b, "action ::%d became project ::%d  %s  version:%d\n", e.ID, e.Became, e.Line, e.Version)
				fmt.Fprintf(&b, "    this session now changes project ::%d and its actions\n", e.Became)
			default:
				mark := ""
				if e.Created {
					mark = "created "
				}
				fmt.Fprintf(&b, "%s%s ::%d  %s  version:%d\n", mark, e.Kind, e.ID, e.Line, e.Version)
				if e.Left {
					fmt.Fprintf(&b, "    left the project, and with it this session: it can no longer be changed here\n")
				}
			}
		}
		writePlain(w, b.String())
		return
	}
	type editedJSON struct {
		Kind    string `json:"kind"`
		ID      int64  `json:"id"`
		Version int64  `json:"version"`
		Line    string `json:"line"`
		Created bool   `json:"created,omitempty"`
		Left    bool   `json:"left,omitempty"`
		Became  int64  `json:"becameProject,omitempty"`
	}
	var out []editedJSON
	for _, e := range edited {
		out = append(out, editedJSON{e.Kind, e.ID, e.Version, e.Line, e.Created, e.Left, e.Became})
	}
	writeJSON(w, map[string]any{"status": "applied", "items": out})
}

// apiSessionEnd ends the session the folder names.
func (s *Server) apiSessionEnd(w http.ResponseWriter, r *http.Request) {
	format, ok := apiFormat(w, r)
	if !ok {
		return
	}
	var in struct {
		Folder  string `json:"folder"`
		Summary string `json:"summary"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		jsonError(w, http.StatusBadRequest, "the body is JSON: {\"folder\": ..., \"summary\": ...}: "+err.Error())
		return
	}
	kind, id, err := s.sessionItem(in.Folder)
	if err != nil {
		sessionError(w, err)
		return
	}
	g, n, err := s.app.EndSession(kind, id, in.Summary)
	if err != nil {
		sessionError(w, err)
		return
	}
	if format == "text" {
		changes := strconv.Itoa(n) + " changes"
		if n == 1 {
			changes = "1 change"
		}
		writePlain(w, fmt.Sprintf("Session ended, after %s. This folder can only read now, until q is pressed on "+
			"the item again. Nothing was undone; the changes can still be taken back in todoistik.\n", changes))
		return
	}
	writeJSON(w, map[string]any{"status": "ended", "changes": n, "grant": g.ID})
}

// sessionScopeLine is the line a read starts with when the caller names its
// session folder: what that session may change, so that an item in the answer
// can be told to be in reach or not. It names each item with its kind, since
// ids are numbered per kind and the same ::7 can be a project and an action.
func (s *Server) sessionScopeLine(r *http.Request) string {
	folder := r.URL.Query().Get("session")
	if folder == "" {
		return ""
	}
	kind, id, err := s.sessionItem(folder)
	if err != nil {
		return "this session can change: nothing (it only reads)\n\n"
	}
	sc, err := s.app.Session(kind, id)
	if err != nil {
		return "this session can change: nothing (it only reads)\n\n"
	}
	var names []string
	for _, it := range sc.Items {
		names = append(names, it.Kind+" ::"+strconv.FormatInt(it.ID, 10))
	}
	if len(names) == 0 {
		return "this session can change: nothing (" + sc.Describe() + ")\n\n"
	}
	return "this session can change: " + strings.Join(names, ", ") + "\n\n"
}

// sessionPageData is one session on its own screen.
type sessionPageData struct {
	*app.SessionRecord
	Href string // the item's own screen, or the Audit screen when it is gone
}

// itemHref is where an item of this kind is opened.
func itemHref(kind string, id int64) string {
	switch kind {
	case "inbox":
		return "/process?item=" + itoa(id)
	case "action":
		return "/action/" + itoa(id)
	case "project":
		return "/project/" + itoa(id)
	case "someday":
		return "/somedayitem/" + itoa(id)
	case "reference":
		return "/referenceitem/" + itoa(id)
	}
	return "/audit"
}

// sessionPage is one session, looked back at: reached from the Claude marker
// on its item and from its entries on the Audit screen.
func (s *Server) sessionPage(w http.ResponseWriter, r *http.Request) {
	rec, err := s.app.SessionRecordOf(idParam(r))
	if err != nil {
		httpError(w, err)
		return
	}
	d := &sessionPageData{SessionRecord: rec, Href: "/audit"}
	if !rec.Scope.Gone {
		d.Href = itemHref(rec.Kind, rec.Scope.ItemID)
	}
	p := s.newPage("Audit log", "audit", r).step("Claude "+rec.Grant.Label(), "")
	p.Data = d
	s.render(w, "session.html", p)
}

// sessionEnd is the session ended from the app.
func (s *Server) sessionEnd(w http.ResponseWriter, r *http.Request) {
	id := idParam(r)
	if err := s.app.EndGrant(id); err != nil {
		httpError(w, err)
		return
	}
	http.Redirect(w, r, "/session/"+itoa(id), http.StatusSeeOther)
}

// sessionUndo takes the whole session back. A refusal — something done since
// stands in the way — comes back as the screen's banner, in its own words.
func (s *Server) sessionUndo(w http.ResponseWriter, r *http.Request) {
	id := idParam(r)
	if _, err := s.app.UndoSession(id); err != nil {
		http.Redirect(w, r, "/session/"+itoa(id)+"?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/session/"+itoa(id), http.StatusSeeOther)
}

// markNow is where the audit log ends, for a page asking whether it is still
// current (implementation.md, "Keeping an open page current").
func (s *Server) markNow(w http.ResponseWriter, r *http.Request) {
	writePlain(w, strconv.FormatInt(s.app.AuditMark(), 10))
}

func writePlain(w http.ResponseWriter, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, text)
}
