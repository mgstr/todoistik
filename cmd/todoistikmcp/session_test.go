package main

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todoistik/internal/apiclient"
	"todoistik/internal/app"
	"todoistik/internal/conf"
	"todoistik/internal/web"
)

// A session's tools, end to end: the real protocol into the real app, with
// the server started "in" a folder the way Claude Code starts it in the item's
// own folder. The scope is the app's answer; what is pinned here is that the
// folder reaches it, that the answers come back as sentences, and that a
// refusal is told to the model rather than swallowed.

type sessionRig struct {
	app  *app.App
	root string
	url  string
}

func newRig(t *testing.T) *sessionRig {
	t.Helper()
	a, err := app.Open(filepath.Join(t.TempDir(), "test.db"), time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	root := t.TempDir()
	ws, err := web.New(a, "", conf.Config{ClaudeRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(ws.Handler())
	t.Cleanup(srv.Close)
	return &sessionRig{app: a, root: root, url: srv.URL}
}

// in connects a server started in folder, a path under the rig's root.
func (r *sessionRig) in(t *testing.T, folder string) *mcp.ClientSession {
	t.Helper()
	c := apiclient.New(apiclient.Base(r.url), "")
	c.Folder = filepath.Join(r.root, folder)
	ctx := context.Background()
	clientT, serverT := mcp.NewInMemoryTransports()
	go newServer(c).Run(ctx, serverT)
	s, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func id(n int64) string { return strconv.FormatInt(n, 10) }

// refusedTool is a call the app declined: an error result carrying the app's
// sentence, not a protocol failure.
func refusedTool(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if !res.IsError {
		t.Fatalf("not refused: %s", said(res))
	}
	return said(res)
}

// Six tools now: the three that read and capture, and a session's three.
func TestTheServerOffersSixTools(t *testing.T) {
	s, _ := connect(t)
	res, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, tool := range res.Tools {
		got = append(got, tool.Name)
	}
	sort.Strings(got)
	want := "todoistik_capture todoistik_context todoistik_edit todoistik_end_session todoistik_read_view todoistik_session"
	if strings.Join(got, " ") != want {
		t.Fatalf("tools are %v, want %s", got, want)
	}
}

// The op enum is the app's own list, so a name the app does not take cannot
// be sent and one it takes is never missing from the schema.
func TestTheOpEnumIsTheAppsOpList(t *testing.T) {
	if strings.Join(ops, " ") != strings.Join(app.SessionOps, " ") {
		t.Fatalf("ops %v, app %v", ops, app.SessionOps)
	}
}

// 1, 2. q on an action, then the session reads its scope, changes the action,
// and is refused the item next to it in a sentence that names the scope.
func TestAnActionSessionThroughTheTools(t *testing.T) {
	r := newRig(t)
	act, _ := r.app.CreateAction(0, app.ActionFields{Title: "Tyre thing"})
	other, _ := r.app.CreateAction(0, app.ActionFields{Title: "Pay the bank"})
	if _, err := r.app.StartSession("action", act.ID); err != nil {
		t.Fatal(err)
	}
	s := r.in(t, "action-"+id(act.ID)+"-tyre-thing")

	scope := said(call(t, s, "todoistik_session", nil))
	if !strings.Contains(scope, "can change: only action ::"+id(act.ID)) || !strings.Contains(scope, "version:") {
		t.Fatalf("scope:\n%s", scope)
	}
	got := said(call(t, s, "todoistik_edit", map[string]any{"changes": []any{
		map[string]any{"id": "::" + id(act.ID), "op": "edit", "set": map[string]any{"title": "Buy a tyre deflator", "due": "2026-12-01"}},
		map[string]any{"op": "complete"},
	}}))
	if !strings.Contains(got, "Applied.") || !strings.Contains(got, "Buy a tyre deflator") {
		t.Fatalf("edit answered:\n%s", got)
	}
	if a, _ := r.app.Action(act.ID); a.Title != "Buy a tyre deflator" || a.DueDate != "2026-12-01" || a.CompletedAt == nil {
		t.Fatalf("not written: %+v", a)
	}

	msg := refusedTool(t, call(t, s, "todoistik_edit", map[string]any{"changes": []any{
		map[string]any{"id": "::" + id(other.ID), "op": "complete"},
	}}))
	if !strings.Contains(msg, "outside this session") || !strings.Contains(msg, "todoistik_capture") {
		t.Fatalf("refusal: %s", msg)
	}
	// reads still see everything, and say what is in reach
	view := said(call(t, s, "todoistik_read_view", map[string]any{"view": "tasks"}))
	if !strings.Contains(view, "this session can change: action ::"+id(act.ID)) || !strings.Contains(view, "Pay the bank") {
		t.Fatalf("read:\n%s", view)
	}
}

// 6, 7. A folder with no grant reads and does not write; the session tool
// says why as an answer, not as a failure. Ending a session puts the folder
// back there.
func TestWithoutASessionTheToolsOnlyRead(t *testing.T) {
	r := newRig(t)
	act, _ := r.app.CreateAction(0, app.ActionFields{Title: "Tyre thing"})
	s := r.in(t, "action-"+id(act.ID))

	res := call(t, s, "todoistik_session", nil)
	if res.IsError || !strings.Contains(said(res), "No active session for this folder") {
		t.Fatalf("session without a grant: %v %s", res.IsError, said(res))
	}
	if msg := refusedTool(t, call(t, s, "todoistik_edit", map[string]any{"changes": []any{map[string]any{"op": "complete"}}})); !strings.Contains(msg, "Press q") {
		t.Fatalf("edit without a grant: %s", msg)
	}
	if !strings.Contains(said(call(t, s, "todoistik_context", nil)), "Tyre thing") {
		t.Fatal("reads stopped working")
	}

	r.app.StartSession("action", act.ID)
	call(t, s, "todoistik_edit", map[string]any{"changes": []any{map[string]any{"op": "edit", "set": map[string]any{"title": "Tyre deflator"}}}})
	end := said(call(t, s, "todoistik_end_session", map[string]any{"summary": "renamed it"}))
	if !strings.Contains(end, "Session ended, after 1 change") {
		t.Fatalf("end: %s", end)
	}
	if msg := refusedTool(t, call(t, s, "todoistik_edit", map[string]any{"changes": []any{map[string]any{"op": "complete"}}})); !strings.Contains(msg, "was ended") {
		t.Fatalf("edit after the end: %s", msg)
	}

	// a folder outside the root is nobody's session
	stray := apiclient.New(apiclient.Base(r.url), "")
	stray.Folder = "/somewhere/else"
	if _, err := stray.Edit(stray.Folder, []byte(`[{"op":"complete"}]`)); !apiclient.IsRefusal(err) || !strings.Contains(err.Error(), "not an item's folder") {
		t.Fatalf("a stray folder: %v", err)
	}
}

// 3, 4, 8. A project session reaches the project and its actions; an action
// session's make_project turns it into one; an outdated version is refused
// with the item as it reads now.
func TestProjectsThroughTheTools(t *testing.T) {
	r := newRig(t)
	act, _ := r.app.CreateAction(0, app.ActionFields{Title: "Winter tyres"})
	r.app.StartSession("action", act.ID)
	s := r.in(t, "action-"+id(act.ID)+"-winter-tyres")

	got := said(call(t, s, "todoistik_edit", map[string]any{"changes": []any{map[string]any{
		"op": "make_project", "outcome": "Winter tyres on the car",
		"actions": []any{map[string]any{"title": "Ring the garage"}, map[string]any{"title": "Buy the tyres"}},
	}}}))
	if !strings.Contains(got, "became project ::") || !strings.Contains(got, "now changes project") {
		t.Fatalf("make_project answered:\n%s", got)
	}
	scope := said(call(t, s, "todoistik_session", nil))
	if !strings.Contains(scope, "session: project ::") || !strings.Contains(scope, "Ring the garage") {
		t.Fatalf("scope after make_project:\n%s", scope)
	}
	got = said(call(t, s, "todoistik_edit", map[string]any{"changes": []any{
		map[string]any{"op": "create", "fields": map[string]any{"title": "Fit them"}},
	}}))
	if !strings.Contains(got, "created action ::") {
		t.Fatalf("create answered:\n%s", got)
	}

	// the user edits the project at the desk; a change against the version
	// read before that is refused with how it reads now
	projects, _ := r.app.ProjectList(app.Filters{})
	p := projects[0]
	sc, _ := r.app.Session("action", act.ID)
	v := sc.Items[0].Version
	r.app.UpdateProject(p.ID, app.ProjectFields{Title: "Winter tyres fitted", DOD: p.DOD})
	msg := refusedTool(t, call(t, s, "todoistik_edit", map[string]any{"changes": []any{
		map[string]any{"id": "::" + id(p.ID), "kind": "project", "op": "edit", "version": v, "set": map[string]any{"title": "x"}},
	}}))
	if !strings.Contains(msg, "changed since you read it") || !strings.Contains(msg, "Winter tyres fitted") {
		t.Fatalf("stale version: %s", msg)
	}
}
