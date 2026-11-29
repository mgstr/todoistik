package app

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

// A Claude session changes what q was pressed on, and nothing else (design.md,
// "A session can change what it was opened about"). These pin the scope, the
// refusals, the version check and the way back — the acceptance criteria the
// feature was specified with, one test each where one will do.

func startSession(t *testing.T, a *App, kind string, id int64) *Grant {
	t.Helper()
	g, err := a.StartSession(kind, id)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func edit(t *testing.T, a *App, kind string, id int64, changes ...Change) []*Edited {
	t.Helper()
	out, err := a.SessionEdit(kind, id, changes)
	if err != nil {
		t.Fatalf("SessionEdit: %v", err)
	}
	return out
}

// refused is a change the session may not make, and the sentence it is told.
func refused(t *testing.T, a *App, kind string, id int64, changes ...Change) string {
	t.Helper()
	_, err := a.SessionEdit(kind, id, changes)
	var r *Refusal
	if !errors.As(err, &r) {
		t.Fatalf("not refused: %v", err)
	}
	return r.Msg
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func task(t *testing.T, a *App, title string) *Action {
	t.Helper()
	act, err := a.CreateAction(0, ActionFields{Title: title})
	if err != nil {
		t.Fatal(err)
	}
	return act
}

// 1. q on an action is the whole approval: the session edits, completes and
// reopens it, and sets what puts it on Waiting for and the Calendar.
func TestAnActionSessionChangesItsAction(t *testing.T) {
	a, _ := newTestApp(t)
	a.AddTag("car")
	a.AddContext("errands", "")
	act := task(t, a, "Tyre thing")
	startSession(t, a, "action", act.ID)

	edit(t, a, "action", act.ID,
		Change{ID: "::" + itoa(act.ID), Op: "edit", Set: map[string]any{
			"title": "Buy a tyre deflator", "context": "@errands", "tags": []any{"car"},
			"size": "short", "focus": true, "due": "2026-09-20", "notes": "the Biltema one",
			"waiting_on": "Marju",
		}})
	got, _ := a.Action(act.ID)
	if got.Title != "Buy a tyre deflator" || got.Context != "errands" || len(got.Tags) != 1 ||
		got.Duration != DurShort || !got.NeedsFocus || got.DueDate != "2026-09-20" ||
		got.Description != "the Biltema one" || got.AssignedTo != "Marju" {
		t.Fatalf("not edited: %+v", got)
	}

	edit(t, a, "action", act.ID, Change{Op: "complete"})
	if got, _ := a.Action(act.ID); got.CompletedAt == nil {
		t.Fatal("not completed")
	}
	// completing it does not end the session, so it can still take it back
	edit(t, a, "action", act.ID, Change{Op: "reopen"})
	if got, _ := a.Action(act.ID); got.CompletedAt != nil {
		t.Fatal("not reopened")
	}
}

// 2. Any other item is refused, and the refusal names what the session may
// change and where the rest goes.
func TestAnActionSessionCannotTouchAnotherItem(t *testing.T) {
	a, _ := newTestApp(t)
	act := task(t, a, "Tyre thing")
	other := task(t, a, "Pay the bank")
	startSession(t, a, "action", act.ID)

	msg := refused(t, a, "action", act.ID, Change{ID: "::" + itoa(other.ID), Op: "complete"})
	if !strings.Contains(msg, "outside this session") || !strings.Contains(msg, `only action ::`+itoa(act.ID)) ||
		!strings.Contains(msg, "todoistik_capture") {
		t.Fatalf("refusal does not name the scope: %s", msg)
	}
	if got, _ := a.Action(other.ID); got.CompletedAt != nil {
		t.Fatal("the other item was completed")
	}
	if msg := refused(t, a, "action", act.ID, Change{Op: "create", Fields: map[string]any{"title": "x"}}); !strings.Contains(msg, "make_project") {
		t.Fatalf("create in an action session: %s", msg)
	}
}

// A batch is all or nothing: one refused change keeps every change before it
// from being written, and says which one it was.
func TestABatchIsAllOrNothing(t *testing.T) {
	a, _ := newTestApp(t)
	act := task(t, a, "Tyre thing")
	other := task(t, a, "Pay the bank")
	startSession(t, a, "action", act.ID)

	msg := refused(t, a, "action", act.ID,
		Change{Op: "edit", Set: map[string]any{"title": "Renamed"}},
		Change{ID: itoa(other.ID), Op: "complete"})
	if !strings.Contains(msg, "Change 2 of 2") || !strings.Contains(msg, "Nothing in this batch was applied") {
		t.Fatalf("refusal: %s", msg)
	}
	if got, _ := a.Action(act.ID); got.Title != "Tyre thing" {
		t.Fatal("the first change of a refused batch was written")
	}
}

// 3. A project session reaches the project and everything linked to it,
// whatever list it is on, creates actions in it, and nothing outside it.
func TestAProjectSessionReachesTheProjectAndItsActions(t *testing.T) {
	a, _ := newTestApp(t)
	p := shed(t, a)
	outside := task(t, a, "Pay the bank")
	startSession(t, a, "project", p.ID)
	base, paint := p.Actions[0].ID, p.Actions[1].ID

	out := edit(t, a, "project", p.ID,
		Change{ID: itoa(p.ID), Kind: "project", Op: "edit", Set: map[string]any{"outcome": "Roof on, door hung"}},
		Change{ID: itoa(paint), Kind: "action", Op: "edit", Set: map[string]any{"waiting_on": "the painter"}},
		Change{Op: "create", Fields: map[string]any{"title": "Hang the door"}},
		Change{ID: itoa(base), Kind: "action", Op: "complete"})
	var created int64
	for _, e := range out {
		if e.Created {
			created = e.ID
		}
	}
	got, _ := a.Project(p.ID)
	if got.DOD != "Roof on, door hung" || created == 0 || len(got.Actions) != 3 {
		t.Fatalf("project after the batch: %+v (created %d)", got, created)
	}
	// the action made in this session is in the scope from then on
	edit(t, a, "project", p.ID, Change{ID: itoa(created), Kind: "action", Op: "next"})
	edit(t, a, "project", p.ID, Change{Op: "reorder", Order: []string{itoa(created), itoa(paint)}})

	msg := refused(t, a, "project", p.ID, Change{ID: itoa(outside.ID), Kind: "action", Op: "edit", Set: map[string]any{"title": "x"}})
	if !strings.Contains(msg, "project ::"+itoa(p.ID)) {
		t.Fatalf("refusal: %s", msg)
	}
	if msg := refused(t, a, "project", p.ID, Change{ID: itoa(p.ID), Kind: "project", Op: "edit", Set: map[string]any{"due": "2026-10-01"}}); !strings.Contains(msg, "no due date") {
		t.Fatalf("a project due date: %s", msg)
	}
}

// 5. An action detached from the project leaves the scope at that moment —
// within the same batch, and for every batch after it.
func TestADetachedActionLeavesTheScope(t *testing.T) {
	a, _ := newTestApp(t)
	p := shed(t, a)
	startSession(t, a, "project", p.ID)
	paint := p.Actions[1].ID

	msg := refused(t, a, "project", p.ID,
		Change{ID: itoa(paint), Kind: "action", Op: "detach"},
		Change{ID: itoa(paint), Kind: "action", Op: "edit", Set: map[string]any{"title": "x"}})
	if !strings.Contains(msg, "outside this session") {
		t.Fatalf("an action edited after leaving in the same batch: %s", msg)
	}
	out := edit(t, a, "project", p.ID, Change{ID: itoa(paint), Kind: "action", Op: "detach"})
	if len(out) != 1 || !out[0].Left {
		t.Fatalf("the answer does not say it left: %+v", out)
	}
	refused(t, a, "project", p.ID, Change{ID: itoa(paint), Kind: "action", Op: "edit", Set: map[string]any{"title": "x"}})
}

// 4. make_project turns the session's action into a project through the
// promote the screen uses, and the session reaches the project from then on.
// Undoing it puts the action back, and the session reaches the action again.
func TestMakeProjectUpgradesTheSession(t *testing.T) {
	a, _ := newTestApp(t)
	a.AddTag("car")
	act, _ := a.CreateAction(0, ActionFields{Title: "Winter tyres", Tags: []string{"car"}, Description: "205/55 R16"})
	startSession(t, a, "action", act.ID)

	if msg := refused(t, a, "action", act.ID, Change{Op: "make_project", Actions: []map[string]any{{"title": "x"}}}); !strings.Contains(msg, "outcome") {
		t.Fatalf("no outcome: %s", msg)
	}
	out := edit(t, a, "action", act.ID, Change{Op: "make_project", Outcome: "Winter tyres on the car",
		Actions: []map[string]any{{"title": "Ring the garage"}, {"title": "Buy the tyres"}}})
	var pid int64
	for _, e := range out {
		if e.Became != 0 {
			pid = e.Became
		}
	}
	p, err := a.Project(pid)
	if err != nil || p.Title != "Winter tyres" || p.DOD != "Winter tyres on the car" || len(p.Actions) != 2 ||
		len(p.Tags) != 1 || p.Actions[0].Description != "205/55 R16" {
		t.Fatalf("project: %+v %v", p, err)
	}
	// the action is gone, and its number may now be the project's first
	// step (actions reuse the newest id) — never a standalone action
	if got, err := a.Action(act.ID); err == nil && got.ProjectID != pid {
		t.Fatalf("the action is still there beside its project: %+v", got)
	}
	s, _ := a.Session("action", act.ID)
	if s.Kind != "project" || s.ItemID != pid || len(s.Items) != 3 {
		t.Fatalf("scope after make_project: %+v", s)
	}
	edit(t, a, "action", act.ID,
		Change{ID: itoa(p.Actions[1].ID), Kind: "action", Op: "edit", Set: map[string]any{"title": "Buy 205/55 R16"}},
		Change{Op: "create", Fields: map[string]any{"title": "Fit them"}})
	if g, _ := a.SessionOn("project", pid); g == nil {
		t.Fatal("the new project does not carry the session")
	}

	// back through every step, newest first: the action returns, and the
	// session is an action session again
	mustUndo(t, a) // the edit and the create, one call
	mustUndo(t, a) // make_project
	if got, err := a.Action(act.ID); err != nil || got.Title != "Winter tyres" {
		t.Fatalf("the action did not come back: %+v %v", got, err)
	}
	if s, _ := a.Session("action", act.ID); s.Kind != "action" || s.ItemID != act.ID {
		t.Fatalf("scope after the undo: %+v", s)
	}
}

// 4a. An inbox, someday or reference session edits its own item and nothing
// else; processing a capture and promoting an idea stay the user's.
func TestOtherKindsEditOnlyTheirOwnItem(t *testing.T) {
	a, _ := newTestApp(t)
	a.AddTag("home")
	in, _, _ := a.Capture("heat pump\nsomething about air-to-water", SourceApp)
	c1, _, _ := a.Capture("Learn to sail", SourceApp)
	sm, err := a.ProcessSomeday(c1.ID, SomedayFields{Text: "Learn to sail"})
	if err != nil {
		t.Fatal(err)
	}
	c2, _, _ := a.Capture("Boiler manual", SourceApp)
	ref, err := a.ProcessReference(c2.ID, ReferenceFields{Text: "Boiler manual"})
	if err != nil {
		t.Fatal(err)
	}

	startSession(t, a, "inbox", in.ID)
	edit(t, a, "inbox", in.ID, Change{Op: "edit", Set: map[string]any{"title": "Compare heat pumps", "body": "Nibe vs Daikin"}})
	if got, _ := a.InboxItem(in.ID); got.Text != "Compare heat pumps\nNibe vs Daikin" {
		t.Fatalf("inbox text: %q", got.Text)
	}
	for _, op := range []string{"process", "to_action", "trash"} {
		if msg := refused(t, a, "inbox", in.ID, Change{Op: op}); !strings.Contains(msg, "Inbox Zero") && !strings.Contains(msg, "deleted") {
			t.Fatalf("%s on an inbox capture: %s", op, msg)
		}
	}
	if msg := refused(t, a, "inbox", in.ID, Change{Op: "complete"}); !strings.Contains(msg, "Only actions and projects") {
		t.Fatalf("complete on a capture: %s", msg)
	}
	// ids are numbered per kind — the capture and the idea are both ::1 here —
	// so the kind says which item is meant
	refused(t, a, "inbox", in.ID, Change{ID: itoa(sm.ID), Kind: "someday", Op: "edit", Set: map[string]any{"text": "x"}})

	startSession(t, a, "someday", sm.ID)
	edit(t, a, "someday", sm.ID, Change{Op: "edit", Set: map[string]any{"text": "Learn to sail a dinghy", "tags": []any{"home"}}})
	if got, _ := a.SomedayItem(sm.ID); got.Text != "Learn to sail a dinghy" || len(got.Tags) != 1 {
		t.Fatalf("someday: %+v", got)
	}
	if msg := refused(t, a, "someday", sm.ID, Change{Op: "promote"}); !strings.Contains(msg, "weekly review") {
		t.Fatalf("promote an idea: %s", msg)
	}

	startSession(t, a, "reference", ref.ID)
	edit(t, a, "reference", ref.ID, Change{Op: "edit", Set: map[string]any{"body": "model 2210, serviced 2025"}})
	if got, _ := a.ReferenceItem(ref.ID); got.Text != "Boiler manual\nmodel 2210, serviced 2025" {
		t.Fatalf("reference: %q", got.Text)
	}
}

// 6 and 7. A session that ended, or a folder that never had one, writes
// nothing — until q is pressed on the item again.
func TestWithoutAnActiveGrantEveryWriteIsRefused(t *testing.T) {
	a, _ := newTestApp(t)
	act := task(t, a, "Tyre thing")

	if msg := refused(t, a, "action", act.ID, Change{Op: "complete"}); !strings.Contains(msg, "Press q") {
		t.Fatalf("no grant: %s", msg)
	}
	startSession(t, a, "action", act.ID)
	edit(t, a, "action", act.ID, Change{Op: "edit", Set: map[string]any{"title": "Tyre deflator"}})
	g, n, err := a.EndSession("action", act.ID, "renamed it")
	if err != nil || n != 1 || g.Summary != "renamed it" || g.EndedAt == nil {
		t.Fatalf("end: %+v %d %v", g, n, err)
	}
	if msg := refused(t, a, "action", act.ID, Change{Op: "complete"}); !strings.Contains(msg, "was ended") {
		t.Fatalf("after the end: %s", msg)
	}
	if _, err := a.Session("action", act.ID); err == nil {
		t.Fatal("an ended session still has a scope")
	}
	startSession(t, a, "action", act.ID)
	edit(t, a, "action", act.ID, Change{Op: "complete"})
}

// 8. A change against a version the item has moved past is refused with the
// item as it reads now.
func TestAnOutdatedVersionIsRefused(t *testing.T) {
	a, _ := newTestApp(t)
	act := task(t, a, "Tyre thing")
	startSession(t, a, "action", act.ID)
	s, _ := a.Session("action", act.ID)
	v := s.Items[0].Version

	// two changes to one item in one batch both name the version that was read
	edit(t, a, "action", act.ID,
		Change{Op: "edit", Version: v, Set: map[string]any{"title": "Tyre deflator"}},
		Change{Op: "edit", Version: v, Set: map[string]any{"notes": "Biltema"}})
	// the user edits it at the desk meanwhile
	if err := a.UpdateAction(act.ID, ActionFields{Title: "Tyre deflator, the cheap one"}); err != nil {
		t.Fatal(err)
	}
	msg := refused(t, a, "action", act.ID, Change{Op: "edit", Version: v, Set: map[string]any{"title": "x"}})
	if !strings.Contains(msg, "changed since you read it") || !strings.Contains(msg, "Tyre deflator, the cheap one") {
		t.Fatalf("refusal: %s", msg)
	}
	s, _ = a.Session("action", act.ID)
	edit(t, a, "action", act.ID, Change{Op: "edit", Version: s.Items[0].Version, Set: map[string]any{"title": "x"}})
}

// 9. Nothing is deleted from a session, and the catalogs are not changed: an
// unknown tag or context is refused by name.
func TestDeletionAndCatalogChangesAreRefused(t *testing.T) {
	a, _ := newTestApp(t)
	act := task(t, a, "Tyre thing")
	startSession(t, a, "action", act.ID)
	for _, op := range []string{"delete", "archive", "trash"} {
		if msg := refused(t, a, "action", act.ID, Change{Op: op}); !strings.Contains(msg, "Nothing is deleted") {
			t.Fatalf("%s: %s", op, msg)
		}
	}
	if msg := refused(t, a, "action", act.ID, Change{Op: "create_tag"}); !strings.Contains(msg, "not changed from a session") {
		t.Fatalf("create_tag: %s", msg)
	}
	if msg := refused(t, a, "action", act.ID, Change{Op: "edit", Set: map[string]any{"tags": []any{"boat"}}}); !strings.Contains(msg, "#boat is not a tag") {
		t.Fatalf("unknown tag: %s", msg)
	}
	if msg := refused(t, a, "action", act.ID, Change{Op: "edit", Set: map[string]any{"context": "@harbour"}}); !strings.Contains(msg, "@harbour is not a context") {
		t.Fatalf("unknown context: %s", msg)
	}
	tags, _ := a.Tags()
	ctxs, _ := a.Contexts()
	if len(tags) != 0 || len(ctxs) != 0 {
		t.Fatalf("the catalogs moved: %v %v", tags, ctxs)
	}
	if got, _ := a.Action(act.ID); got == nil {
		t.Fatal("the action is gone")
	}
}

// A completed item is frozen for a session as for the desk.
func TestACompletedItemIsNotEditedUntilReopened(t *testing.T) {
	a, _ := newTestApp(t)
	act := task(t, a, "Tyre thing")
	startSession(t, a, "action", act.ID)
	edit(t, a, "action", act.ID, Change{Op: "complete"})
	if msg := refused(t, a, "action", act.ID, Change{Op: "edit", Set: map[string]any{"title": "x"}}); !strings.Contains(msg, "Reopen it first") {
		t.Fatalf("edit of a completed action: %s", msg)
	}
}

// 10. Every change is in the audit log under its session, each call is one
// step `u` takes back, and a session can be taken back as a whole — but not
// over a later change to the same item.
func TestASessionsChangesAreRecordedAndCanBeUndone(t *testing.T) {
	a, _ := newTestApp(t)
	p := shed(t, a)
	g := startSession(t, a, "project", p.ID)
	// the press itself is not a step
	before, _ := a.LastUndo()
	a.Gesture(func() { a.StartSession("project", p.ID) })
	if after, _ := a.LastUndo(); after.ID != before.ID {
		t.Fatal("pressing q made an undo step")
	}

	edit(t, a, "project", p.ID, Change{ID: itoa(p.ID), Kind: "project", Op: "edit", Set: map[string]any{"title": "Shed up"}})
	edit(t, a, "project", p.ID, Change{Op: "create", Fields: map[string]any{"title": "Hang the door"}})
	last, _ := a.LastUndo()
	if last.Session != g.ID || last.SessionLabel != "session ::"+itoa(p.ID) {
		t.Fatalf("the step does not carry its session: %+v", last)
	}
	log, _ := a.AuditLog(3)
	if log[0].Session != g.ID || log[1].Session != g.ID {
		t.Fatalf("audit entries without the session: %+v %+v", log[0], log[1])
	}

	// unrelated work at the desk does not stand in the way
	other := task(t, a, "Pay the bank")
	do(t, a, func() error { return a.UpdateAction(other.ID, ActionFields{Title: "Pay the bank today"}) })
	n, err := a.UndoSession(g.ID)
	if err != nil || n != 2 {
		t.Fatalf("undo session: %d %v", n, err)
	}
	got, _ := a.Project(p.ID)
	if got.Title != "Shed built" || len(got.Actions) != 2 {
		t.Fatalf("not taken back: %+v", got)
	}
	if o, _ := a.Action(other.ID); o.Title != "Pay the bank today" {
		t.Fatal("undoing the session took back the desk's edit")
	}

	// a later change to an item the session changed is in the way
	edit(t, a, "project", p.ID, Change{ID: itoa(p.ID), Kind: "project", Op: "edit", Set: map[string]any{"title": "Shed up"}})
	do(t, a, func() error { return a.UpdateProject(p.ID, ProjectFields{Title: "Shed: up", DOD: "Roof on"}) })
	if _, err := a.UndoSession(g.ID); err == nil || !strings.Contains(err.Error(), "changed again") {
		t.Fatalf("undo over a later change: %v", err)
	}
}
