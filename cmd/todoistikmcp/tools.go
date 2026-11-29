package main

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todoistik/internal/apiclient"
)

// source is what this program is called in an inbox item's "source" (design.md,
// "Inbox item"): every capture made here is an agent's, whichever agent it is.
// Naming the model or the session instead would make the channel a different
// one every month, and the count exists to be read over a year.
const source = "mcp"

// Six tools: the situation, one view, the one way in for new things, and the
// three a Claude session that q opened changes its own item with — its scope,
// its changes, its end.
//
// Not one tool per view. Eleven tools would put the rule that a view answers
// only by its own filters into the schemas themselves, which is worth
// something — but it would also put eleven near-identical schemas into every
// session that ever loads this server, to buy a refusal the app already gives
// in words a caller can read (`@home is not a filter this view has`). The
// three below cost a fraction of that and are refused just as clearly.
//
// The capture is still the only way a new item comes in, and the way anything
// about an item outside a session's scope reaches the user: it is decided
// about by hand on the processing screen — the same round trip a reminder
// ticked off on a phone makes (design.md, "Completion requests"). What a
// session may change directly is the app's answer, not this program's: it
// sends the folder it was started in and passes on what it is told.

// views is what todoistik_read_view will answer, and the enum the client's
// schema carries — so a wrong name is a thing the model cannot send rather
// than a refusal it has to read. It is the app's own list, in the order the
// navigation rail has them.
var views = []string{
	"inbox", "today", "next", "projects", "tasks",
	"waiting", "calendar", "someday", "reference", "scheduler", "review", "archive",
}

type contextArgs struct {
	Archive string `json:"archive,omitempty"`
}

type readViewArgs struct {
	View string `json:"view"`
	Q    string `json:"q,omitempty"`
}

type captureArgs struct {
	Text string `json:"text"`
}

type editArgs struct {
	Changes json.RawMessage `json:"changes"`
}

type endArgs struct {
	Summary string `json:"summary,omitempty"`
}

// ops is what todoistik_edit's "op" may be, and the one enum among its
// fields: a wrong op wastes the whole batch, and its list is short and fixed.
// Everything else in a change is refused by the app in words the model can
// act on. TestTheOpEnumIsTheAppsOpList keeps it the app's own list.
var ops = []string{"edit", "complete", "reopen", "create", "reorder", "next", "detach", "make_project"}

