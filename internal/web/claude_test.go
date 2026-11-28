package web

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"todoistik/internal/app"
)

// `q` from the outside: the key is on an item's own screen, the press hands
// the item to the opener and changes nothing in the app. What the opener then
// does with Herdr is pinned in internal/research.

type openCall struct {
	kind        string
	id          int64
	title, task string
}

type recordOpener struct {
	calls []openCall
	err   error
}

func (r *recordOpener) Open(kind string, id int64, title, task string) error {
	r.calls = append(r.calls, openCall{kind, id, title, task})
	return r.err
}

func pressQ(t *testing.T, s *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
	return rec
}

func TestQOpensASessionAboutTheItem(t *testing.T) {
	s, a := newTestServer(t)
	rec := &recordOpener{}
	s.research = rec

	postForm(t, s, "/capture", url.Values{"text": {"Heat pumps\ncompare air-to-water models"}, "back": {"/inbox"}})
	act, err := a.CreateAction(0, app.ActionFields{Title: "Renew passport", Description: "the old one runs out in May"})
	if err != nil {
		t.Fatal(err)
	}

	for path, want := range map[string]string{
		"/process?item=1":         `data-claude="/claude/inbox/1"`,
		"/action/" + itoa(act.ID): `data-claude="/claude/action/` + itoa(act.ID) + `"`,
	} {
		if body := getPage(t, s, path); !strings.Contains(body, want) || !strings.Contains(body, `data-key="q"`) {
			t.Errorf("%s does not carry q (%s)", path, want)
		}
	}

	_, before := askUndo(t, s)
	if got := pressQ(t, s, "/claude/inbox/1"); got.Code != http.StatusNoContent {
		t.Fatalf("q on a capture answered %d: %s", got.Code, got.Body)
	}
	if got := pressQ(t, s, "/claude/action/"+itoa(act.ID)); got.Code != http.StatusNoContent {
		t.Fatalf("q on a task answered %d: %s", got.Code, got.Body)
	}
	if len(rec.calls) != 2 {
		t.Fatalf("opener called %d times", len(rec.calls))
	}
	c := rec.calls[0]
	if c.kind != "inbox" || c.id != 1 || c.title != "Heat pumps" ||
		!strings.Contains(c.task, "inbox capture") || !strings.Contains(c.task, "compare air-to-water models") {
		t.Errorf("inbox call %+v", c)
	}
	c = rec.calls[1]
	if c.kind != "action" || c.title != "Renew passport" ||
		!strings.Contains(c.task, "todoistik task") || !strings.Contains(c.task, "runs out in May") {
		t.Errorf("action call %+v", c)
	}

	// nothing was written, so the last thing undo would take back is still
	// the capture
	if _, after := askUndo(t, s); after != before {
		t.Errorf("q left a step of its own to undo:\n%s", after)
	}
}

func TestQSaysWhyItFailed(t *testing.T) {
	s, a := newTestServer(t)
	s.research = &recordOpener{err: errors.New("herdr-app ls: no window")}
	act, _ := a.CreateAction(0, app.ActionFields{Title: "X"})
	got := pressQ(t, s, "/claude/action/"+itoa(act.ID))
	if got.Code != http.StatusBadGateway || !strings.Contains(got.Body.String(), "no window") {
		t.Errorf("a Herdr failure answered %d: %s", got.Code, got.Body)
	}
	if got := pressQ(t, s, "/claude/schedule/1"); got.Code != http.StatusBadRequest {
		t.Errorf("a kind with no folder answered %d", got.Code)
	}
	if got := pressQ(t, s, "/claude/action/999"); got.Code == http.StatusNoContent {
		t.Error("an item that does not exist was opened")
	}
}
