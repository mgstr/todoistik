package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"todoistik/internal/app"
)

// A session from the outside: q grants it, the item's screen wears the
// marker, the Audit screen says which changes Claude made, and the session's
// own page ends it and takes it back (design.md, "A session can change what
// it was opened about"). The rules themselves are pinned in internal/app.

func TestQGrantsTheSessionAndTheScreenSaysSo(t *testing.T) {
	s, a := newTestServer(t)
	s.research = &recordOpener{}
	act, _ := a.CreateAction(0, app.ActionFields{Title: "Renew passport"})

	if body := getPage(t, s, "/action/"+itoa(act.ID)); strings.Contains(body, `class="claude-mark"`) {
		t.Fatal("the marker is up before q")
	}
	if got := pressQ(t, s, "/claude/action/"+itoa(act.ID)); got.Code != http.StatusNoContent {
		t.Fatalf("q answered %d", got.Code)
	}
	g, err := a.SessionOn("action", act.ID)
	if err != nil || g == nil {
		t.Fatalf("q granted nothing: %v", err)
	}
	if body := getPage(t, s, "/action/"+itoa(act.ID)); !strings.Contains(body, `href="/session/`+itoa(g.ID)+`"`) {
		t.Fatal("no marker on the item's screen")
	}
	// a second press renews the same session rather than starting another
	pressQ(t, s, "/claude/action/"+itoa(act.ID))
	if again, _ := a.SessionOn("action", act.ID); again.ID != g.ID {
		t.Fatalf("a second q started session %d beside %d", again.ID, g.ID)
	}
	// a press Herdr refused grants nothing
	other, _ := a.CreateAction(0, app.ActionFields{Title: "Other"})
	s.research = &recordOpener{err: errHerdr}
	pressQ(t, s, "/claude/action/"+itoa(other.ID))
	if g, _ := a.SessionOn("action", other.ID); g != nil {
		t.Fatal("a refused press left a session behind")
	}
}

var errHerdr = &app.Refusal{Msg: "no window"}

// The Audit screen and the undo question say "by Claude Code"; the session's
// page lists what it changed, ends it, and takes it back.
func TestTheSessionPageEndsAndTakesBack(t *testing.T) {
	s, a := newTestServer(t)
	root := t.TempDir()
	s.claudeRoot = root
	act, _ := a.CreateAction(0, app.ActionFields{Title: "Renew passport"})
	g, _ := a.StartSession("action", act.ID)

	body, _ := json.Marshal(map[string]any{
		"folder":  filepath.Join(root, "action-"+itoa(act.ID)+"-renew-passport"),
		"changes": []map[string]any{{"op": "edit", "set": map[string]any{"title": "Renew the passport"}}},
	})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/session/edit?format=text", bytes.NewReader(body)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Applied.") {
		t.Fatalf("edit: %d %s", rec.Code, rec.Body)
	}
	if audit := getPage(t, s, "/audit"); !strings.Contains(audit, "by Claude Code (session ::"+itoa(act.ID)+")") {
		t.Fatal("the Audit screen does not say Claude made the change")
	}
	if _, q := askUndo(t, s); !strings.Contains(q, "by Claude Code") {
		t.Fatalf("the undo question does not say who: %s", q)
	}

	page := getPage(t, s, "/session/"+itoa(g.ID))
	for _, want := range []string{"Renew the passport", `data-key="d"`, `data-key="U"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("the session page lacks %q", want)
		}
	}
	postForm(t, s, "/session/"+itoa(g.ID)+"/end", url.Values{})
	if g2, _ := a.SessionOn("action", act.ID); g2 != nil {
		t.Fatal("End session left it active")
	}
	if page := getPage(t, s, "/session/"+itoa(g.ID)); strings.Contains(page, `data-key="d"`) {
		t.Fatal("an ended session still offers End")
	}
	// ending undoes nothing, and the session can still be taken back
	postForm(t, s, "/session/"+itoa(g.ID)+"/undo", url.Values{})
	if got, _ := a.Action(act.ID); got.Title != "Renew passport" {
		t.Fatalf("the session was not taken back: %q", got.Title)
	}
	if page := getPage(t, s, "/session/"+itoa(g.ID)); strings.Contains(page, `data-key="U"`) {
		t.Fatal("a session with nothing left still offers U")
	}
}

// A page carries where the audit log ended, and /mark says where it ends now,
// so a screen brought back into focus can tell whether to redraw.
func TestTheMarkMovesWithEveryWrite(t *testing.T) {
	s, a := newTestServer(t)
	before := strings.TrimSpace(getPage(t, s, "/mark"))
	if !strings.Contains(getPage(t, s, "/inbox"), `data-mark="`+before+`"`) {
		t.Fatal("the page does not carry the mark")
	}
	a.CreateAction(0, app.ActionFields{Title: "X"})
	if after := strings.TrimSpace(getPage(t, s, "/mark")); after == before {
		t.Fatal("the mark did not move")
	}
}