func newServer(c *apiclient.Client) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "todoistik", Version: version}, nil)

	mcp.AddTool(s, &mcp.Tool{
		Name: "todoistik_context",
		Description: "Read the whole GTD situation from todoistik: every view at once — " +
			"inbox, today, next actions, projects, standalone tasks, what is waiting on " +
			"somebody, the calendar, someday/maybe, kept reference material, schedules, " +
			"the weekly review's counts, " +
			"and the recent archive. Use this to find out what is going on before answering " +
			"anything about the user's commitments. Items are named ::41 and can be referred " +
			"to by that.",
		InputSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"archive": {
					Type: "string",
					Description: "How far back the archive section reaches: a date (2026-09-13), " +
						"a day name, today, yesterday, week, month, year, or 2weeks/3months/2years " +
						"for that period and the ones before it. 'none' leaves the archive out. " +
						"Default: 3months.",
				},
			},
		},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in contextArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.ContextText(in.Archive)
		if err != nil {
			return nil, nil, err
		}
		return text(out), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "todoistik_read_view",
		Description: "Read one view of todoistik, optionally filtered. Prefer this over " +
			"todoistik_context when the question is about one list. Each view narrows by its " +
			"own subset of filters; a filter a view does not offer is named in the answer " +
			"rather than applied, and so is a tag or context the app does not know.",
		InputSchema: &jsonschema.Schema{
			Type:     "object",
			Required: []string{"view"},
			Properties: map[string]*jsonschema.Schema{
				"view": {
					Type:        "string",
					Enum:        enumOf(views),
					Description: "Which view to read.",
				},
				"q": {
					Type: "string",
					Description: "The filter line, written the way it is typed on the screen: " +
						"'@home' a context, '#car' a tag, '#short'/'#medium'/'#long' a size, " +
						"'#focus' needing focus, 'due:today|tomorrow|thisweek|nextweek', " +
						"'completed:week' on the archive, and any bare words a title must contain. " +
						"Example: '@home #car milk'. Omit for the whole view.",
				},
			},
		},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in readViewArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.ReadText(in.View, in.Q)
		if err != nil {
			return nil, nil, err
		}
		return text(out), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "todoistik_capture",
		Description: "Put text into todoistik's inbox. This is the only way a new item gets " +
			"into the app, and it decides nothing: the user processes the inbox by hand and " +
			"says what the item is. Use it for anything outside this session's scope — a " +
			"suggestion, a reminder or a finding about another item, as plain words; use " +
			"todoistik_edit for the items in scope. Several lines are one item, of which the " +
			"first is what the inbox shows.",
		InputSchema: &jsonschema.Schema{
			Type:     "object",
			Required: []string{"text"},
			Properties: map[string]*jsonschema.Schema{
				"text": {Type: "string", Description: "The text to capture."},
			},
		},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in captureArgs) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Text) == "" {
			// said here rather than sent, because the app's refusal for this
			// would be about a body it never received
			return nil, nil, errEmptyCapture
		}
		status, err := c.Capture(in.Text, source)
		if err != nil {
			return nil, nil, err
		}
		// "duplicate" is not a failure and must not read like one: the loop it
		// describes is already in the inbox waiting to be decided about
		// (design.md, "Duplicate captures"), and a model told it failed would
		// try again.
		switch status {
		case "duplicate":
			return text("Already in the inbox, so nothing was added. The identical text is already there waiting to be processed."), nil, nil
		default:
			return text("Added to the inbox."), nil, nil
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "todoistik_session",
		Description: "What this Claude session may change in todoistik. Pressing q on an item " +
			"opened this session in the item's folder and lets it change that item — or, for a " +
			"project, the project and every action linked to it. Lists each item in scope with " +
			"its kind, id and version. Call it first, and again before changing an item, to read " +
			"it fresh. If the folder has no active session, says why; reads still work.",
		InputSchema: &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{}},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		out, err := c.Session(c.Folder)
		if apiclient.IsRefusal(err) {
			// no session is a state to report, not a failed call: reads work
			return text(err.Error()), nil, nil
		}
		if err != nil {
			return nil, nil, err
		}
		return text(out), nil, nil
	})

	field := func(t, d string) *jsonschema.Schema { return &jsonschema.Schema{Type: t, Description: d} }
	mcp.AddTool(s, &mcp.Tool{
		Name: "todoistik_edit",
		Description: "Change items in this session's scope, as one batch: every change is applied " +
			"or none is. Read the items with todoistik_session first and send the version you read; " +
			"if an item changed since, the batch is refused with how it reads now. Anything outside " +
			"the scope is refused — send it to the inbox with todoistik_capture. Nothing can be " +
			"deleted, and only contexts and tags todoistik already has can be used.\n\n" +
			"Fields for edit's \"set\" (create's \"fields\" and make_project's steps take the action ones):\n" +
			"- action: title, description, context (\"@errands\"), tags ([\"car\"]), size (short|medium|long), " +
			"focus (true|false), due and snooze (YYYY-MM-DD, \"\" clears), waiting_on (who it waits on)\n" +
			"- project: title, outcome, tags, snooze\n" +
			"- inbox capture: text, or title and body\n" +
			"- someday or reference item: text, or title and body; tags\n\n" +
			"Ops: edit; complete and reopen (actions, projects); create, reorder (the full list of open " +
			"action ids), next (make an action the project's next one) and detach (take an action out of " +
			"the project, and so out of scope) in a project session; make_project in an action session — " +
			"turns the action into a project with the given steps, and the session can then change the " +
			"project and its actions. Ids are per kind, so where a project and an action share a number, " +
			"add \"kind\".",
		InputSchema: &jsonschema.Schema{
			Type:     "object",
			Required: []string{"changes"},
			Properties: map[string]*jsonschema.Schema{
				"changes": {
					Type:     "array",
					MinItems: jsonschema.Ptr(1),
					Items: &jsonschema.Schema{
						Type:     "object",
						Required: []string{"op"},
						Properties: map[string]*jsonschema.Schema{
							"id":      field("string", "The item, like ::302. Omit for the session's own item."),
							"kind":    field("string", "action, project, inbox, someday or reference — only where an id is ambiguous."),
							"op":      {Type: "string", Enum: enumOf(ops), Description: "What to do."},
							"version": field("integer", "The version you read. Recommended; without it the last write wins."),
							"set":     field("object", "edit: the fields to change."),
							"fields":  field("object", "create: the new action's fields; title is required."),
							"order": {Type: "array", Items: &jsonschema.Schema{Type: "string"},
								Description: "reorder: every open action id of the project, in the new order."},
							"title":   field("string", "make_project: the project's title, if not the action's."),
							"outcome": field("string", "make_project: what done looks like. Required."),
							"actions": {Type: "array", Items: &jsonschema.Schema{Type: "object"},
								Description: "make_project: the steps, at least one, each with the action fields."},
						},
					},
				},
			},
		},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in editArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.Edit(c.Folder, in.Changes)
		if err != nil {
			// a refusal is the app's sentence, passed on whole: it names the
			// scope and says what to do instead
			return nil, nil, err
		}
		return text(out), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "todoistik_end_session",
		Description: "End this session: from then on this folder can only read todoistik, until the " +
			"user presses q on the item again. Call it only when the user says they are done with the " +
			"item (\"done\", \"that's it\", \"close the session\"). Never end a session on your own because " +
			"the work looks finished; you may ask first. Ending undoes nothing.",
		InputSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"summary": field("string", "One line on what was done in this session, kept with it in todoistik."),
			},
		},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in endArgs) (*mcp.CallToolResult, any, error) {
		out, err := c.EndSession(c.Folder, in.Summary)
		if err != nil {
			return nil, nil, err
		}
		return text(out), nil, nil
	})

	return s
}

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func enumOf(names []string) []any {
	out := make([]any, 0, len(names))
	for _, n := range names {
		out = append(out, n)
	}
	return out
}
