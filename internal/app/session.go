package app

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// A Claude session can change what it was opened about (design.md, "A session
// can change what it was opened about").
//
// Pressing q on an item opens a Claude session in the item's own folder, and
// the press is also the decision to let that session change the item: a grant,
// found again by the item's kind and number — the two parts that find the
// folder. A project session may change the project and everything linked to
// it; every other session may change its own item and nothing else. The check
// is made here, on every change, against the scope as it stands at that
// moment, so an action detached from the project half-way through a batch is
// already out of reach for the rest of it.
//
// What a session writes goes through the same writes the screens use, inside
// one transaction per call, and is one undo step carrying the grant — so `u`
// takes it back like a press, and a whole session can be taken back as one.

// SessionKinds are the kinds of item a session can be about: the tables an
// item lives in, which is also the first part of its folder's name.
var SessionKinds = []string{"inbox", "action", "project", "someday", "reference"}

// Grant is one session's right to change what it was opened about.
type Grant struct {
	ID         int64
	Kind       string // the kind the q press was on, and the folder's
	ItemID     int64
	PromotedTo int64 // the project an action session turned its action into
	StartedAt  time.Time
	LastUsedAt time.Time
	EndedAt    *time.Time
	Summary    string
}

// Label is how the audit log and the screens name the session: by the item it
// was opened on, in the notation every read names items in.
func (g *Grant) Label() string { return "session ::" + strconv.FormatInt(g.ItemID, 10) }

// Refusal is a change a session may not make, said as a sentence the session
// can act on: what was refused, and what it may do instead. It is a type of its
// own so that the web layer can answer it as a refusal rather than as a broken
// request, and so that the MCP server passes it on in these words.
type Refusal struct{ Msg string }

func (r *Refusal) Error() string { return r.Msg }

func refuse(format string, args ...any) error { return &Refusal{fmt.Sprintf(format, args...)} }

// ErrNoSession is a folder with no session that may write: none was ever
// started there, or the one that was has ended.
var ErrNoSession = errors.New("no active session")

// noSessionTx says why a folder cannot write, in the session's own terms.
func noSessionTx(tx *sql.Tx, kind string, id int64) error {
	var ended sql.NullString
	err := tx.QueryRow(`SELECT ended_at FROM claude_grants WHERE kind=? AND item_id=? ORDER BY id DESC LIMIT 1`,
		kind, id).Scan(&ended)
	if err == nil && ended.Valid {
		return &Refusal{fmt.Sprintf("The session for this folder was ended %s, so it can only read now. "+
			"Press q on the item in todoistik to start a new one.", parseTS(ended.String).Format("2 Jan 2006 15:04"))}
	}
	return &Refusal{"No active session for this folder, so it can only read. Press q on the item in todoistik."}
}

func validSessionKind(kind string) bool {
	for _, k := range SessionKinds {
		if k == kind {
			return true
		}
	}
	return false
}

const grantCols = `id, kind, item_id, promoted_to, started_at, last_used_at, ended_at, summary`

func scanGrant(row rowScanner) (*Grant, error) {
	g := &Grant{}
	var started, used string
	var ended sql.NullString
	if err := row.Scan(&g.ID, &g.Kind, &g.ItemID, &g.PromotedTo, &started, &used, &ended, &g.Summary); err != nil {
		return nil, err
	}
	g.StartedAt, g.LastUsedAt, g.EndedAt = parseTS(started), parseTS(used), parseTSPtr(ended)
	return g, nil
}

func activeGrantTx(tx *sql.Tx, kind string, id int64) (*Grant, error) {
	g, err := scanGrant(tx.QueryRow(`SELECT `+grantCols+` FROM claude_grants
		WHERE kind=? AND item_id=? AND ended_at IS NULL ORDER BY id DESC LIMIT 1`, kind, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoSession
	}
	return g, err
}

func grantTx(tx *sql.Tx, id int64) (*Grant, error) {
	return scanGrant(tx.QueryRow(`SELECT `+grantCols+` FROM claude_grants WHERE id=?`, id))
}

// sessionLabelTx names a grant for the undo question and the Audit screen.
func sessionLabelTx(tx *sql.Tx, id int64) string {
	g, err := grantTx(tx, id)
	if err != nil {
		return "a Claude session"
	}
	return g.Label()
}

// StartSession is what a q press writes: a grant for the item, or the one it
// already has, renewed. It is not audited and makes no undo step — opening a
// session is not a change to the item, and the press that makes it is a
// decision, which undo is not for (design.md, "Researching an item with
// Claude").
func (a *App) StartSession(kind string, id int64) (*Grant, error) {
	if !validSessionKind(kind) {
		return nil, fmt.Errorf("%q is not a kind of item with a folder", kind)
	}
	var g *Grant
	err := a.tx(func(tx *sql.Tx) error {
		if _, err := itemTitleTx(tx, kind, id); err != nil {
			return err
		}
		now := ts(a.now())
		var err error
		g, err = activeGrantTx(tx, kind, id)
		if err == nil {
			_, err = tx.Exec(`UPDATE claude_grants SET last_used_at=? WHERE id=?`, now, g.ID)
			return err
		}
		if !errors.Is(err, ErrNoSession) {
			return err
		}
		res, err := tx.Exec(`INSERT INTO claude_grants (kind, item_id, started_at, last_used_at) VALUES (?,?,?,?)`,
			kind, id, now, now)
		if err != nil {
			return err
		}
		gid, _ := res.LastInsertId()
		g, err = grantTx(tx, gid)
		return err
	})
	return g, err
}

// itemTitleTx is the line an item is known by, and the item's existence.
func itemTitleTx(tx *sql.Tx, kind string, id int64) (string, error) {
	at, ok := itemNames[kind]
	if !ok {
		return "", fmt.Errorf("%q is not a kind of item", kind)
	}
	var name string
	if err := tx.QueryRow(`SELECT `+at[1]+` FROM `+at[0]+` WHERE id=?`, id).Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("no %s ::%d", kind, id)
		}
		return "", err
	}
	line, _ := SplitCapture(name)
	return line, nil
}

