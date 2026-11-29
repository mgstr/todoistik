package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"todoistik/internal/app"
)

func jsonError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

// apiCapture is the single way in from outside: a text payload becomes an
// inbox item. The response distinguishes accepted from duplicate, so a
// script cannot mistake "silently vanished" for "accepted".
func (s *Server) apiCapture(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		jsonError(w, http.StatusBadRequest, "unreadable body")
		return
	}
	text := string(body)
	// The caller names the channel it is, in the query string or in the JSON
	// payload beside the text — whichever it was already writing. Nothing here
	// is rejected over it: an unknown name is a channel this app has not met
	// yet, and `api` is what a caller that said nothing is (design.md,
	// "External capture").
	source := r.URL.Query().Get("source")
	// accept both raw text and {"text": "..."}
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		var payload struct {
			Text   string `json:"text"`
			Source string `json:"source"`
		}
		if json.Unmarshal(body, &payload) == nil && payload.Text != "" {
			text = payload.Text
			if payload.Source != "" {
				source = payload.Source
			}
		}
	}
	if app.NormalizeSource(source) == "" {
		source = app.SourceAPI
	}
	item, accepted, err := s.app.Capture(text, source)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !accepted {
		writeJSON(w, map[string]any{"status": "duplicate"})
		return
	}
	w.WriteHeader(http.StatusCreated)
	writeJSON(w, map[string]any{"status": "accepted", "item": item})
}

// apiViews is every view the read API answers, in the order the navigation
// rail has them. It is the list a bad name is answered with, and the order
// /api/context reads them in — one list rather than two, so a view cannot be
// added to the app and quietly left out of the bundle.
var apiViews = []string{
	"inbox", "today", "next", "projects", "tasks",
	"waiting", "calendar", "someday", "reference", "scheduler", "review", "archive",
}

// apiAnswer is one view's answer: what was asked, what was actually applied,
// and what came back. A bundle is a list of these, which is what makes it a
// concatenation of ordinary reads rather than a query of its own.
type apiAnswer struct {
	View     string       `json:"view"`
	Filters  app.Filters  `json:"filters"`
	Items    any          `json:"items"`
	Problems []apiProblem `json:"problems,omitempty"`
}

// apiFormat reads ?format= and refuses one it does not have.
//
// The format is asked for in the URL rather than in an Accept header, so that
// it can be typed into a browser's address bar and read back off a log line —
// the same reason `q` is a parameter (design.md, "The read API"). An unknown
// one is refused rather than served as the default, because a caller that
// asked for text and got JSON would parse it wrong and never learn why.
func apiFormat(w http.ResponseWriter, r *http.Request) (string, bool) {
	switch format := r.URL.Query().Get("format"); format {
	case "":
		return "json", true
	case "json", "text":
		return format, true
	default:
		jsonError(w, http.StatusBadRequest, "no such format; one of: json text")
		return "", false
	}
}

// readView is the read itself, with no HTTP around it: the one place a view's
// name is turned into the domain call that answers it. Both the single read
// and the bundle go through it, so neither can grow its own idea of what a
// view holds.
func (s *Server) readView(name string, f app.Filters) (data any, err error, known bool) {
	switch name {
	case "inbox":
		data, err = s.app.Inbox()
	case "someday":
		data, err = s.app.SomedayItems(f)
	case "reference":
		data, err = s.app.ReferenceItems(f)
	case "projects":
		data, err = s.app.ProjectList(f)
	case "tasks":
		data, err = s.app.Tasks(f)
	case "next":
		data, err = s.app.NextActions(f)
	case "today":
		data, err = s.app.TodayItems()
	case "waiting":
		data, err = s.app.WaitingFor(f)
	case "calendar":
		data, err = s.app.Calendar(f)
	case "archive":
		data, err = s.app.Archive(f)
	case "scheduler":
		data, err = s.app.Schedules(f.Name)
	case "review":
		data, err = s.app.ReviewCounts()
	default:
		return nil, nil, false
	}
	return data, err, true
}

// apiView is the read API: one endpoint per view, the caller's own filters
// as query parameters, independent of the screen's filter state. Read only.
func (s *Server) apiView(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	format, ok := apiFormat(w, r)
	if !ok {
		return
	}
	f, problems := s.apiFilters(name, r.URL.Query())
	data, err, known := s.readView(name, f)
	if !known {
		jsonError(w, http.StatusNotFound, "no such view; one of: "+strings.Join(apiViews, " "))
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if format == "text" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, s.sessionScopeLine(r)+s.textAnswer(name, f, problems, data))
		return
	}
	writeJSON(w, apiAnswer{View: name, Filters: f, Items: data, Problems: problems})
}

// apiProblem is one part of a filter line a read left out: the token as it was
// written, and why, in app.QueryProblem's kinds.
type apiProblem struct {
	Token string `json:"token"`
	Kind  string `json:"kind"`
}

// apiFilters reads the caller's filters and reports what it could not use.
//
// A read is answered with what the app could make of the request, the way the
// screen narrows by the rest of a line it could only partly read — but the
// screen marks what it left out, and a caller has no mark to see unless it is
// told. Two things get left out: a name the app does not know (`#cra` for
// `#car`), and a filter this view does not offer (`@home` on "Tasks", which
// design.md gives no context filter). Unsaid, either one is a read of a wider
// view that looks exactly like a read of the narrow one.
func (s *Server) apiFilters(view string, q url.Values) (app.Filters, []apiProblem) {
	var problems []app.QueryProblem
	if line := q.Get("q"); strings.TrimSpace(line) != "" {
		v, err := s.app.Vocabulary()
		if err != nil {
			v = &app.Vocabulary{}
		}
		_, problems = app.ParseQuery(line, v)
	}
	// the filters themselves come from the shared reader, so the API and the
	// screen never disagree about what a parameter means
	f, dropped := app.NarrowToView(view, s.parseFilters(q))
	problems = append(problems, dropped...)

	var out []apiProblem
	for _, p := range problems {
		out = append(out, apiProblem{Token: p.Token, Kind: p.Kind})
	}
	return f, out
}

var _ = app.Filters{} // keep the import when the switch changes