// ScopeItem is one item a session may change, as it stands now.
type ScopeItem struct {
	Kind      string
	ID        int64
	Title     string
	Version   int64
	Completed bool
	Line      string // the item in one line, the way a read writes it
}

// Scope is what a session may change at this moment.
type Scope struct {
	Grant *Grant
	// Kind and ItemID are what the session is about now: the item q was
	// pressed on, or the project an action session turned it into.
	Kind   string
	ItemID int64
	Title  string
	Items  []*ScopeItem
	// Gone is an item that no longer exists — deleted at the desk. The
	// session has nothing to change until undo brings it back.
	Gone bool
}

// Contains reports whether a session may change this item.
func (s *Scope) Contains(kind string, id int64) bool {
	for _, it := range s.Items {
		if it.Kind == kind && it.ID == id {
			return true
		}
	}
	return false
}

// Describe is the scope said in one sentence, for every refusal to name.
func (s *Scope) Describe() string {
	if s.Gone {
		return fmt.Sprintf("nothing: %s ::%d no longer exists", s.Kind, s.ItemID)
	}
	if s.Kind != "project" {
		return fmt.Sprintf("only %s ::%d %q", nounOf(s.Kind), s.ItemID, s.Title)
	}
	var acts []string
	for _, it := range s.Items {
		if it.Kind == "action" {
			acts = append(acts, "::"+strconv.FormatInt(it.ID, 10))
		}
	}
	if len(acts) == 0 {
		return fmt.Sprintf("project ::%d %q and the actions in it (none yet)", s.ItemID, s.Title)
	}
	return fmt.Sprintf("project ::%d %q and the actions in it (%s)", s.ItemID, s.Title, strings.Join(acts, ", "))
}

func nounOf(kind string) string {
	switch kind {
	case "inbox":
		return "inbox capture"
	case "someday":
		return "someday item"
	case "reference":
		return "reference item"
	}
	return kind
}

// scopeTx works out what a grant reaches now. It is worked out on every
// change rather than remembered, because the answer moves: an action detached
// from the project leaves it, one created in it joins.
//
// An action session that turned its action into a project reaches the
// project — unless that was undone, which puts the action back and deletes the
// project, and then it reaches the action again. The grant is not undone with
// the promotion (it carries no undo triggers), so the rows have to say which.
//
// "The action exists" does not say it: promoting deletes the action, and the
// project's first step is written straight after and is given the number just
// freed, since actions reuse the newest id. So the promotion stands while the
// project exists and the action's number is either free or one of that
// project's steps; an undone one leaves the project gone, or the action back
// on its own.
func (a *App) scopeTx(tx *sql.Tx, g *Grant) (*Scope, error) {
	s := &Scope{Grant: g, Kind: g.Kind, ItemID: g.ItemID}
	if g.Kind == "action" && g.PromotedTo != 0 {
		if _, err := itemTitleTx(tx, "project", g.PromotedTo); err == nil {
			var pid sql.NullInt64
			err := tx.QueryRow(`SELECT project_id FROM actions WHERE id=?`, g.ItemID).Scan(&pid)
			if errors.Is(err, sql.ErrNoRows) || (err == nil && pid.Int64 == g.PromotedTo) {
				s.Kind, s.ItemID = "project", g.PromotedTo
			} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}
		}
	}
	title, err := itemTitleTx(tx, s.Kind, s.ItemID)
	if err != nil {
		s.Gone = true
		return s, nil
	}
	s.Title = title
	add := func(kind string, id int64) error {
		it, err := a.scopeItemTx(tx, kind, id)
		if err != nil {
			return err
		}
		s.Items = append(s.Items, it)
		return nil
	}
	if err := add(s.Kind, s.ItemID); err != nil {
		return nil, err
	}
	if s.Kind == "project" {
		acts, err := a.projectActionsTx(tx, s.ItemID)
		if err != nil {
			return nil, err
		}
		for _, act := range acts {
			if err := add("action", act.ID); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

// scopeItemTx is one item as a session sees it: its line, and its version.
func (a *App) scopeItemTx(tx *sql.Tx, kind string, id int64) (*ScopeItem, error) {
	it := &ScopeItem{Kind: kind, ID: id}
	var err error
	if it.Version, err = versionTx(tx, kind, id, 0); err != nil {
		return nil, err
	}
	switch kind {
	case "action":
		act, err := a.actionTx(tx, id)
		if err != nil {
			return nil, err
		}
		it.Title, it.Completed = act.Title, act.CompletedAt != nil
		it.Line = joinLine(act.Title, act.Meta())
	case "project":
		p, err := a.projectRowTx(tx, id)
		if err != nil {
			return nil, err
		}
		it.Title, it.Completed = p.Title, p.CompletedAt != nil
		it.Line = joinLine(p.Title, p.Meta())
		if p.DOD != "" {
			it.Line += "  done when: " + p.DOD
		}
	case "inbox":
		in, err := a.inboxItemTx(tx, id)
		if err != nil {
			return nil, err
		}
		it.Title = in.Line()
		it.Line = in.Line()
	case "someday":
		sm, err := a.somedayTx(tx, id)
		if err != nil {
			return nil, err
		}
		it.Title, _ = SplitCapture(sm.Text)
		it.Line = joinLine(it.Title, sm.Meta())
	case "reference":
		r, err := a.referenceTx(tx, id)
		if err != nil {
			return nil, err
		}
		it.Title, _ = SplitCapture(r.Text)
		it.Line = joinLine(it.Title, r.Meta())
	}
	return it, nil
}

func joinLine(title, meta string) string {
	if meta == "" {
		return title
	}
	return title + "  " + meta
}

// versionTx is an item's version: the id of the newest audit entry about it.
//
// No column was added for it, because the audit log already is one. Every
// change to an item writes an entry (README, "The audit log always gets a
// snapshot"), the ids only grow, and what is never audited — a pick for today —
// is exactly what should not count as the item having changed under somebody.
// upTo, when not 0, ignores entries after it: a batch compares against the
// item as the caller read it, not as the batch's own earlier changes left it.
func versionTx(tx *sql.Tx, kind string, id, upTo int64) (int64, error) {
	q := `SELECT COALESCE(MAX(id),0) FROM audit_log WHERE item_type=? AND item_id=?`
	args := []any{kind, id}
	if upTo != 0 {
		q += ` AND id <= ?`
		args = append(args, upTo)
	}
	var v int64
	err := tx.QueryRow(q, args...).Scan(&v)
	return v, err
}

// Session is the scope of the session whose folder is kind-id, for the
// session to read before it changes anything. A folder that may not write is
// a Refusal saying why.
func (a *App) Session(kind string, id int64) (*Scope, error) {
	var s *Scope
	err := a.tx(func(tx *sql.Tx) error {
		g, err := activeGrantTx(tx, kind, id)
		if errors.Is(err, ErrNoSession) {
			return noSessionTx(tx, kind, id)
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE claude_grants SET last_used_at=? WHERE id=?`, ts(a.now()), g.ID); err != nil {
			return err
		}
		s, err = a.scopeTx(tx, g)
		return err
	})
	return s, err
}

// Change is one change a session asks for. Which fields are read depends on
// Op; see SessionOps.
type Change struct {
	ID      string           `json:"id,omitempty"`
	Kind    string           `json:"kind,omitempty"`
	Op      string           `json:"op"`
	Version int64            `json:"version,omitempty"`
	Set     map[string]any   `json:"set,omitempty"`
	Fields  map[string]any   `json:"fields,omitempty"`
	Order   []string         `json:"order,omitempty"`
	Title   string           `json:"title,omitempty"`
	Outcome string           `json:"outcome,omitempty"`
	Actions []map[string]any `json:"actions,omitempty"`
}

// SessionOps are the changes a session may ask for, in the order the tool
// lists them.
var SessionOps = []string{"edit", "complete", "reopen", "create", "reorder", "next", "detach", "make_project"}

// Edited is one item a batch changed, as it stands afterwards.
type Edited struct {
	Kind    string
	ID      int64
	Version int64
	Line    string
	Created bool
	// Left is an action that left the scope in this batch — detached from the
	// session's project — and can no longer be changed by it.
	Left bool
	// Became is the project an action was turned into, 0 otherwise.
	Became int64
}

// SessionEdit applies a batch of changes from the session whose folder is
// kind-id: all of them, or none (design.md, "A session can change what it was
// opened about"). Each change is checked against the scope as it stands when
// it is made, and against the version the session read, when it sent one.
//
// The batch is one gesture, so it is one undo step, and it carries the grant:
// the audit log says which session made each change.
func (a *App) SessionEdit(kind string, id int64, changes []Change) ([]*Edited, error) {
	if len(changes) == 0 {
		return nil, refuse("No changes were sent.")
	}
	var g *Grant
	err := a.tx(func(tx *sql.Tx) error {
		var err error
		g, err = activeGrantTx(tx, kind, id)
		if errors.Is(err, ErrNoSession) {
			return noSessionTx(tx, kind, id)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	var out []*Edited
	a.sessionGesture(g.ID, func() {
		err = a.tx(func(tx *sql.Tx) error {
			// the grant may have ended between the look and the lock
			cur, err := grantTx(tx, g.ID)
			if err != nil {
				return err
			}
			if cur.EndedAt != nil {
				return noSessionTx(tx, kind, id)
			}
			mark, err := auditMark(tx)
			if err != nil {
				return err
			}
			b := &batch{a: a, tx: tx, grant: cur, mark: mark, seen: map[string]*Edited{}}
			for i, c := range changes {
				if err := b.apply(c); err != nil {
					if len(changes) > 1 {
						var r *Refusal
						if errors.As(err, &r) {
							return &Refusal{fmt.Sprintf("Change %d of %d (%s): %s Nothing in this batch was applied.",
								i+1, len(changes), c.Op, r.Msg)}
						}
						return fmt.Errorf("change %d of %d (%s): %w; nothing in this batch was applied", i+1, len(changes), c.Op, err)
					}
					return err
				}
			}
			if _, err := tx.Exec(`UPDATE claude_grants SET last_used_at=? WHERE id=?`, ts(a.now()), cur.ID); err != nil {
				return err
			}
			// what each changed item is now, at the version the next change
			// to it has to name
			for _, e := range b.order {
				if e.Became != 0 {
					it, err := a.scopeItemTx(tx, "project", e.Became)
					if err != nil {
						return err
					}
					e.Version, e.Line = it.Version, it.Line
					continue
				}
				it, err := a.scopeItemTx(tx, e.Kind, e.ID)
				if err != nil {
					return err
				}
				e.Version, e.Line = it.Version, it.Line
			}
			out = b.order
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// batch is one SessionEdit call while it is being applied.
type batch struct {
	a     *App
	tx    *sql.Tx
	grant *Grant
	mark  int64 // where the audit log ended when the batch began
	seen  map[string]*Edited
	order []*Edited
}

func (b *batch) touched(kind string, id int64) *Edited {
	k := kind + ":" + strconv.FormatInt(id, 10)
	if e, ok := b.seen[k]; ok {
		return e
	}
	e := &Edited{Kind: kind, ID: id}
	b.seen[k] = e
	b.order = append(b.order, e)
	return e
}

// parseItemID reads ::302, #302 or 302.
func parseItemID(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(strings.TrimPrefix(s, "::"), "#")
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil && n > 0
}

// target finds the item a change names, among the items the session may change
// now. Ids are numbered per kind — a project and an action can both be ::7 —
// so an id that matches two items in scope asks for the kind.
func (b *batch) target(s *Scope, c Change) (string, int64, error) {
	if strings.TrimSpace(c.ID) == "" {
		return s.Kind, s.ItemID, nil
	}
	id, ok := parseItemID(c.ID)
	if !ok {
		return "", 0, refuse("%q is not an item id; items are named like ::302.", c.ID)
	}
	var hits []*ScopeItem
	for _, it := range s.Items {
		if it.ID == id && (c.Kind == "" || c.Kind == it.Kind) {
			hits = append(hits, it)
		}
	}
	switch len(hits) {
	case 0:
		return "", 0, refuse("::%d is outside this session, which can change %s. "+
			"Anything about another item goes to the inbox with todoistik_capture.", id, s.Describe())
	case 1:
		return hits[0].Kind, hits[0].ID, nil
	}
	return "", 0, refuse("::%d is both the project and one of its actions; say which with \"kind\": \"project\" or \"action\".", id)
}

func (b *batch) apply(c Change) error {
	s, err := b.a.scopeTx(b.tx, b.grant)
	if err != nil {
		return err
	}
	if s.Gone {
		return refuse("%s ::%d no longer exists in todoistik, so this session has nothing to change. "+
			"Read the views to see what is there.", nounOf(s.Kind), s.ItemID)
	}
	op := strings.ToLower(strings.TrimSpace(c.Op))
	if err := refusedOp(op, s); err != nil {
		return err
	}
	kind, id, err := b.target(s, c)
	if err != nil {
		return err
	}
	if c.Version != 0 {
		v, err := versionTx(b.tx, kind, id, b.mark)
		if err != nil {
			return err
		}
		if v != c.Version {
			it, err := b.a.scopeItemTx(b.tx, kind, id)
			if err != nil {
				return err
			}
			return refuse("::%d has changed since you read it (you sent version %d; it is at %d). "+
				"It now reads: %s. Read it again with todoistik_session and send the change against version %d.",
				id, c.Version, v, it.Line, v)
		}
	}
	tx, a := b.tx, b.a
	switch op {
	case "edit":
		if len(c.Set) == 0 {
			return refuse("edit needs \"set\": the fields to change.")
		}
		if err := b.edit(kind, id, c.Set); err != nil {
			return err
		}
		b.touched(kind, id)
	case "complete":
		switch kind {
		case "action":
			err = a.completeOpenActionTx(tx, id)
		case "project":
			err = a.completeProjectTx(tx, id)
		default:
			return refuse("Only actions and projects are completed. %s", whyNot(kind))
		}
		if err != nil {
			return said(err)
		}
		b.touched(kind, id)
	case "reopen":
		switch kind {
		case "action":
			act, err := a.actionTx(tx, id)
			if err != nil {
				return err
			}
			if act.CompletedAt == nil {
				return refuse("::%d is not completed, so there is nothing to reopen.", id)
			}
			if err := a.setActionCompleted(tx, id, nil); err != nil {
				return err
			}
		case "project":
			p, err := a.projectRowTx(tx, id)
			if err != nil {
				return err
			}
			if p.CompletedAt == nil {
				return refuse("::%d is not completed, so there is nothing to reopen.", id)
			}
			if err := a.uncompleteProjectTx(tx, id); err != nil {
				return err
			}
		default:
			return refuse("Only actions and projects are completed, so only they are reopened.")
		}
		b.touched(kind, id)
	case "create":
		if s.Kind != "project" {
			return refuse("Only a project session creates actions. To split this action into steps, " +
				"use make_project; anything else goes to the inbox with todoistik_capture.")
		}
		if len(c.Fields) == 0 {
			return refuse("create needs \"fields\", with at least a title.")
		}
		f, err := b.actionFields(&Action{}, c.Fields)
		if err != nil {
			return err
		}
		if err := f.validate(); err != nil {
			return said(err)
		}
		act, err := a.createActionTx(tx, s.ItemID, f)
		if err != nil {
			return said(err)
		}
		b.touched("action", act.ID).Created = true
	case "reorder":
		if s.Kind != "project" || kind != "project" {
			return refuse("Only a project session reorders, and what it reorders is its project's plan.")
		}
		var order []int64
		for _, o := range c.Order {
			n, ok := parseItemID(o)
			if !ok {
				return refuse("%q in order is not an action id.", o)
			}
			order = append(order, n)
		}
		if err := a.reorderActionsTx(tx, id, order); err != nil {
			if errors.Is(err, ErrStalePlan) {
				return refuse("order has to name every open action of the project exactly once. " +
					"Read the scope again with todoistik_session for the current list.")
			}
			return said(err)
		}
		b.touched("project", id)
	case "next":
		if kind != "action" || s.Kind != "project" {
			return refuse("next points the project at one of its actions; name the action.")
		}
		if err := a.makeNextTx(tx, id); err != nil {
			return said(err)
		}
		b.touched("project", s.ItemID)
	case "detach":
		if kind != "action" || s.Kind != "project" {
			return refuse("detach takes one of the project's actions out of it; name the action.")
		}
		if err := a.detachTx(tx, id); err != nil {
			return said(err)
		}
		b.touched("action", id).Left = true
	case "make_project":
		if s.Kind != "action" {
			return refuse("make_project turns the action this session was opened on into a project; "+
				"this session is about a %s.", nounOf(s.Kind))
		}
		return b.makeProject(s, c)
	default:
		return refuse("%q is not a change a session can make. It can: %s.", c.Op, strings.Join(SessionOps, ", "))
	}
	return nil
}

// refusedOp answers, in words, the changes that are never a session's to make
// — so a model that tries one learns why rather than that the name is wrong.
func refusedOp(op string, s *Scope) error {
	switch op {
	case "delete", "trash", "remove", "destroy", "purge", "archive", "unarchive":
		return refuse("Nothing is deleted from a Claude session. A finished action or project is completed; " +
			"anything the user should decide to remove goes to the inbox as a note with todoistik_capture.")
	case "process", "move", "promote", "to_action", "to_project", "to_someday", "to_reference",
		"make_action", "make_task", "make_someday", "make_reference", "return_to_inbox":
		switch s.Kind {
		case "inbox":
			return refuse("Processing an inbox capture — deciding what it is — is the user's job, done in " +
				"Inbox Zero. This session can edit the capture's text; say what you found and leave the deciding.")
		case "someday":
			return refuse("Moving an idea off the someday list is a decision for the weekly review. " +
				"This session can edit the idea's text and tags.")
		case "reference":
			return refuse("Reference material stays reference material. If it turned out to need doing, " +
				"capture the new commitment with todoistik_capture.")
		}
		return refuse("Lists in todoistik are not places an item moves to. Waiting, the calendar and next are " +
			"fields: set waiting_on, due or snooze with edit. To split this action into steps use make_project; " +
			"to take an action out of its project use detach in a project session.")
	case "create_tag", "rename_tag", "delete_tag", "create_context", "rename_context", "delete_context",
		"add_tag", "add_context", "schedule", "settings":
		return refuse("Contexts, tags, schedules and settings are not changed from a session. " +
			"Use the contexts and tags the app already has; ask the user to add one if it is missing.")
	}
	return nil
}

func whyNot(kind string) string {
	switch kind {
	case "inbox":
		return "An inbox capture is processed by the user, in Inbox Zero."
	case "someday":
		return "A someday idea is not a commitment yet."
	case "reference":
		return "Reference material is kept, not done."
	}
	return ""
}

// said passes a domain error on as a refusal in its own words: the app's
// rules are already written as sentences, and a session reads them.
func said(err error) error {
	var r *Refusal
	if errors.As(err, &r) {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("That item does not exist.")
	}
	msg := err.Error()
	if msg != "" {
		msg = strings.ToUpper(msg[:1]) + msg[1:]
	}
	if !strings.HasSuffix(msg, ".") {
		msg += "."
	}
	return &Refusal{msg}
}

// edit writes the fields a change sets onto the item as it stands.
func (b *batch) edit(kind string, id int64, set map[string]any) error {
	tx, a := b.tx, b.a
	switch kind {
	case "action":
		act, err := a.actionTx(tx, id)
		if err != nil {
			return err
		}
		if act.CompletedAt != nil {
			return refuse("::%d is completed, and a completed item is not changed. Reopen it first if it is not finished.", id)
		}
		f, err := b.actionFields(act, set)
		if err != nil {
			return err
		}
		if err := f.validate(); err != nil {
			return said(err)
		}
		return refusalOf(a.updateActionTx(tx, id, f))
	case "project":
		p, err := a.projectRowTx(tx, id)
		if err != nil {
			return err
		}
		if p.CompletedAt != nil {
			return refuse("::%d is completed, and a completed item is not changed. Reopen it first if it is not finished.", id)
		}
		f := ProjectFields{Title: p.Title, DOD: p.DOD, SnoozeUntil: p.SnoozeUntil, Tags: p.Tags}
		for k, v := range set {
			switch k {
			case "title":
				f.Title, err = str(k, v)
			case "dod", "outcome":
				f.DOD, err = str(k, v)
			case "snooze":
				f.SnoozeUntil, err = sessionDate(k, v)
			case "tags":
				f.Tags, err = b.tags(v)
			case "due", "due_date":
				return refuse("A project has no due date in todoistik: deadlines belong to actions. Put the date on the action it is about.")
			default:
				return unknownField(k, "a project", "title, dod (or outcome), tags, snooze")
			}
			if err != nil {
				return err
			}
		}
		return refusalOf(a.updateProjectTx(tx, id, f))
	case "inbox":
		in, err := a.inboxItemTx(tx, id)
		if err != nil {
			return err
		}
		text, err := textFields(in.Text, set, "an inbox capture", false)
		if err != nil {
			return err
		}
		return refusalOf(a.editInboxTextTx(tx, id, text))
	case "someday":
		sm, err := a.somedayTx(tx, id)
		if err != nil {
			return err
		}
		text, err := textFields(sm.Text, set, "a someday item", true)
		if err != nil {
			return err
		}
		f := SomedayFields{Text: text, Tags: sm.Tags}
		if v, ok := set["tags"]; ok {
			if f.Tags, err = b.tags(v); err != nil {
				return err
			}
		}
		if err := f.validate(); err != nil {
			return said(err)
		}
		return refusalOf(a.editSomedayTx(tx, id, f))
	case "reference":
		r, err := a.referenceTx(tx, id)
		if err != nil {
			return err
		}
		text, err := textFields(r.Text, set, "a reference item", true)
		if err != nil {
			return err
		}
		f := ReferenceFields{Text: text, Tags: r.Tags}
		if v, ok := set["tags"]; ok {
			if f.Tags, err = b.tags(v); err != nil {
				return err
			}
		}
		if err := f.validate(); err != nil {
			return said(err)
		}
		return refusalOf(a.editReferenceTx(tx, id, f))
	}
	return refuse("%s items are not edited from a session.", kind)
}

// refusalOf is said for a write that may have succeeded: nil stays nil.
func refusalOf(err error) error {
	if err == nil {
		return nil
	}
	return said(err)
}

// textFields reads the text of a capture-shaped item: all of it as "text", or
// its first line as "title" and the rest as "body" — the line every list shows
// and what was written under it (design.md, "Inbox item").
func textFields(cur string, set map[string]any, what string, tags bool) (string, error) {
	title, body := SplitCapture(cur)
	text := ""
	whole := false
	for k, v := range set {
		var err error
		switch k {
		case "text":
			text, err = str(k, v)
			whole = true
		case "title":
			title, err = str(k, v)
		case "body", "notes", "description":
			body, err = str(k, v)
		case "tags":
			if !tags {
				return "", refuse("An inbox capture has no tags; write them into its text if they belong there.")
			}
		default:
			allowed := "text, or title and body"
			if tags {
				allowed += ", and tags"
			}
			return "", unknownField(k, what, allowed)
		}
		if err != nil {
			return "", err
		}
	}
	if whole {
		return text, nil
	}
	title = strings.TrimSpace(strings.ReplaceAll(title, "\n", " "))
	if strings.TrimSpace(body) == "" {
		return title, nil
	}
	return title + "\n" + strings.Trim(body, "\n"), nil
}

// actionFields writes the fields a change sets onto an action's own. The names
// are the fields' names in todoistik, with "notes" and "size" accepted beside
// "description" and "duration" because that is what they are called on the
// screen.
func (b *batch) actionFields(act *Action, set map[string]any) (ActionFields, error) {
	f := ActionFields{
		Title: act.Title, Context: act.Context, ContextParam: act.ContextParam,
		Duration: act.Duration, NeedsFocus: act.NeedsFocus, Description: act.Description,
		AssignedTo: act.AssignedTo, DueDate: act.DueDate, SnoozeUntil: act.SnoozeUntil,
		SnoozeActionID: act.SnoozeActionID, Tags: act.Tags,
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := set[k]
		var err error
		switch k {
		case "title":
			f.Title, err = str(k, v)
		case "description", "notes":
			f.Description, err = str(k, v)
		case "context":
			var c string
			if c, err = str(k, v); err == nil {
				f.Context, f.ContextParam, err = b.context(c)
			}
		case "tags":
			f.Tags, err = b.tags(v)
		case "size", "duration":
			var d string
			if d, err = str(k, v); err == nil {
				f.Duration = Duration(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(d)), "#"))
				if !f.Duration.Valid() {
					err = refuse("size is short, medium, long, or empty; %q is none of them.", d)
				}
			}
		case "focus", "needs_focus":
			f.NeedsFocus, err = boolean(k, v)
		case "due", "due_date":
			f.DueDate, err = sessionDate(k, v)
		case "snooze", "snooze_until":
			f.SnoozeUntil, err = sessionDate(k, v)
			// a date and a sibling are the two halves of one snooze, and an
			// action carries at most one (design.md, "Time fields")
			f.SnoozeActionID = 0
		case "waiting_on", "assigned_to":
			f.AssignedTo, err = str(k, v)
		case "project", "project_id":
			return f, refuse("An action is not moved into or out of a project by editing it. " +
				"In a project session, detach takes an action out; nothing moves one in from a session.")
		default:
			return f, unknownField(k, "an action",
				"title, description (or notes), context, tags, size, focus, due, snooze, waiting_on")
		}
		if err != nil {
			return f, err
		}
	}
	return f, nil
}

func unknownField(k, what, allowed string) error {
	return refuse("%q is not a field of %s. Its fields are: %s.", k, what, allowed)
}

func str(k string, v any) (string, error) {
	switch t := v.(type) {
	case string:
		return t, nil
	case nil:
		return "", nil
	}
	return "", refuse("%s is text; %v is not.", k, v)
}

func boolean(k string, v any) (bool, error) {
	if t, ok := v.(bool); ok {
		return t, nil
	}
	return false, refuse("%s is true or false; %v is neither.", k, v)
}

func sessionDate(k string, v any) (string, error) {
	s, err := str(k, v)
	if err != nil {
		return "", err
	}
	s = strings.TrimSpace(s)
	if s != "" && !ValidDate(s) {
		return "", refuse("%s is a date written YYYY-MM-DD, or empty to clear it; %q is not.", k, s)
	}
	return s, nil
}

// tags reads a list of tags, every one of which has to be on the app's list:
// a session uses the catalog and never adds to it (design.md, "A session can
// change what it was opened about"). #today is built in and on no list.
func (b *batch) tags(v any) ([]string, error) {
	var raw []string
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			s, ok := x.(string)
			if !ok {
				return nil, refuse("tags is a list of names; %v is not one.", x)
			}
			raw = append(raw, s)
		}
	case []string:
		raw = t
	case nil:
	default:
		return nil, refuse("tags is a list of names, like [\"car\", \"home\"].")
	}
	out := normTags(raw)
	for _, t := range out {
		if t == TodayTag {
			continue
		}
		var n int
		if err := b.tx.QueryRow(`SELECT COUNT(*) FROM tags WHERE name=?`, t).Scan(&n); err != nil {
			return nil, err
		}
		if n == 0 {
			hint := ""
			if Duration(t).Valid() || t == "focus" {
				hint = " Size and focus are fields of their own: set size or focus instead."
			}
			return nil, refuse("#%s is not a tag todoistik has, and a session does not add tags.%s "+
				"Use one the app already has, or ask the user to add it.", t, hint)
		}
	}
	return out, nil
}

// context reads "@errands", "errands" or "@person(Marju)". The context has to
// be on the app's list; the part in brackets is a value, like a name or a
// shop, and is not.
func (b *batch) context(c string) (string, string, error) {
	c = strings.TrimPrefix(strings.TrimSpace(c), "@")
	if c == "" {
		return "", "", nil
	}
	name, param := c, ""
	if i := strings.Index(c, "("); i > 0 && strings.HasSuffix(c, ")") {
		name, param = c[:i], strings.TrimSpace(c[i+1:len(c)-1])
	}
	var n int
	if err := b.tx.QueryRow(`SELECT COUNT(*) FROM contexts WHERE name=?`, name).Scan(&n); err != nil {
		return "", "", err
	}
	if n == 0 {
		return "", "", refuse("@%s is not a context todoistik has, and a session does not add contexts. "+
			"Use one the app already has, or ask the user to add it.", name)
	}
	return name, param, nil
}

// makeProject turns the session's action into a project with the steps given,
// through the same Promote the action's own screen uses, and upgrades the
// session to a project session (design.md, "A session can change what it was
// opened about").
func (b *batch) makeProject(s *Scope, c Change) error {
	tx, a := b.tx, b.a
	act, err := a.actionTx(tx, s.ItemID)
	if err != nil {
		return err
	}
	if act.ProjectID != 0 {
		return refuse("::%d is an action of a project, and an action session does not move it out of one. "+
			"Capture the suggestion with todoistik_capture, or ask the user to open a session on the project.", act.ID)
	}
	if strings.TrimSpace(c.Outcome) == "" {
		return refuse("make_project needs \"outcome\": what done looks like for the project. todoistik requires it of every new project.")
	}
	if len(c.Actions) == 0 {
		return refuse("make_project needs \"actions\": at least one step, which becomes the project's next action.")
	}
	var steps []ActionFields
	for i, fields := range c.Actions {
		f, err := b.actionFields(&Action{}, fields)
		if err != nil {
			return err
		}
		if err := f.validate(); err != nil {
			return refuse("Step %d: %s", i+1, said(err).Error())
		}
		steps = append(steps, f)
	}
	// what the action carried that a project has no field for goes down to the
	// first step, the way the promote screen prefills it (design.md,
	// "Reshaping items")
	if steps[0].Description == "" {
		steps[0].Description = act.Description
	}
	title := strings.TrimSpace(c.Title)
	if title == "" {
		title = act.Title
	}
	p, err := a.promoteTx(tx, act.ID, ProjectFields{Title: title, DOD: c.Outcome, Tags: act.Tags}, steps)
	if err != nil {
		return said(err)
	}
	if _, err := tx.Exec(`UPDATE claude_grants SET promoted_to=? WHERE id=?`, p.ID, b.grant.ID); err != nil {
		return err
	}
	b.grant.PromotedTo = p.ID
	b.touched("action", act.ID).Became = p.ID
	for _, st := range p.Actions {
		b.touched("action", st.ID).Created = true
	}
	return nil
}

// EndSession ends the session whose folder is kind-id: from then on that
// folder only reads, until q is pressed on the item again. summary is the
// session's own note on what it did. It returns the grant and how many changes
// the session made.
func (a *App) EndSession(kind string, id int64, summary string) (*Grant, int, error) {
	var g *Grant
	var n int
	err := a.tx(func(tx *sql.Tx) error {
		var err error
		g, err = activeGrantTx(tx, kind, id)
		if errors.Is(err, ErrNoSession) {
			return noSessionTx(tx, kind, id)
		}
		if err != nil {
			return err
		}
		if n, err = endGrantTx(tx, g, strings.TrimSpace(summary), a.now()); err != nil {
			return err
		}
		g, err = grantTx(tx, g.ID)
		return err
	})
	return g, n, err
}

// EndGrant is the session ended from the app rather than by Claude.
func (a *App) EndGrant(id int64) error {
	return a.tx(func(tx *sql.Tx) error {
		g, err := grantTx(tx, id)
		if err != nil {
			return err
		}
		if g.EndedAt != nil {
			return nil
		}
		_, err = endGrantTx(tx, g, g.Summary, a.now())
		return err
	})
}

func endGrantTx(tx *sql.Tx, g *Grant, summary string, now time.Time) (int, error) {
	if _, err := tx.Exec(`UPDATE claude_grants SET ended_at=?, summary=? WHERE id=?`, ts(now), summary, g.ID); err != nil {
		return 0, err
	}
	var n int
	err := tx.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE session=?`, g.ID).Scan(&n)
	return n, err
}

// SessionOn is the active session on an item, if there is one — the one
// opened on it, or the action session that turned an action into it.
func (a *App) SessionOn(kind string, id int64) (*Grant, error) {
	var g *Grant
	err := a.tx(func(tx *sql.Tx) error {
		var err error
		g, err = activeGrantTx(tx, kind, id)
		if err == nil || !errors.Is(err, ErrNoSession) {
			return err
		}
		g = nil
		if kind != "project" {
			return nil
		}
		pg, err := scanGrant(tx.QueryRow(`SELECT `+grantCols+` FROM claude_grants
			WHERE kind='action' AND promoted_to=? AND ended_at IS NULL ORDER BY id DESC LIMIT 1`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if s, err := a.scopeTx(tx, pg); err == nil && s.Kind == "project" && s.ItemID == id {
			g = pg
		}
		return nil
	})
	return g, err
}

// SessionRecord is one session, looked back at: the grant, the item it was
// opened on, what it changed, and how many of its steps can still be taken
// back.
type SessionRecord struct {
	Grant    *Grant
	Kind     string
	Title    string
	Entries  []*AuditEntry
	Undoable int
	Scope    *Scope
}

// SessionRecordOf reads one session for its own page.
func (a *App) SessionRecordOf(id int64) (*SessionRecord, error) {
	r := &SessionRecord{}
	err := a.tx(func(tx *sql.Tx) error {
		g, err := grantTx(tx, id)
		if err != nil {
			return err
		}
		r.Grant = g
		if r.Scope, err = a.scopeTx(tx, g); err != nil {
			return err
		}
		r.Kind, r.Title = r.Scope.Kind, r.Scope.Title
		if r.Scope.Gone {
			r.Title = ""
		}
		rows, err := tx.Query(`SELECT id, at, event, item_type, item_id, snapshot, session
			FROM audit_log WHERE session=? ORDER BY id DESC`, id)
		if err != nil {
			return err
		}
		for rows.Next() {
			e := &AuditEntry{}
			var at string
			if err := rows.Scan(&e.ID, &at, &e.Event, &e.ItemType, &e.ItemID, &e.Snapshot, &e.Session); err != nil {
				rows.Close()
				return err
			}
			e.At = parseTS(at)
			e.SessionLabel = g.Label()
			r.Entries = append(r.Entries, e)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		return tx.QueryRow(`SELECT COUNT(*) FROM undo_steps WHERE session=?`, id).Scan(&r.Undoable)
	})
	return r, err
}

// UndoSession takes back every step of one session that undo still holds,
// newest first, in one transaction (design.md, "Undo").
//
// Undo is otherwise strictly the last step, and the reason is what an update's
// way back is: it sets back the columns that moved. Taking back an older step
// after a newer one changed the same item would set those columns back over
// the newer change. So the session's steps may be taken back out of turn only
// while nothing done since — at the keyboard or by another session — touched an
// item the session touched, and the refusal names the item that is in the way.
func (a *App) UndoSession(id int64) (int, error) {
	tx, err := a.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT id FROM undo_steps WHERE session=? ORDER BY id DESC`, id)
	if err != nil {
		return 0, err
	}
	var ids []int64
	for rows.Next() {
		var sid int64
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, sid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, refuse("Nothing from this session is left to undo.")
	}
	var steps []*UndoStep
	mine := map[string]bool{}
	for _, sid := range ids {
		st, err := a.undoStepTx(tx, sid)
		if err != nil {
			return 0, err
		}
		steps = append(steps, st)
		for _, e := range st.Entries {
			mine[e.ItemType+":"+strconv.FormatInt(e.ItemID, 10)] = true
		}
	}
	oldest := ids[len(ids)-1]
	later, err := tx.Query(`SELECT id FROM undo_steps WHERE id > ? AND session != ? ORDER BY id`, oldest, id)
	if err != nil {
		return 0, err
	}
	var others []int64
	for later.Next() {
		var sid int64
		if err := later.Scan(&sid); err != nil {
			later.Close()
			return 0, err
		}
		others = append(others, sid)
	}
	later.Close()
	for _, sid := range others {
		st, err := a.undoStepTx(tx, sid)
		if err != nil {
			return 0, err
		}
		for _, e := range st.Entries {
			if mine[e.ItemType+":"+strconv.FormatInt(e.ItemID, 10)] {
				return 0, refuse("%s %q was changed again after this session (%s), so the session can not be "+
					"taken back over it. Undo that first, or undo the session's changes one at a time.",
					e.ItemType, e.Name, e.Event)
			}
		}
	}
	if _, err := tx.Exec(`PRAGMA defer_foreign_keys = ON`); err != nil {
		return 0, err
	}
	for _, st := range steps {
		if err := a.takeBackTx(tx, st); err != nil {
			return 0, err
		}
	}
	if err := tidyAfterUndoTx(tx); err != nil {
		return 0, err
	}
	return len(steps), tx.Commit()
}

// AuditMark is where the audit log ends now: the number a page is drawn at,
// and asked for again to learn whether anything has been written since
// (implementation.md, "Keeping an open page current").
func (a *App) AuditMark() int64 {
	var id int64
	a.db.QueryRow(`SELECT COALESCE(MAX(id),0) FROM audit_log`).Scan(&id)
	return id
}

// labelSessions names the session on every entry a Claude session wrote, for
// the screens that say "by Claude Code".
func (a *App) labelSessions(entries []*AuditEntry) {
	labels := map[int64]string{}
	for _, e := range entries {
		if e.Session == 0 {
			continue
		}
		l, ok := labels[e.Session]
		if !ok {
			l = "a Claude session"
			if g, err := scanGrant(a.db.QueryRow(`SELECT `+grantCols+` FROM claude_grants WHERE id=?`, e.Session)); err == nil {
				l = g.Label()
			}
			labels[e.Session] = l
		}
		e.SessionLabel = l
	}
}
