# todoistik — implementation

The technical decisions behind [design.md](design.md). That document says what the app does and why; this one says what it is built out of. It records decisions, not behavior — when the two disagree, design.md wins.

Every heading in it, in order — `./doctoc.sh` rewrites this list:

<!-- toc -->

- [Platform](#platform) — one self-hosted process, single user, reachable from a phone
- [Storage](#storage) — SQLite, one file, WAL; views are queries and never stored
- [Backups](#backups) — one snapshot an hour, taken by the app itself, oldest first out
- [Stack](#stack) — Go, server-rendered HTML with HTMX, and vanilla JS for the keyboard
- [API authentication](#api-authentication) — one static bearer token, checked on every request
  - [A read is spelled as data or as text](#a-read-is-spelled-as-data-or-as-text) — `?format=` answers as JSON or as plain text
  - [Every view in one answer](#every-view-in-one-answer) — `GET /api/context`, every view through the one read path
  - [Where a secret lives](#where-a-secret-lives) — one sourced 0600 file, and why a secret is never a flag
  - [Working on it](#working-on-it) — `cmd/start-todoistik-dev.sh`, the dev server that rebuilds on every save
- [Reminders, both ways](#reminders-both-ways) — `cmd/remindersync`, between a macOS list and the app
  - [move: a list into the inbox](#move-a-list-into-the-inbox) — one capture per reminder, and the reminder deleted
  - [sync: a view onto a list](#sync-a-view-onto-a-list) — the list made to hold what a view and its filter hold
  - [The completion channel](#the-completion-channel) — a ticked reminder is the one thing Reminders says back
  - [loop: every direction, on a period](#loop-every-direction-on-a-period) — the other two directions, repeated on a period
- [Mail into the inbox](#mail-into-the-inbox) — `cmd/mailsync`, a Gmail label emptied one capture per message
- [Telegram](#telegram) — `cmd/telegrambot`, the app in one chat: capture in, views out
- [The app as an MCP server](#the-app-as-an-mcp-server) — `cmd/todoistikmcp`, the same APIs over stdin and stdout
- [A Claude session about an item](#a-claude-session-about-an-item) — `q` drives Herdr from the server: the folder, the tab, the first message
- [What a session may change, as built](#what-a-session-may-change-as-built) — grants, the scope worked out per change, one transaction per batch, versions off the audit log
- [The watch's battery](#the-watchs-battery) — `watch/`, a Zepp OS app that files one capture per discharge
- [Keyboard](#keyboard) — how the layer works; the map itself is in keys.md
  - [Which key is which](#which-key-is-which) — a key is a place on the keyboard, not the character it types
  - [Which layout the keyboard is in](#which-layout-the-keyboard-is-in) — the bar says Russian while the keyboard is Russian
  - [Jumping to a control](#jumping-to-a-control) — `m` marks the controls on the screen already open
- [Capture](#capture) — a dialog summoned on demand, never a box in the chrome
  - [Which way in a capture came by](#which-way-in-a-capture-came-by) — `inbox_items.source`, one word, written in one place
- [Processing from the Inbox](#processing-from-the-inbox) — the Inbox is a list and two keys, and nothing else
- [The processing screen](#the-processing-screen) — one capture and a menu of answers to “what is it?”
  - [The keys](#the-keys) — seven branches, one letter each, in the order the rows present them
  - [A completion request asks one question](#a-completion-request-asks-one-question) — a line that says what it is replaces stage one
  - [The match list](#the-match-list) — what the capture looks like, open items first, then finished
  - [A Create that is asked about](#a-create-that-is-asked-about) — the Task form stopping on a title an open task already has
  - [Seeding a copy](#seeding-a-copy) — `from=<id>` starts stage two from a finished item
  - [The project picker](#the-project-picker) — the Action branch asks which plan, on a screen between the question and the form
- [Stage two](#stage-two) — the form the Task, Action, Project, Someday/Maybe and Reference branches open
- [The someday item's page](#the-someday-items-page) — two fields and three buttons, the only screen acting on an idea
- [The reference item's page](#the-reference-items-page) — the someday item's page with Delete where Inbox stands
- [The weekly review screens](#the-weekly-review-screens) — the running order, and one step of it
- [Button labels](#button-labels) — one word per act, and the same word wherever the act appears
- [Create buttons](#create-buttons) — unmet prerequisites disable a create button, never hide it
  - [A refused post is never silent](#a-refused-post-is-never-silent) — htmx swallows a 4xx, so a refusal has to be rendered
- [Unsaved work](#unsaved-work) — the title bar says so, and every way out asks first
- [The remembered lists](#the-remembered-lists) — the Settings page, where a name is learned and unlearned
- [Interface density](#interface-density) — progressive disclosure on the filter controls, never on the rows
  - [The Next view's controls are a line, not a panel](#the-next-views-controls-are-a-line-not-a-panel) — the widest panel replaced by a typed line
  - [What the Next view leaves out, it leaves out in the query](#what-the-next-view-leaves-out-it-leaves-out-in-the-query) — one function, so no count disagrees with its list
  - [A field's name sits beside its box, not above it](#a-fields-name-sits-beside-its-box-not-above-it) — the label moves into a gutter and buys back height
  - [A box is as wide as the form, and as tall as what is in it](#a-box-is-as-wide-as-the-form-and-as-tall-as-what-is-in-it) — 48rem, and a box that grows with its content
- [Token boxes](#token-boxes) — the filter line and the three meta lines are one control
- [Item lines](#item-lines) — one row template for every list, so this is one decision
  - [Ages are written out, not coded](#ages-are-written-out-not-coded) — `3 weeks ago`, not `3w`, and the scale that produces it
  - [Ages are hidden by default](#ages-are-hidden-by-default) — `e` turns them on, one flag for the whole app
  - [The year is the one field that is not cron](#the-year-is-the-one-field-that-is-not-cron) — a fourth calendar field, optional, meaning every year
  - [A rule reads back as a phrase](#a-rule-reads-back-as-a-phrase) — the Scheduler says a cron rule in words
  - [A rule can be written in words](#a-rule-can-be-written-in-words) — phrases like workdays parse into the same Expr, stored as typed
  - [A firing is what the inbox accepted, not what the loop attempted](#a-firing-is-what-the-inbox-accepted-not-what-the-loop-attempted) — a collapsed duplicate is not a firing
- [Links in item text](#links-in-item-text) — `internal/web/links.go`, and why it is not in internal/app
  - [Following one from the keyboard](#following-one-from-the-keyboard) — `l` takes the link belonging to whatever the cursor is on
- [Markdown in a body](#markdown-in-a-body) — `internal/web/markdown.go`: goldmark, and the four places it is overridden
- [Doing](#doing) — the doing screen, its timer, and the keys that open and leave it
- [Settings file](#settings-file) — `key = value`, read once at startup, for what deserves no screen
- [A moment that shows itself](#a-moment-that-shows-itself) — the animation that proves a destructive press landed
- [Screen layout](#screen-layout) — a rail, a title bar, a key bar, and the view scrolling between
- [Panels](#panels) — the title bar, the key bar and the rail, each removable
  - [The key bar is the buttons](#the-key-bar-is-the-buttons) — a row of buttons under a form was the bar drawn twice
- [Theme](#theme) — `light-dark()`, and how being told which palette is remembered
- [Bookmarked filters](#bookmarked-filters) — `internal/web/bookmarks.go`, the wiring under the nine digits
- [Snippets](#snippets) — `internal/web/snippets.go`, the bookmarks' twin on the other line
- [View help](#view-help) — `?` opens one panel saying what this view is for
- [Navigation](#navigation) — the rail, its five captions, its badges, and the jump overlay
- [The Dashboard](#the-dashboard) — three forms that fit the window, one on the screen, changed by links that declare keys
  - [What is not built](#what-is-not-built) — the first screen whose cost grows with history, and what that costs
- [Keeping an open page current](#keeping-an-open-page-current) — what puts items in without the page asking again
- [The meta line](#the-meta-line) — `internal/app/tokens.go`, the codec between the line and the columns
- [Writing an action](#writing-an-action) — one form wherever an action is written, in one partial
- [The verb a title opens with](#the-verb-a-title-opens-with) — a remembered list, a suffix rule, and no server-side refusal
- [Reading a completed item](#reading-a-completed-item) — a frozen item's page reads and does not write
- [Writing a project](#writing-a-project) — a project and its first actions are created in one submit
  - [The project's page](#the-projects-page)
- [Specified, not yet built](#specified-not-yet-built) — rules design.md states that the code does not yet apply
- [Deferred, by decision](#deferred-by-decision) — rough edges looked at, understood, and left for now
- [Schema changes](#schema-changes) — no migration files: a schema, then steps that are no-ops twice
- [Undo](#undo) — triggers that record each write's inverse, a POST as one step, and the question fetched at the press
- [Wanted, not specified](#wanted-not-specified) — why `todo.md` is a third list, and unlike the two above

<!-- /toc -->

## Platform

A **self-hosted web app**: one server process serving the UI, the capture API and the read API, running on an always-on machine (home server or VPS) so that it is reachable from a phone at any time.

- single process, single user. No accounts, no multi-tenancy
- the phone requirement is what settles this: capture from a share sheet has to land somewhere that is up when the capture happens. Lazy firing and idempotent capture already tolerate the *app* being away; nothing tolerates the capture endpoint being away
- the UI is a website in whatever browser is at hand, so there is nothing to install per device

## Storage

**SQLite**, one database file, WAL mode.

- a transactional store is what the audit log and the capture API need, and single-file is what a single-user app deserves: a backup is one file, and the app takes its own every hour (see "Backups")
- the views are queries by design (see design.md, "Views"), and SQL is the natural home for queries. Stalled, next, overdue — all derived at read time, never stored
- the audit log is a table like any other. Recoverability means an audit entry carries a snapshot of the item as it was, not just the fact that something happened
- **an instant is stored in UTC, a day is stored as a day, and neither is ever read as the other.** `ts()` writes RFC3339 in UTC; `counted_from`, `due` and every other date column is `YYYY-MM-DD` on the app's single clock (design.md, "Time fields"). So an instant being reduced to a day for comparison has to be moved into that zone first — `t.In(a.loc).Format(DateFormat)`, never `t.Format(DateFormat)`. East of UTC the difference is invisible for most of the day and wrong for exactly the hours the day boundary runs in: a day start a minute after local midnight is stamped on the previous UTC day, which is how `last_fired_at` once reported a schedule's freshly fired occurrence as unfired and fired it again the following night
- **there is exactly one index, and it is on the audit log** — `idx_audit_item`, over `(item_type, item_id, event, at)`. Every screen but one queries what is open, which is bounded by how much you have going on, and SQLite's primary keys carry those perfectly well; the Dashboard queries the log, which is bounded by how long you have been using the app, and its duration panels paired each item's leaving with its own creation as a correlated subquery. Without the index that was rows-that-left x whole-log, and one year of moderate use already cost a quarter of a second. Those panels are gone and the index is kept — see "The Dashboard", "What is not built". It is in the `CREATE ... IF NOT EXISTS` schema like everything else, so an existing database gains it on the next start with no migration step
- **tags are their own table, keyed by item type and id** (`item_tags`), not a column on each item. It was built that way for actions and projects, and it is why giving someday/maybe items tags (design.md, "Tags") needed no schema change at all: a new item type is a new string in a column that already exists. Reference material arrived the same way and cost the same nothing — `item_type='reference'`, and the Settings screen's usage counts picked it up without being told, since they count `item_tags` rather than asking each table. The one thing that does not come free is deletion — a row that outlives its item would keep a tag name in use forever, so every delete takes its tag rows with it
- **reference material is its own table, and it is the shortest one** — `reference_items(id, text, created_at)`. It is `someday_items` without `last_reviewed_at`, and that missing column is the design rather than an omission: material is never walked, so there is nothing for a review cadence to compare against (design.md, "Reference item"). A `kind` column on `someday_items` would have been the other shape and the wrong one — every query in the app would then have had to remember which kind it meant, and the two are different nouns in every sentence design.md writes about them

## Backups

One snapshot of the database an hour, kept in a `<database>.backups` directory
beside it, oldest first out. `backup.days` says how many days of them to keep;
the default is 2, which is 48 files.

- **the app takes them itself rather than leaving it to the machine.** This is
  a single binary you copy to a server and run (see "Stack"), so anything that
  needs a second thing installed and configured is a thing that will not be
  there when it is needed. The one job it cannot do for itself is getting a
  copy off this machine, which is what the directory is for
- **`VACUUM INTO`, not a copy of the file.** In WAL mode the newest writes are
  in the `-wal` file, so copying the database alone copies some older moment —
  and a three-file copy taken while the app is writing is not a moment at all.
  What this writes is one consistent file with nothing to replay: it opens on
  its own, and putting it back means renaming it over the database
- **the name is the hour**, `todoistik-2026-09-09T15.db`, in the app's
  timezone — the same one that decides what "today" means. No colon, because a
  colon in a filename is an argument with some filesystem eventually, and the
  names sort lexicographically into chronological order, which is what makes
  "the oldest" a matter of sorting names rather than trusting an mtime a
  restore would have rewritten
- **one name per hour means an hour is backed up over, not twice.** A restart
  mid-hour writes the same file again with the newer data in it, which is the
  answer that loses nothing. `VACUUM INTO` refuses an existing file, so it
  writes `.part` beside it and renames over — which also means a snapshot
  interrupted halfway is never left looking like a good one
- **pruning is by count and only of this database's snapshots.** Anything else
  in that directory is left where it is: it sits next to someone's data, and
  deleting what it did not write is not its business. `backup.days = 0` keeps
  none, and takes the existing ones with it — turning backups off has to tidy
  up, or it leaves a pile nothing will ever come back for
- **hourly on the clock, not an hour from whenever the process started.** The
  file is named for its hour, so a loop drifting past one would leave that hour
  with no snapshot. The goroutine sleeps to the next hour boundary each time
- **it shares the one connection the app uses.** `SetMaxOpenConns(1)` is what
  keeps SQLITE_BUSY out of this app (see "Storage"), so a snapshot and a
  request take turns rather than overlap — on a database this size that is a
  few milliseconds once an hour, and a second connection to avoid it would be
  buying back the problem that setting exists to remove
- **an error is a line in the log and nothing more.** A backup that fails must
  not stop the app: the thing it is protecting is still running, and losing
  that is the failure that matters
- **it does not follow the lazy-on-use rule the day boundary follows**
  (design.md, "Schedule"), and does not need to: that rule exists because a
  reminder missed while nothing was running is invisible, and a backup missed
  while nothing was running has nothing in it that the last one does not. What
  it does mean is that a machine left asleep for a day comes back with
  yesterday's snapshots and takes a new one at once, on startup

## Stack

**Go**, server-rendered HTML with **HTMX**, and a small amount of vanilla JS for the keyboard layer.

- one static binary makes the self-hosted platform cheap to operate: copy it to the server and run it, nothing else installed
- **every binary is built into `bin/`, by `cmd/build.sh`, and none of them is tracked.** There are five of them now — the app and the four programs under `cmd/` — and at 10 to 20 MB each they were five untracked files sitting in the repository root, one `.gitignore` line apiece, in the way of every `ls` and every search that did not exclude them. One directory is one ignore rule (`/bin/`) and it stays one however many commands are added. **The script lives with the source it builds, not with the output**: `bin/` holds build products only, so it can be ignored whole and deleted whole, where a script kept inside it is source surviving on a `!` exception that `rm -rf bin` silently undoes. `cmd/` is where the programs are, a non-directory there is not a command, and both `go` and the script's own `[ -d ]` loop step over it. The script discovers what to build — the module root, then each directory under `cmd/` — rather than listing it, because a build script that has to be edited when a command is added is a build script that is quietly wrong for as long as nobody notices
- server-rendered pages keep the app fast and the client thin. HTMX covers the in-place updates a working view needs (completing an action, toggling a filter) without a frontend framework
- no ORM ceremony required — the schema is small and the queries are the views
- JS exists for exactly one job: the keyboard layer. Everything it triggers is a request the server answers, so the server stays the single source of truth
- **a page links its static files by content, not by name** —
  `/static/style.css?v=<hash>`, through the `asset` template function in
  `internal/web/assets.go`, the hash taken once from the embedded file at
  startup. Under the bare name, every cache between the binary and the screen
  (Cloudflare in front of the public address, and the browser behind it, each
  keeping a file for hours) went on serving the old stylesheet to the new
  markup, and the result was a page that looked broken rather than stale: a
  sidebar laid out by CSS that predated it. A changed file is now a changed
  address, so no cache can pair the two, and nothing has to be purged by hand
  after a release or a dev-server rebuild. The hash is of the contents rather
  than a build number so an unchanged file keeps its cached copy. A test fails
  on any template that links `/static/` by bare name, since one forgotten link
  brings the whole failure back for that file

## API authentication

A **static bearer token**, one long-lived secret, checked on every request.

- one token, set in the server's configuration, sent as `Authorization: Bearer <token>`. It covers the capture API, the read API and the UI alike — the UI accepts it once and keeps it in a cookie
- **there is no way to run without one.** `main.go` refuses to start on an empty token, before it opens the database. It was optional once, on the argument that an empty token is fine behind localhost — and that argument is sound about the afternoon it is made and worthless about the app, because binding to `0.0.0.0` later is one word in a unit file and nothing about that word says it is also turning authentication off. A rule that holds only while nobody edits the address is not a rule, so the address is no longer part of it. The refusal is in the binary rather than in `cmd/start-todoistik.sh`, where it briefly lived, for the reason it is in the binary and not in the script: a check in one way of starting the app is a check the other ways do not get, and the ways multiply (a unit file, a cron line, a shell)
- **the token is trimmed before it is used.** It arrives from a file or an editor as often as it is typed, and both leave a newline; an untrimmed token is a server that starts, looks right, and refuses every login for a reason nothing displays. `checkedToken` in `main.go` does it, and is the one thing in that file with a test of its own — what it prevents is silent, so a build that lost it would look exactly like a build that had it
- trivial for every intended caller: a curl one-liner, a share-sheet shortcut, a cron script, an AI reading a view
- this is a single-user app; scoped tokens, rotation machinery and OAuth are complexity with no second user to justify them. If the token leaks, change it — every caller is yours

The endpoints, matching design.md exactly:

- `POST /api/capture` — text payload in, an inbox item out. Replies distinctly for **accepted** and **duplicate**, so a script can tell the two apart (see design.md, "Duplicate captures"). The caller may name the channel it is, as `?source=` or as a `"source"` beside `"text"`; one that names none is recorded as `api` (see "Which way in a capture came by")
- `GET /api/context` — every view in one answer, in the navigation rail's order. Same formats, one parameter of its own (see "Every view in one answer")
- `GET /api/view/<name>` — one endpoint per view, returning the view as JSON, or as plain text with `?format=text` (see "A read is spelled as data or as text"). The caller passes its own filters as query parameters (e.g. `?context=home&tag=car&name=tyre`) — exactly the filters that view offers on screen, same semantics, nothing more. No parameters returns the complete view. Independent of the UI's filter state in both directions (see design.md, "The read API")
  - **which filters a view offers is `app.FiltersFor`**, a table in the domain rather than in a screen, and `app.NarrowToView` drops what the named view does not offer and says so — a `@home` asked of "Tasks" is reported as `not-in-view`, whether it was written in a `q` or spelled out as `?context=home`. The screen's own copy of the table is `BOX_RULES` in `app.js` (see "Token boxes"), which is about what a box will *let you type*; this one is about what a read may answer with, and the two have to agree, so a view gaining a filter changes both. Before it existed the check lived only in the browser, so the read API answered questions the screen could not ask — which contradicted design.md's "nothing can be asked for that a view does not already offer" for every caller that was not a browser
  - a `q` with tokens the app could not read adds `"problems": [{"token": "#cra", "kind": "tag"}]` beside the items, in `app.QueryProblem`'s kinds. It is a field beside the answer rather than a refusal, so a caller that ignores it reads exactly what it read before the field existed: `remindersync sync` is unchanged by it. The line is parsed a second time for this, in `queryProblems`, because `parseFilters` is shared with every screen and none of them wants the problems back from it
- `GET /api/session?folder=` — the scope of the Claude session started in that folder: what it is about, and every item it may change with its version. Refused, in a sentence, for a folder with no active session (see "What a session may change, as built")
- `POST /api/session/edit` — `{"folder": …, "changes": [...]}`, a batch of changes from that session, applied whole or not at all
- `POST /api/session/end` — `{"folder": …, "summary": …}`, the session ended by Claude

The three session endpoints answer in JSON or, with `?format=text`, in text, as the reads do, and a refusal is a 403 carrying the app's sentence. `/api/view` and `/api/context` take one more parameter, `session=<folder>`, and a text answer then opens with the line saying which items that session may change.

Nothing else. The read API is still read only, and capture is still the only way a new item comes in. A session `q` opened may also change the items in its scope, through endpoints of its own rather than through either of those — pressing `q` is the user deciding that this session may work on this item, and the scope and undo are what make that safe to decide in one keypress (design.md, "A session can change what it was opened about").

### A read is spelled as data or as text

`?format=` says how the answer is written down. `json` is the default and what
every existing caller already gets; `text` is the same answer as plain text,
`Content-Type: text/plain; charset=utf-8`. The renderer is
`internal/web/apitext.go`, sitting beside `writeJSON` and reached from the one
place in `apiView` that was already deciding what to send.

- **the format is a query parameter, not an `Accept` header.** It has to be
  typeable into a browser's address bar — that is the whole paste workflow, and
  it is also why the UI's cookie auth is enough to reach it — and it has to be
  visible in a log line, where a header is not. It is the same argument `q` is
  a parameter rather than a body
- **an unknown format is a 400 naming the ones there are**, rather than the
  default quietly. A caller that asked for `text` and was handed JSON parses it
  wrong and never learns why, which is the failure the `problems` field exists
  to prevent one layer up. It matches the refusal an unknown *view* already
  gets, and the settings file's refusal to start on an unknown key
- **the format never changes what is in the answer.** The switch happens after
  the view has been read and the filters narrowed, so text and JSON come off
  the same `data` — one `if` before the envelope is built. There is no second
  path through `apiView` that could grow its own idea of what a view holds
- **text renders the answer, not the screen.** The `projectrow` and `actionrow`
  templates deliberately drop the DOD, a project's actions and an action's
  description, because each is one keystroke away on the item's own page; the
  text form carries all three, since nothing about it has a second page. That
  is why the renderer reads the item structs rather than reusing the templates
- **`textRow` does not end itself.** The blank line between items is written by
  the loop that writes them, so that an action nested under its project does
  not open a gap inside it. This was wrong on the first pass and looked like a
  stray newline after every project title

The shape of one item is its id, the line that names it, and whatever body it
carries indented four spaces under that line — spaces rather than a tab,
because the answer is pasted into places that render a tab as anything from two
columns to eight:

```
next — 2 items
today: 2026-09-22
filter: #car
not read: #cra is no tag

::1  Ring the garage about a slot  [Winter tyres ::1]  @calls #short #car  next:2026-09-22

::3  Buy 205/55 R16 winter tyres  @grocery #short #car due:2026-09-20  next:2026-09-22  overdue
    Rehvimeister quoted 240 eur for the set
    https://rehvimeister.ee/talverehvid
```

- **the item's line is `app.WriteMeta`**, the same function the meta line on
  every form is written with (see "The meta line"). An action reads back in the
  notation it is typed in, so there is one notation to learn and no second
  spelling of `@grocery(Selver)` to keep in step
- **what the meta line cannot say is appended after it**: the project the
  action belongs to as `[title ::id]`, the day it became a next action, the
  `overdue` mark the row paints red, the day it was completed in the Archive,
  and `app.Action.Errors` — each of which is derived rather than stored, and so
  has no token
- **an inbox row carries the hour and the channel**, `captured:2026-09-23T17:42
  via:telegram`, where every other item's `captured:` is a day. The stamp is a
  moment on this one kind of item and on no other (design.md, "Time fields"),
  and the `T` keeps it one token, since these fields are separated by spaces
  and a space inside one would read as two. An item captured before the field
  existed carries no `via:` at all rather than an empty one — `fields()` drops
  what is empty, which is the same way every other optional token is left out.
  JSON carries both as ordinary fields of the item, so the two spellings are
  still one answer
- **dates are absolute, and the header says today's.** Ages elsewhere in the
  app are written out as "3 weeks ago" (see "Ages are written out, not coded")
  because a person glancing at a list wants to know what is rotting; a text
  answer outlives the glance, so it states the calendar instead. `today:` is in
  the header so that a reader can still work out the age
- **the header carries the envelope the JSON answer carries**: the view, the
  count, the filter the read actually applied (`app.Filters.Query`, the same
  writer the filter box uses), and a `not read:` line for anything the app
  could not make of the request. That last one is not cosmetic — without it a
  read of the whole view and a read of the filtered one are the same text
- **the sentence a problem is said in lives in `app.QueryProblem.String`**,
  beside the kinds it switches on. `internal/apiclient` carries the same
  sentences and cannot import `internal/app` without pulling SQLite into every
  client binary, so `apitext_test.go` asserts the two agree kind for kind,
  including for a kind neither knows. Two wordings for one refusal is exactly
  the drift that test exists to catch
- **`review` is the one view that is not a list of items**, so it is written as
  its counts, one per line, and its header carries no count. A step with
  nothing outstanding prints `0` rather than being left out: the point of the
  review is that every step was looked at

### Every view in one answer

`GET /api/context` is `internal/web/apicontext.go`. It is a loop over
`apiViews` calling `Server.readView`, which is the same function `/api/view`
calls — the one place a view's name becomes a domain call, extracted when this
endpoint was written so that the bundle could not grow its own idea of what a
view holds.

- **`apiViews` is one list, used three ways**: the order the bundle reads in,
  the order the navigation rail has (`_layout.html`), and the list an unknown
  view name is answered with. Before it there were two lists; a twelfth view
  would have been added to the app and quietly left out of the bundle, and
  nothing would have said so. `TestTheBundleAnswersEveryViewTheReadAPIHas`
  compares the answer against `apiViews` rather than against a list written out
  in the test, so the test cannot drift either
- **the JSON bundle is `{"today": ..., "views": [answer, ...]}`**, where each
  answer is the same `apiAnswer` struct a single read returns — the envelope
  became a struct instead of a map for this, and the single read now uses it
  too. `today` is at the top because it is the one fact about the bundle rather
  than about any view in it
- **the text bundle is the sections joined by a blank line**, each one byte for
  byte what `?format=text` gives for that view, header and all. Eleven
  repetitions of `today:` is the price, and it buys the property that any
  section can be cut out of a paste and still be a complete answer that says
  which view it is and which day it was given on.
  `TestEachTextSectionIsThatViewsOwnAnswer` asserts exactly that, by asking for
  the view alone and looking for it inside the bundle
- **`?archive=` is the one parameter**, and it sets `Filters.Completed` on the
  Archive read and on nothing else. The value is whatever `app.CompletedRange`
  accepts — the vocabulary the Archive screen's `completed:` filter already has
  — plus `none`, which leaves the section out. `none` has to be a word of the
  bundle's own because "no window at all" is the one thing a window cannot say
- **the default is `3months`**, the month you are in and the two before it. A
  bare `month` would make the bundle nearly empty on the first of a month,
  which would make its usefulness depend on the date; every value here is a
  calendar period rather than a rolling window, which is the Archive's own rule
  (design.md, "Archive")
- **a window the app does not have fails the whole read with a 400** naming the
  vocabulary, rather than falling back to the default. This is deliberately not
  what a bad filter *token* gets — that is reported beside the items and the
  list is still answered — because the two failures are different: a missing
  token leaves a list that is wider than asked for and says so, while a silently
  substituted archive window is the wrong answer in the right shape, with
  nothing in it to notice
- **the bundle validates the window itself rather than going through
  `apiFilters`.** `apiFilters` narrows one named view and collects problems for
  it; a bundle reads twelve views and would have to say which of them each
  problem belonged to. Since the bundle takes no filters but this one, the one
  check is written where it applies

### Where a secret lives

Every binary reads its secrets from the environment, and the environment is
filled from **`.env/secrets.sh`**, one file, sourced before a run:

```sh
. .env/secrets.sh
./bin/todoistik
```

- **a secret is never a flag value.** `-token`, `-password` and the like exist
  for the app's own token only because a flag is in the process list, where any
  `ps` on the machine reads it. The bot token, the mail app password and the
  bearer token come from an export or from a `-*-file` path instead — which is
  why `mailsync` and `telegrambot` have a `-password-file`/`-token-file` and no
  `-password`/`-token` of their own
- **one secret, one copy, and the file is the copy.** The bearer token is in
  `.env/todoistik-token`, and `.env/secrets.sh` exports `TODOISTIK_TOKEN` by
  reading that file rather than by repeating its value. It was written out in
  both places at first, since the file exists for the rule below and the
  variable exists for everything that inherits its environment — and the two
  drifted within a day: the server came up under the development throwaway
  while `telegrambot` sent the real one, and every read the bot made returned
  `missing or wrong bearer token` from an app that was working perfectly. The
  general form is that a value stored twice is a value that will disagree with
  itself, and the fix is not vigilance but arithmetic: derive one from the
  other, so that there is nothing to keep in step. Deriving *this* way round is
  forced — a file holding a path could not be handed to `-app-token-file`
- **a secret that has to be named on a command line is named as a path.** The
  rule above is about the *value*, and the escape from it is always the same
  shape: `telegrambot`'s `-app-token-file` does for the app's bearer token what
  its `-token-file` already did for the bot's, and `cmd/start-telegrambot.sh`
  passes it. The difference is the whole point — `ps` then shows where the
  token is rather than what it is, and where it is, is a `0600` file in a
  `0700` directory that the reader would have needed to be you to open. A
  named file that is missing or empty is refused rather than fallen back on,
  because naming one is a stated intention and a silent fallback would start
  the program with no credential and fail it a layer later, as a 401 from the
  app, where the cause no longer names the file meant to supply it. It is the
  one client that has this, because it is the one whose script hands the token
  over; the others inherit it from the environment and need no path
- **one file rather than a shell rc**, because the set is then visible as a
  set: what the app needs is one `cat` away, and a machine that has lost a
  secret shows it as an empty line rather than as a variable that was never
  exported anywhere findable
- **`.env/` is `0700` and `secrets.sh` is `0600`**, so the file is unreadable
  by other accounts and the directory cannot be walked by them either. A
  directory needs its execute bit to be entered at all, which is why it is not
  `0600` like the file it holds
- **`.env/` is in `.gitignore`**, for the reason `todoistik.conf` is: a file
  git has never been offered cannot be committed by an absent-minded `git add
  -A`. The template of what belongs in it lives in README, "Secrets", the same
  way the settings file's shape does
- **the directory holds what is yours, not only what is secret.**
  `remindersync.conf` is in it beside the secrets, and it is not a credential:
  it is the names of your Reminders lists and the filters you watch, in a file
  whose every line *may* carry a token but usually does not. It is there
  because the two want the same treatment for two different reasons that arrive
  at the same rule — a secret must not be committed and must not be readable, a
  personal config should not be committed and is nobody else's business — and
  one `0700` directory ignored whole gives both, where `/remindersync.conf` in
  the root needed an ignore line of its own and still sat in the way of every
  `ls`. What separates this directory from `todoistik.conf` is whose file it
  is: the settings file is the *app's* configuration, the same on any machine
  running it the same way, and it is ignored only because the values in it are
  a preference. `.env/` is the machine's and the person's
- **every long-running program has a `cmd/start-<program>.sh` apiece**,
  which sources the file and starts that one program. The scripts are what
  know which pieces of the environment each program needs — the account and
  the label for `mailsync`, the config file for `remindersync`, nothing beyond
  the token for `telegrambot`, and none of it in the root — so that knowledge
  is in the repository rather
  than in one machine's shell history. They pass their arguments through, so a
  `-dry-run` or a `-period` still reaches the program, and each refuses with
  one line naming what is missing rather than starting a program that will fail
  later and further away. A script hands its pieces over as **flags rather than
  leaving them in the environment for the program to find**, even where the
  program would read the same variable itself: `MAILSYNC_USER` is `mailsync`'s
  own default for `-user`, and passing it anyway is what lets the script refuse
  a missing account by the name of the file it belongs in, instead of letting
  the program's own "required" arrive a layer further away from the fix.
  `telegrambot`'s `-chat` is handed over the same way and is passed *even when
  empty*, because there empty is an answer rather than an omission — a bot with
  no chat answers nobody and prints the id of whoever writes, which is the only
  way to learn the number — so a guard like `mailsync`'s would refuse the one
  run whose purpose is to be refused by Telegram. The token it does guard is
  the app's, and it is the one thing a script checks that it then declines to
  pass by value: it hands over `-app-token-file` if the file is there, leaves
  the environment to carry it if not, and refuses only when neither holds
  anything. That
  is not a contradiction of the rule above, because a Gmail address is an
  identifier and not a credential — it is on every message in the mailbox — and
  `ps` learning it costs nothing the mailbox does not already spend. The
  password beside it stays out of the flags for exactly the reason the rule
  gives. What has no sensible default is refused rather than guessed
  (`MAILSYNC_USER`: whose mailbox this is cannot be inferred), and what has one
  keeps it (`MAILSYNC_LABEL` falls back to `todoistik`). `remindersync`'s script
  runs `loop`: `move` and `sync` are single passes, typed out when one list is
  wanted now, and the file it runs is `REMINDERSYNC_CONF`,
  `.env/remindersync.conf` by default. **A script reads the environment only
  after it has sourced the file that sets it** — obvious written down, and
  wrong in `start-remindersync.sh` for as long as the config path was resolved
  above the `.` line: `REMINDERSYNC_CONF` was read from whatever shell had
  started the script and never from the file that documents it, so the one
  variable the file offered that script did nothing at all. `start-todoistik.sh`
  is the one that passes *nothing*, because every setting the server has is an
  env var `main.go` already reads and naming them again as flags would put the
  bearer token on the process list for the sake of saying it twice — so what
  the script contributes is the sourcing and the two refusals every one of
  these makes — no secrets file, no binary. It has no token check of its own:
  it had one for a while, against the address, and the rule it was enforcing
  has since moved into the binary where it belongs (see "API authentication").
  That is the general shape and not a one-off — a script can only refuse for
  the way in it is, and the app is started other ways.
  `start-todoistik-dev.sh` is its twin and has "Working on it" to itself
- **nothing loads the file by itself.** There is no dotenv reader in any
  binary: the shell sources it, the binaries only read `os.Getenv`. A program
  that silently picks up a file beside it behaves differently depending on the
  directory it was started from, and these run from cron, from a loop and from
  an MCP client, all with different working directories

### Working on it

`cmd/start-todoistik-dev.sh` is the development server: `wgo` watching the
tree, rebuilding and restarting the app on every save, on `127.0.0.1:8390`. It
is `cmd/start-todoistik.sh`'s twin, and the pair is the point: **one name, two
scripts, and the suffix says which half you are in** — running the app, or
working on it. They were one script under two names before (`dev.sh` in the
root, and nothing at all for running it), which made the choice invisible to
anyone who had not already made it.

- **it watches `.html`, `.css` and `.js` as well as the Go files**, because
  `templates/` and `static/` are `//go:embed`-ed (see "Stack"). An embedded
  file is baked in at compile time, so a template edit that does not recompile
  is a template edit that does not exist — and the failure is a page that looks
  unchanged, which reads as "my edit was wrong" rather than "my edit was not
  built". Watching the three extensions is what keeps those two apart
- **it sources `.env/secrets.sh` like every other start script, and then
  fills what the file left empty.** The order is what makes that work: the
  sourcing first, the `${VAR:-default}` assignments after, so the file always
  wins and the defaults are only ever what is left. The one that matters is the
  token — with none of your own it serves under a fixed throwaway one, `go`. A
  random token per start would log you out on every save, which is every few
  seconds while a template is being shaped, and requiring a real one would put
  a setup step in front of the first run of a server whose whole purpose is to
  be restarted carelessly. A fixed one is neither. Since the app began refusing
  to start without a token (see "API authentication") this fallback is what
  keeps the dev server startable on a machine whose secrets file is still
  empty, which is the first machine anyone builds this on
- **it lives in `cmd/` with the other start scripts, and is named as one.** A
  `dev.sh` in the root said "this is different" by being somewhere else, at the
  cost of nothing in the root saying the other scripts existed at all, and of
  the difference being a location rather than a sentence. `cmd/` holds every
  way this repository is started, the suffix carries the distinction, and a
  reader who opens the directory sees the whole set and can tell the halves
  apart without opening anything
- **`keytest.sh` is its companion and stays in the root**, on 8391 against a
  copy of the database, so an unfamiliar key can be pressed without reaching
  real work. It is separate from this so both run at once — the app as it was
  on 8390, the trial on 8391 — which is the only way to compare a key by feel
  (keys.md, "The two modes"). It is not a `cmd/start-*.sh` because it does
  not start this app: it starts a copy of it, pointed at a copy of the data,
  to be thrown away

## Reminders, both ways

`cmd/remindersync` carries items between a macOS Reminders list and the app, in
either direction. It is a separate command, not part of the server — it is one
person's way to and from one other program, and nothing about it belongs in a
process that serves every request.

**The direction is a subcommand, not a flag**: `remindersync move` empties a
list into the inbox, `remindersync sync` makes a list say what a view says. A
run with neither named does nothing and says so, because the two do opposite
things to the same list — a default here would be a guess that costs items.

- **it goes through the APIs**, like anything else outside the app, rather than
  opening the database beside the server: `POST /api/capture` on the way in and
  `GET /api/view/<name>` on the way out. Those are the only ways in and out by
  design (design.md, "External capture" and "The read API"); a second writer
  would skip the duplicate collapse and the audit entry, and would have to be
  trusted to keep the schema
- **`osascript` and JavaScript for Automation, not EventKit.** EventKit is the
  better interface and would mean a second language in the tree and a signed
  bundle of its own for the privacy prompt, for the same five fields
- **the list name and the reminder ids are spliced into the scripts as JSON
  literals**, which are also JavaScript string literals, so a list named with a
  quote in it cannot become script
- **the list has to exist.** A name that is not there is an error naming the
  lists that are, in both directions. Creating one would turn a typo into a
  second list that quietly collects items nobody looks at
- **a run that changed nothing says nothing.** Every line printed is an item
  that actually moved — a reminder written, retitled or deleted, a line
  captured, a request filed — followed by a tally of exactly those lines. No
  heading, no "nothing to do", no row of zeroes. These run every few minutes
  for months, and a log saying "0 created, 0 deleted" nine hundred times is a
  log nobody reads, which is a log that hides the one line that mattered.
  Silence is the good outcome and worth being able to recognise at a glance.
  A dry run is the exception and always answers, because it was asked
- **what was left behind is counted in the tally but is never the reason for
  one.** The first version printed the tally whenever anything was left, which
  put "0 captured, 0 duplicate, 1 left" on standard output every time a run
  failed — the zero tally this rule exists to prevent, beside a stderr line
  already saying why. A failure is stderr's to report, in full, and standard
  output stays for what moved
- **what went wrong goes to stderr**, whether or not anything moved: a failure
  is not a change, but it is not the quiet outcome either. And both directions
  exit non-zero if anything was left behind — this runs unattended, where the
  tally is not read but the status is

### move: a list into the inbox

One capture per reminder, and the reminder deleted once the app has said it has
the text.

- **a reminder becomes one capture, carrying everything it held** — title, due
  date, note. The reminder is deleted immediately after, so anything left out
  here is lost, and the inbox is raw text with no field to put a date in
  instead
- **the title and the due date are the first line, and the note is the rest.**
  The note used to be flattened onto that one line with them, because the inbox
  was a list of lines and a note's own breaks had nowhere to go. They have one
  now (design.md, "Inbox item"), and a note is exactly what it is for: it
  survives the trip intact, and processing puts it in a description — which is
  where `sync` reads a note back out of, so a note carried in by `move` returns
  to the phone as the note it was
- **nothing is written as a token.** No `#tag`, no `@context`, however
  obviously a list called "дом" maps to one. A captured line is prose until
  someone processes it, and deciding what an item means at capture time is the
  one thing capture must never require (design.md, "Capture costs nothing")
- **a reminder is deleted only after the app answered for it**, and
  **duplicate counts as delivered**: the identical line is already in the
  inbox, so the reminder has nothing left to carry. It is still printed, or a
  reminder that vanished would look the same as one that moved
- **everything is captured first, and the deletions follow in one pass.** Each
  round trip to Reminders costs about five seconds whatever it carries, so
  deleting one at a time would make a twenty-item list take minutes. Nothing is
  lost by the order: a run cut short between the two leaves the reminder in
  place, and the next run re-captures it, is told it is a duplicate, and
  deletes it then
- **completed reminders are left where they are.** The list is being emptied of
  what is still outstanding; a finished reminder is a record, not an inbox item

### sync: a view onto a list

The list is made to hold what the view holds — `-view next -q "#gc #sync"` is
the same view and the same filter line as the screen (design.md, "The read
API"), so a filter worked out once is the thing that goes across. It exists to
read a filter away from the desk: a Reminders list is on the phone and the
watch already. That is not the app on a phone — what arrives is a list of
titles, not a view, and processing and reviewing still happen at the desk
(design.md, "the app is used at a desk").

- **it never completes anything in the app.** The read API is read only, and
  this is a caller of it. A tick on the phone does not complete the action: it
  files a request through the capture API and a person answers it at the desk
  (see "The completion channel"). A second way to complete things would be a
  second source of truth about what is done, and the audit log would hold
  completions nobody confirmed
- **the whole difference is worked out before anything is written**, so a dry
  run and a real run are the same decision made twice
- **a reminder is recognised by the marker in its title**, `(::15)`, which is
  the action's own id. The whole title was the alternative and is worse: it
  strands a reminder the moment the action is renamed, writes a duplicate
  beside it, and cannot tell two items with one title apart. A marker in the
  note was the other, and is worse again — the note is a field this also
  writes and that you may edit on the phone, so the identity would be living in
  the most fragile place available. The cost is that the marker is read on the
  watch every day, and it is accepted: it is what makes the return channel
  possible at all (see "The completion channel"), and an identity has to sit
  where neither side rewrites it casually
- **a reminder with no marker matches nothing**, and is therefore not ours.
  Reminders written before there were markers are written again once, on the
  first run, rather than matched by title as well: a fallback path for a
  one-off event outlives the event and then has to be explained forever
- **the title carries the item's name and the marker, and nothing else.** None
  of the notation the filter was written in goes across: a `#gc` in a
  reminder's name would be todoistik's vocabulary leaking into a program that
  has no idea what a tag is, and it would come back as prose if it came back at
  all. The marker is not vocabulary — it is an identity, meaningless to
  Reminders and meaningless as prose — which is why it can share the field
  without pretending to be part of the name. The import keeps the same rule in
  the other direction
- **the description becomes the note and the due date the reminder's own due
  date**, because those two are the only fields Reminders has that mean the
  same thing. A tag, a context, a size, a project: todoistik keeps those. The
  reminder is a copy of what to do, not a copy of the item, and a phone that
  showed the whole item would invite editing it there
- **the list is the view, plus whatever you typed on it.** A reminder carrying
  a marker no item in the view holds is deleted: an action that left the filter
  takes its reminder with it, which is what keeps the list readable as an
  answer to "what is on this filter" rather than a pile that only grows. A
  reminder carrying **no** marker is left exactly where it is, ticked or not.
  It was deleted at first, on the argument that a list saying two things at
  once — some of it the filter's answer, some of it whatever survived — has
  nothing on screen to say which row is which. That is true and it is the
  smaller problem: the list is on the phone precisely where the app is not, so
  something remembered in the shop goes onto it there, skipping an inbox and a
  processing step that both want a desk (design.md, "the app is used at a
  desk"). A list that silently eats what you write on it in the one place it is
  most useful is worse than a list you have to read in two halves — and the
  marker is what lets you read it in two halves, since the rows without one are
  yours. Clearing a typed reminder stays yours to do: tick it off, or move it
  onto the import list for normal processing
- **a typed reminder that has been ticked is left alone too**, rather than
  tidied away. There is no item to name in a completion request and nothing in
  the app it could be about, so the only thing left to decide is whose row it
  is — and it is the same row it was before it was ticked. Reminders hides
  completed rows on its own, so nothing accumulates on screen
- **the typed ones are counted in a dry run, not named.** A shopping list
  legitimately holds a dozen, and the count is the whole of what the run has to
  say about them: that it saw them and is leaving them there. A real run says
  nothing at all, because nothing moved
- **a reminder that has been ticked off is not an item on the list any more,
  it is a message**: it files a completion request and is deleted (see "The
  completion channel"). It is never re-opened in place and never rewritten,
  because a reminder rewritten after being ticked would be the run arguing with
  the phone about work already done
- **only what todoistik knows is written.** A note or a due date the item does
  not carry leaves the reminder's own alone: an empty field in todoistik is not
  an assertion that Reminders should be empty too, and clearing it would erase
  what the phone had set, on every single run. A due date already on the right
  day is left as it is, time and all — an action's due date is a day and
  nothing finer, so a reminder due at 14:30 that day already says what the
  action says, and rewriting it to midnight would throw away a time only the
  phone knew
- **additions first, deletions last, one visit each.** A round trip costs about
  five seconds whatever it carries, so each kind of change is one script over
  the whole batch, and a batch with nothing in it makes no visit at all. A run
  cut off in the middle then leaves the list holding too much rather than too
  little, and too much is what the next run can fix
- **`-view today` is one list, out of time first and then picked, and an
  action in both is on it once.** The read API answers Today as its two groups
  (design.md, "Today"), because the screen shows them apart; a Reminders list
  has nowhere to show a group, so the client reads them back into one in the
  screen's own order. The screen shows an action that is both due and picked
  twice because each group answers its own question — on a list the second
  copy would be a second reminder for one action, and ticking one would leave
  the other still saying it is to do. Flattening happens in `internal/apiclient`,
  where every view is read, so no caller has to know which views come grouped
- **a `-q` the app could not read whole stops the run**, before Reminders is
  visited at all, naming the token: `the filter line was not read whole: #cra
  is no tag`. The read API answers such a line with the part it could read and
  says what it left out (see "API authentication"), and for a mirror that
  answer is the dangerous one — the list *is* the view, so `#cra` for `#car`
  would write everything the view holds onto the phone and delete nothing that
  disagreed, a list claiming to be one filter's worth while holding the lot.
  The refusal lives in `apiclient.View`, so every caller that mirrors a view
  has it; the reading it refuses is still available through `Read`, which is
  what `telegrambot` uses to say what was wrong. It is fatal rather than a
  skipped item: the line comes from a flag or a config file, so the next pass
  would fail identically
- **`-q` is refused with `-view today`.** Today carries no filters, so the app
  answers the whole view whatever the line says. Accepting it would leave a
  config line claiming the list is `#gc` while the list held everything picked,
  and an error on the first run is cheaper than that being noticed on the
  phone

### The completion channel

A ticked reminder is the one thing Reminders can say back, and `sync` reads it:
a reminder that is completed and carries a marker files one capture, and is
then deleted.

- **the request goes in through `POST /api/capture`** like everything else,
  as the line design.md specifies (see design.md, "Completion requests"):
  `Completion request from reminders ::15 ::2026-09-08T14:30 залогировать кеш 8
  сентября`. The prefix names the source, so a second kind of sync later files
  its own kind of line instead of being told apart by guesswork
- **the request is the first line of the capture, and only the first.** An
  item's text may run to more than one (design.md, "Inbox item"), so the
  grammar has to name the line it reads or acquire a second meaning the first
  time anything files a request with a body under it. Nothing does today, and
  saying which line is read costs a sentence now instead of a decision later
- **`::` is the sigil because the app's notation does not use it.** `@` and `#`
  are vocabulary, read against the remembered lists (see "The meta line"), and
  `::` is read by nothing — so a request cannot half-parse into fields on the
  way through a form, and a marker in a title cannot become a tag on the way
  back in
- **the time carries a time, not only a day.** design.md has accepting a
  request stamp the moment the work was finished, and Reminders knows the
  moment; a bare day would stamp midnight, which is a fiction the Archive would
  then repeat forever. It is written `2026-09-08T14:30`, local, as one word,
  because everything that reads this line splits it on whitespace
- **the reminder is deleted once the request is filed.** The tick is a message,
  and a message left in the outbox is sent again on every run — nothing
  remembers that a request was made once it has been answered, and design.md keeps it
  that way deliberately, because "not done" is a state and not a decision.
  Deleting it closes the loop with no stored state at all: accepting means the
  reminder never returns, and ignoring means the next run finds the action still
  in the view with nothing waiting on it and writes a fresh open reminder, which
  is the truthful answer to "no, I have not done that". The cost is that the
  item is neither on the phone nor finished until the request is answered, and
  that is only the safe direction to be wrong in because the item is in the app
  throughout
- **an item a request in the inbox names is held back from the list** until the
  request is answered. The first version only held it back on the run that
  filed the request, on the assumption that the answer would come before the
  next one; with `loop` running every five minutes it never did, and the ticked
  item was back on the phone, open, long before anyone reached the desk. So
  each run reads `GET /api/view/inbox` as well as its view, and an item any
  unanswered request names counts as not in the view. The unanswered request
  is the memory — nothing else here has to keep one, and deleting it at the
  desk is exactly what lets the item come back. Beyond that:
  - **it is taken out of the view, not only spared a new reminder**, so an open
    reminder it still has — on another list, or written back before this rule —
    is deleted like any other marker the view does not hold. The request is
    about the action, not about the list it was ticked on
  - **a request from any source counts.** Only `reminders` files one today, but
    anything saying "this looks done" is the same reason not to show the item
    as undone
  - **the line is read with `internal/request`**, the grammar it was written
    with. The inbox carries `::15`, not the `(::15)` a title does, and matching
    it by pattern here would be a second copy of the grammar to drift
  - **a run that cannot read the inbox stops**, as it does when it cannot read
    the view. Carrying on would write every held item back as open, which is
    the one thing the read is for
  - **holding back prints nothing in a real run**, because nothing moved. A dry
    run names each held item, since it was asked why the list will look the
    way it will
- **a ticked reminder files its request whether or not its action is still in
  the view.** The marker is an identity and the app resolves one without a view,
  so an action snoozed or untagged between the tick and the run does not
  lose the tick. Treating the filter as the channel was the alternative, and it
  drops the only signal this direction has, silently. The price is a request
  that resolves to "completed here already" when both sides did the same work,
  and design.md gives that case its own answer on the screen
- **the tick is read, and nothing else is.** A reminder deleted on the phone is
  indistinguishable from one that was never there, so it says nothing and the
  next run writes it again; ticking is the only gesture Reminders keeps a record
  of

### loop: every direction, on a period

`remindersync loop <config file>` runs each direction named in a file, over and
over. The direction is a subcommand like the other two, because a loop is not a
third direction — it is the other two, repeated.

- **a loop rather than a cron entry.** Reminders costs about five seconds a
  visit and answers one caller at a time, so a schedule that fires two runs at
  once has them queueing behind each other with no idea the other is there, and
  a laptop that was asleep has cron firing every missed run at once. One
  process, one pass at a time, is the whole of the concurrency control — and it
  means this can be tried out without writing a `launchd` plist first
- **the wait starts when a pass ends**, not when it began, so however long a
  pass takes two of them can never overlap. `-period` is in minutes because
  nothing here is worth doing more often than that: a tick on a watch is
  answered at the desk, and five minutes is faster than the walk back
- **a config line is the words you would type**, direction and all, and the
  program's own name at the front is allowed and dropped. That is what makes
  the file need no documentation of its own: anything that can be typed can be
  filed, and learning the file is learning nothing. Refusing the leading
  `./remindersync` was the first version, and it was wrong for exactly that
  reason — the words a person would type start with it, so a file promising
  "what you would type" that then rejects it has an exception to remember,
  which is the one thing it was for. The quoting is a shell's — `-q "#gc
  #sync"` — because the filter line is written that way everywhere else, and an
  unquoted `#` starts a comment, which is why the quoting has to be understood
  rather than the line cut at the first hash
- **`-url` and `-token` given to the loop go in *front* of each line's own
  arguments**, so a line that names either one wins: the flag package lets the
  last of a repeated flag win, and putting the defaults first is the whole
  implementation of "unless the line says otherwise"
- **a wrong file refuses to start**, naming the line: an unknown direction, a
  line with nothing to work on, a quote never closed. The same rule the app's
  settings file keeps (README, "Settings"), and for the same reason — a typo
  that is not fatal here is a typo printed once a pass, forever
- **a failing run is the run's failure and never the loop's.** It is printed
  and the pass carries on; the next pass tries again, because a direction that
  cannot reach the app now is usually one that can in five minutes. This is
  what `-list is required` stopped being fatal for: a direction typed at the
  prompt still exits, and the same words read from a file come back as an error
  the loop can print
- **nothing echoes a token.** The output is what gets redirected to a log and
  read weeks later, so what is printed for each run is the config line as
  written, with any token in it replaced — a secret that reaches a log is a
  secret to change
- **it says what it will do once, at the start, and then only what it did.**
  The opening block is the parsed runs rather than the file's own text, because
  what was *understood* is the thing worth checking: a comment, a dropped
  program name and a quoted filter line all read back there as what will
  actually run. After it, a pass where nothing moved prints nothing — see the
  quiet rule above
- **each stream says which run it is about, for itself.** Standard output gets
  a `=== time  run` heading, printed lazily by the first line the run writes,
  so a heading never appears with nothing under it. Standard error puts the
  same time and run in front of every line instead, because the two streams
  are often redirected to different files: an error traced upwards to find out
  which list it was about is an error nobody traces, and a heading in the other
  file is no help at all
- **`ctrl-c` stops after the run it is in**, not part-way through one. A pass
  abandoned between a capture and a deletion is exactly the state each run's own
  ordering works to avoid

What that interface can and cannot answer shaped both directions:

- **every property is read for the whole list at once and the reminders sorted
  out here**, rather than asked for with a `whose` filter. A filtered
  collection re-runs its filter on every property read — the difference between
  a read that takes five seconds and one that never finishes. Completed
  reminders come back too, with a flag, because the two directions want
  opposite things from them
- **a due date falling exactly on local midnight is written as a day alone**,
  without a time, which is how Reminders stores a reminder set for a date
  rather than a moment. Its `allDayDueDate` says so directly and cannot be read
  over this interface at all, in bulk or one at a time — so a day is written
  the same way, as local midnight, and reads back as the day it was
- **deletions go from the back of the list forward**, by the ids read earlier,
  so that removing one does not shift the position of another still to go

## Mail into the inbox

`cmd/mailsync` empties a Gmail label into the inbox, one capture per message.
It is a second utility rather than a third direction of the first: it shares
nothing with `remindersync` but the app it talks to, and a program that has to
say which of Reminders and Gmail it means before it can do anything has the
wrong shape.

- **the label is the queue.** A mail worth deciding about gets a label — on
  the phone, in the browser, wherever it is read — and the run takes what is
  wearing that label and takes the label off. It is exactly `move`'s shape: the
  reminder is deleted once the app has said it has the text, and the label
  comes off at that same moment and for the same reason. The gesture is
  deliberate, because a filter that labels mail on its own would fill the one
  list that has to be emptied with things nobody decided were loops
- **the label comes off by moving the message to All Mail**, not by deleting
  it. A Gmail label is an IMAP folder and a message sits in the folder of every
  label it wears, so moving it out of that one folder *is* "remove this label"
  and nothing else — the mail stays in the account, its read state untouched,
  still in All Mail where it always was. Deleting it from the folder would ask
  Gmail's own expunge setting what that means, and that setting is not
  something this program can see, let alone one it should be able to surprise
  you with
- **All Mail is found by its `\All` attribute and never by its name.** It is
  `[Gmail]/All Mail` in an English account and `[Gmail]/Kogu meil` in an
  Estonian one, so a hard-coded name works until the day the interface language
  changes and then silently fails to find the one folder the run needs. `LIST`
  with `SELECT-SPECIAL-USE` answers with the attribute, which is the same
  question asked in a way the answer cannot drift out of
- **IMAP rather than the Gmail API.** The API is the better interface and costs
  a Cloud project, a consent screen that expires and a refresh token on disk,
  for a job that is "list a folder, read five headers, move a message". IMAP
  costs an app password in the environment. What it gives up is thread
  awareness and Gmail's own metadata, and emptying a label needs neither
- **`github.com/emersion/go-imap/v2` is the one direct dependency in the
  tree**, and it is here for the protocol only. The five commands this needs
  are simple; what is not simple is literals, tagged responses, modified UTF-7
  mailbox names and the `\All` lookup, which is where a hand-rolled client
  would spend its bugs. It is a beta, pinned in `go.sum` like everything else —
  the v1 API is stable and worse, and this program is a hundred lines of it
- **the whole folder is read, never searched.** `SELECT` already says how many
  messages the label holds, so the fetch is `1:*` and there is no `SEARCH` in
  the run at all. There is no criterion left to apply — the label *is* the
  criterion, and a mail wearing it was chosen by hand — so a search could only
  ask a question with no purpose, in an extension (`ESEARCH`) the server is not
  obliged to have
- **the header decoding is stdlib's.** `mime.WordDecoder` reads
  `=?UTF-8?B?...?=` back into a subject, because go-imap hands the envelope over
  exactly as it arrived; a subject in Estonian or Russian is the normal case
  here, not the edge one. A charset the decoder does not know leaves the raw
  header, which is ugly and readable, rather than failing the message
- **the password is never a flag.** `MAILSYNC_PASSWORD`, or `-password-file`
  for a launchd plist that should not carry a secret either. A flag is on the
  process list for anything on the machine to read, and this one is an app
  password with the whole mailbox behind it
- **the subject is the first line and the rest is the body.** An inbox row then
  reads like every other capture, and what makes the mail findable again — who
  it is from and a link straight to it — rides underneath, unshown until the
  item is processed, when it goes into the action's description (design.md,
  "Inbox item", "Action"). This is the capture that multi-line inbox items were
  for: on one line the link would be most of what the row said
- **the link is a search for the message id**, `#search/rfc822msgid:...`, not a
  link to a thread. A message id is assigned once by whoever sent the mail and
  never changes, while a thread's own URL is per-account and moves when the
  thread does. A message with no id captures without a link rather than with a
  broken one. It arrives as text, like the rest of the capture, and is pressable
  wherever that text is shown — see "Links in item text"
- **nothing is written as a token.** No `#tag`, no `@context`, however
  obviously a label called "arved" maps to one — the same rule `move` obeys,
  for the same reason: a captured line is prose until someone processes it
- **everything is captured first and the labels come off in one pass.** A run
  cut short between the two leaves the label on, and the next run captures the
  mail again, is told it is a duplicate, and takes the label off then. As in
  `move`, **duplicate counts as delivered**: the identical capture is already
  in the inbox, so the mail has nothing left to carry
- **it loops by itself, on `-period` minutes, and five is the default.** This
  was once the opposite decision — IMAP has neither of the problems that made
  `remindersync` need a loop, so a `launchd` interval was left to do the
  repeating. What that argument missed is that a program which only runs when
  something else remembers to run it is a program that needs a plist written
  before it works at all, and the label is a queue nobody watches: a mail
  labelled on the phone should be in the inbox by the time you are back at the
  desk, not when the next thing you set up fires. `-period 0` is the single
  pass that argument was about, kept for the plist that does exist
- **the wait starts when a pass ends**, not when it began, so however long a
  pass takes two of them can never overlap. Overlapping passes are the one way
  the same mail gets captured twice — the second pass reading the label while
  the first is still between its capture and its unlabel
- **a failure belongs to the pass, never to the loop.** A refused login or an
  unreachable app is said on stderr and the next pass tries again, because both
  are usually true for a minute and not for an hour, and the mail is safe
  meanwhile: it keeps its label until a pass gets all the way through. A
  process that exited on the first failure would need something else watching
  it to come back, which is the thing the loop is here to not need
- **a dry run is one pass whatever the period says.** It changes nothing, so
  every pass after the first could only print the same mail again — and it is
  read at a prompt, where a command that does not come back is the wrong answer
  to "show me what this would do"
- **what a pass prints is stamped once, and only if it printed.** Stdout gets a
  `=== <time>` heading the first time a pass writes a line, so the months of
  passes that moved nothing are silent and the log keeps the property that
  every line in it is a mail that moved. A failure carries the time inline
  instead of under a heading, because a failure is read on its own, out of a
  much longer file, and stdout and stderr are often two different files
- **the connection is the one seam a test replaces**, a package-level
  `dialTLS`. A real account cannot be reached from a test, so the run is driven
  against go-imap's own in-memory server instead — with a `LIST` of its own,
  because that server has no way to give a mailbox a special-use attribute and
  the attribute is the thing worth testing. What that buys is the assertion
  this program most needs and could otherwise only be eyeballed: after a run,
  the label is empty **and All Mail still holds the mail**. Losing mail is the
  one mistake here that cannot be undone

## Telegram

`cmd/telegrambot` is the app in one Telegram chat: a message is a capture, and
a command reads a view. It is what "captures and reads, and never processes or
reviews" looks like on a phone (design.md, "Design principles"), and it is
built so that it cannot be anything more — it talks to the app through the
capture API and the read API under the bearer token, like every other program
outside it, and neither of those can decide anything.

- **a chat rather than a phone layout.** A reply is a list of lines, which is
  all a phone is for reading here, and Telegram is already on the phone, the
  watch and the laptop with nothing to install or keep true against the app's
  screens. Everything sent and read passes through Telegram's servers, and bot
  chats are never end-to-end encrypted; for a personal list with nothing
  sensitive in it, that was accepted as the price
- **its own program, not a part of the server.** The app offers its two APIs
  and each way of reaching them from outside lives in a program of its own, as
  `remindersync` and `mailsync` do. A Telegram outage or a wrong bot token is
  this program's failure and never the app's
- **it polls Telegram rather than being called by it.** `getUpdates` is held
  open for fifty seconds at a time, so an idle bot is one request a minute. A
  webhook would need an address on the internet with HTTPS in front of it; a
  poll needs nothing, so the bot runs beside the app and reaches it on
  `127.0.0.1`, which is the same wherever the pair is moved. Telegram keeps a
  message for a day until a poll takes it, so a capture sent while the machine
  is asleep lands when it wakes; a read sent then gets its answer late, which
  is the one thing the machine being away still costs
- **an update is confirmed by asking for the ones after it**, which is how the
  Bot API works, so a bot killed mid-batch answers the batch again on the next
  start. On an ordinary stop it confirms what it answered before leaving. A
  capture answered twice is collapsed by the inbox (design.md, "Duplicate
  captures") as long as the first is still there, which is the same guarantee
  every other caller of the capture API has
- **it answers one chat id and ignores everyone else**, with no reply at all —
  a bot is found by anyone who searches its name, and "not you" is still an
  answer. A stranger's chat id is printed to stderr, which is also how the
  owner's own id is found: start it without `-chat`, write to the bot, and copy
  the id out of the log
- **the bot token is never a flag**: `TELEGRAM_TOKEN`, or `-token-file`, for the
  reason `mailsync`'s password is not one. It is also taken out of every error
  before printing, because the Bot API puts the token in the URL and `net/http`
  puts the URL in its errors
- **a message that is not a command is captured whole**, every line of it: the
  first line is the item (design.md, "Inbox item"). Notation in it stays text.
  The reply says `Added to the inbox`, `Already in the inbox` or `Not saved:`
  and why, because a capture that may have vanished is one that has to be
  checked at the desk, which is exactly the trip it was meant to save. A
  message with no text — a photo, a voice note — is refused rather than
  captured by its caption, which would keep the words and lose what they were
  about. An edited message is not asked for: an edit is not a new thought, and
  a second capture with no link to the first would be one
- **a command is `/` and a name, and nothing else is.** `/usr/local is full` is
  a capture. A command the bot does not have is refused, not captured: `/nxet`
  in the inbox is an item nobody meant, found at the desk. `/start`, which
  Telegram sends on the first open of a chat, and `/help` list the commands
- **one command per view** — `/inbox /today /next /tasks /projects /waiting
  /calendar /someday /reference /scheduler /archive` — set as the bot's command
  menu at
  every start, so a view is picked from the list `/` opens instead of spelled on
  a phone keyboard. `/view next` would be one more word on every read. The
  weekly review has no command: it answers with counts, and it is done at the
  desk
- **what follows the command is the filter line, exactly as the screen takes
  it**: `/next @home #car`, `/archive completed:week`. Line breaks in it are
  spaces. The inbox and Today take no filters (design.md, "Today"), and a line
  given to either is refused by name rather than dropped
- **a line the app could not wholly read is not answered with a list.** The
  read API names what it left out (see "API authentication"), and the bot
  replies `Not read: #cra is no tag` instead of a view that is longer than was
  asked for and looks exactly like the right one. The screen can mark the name
  and still show the rest; a reply cannot mark anything, so the honest reply is
  none
- **a reply opens with the view, the line and the count** —
  `Next actions · @home #car · 3` — and is then one line per item: the title,
  or an inbox item's or an idea's first line, and the one date the view is
  about. That is the due date for an open action, when it next fires for a
  schedule, and nothing for the archive, where a deadline is history. A project
  holding nothing open says `stalled`, the one mark a list may never drop
  (design.md, "Stalled projects"). Descriptions, tags and ages are not shown: a
  list on a phone is scanned, and what an item holds besides is read at the
  desk
- **Today keeps its two groups**, `Out of time` and `Picked`, each with its
  count, and an action that is both is in both, as on the screen. `remindersync`
  merges them because a Reminders list has nowhere to put a heading; a reply
  does, so it reads the answer itself (`apiclient.Read`) rather than through
  the flattened `View`
- **plain text, no Markdown.** A title is whatever was typed, and Telegram
  refuses a Markdown message outright over one unbalanced `_`. Link previews
  are off, or a list with one link in one item ends in a card bigger than the
  list
- **a view too long for one message is sent whole, across several**, split
  between lines and never inside one, at Telegram's 4096 — counted in UTF-16
  units, which is what Telegram counts, so a Cyrillic list is measured the way
  it will be measured on arrival. A reply cut off with "and 40 more" would be a
  list that cannot be trusted to be complete (design.md, "Goals"). A burst of
  parts that runs into Telegram's rate limit waits the time Telegram names and
  sends the rest
- **its log is the loop's**: a line per message on stdout, a failure on stderr,
  each with its time, and nothing at all while nothing happens. A network that
  goes away is said once when it goes and once when it is back, not every five
  seconds in between. A token Telegram does not know, or a second process
  polling the same bot, stops the run: both fail identically forever, and a
  bot retrying into a log nobody reads looks alive while answering nothing
- **the tests drive it two ways.** Against stubs of Telegram and of the app,
  for what it does with a message: the owner answered, a stranger ignored and
  printed, the token in no error. And against the real server on a temporary
  database, for what the views look like — because the stubs answer in the
  shapes this program expects, and a view that changed its shape would
  otherwise be found on the phone

## The app as an MCP server

`cmd/todoistikmcp` is the fourth program built the same way as the other
three: it talks to the running app through `internal/apiclient` and never
touches the database. It reads the views, files captures, and — started by a
session `q` opened — uses the session endpoints to change what that session
may change, which the app decides and this program only passes on (see "What a
session may change, as built"). It speaks MCP over stdin and stdout, which
means the client starts it as a child process and nothing has to be reachable
from the network — the same reason the Telegram bot polls rather than being
called.

- **the protocol is `github.com/modelcontextprotocol/go-sdk`, not hand-rolled.**
  MCP over stdio is a small JSON-RPC surface and writing it out by hand would
  have added no dependency, which is the choice made for cron and for the
  Reminders bridge. It is the wrong choice here, and the difference is who owns
  the format: a cron expression and an AppleScript are frozen, while MCP is a
  spec still moving, negotiated with a client this repo does not control. A
  version handshake got subtly wrong fails as "the server does not appear", not
  as a test going red
- **six tools: `todoistik_context`, `todoistik_read_view`,
  `todoistik_capture`, and a session's `todoistik_session`, `todoistik_edit`
  and `todoistik_end_session`.** Not one per view. Twelve tools would put "a
  view answers only by its own filters" into the schemas themselves, which is
  worth something — but it would also put twelve near-identical schemas into
  every session that ever loads this server, in order to buy a refusal the app
  already gives in words the caller can read (`@home is not a filter this view
  has`). The three that read cost a fraction of that and are refused just as
  clearly, and the same argument keeps the session's changes in one tool with
  an `op` rather than one tool per kind of change
- **the folder it was started in names the session.** Claude Code starts a
  stdio server in the folder the session runs in — checked rather than
  assumed, for a fresh `claude`, for `claude --continue` there, and on the live
  servers Herdr's `q` sessions had running, which stood in `~/todoistik/action-…`.
  `main` reads `os.Getwd()` once and the client sends it with every session
  call and every text read. A token handed out at the press was the other way
  to know the session, and it was rejected because `claude --resume` in a plain
  terminal would then lose the session it is resuming
- **`op` is the one enum in `todoistik_edit`.** A wrong op wastes the whole
  batch, and the list is short and fixed; every other field is refused by the
  app in words a model can act on, which is the rule `view` follows above.
  `TestTheOpEnumIsTheAppsOpList` keeps it equal to `app.SessionOps`, and the
  list is written out here rather than imported, so that the MCP binary does
  not link the database driver
- **a refusal is the app's sentence, passed on whole.** `apiclient.Refusal`
  carries the 403's text unprefixed, and a tool returns it as an error result,
  so the model reads "::41 is outside this session, which can change only
  action ::302 …" and not a status code. `todoistik_session` is the exception:
  a folder with no session is a state to report, not a failed call, so the
  sentence comes back as its ordinary answer
- **`todoistik_capture` says when to use it now.** Its description used to say
  not to use it to complete, edit or delete anything; it says to use it for
  anything outside the session's scope, and `todoistik_edit` for the items in
  it
- **the `view` parameter is an enum, and its list is the app's own.** That is
  the one constraint worth spending schema on, because it is the one a model
  cannot recover from by reading the answer: a wrong view name is refused by
  the client before the app is asked, naming the twelve. `TestTheViewEnumIsThe
  AppsViewList` walks the enum and reads each view, so a name here that the app
  does not answer fails rather than waiting to be found in a session
- **the tools answer in the text format, not in JSON.** `?format=text` exists
  for exactly this reader, and the id in front of each item is what lets an
  answer be pointed at rather than described (see "A read is spelled as data or
  as text")
- **a filter line the app could only partly read is not refused here**, unlike
  `Client.View`, which the Reminders bridge uses and which has to refuse. The
  difference is where the answer is going: a Reminders list has nowhere to put
  the sentence `#cra is no tag`, so a partly-read line would put the whole view
  on a phone looking exactly like the filtered one. A block of text is nothing
  but somewhere to put that sentence, and the text answer already carries it in
  its header. So `apiclient` grew `ReadText` and `ContextText` beside `View`
  rather than one of them changing its mind
- **`duplicate` is not phrased as a failure.** The capture tool answers "Already
  in the inbox, so nothing was added", because a model told its call failed
  tries again, and the loop it describes is already in the inbox waiting to be
  decided about (design.md, "Duplicate captures")
- **nothing goes to stdout but protocol.** The client is parsing that stream,
  and one stray line ends the session — which is why there is no logging in the
  tools at all and every word this program has of its own goes to stderr
- **the tests drive the real protocol against the real app**: an in-memory
  transport into an `mcp.Client` on one side, an `httptest` server around the
  actual `web.Server` on the other. A stub on either side would pass while the
  thing it stands for changed, and both ends of this program are ends it does
  not own

## A Claude session about an item

`q` on an item's own screen opens a Claude session about it (design.md,
"Researching an item with Claude"). The server runs on the same Mac as the
Herdr window, so it opens the session itself: `POST /claude/{kind}/{id}` reads
the item, and `internal/research` drives Herdr's two commands to bring up the
tab.

- **Herdr is driven through its command line and nothing else.** `herdr-core
  ls --json` says which terminals are live and the folder each is standing in;
  `herdr-app ls` names the spaces; `herdr-app do` takes one window command as
  a single JSON object. The JSON form is the one that needs no quoting for a
  first message that runs to several lines. Nothing private to Herdr is read,
  so an update that keeps its command line keeps this working. Both programs
  are looked for on the PATH and then in `~/.local/bin`, where Herdr installs
  them, because the server is often started by something whose PATH is not a
  login shell's
- **a terminal already standing in the item's folder is shown, not
  doubled.** It is found by its working folder and not by its tab's name,
  because the tab is named after the title and the title can have changed
  since. `agent.focus` shows it. Otherwise `tab.new` opens a tab named after
  the title, in the space `claude.space` names, running `claude` in the
  folder with the item as its first message. A space of that name that does
  not exist yet is made with `space.new`, with the session as its first tab
- **the folder is `<claude.root>/<kind>-<id>-<slug>`**, and it is found again
  by `<kind>-<id>` alone, so a retitled item keeps its folder. The kind is the
  table the item lives in: `inbox`, `action`, `project`, `someday`,
  `reference`. A task is an `action` here, because a task detached from a
  project or added to one is the same row with the same number, and its
  folder should not change with it. The slug keeps letters in any script,
  since a title in Estonian or Russian should still read in `ls`. An inbox
  number is never handed out twice (see "Undo"); the other tables reuse the
  newest number after a delete, so a new item can find the folder of a
  deleted one. That is accepted rather than guarded against: the folder
  holds notes, and notes about a deleted item are harmless to find
- **the first message is built in `internal/web`, not stored.**
  `claudeBrief` writes the item as Markdown — title as a heading, then the
  project, the meta line, a project's definition of done and open actions,
  the body — under one line naming the kind and number. No `item.md` is
  written into the folder: a copy would go stale the first time the item was
  edited, and the session can read the item fresh through the MCP server (see
  "The app as an MCP server")
- **a `CLAUDE.md` is written, and it holds the rules and never the item.**
  `research.WriteRules` puts `research.Rules` into the folder on every press,
  over whatever is there: read the scope first, change what is in it with
  `todoistik_edit`, send everything else to the inbox, end the session when
  the user says they are done. It is the same text for every session, so it
  cannot go stale the way an `item.md` would, and the reason above for not
  writing one still holds. The app owns the file and replaces it; notes worth
  keeping go in other files in the folder
- **the press is fetched, not submitted.** The control is a `<button
  type="button" data-claude="…">`, and one click handler in `app.js` posts to
  it. A form submit would reload the page, and on an action's or a project's
  page that would throw away a half-written edit for a press that changes
  nothing. The answer is 204 and nothing on the page moves. A failure — no
  Herdr window, the program not found — comes back as 502 with Herdr's own
  words, and is drawn in the same transient banner a refused htmx request
  uses, because a key that silently did nothing cannot be told apart from a
  key that does not exist
- **it is a UI post, so it runs as a gesture, and it writes a grant and
  nothing else.** After Herdr has opened the tab, `app.StartSession` writes
  the session's grant, or renews the one the item already has (see "What a
  session may change, as built"). After and not before, so a press Herdr
  refused leaves no session behind; Claude takes seconds to start, and the
  grant is there long before its first call. Every UI post is wrapped as one
  undoable step (see "Undo"), and this one still makes none: the grant is not
  an item change, so it is not audited, and `claude_grants` carries no undo
  triggers. Undo is for the slip, and a press that opens a session is a
  decision about how to work rather than a slip.
  `TestQOpensASessionAboutTheItem` pins the empty step, and
  `TestQGrantsTheSessionAndTheScreenSaysSo` the grant
- **Claude asks once whether to trust each new folder**, before the first
  message is delivered, because every item folder is a folder it has never
  seen. Its trust is inherited from a parent folder, so the cure is to trust
  `claude.root` itself once — run `claude` there and say yes — after which no
  item folder asks. The app does not answer the question on the person's
  behalf: it is Claude Code's own guard, and a press in a todo app is not the
  place to switch it off
- **the window is not raised.** The tab is opened and shown inside Herdr, and
  the browser keeps the keyboard. Taking focus away from the screen the key
  was pressed on is a bigger act than the press asked for, and switching to
  Herdr is one system shortcut away
- **the screens that carry it** are the processing question (not the branch
  forms, which are already answering it), an open action or task, an open
  project, a someday/maybe item and a reference item. A completed item does
  not carry it (design.md, "Researching an item with Claude")

## What a session may change, as built

design.md, "A session can change what it was opened about" is the rule; this is
what it is built out of. The domain is `internal/app/session.go`, the endpoints
`internal/web/session.go`, and the folder is read back into its item by
`research.Item`.

- **a grant is a row of `claude_grants`, found by kind and item.** The same two
  parts that find the folder, so a retitled item keeps its session as it keeps
  its folder. `promoted_to` is the project an action session turned its action
  into. Ended grants stay, with their `summary`: the session's page reads them,
  and its changes are found by the grant's id. The id is `AUTOINCREMENT` because
  audit entries and undo steps name it, and a number handed out twice would put
  one session's changes under another's
- **the folder is read back into the item, not looked up.** `research.Item`
  takes the first part of the path under `claude.root` and reads `<kind>-<id>`,
  so a session started in a subfolder of the item's folder is still the item's.
  A folder outside the root, or one not named like an item's, is a refusal
  saying the session only reads. The root is the server's own `claudeRoot`,
  expanded once at start, beside the opener it feeds
- **the scope is worked out on every change, not kept.** `scopeTx` reads what
  the grant reaches now — the item, or the project and every action whose
  `project_id` is it — so a detach in the middle of a batch takes the action out
  of reach for the rest of that batch, and an action created in it is in reach
  for the next change. Remembering the scope would be a second copy of a fact
  the actions table already holds
- **a promoted session's scope is decided from the rows, not from the grant.**
  `promoted_to` is set in the same transaction as the promotion and is not
  undone with it, since the grant carries no undo triggers. "The action exists
  again" does not say the promotion was undone: Promote deletes the action and
  writes the project's first step straight after, and actions reuse the newest
  id, so the step is usually given the action's number. The promotion stands
  while the project exists and the number is free or one of its steps; undone,
  the project is gone or the action is back on its own. The tests found this —
  the first version asked only whether the action existed, and a promoted
  session fell straight back to being an action session
- **ids are per kind, so a change may say the kind.** A project and one of its
  actions can both be `::7`, and an inbox capture and a someday item `::1`.
  `target` matches the id against the items in scope, refuses an id two of them
  share and asks for `"kind"`, and with a kind given matches only that kind. The
  scope line on a read names every item with its kind for the same reason
- **a batch is one transaction, so every write it uses takes one.** The writes
  the screens use each opened their own `a.tx`, and with one connection to the
  database a second `Begin` inside the first has nothing to run on. So each one
  a session needs is split into a core that takes the transaction —
  `updateActionTx`, `completeOpenActionTx`, `createActionTx`, `updateProjectTx`,
  `completeProjectTx`, `uncompleteProjectTx`, `makeNextTx`, `reorderActionsTx`,
  `promoteTx`, `createProjectTx`, `editInboxTextTx`, `editSomedayTx`,
  `editReferenceTx` — and the old method is a one-line wrapper. The screens and
  the session run the same validations and write the same audit entries, because
  they run the same code. Promote became one transaction in the same move, where
  it had been a delete and then a create: a project refused for its definition
  of done used to leave the action already gone
- **a version is the id of the item's newest audit entry.** No column was added:
  every change to an item already writes an entry (README, "The audit log always
  gets a snapshot"), ids only grow, and what is never audited — a pick for today
  — is what should not count as the item changing under somebody. A batch
  compares against the log as it stood when the batch began, so two changes to
  one item in one batch can both name the version that was read
- **a refusal is `app.Refusal`, a sentence.** The web layer answers it as 403
  with the sentence, anything else as the failure it is. A refused change inside
  a batch says which one it was and that nothing in the batch was applied. Ops a
  session may never use — delete, archive, process, promote, a catalog change —
  are answered by name in `refusedOp` rather than as an unknown op, so a model
  that tries one learns why
- **the catalogs are read and never written.** `batch.tags` and `batch.context`
  refuse a name that is not on the remembered list, before the write that would
  otherwise add it the way a screen's Save does. A context's parameter is a
  value, like a shop or a name, and is not checked. `#today` is built in and on
  no list, so it is let through
- **a session's call is a gesture of its own.** `SessionEdit` runs inside
  `sessionGesture`, which holds the same lock `Gesture` and `Outside` take, so a
  batch is one undo step and lands in no other. `Handler` leaves `POST
  /api/session/edit` unwrapped for that reason, where every other API post runs
  `Outside`: wrapping it would take the lock twice. The gesture carries the
  grant, `audit` writes it into `audit_log.session`, and `settleUndo` into
  `undo_steps.session` (see "Undo")
- **the marker is drawn by the layout.** `page.claude` looks up `app.SessionOn`
  for the item a screen is about — the action, project, someday and reference
  pages and the processing question — and the layout draws a link to
  `/session/{id}` at the head of `<main>`. A link and not a button: the map has
  no letter left, and a link goes one level in, which is what `m` reaches.
  `SessionOn` also finds the action session that turned an action into the
  project being shown
- **the session's page is where ending and taking back live.** `GET
  /session/{id}` lists the session's audit entries, newest first, with the
  summary it left. `d` ends it and `U` takes it back whole (keys.md, "The map");
  the list on the page is the question `U` answers, the way the undo dialog
  reads out its step. The Audit screen's entries carry a link to it, as "by
  Claude Code (session ::302)", and so does the undo question
- **taking a session back is the ordinary replay, out of turn, behind one
  check.** `UndoSession` replays the session's remaining steps newest first, in
  one transaction, with `takeBackTx`, the part of `Undo` that is not the
  question of which step may go. Before that it reads which items every later
  step outside the session touched, from their audit entries, and refuses if one
  is an item the session touched: an update's way back sets back the columns
  that moved, and set back over a newer change it would lose that change. Steps
  older than undo's hundred are gone for a session as for a press, and are not
  taken back
- **an item deleted at the desk leaves a grant with nothing to reach.** The
  grant is not ended by the delete: `scopeTx` reports the item gone and every
  change is refused saying so, and an undo that brings the item back gives the
  session its item again. Ending it on delete would have meant a hook on every
  delete path, and an undone delete would have ended a session for nothing
- **reads say what is in reach.** A text read carrying `session=<folder>` opens
  with `this session can change: action ::302`, one line in front of the answer
  rather than a mark on each row. Every row writer would otherwise have to be
  told the scope, and the line is all a reader needs to tell an item in reach
  from one that is not

## The watch's battery

`watch/` is a Zepp OS app for an Amazfit watch that files one capture when the
watch wants charging. It is the fifth program outside the app and the first
that is not Go and is not built by `cmd/build.sh`: nothing but Zepp's own
runtime runs on the watch or inside the Zepp app on the phone, so it is
JavaScript, it lives beside `cmd/` rather than under it — the build script
takes every directory there for a Go command — and it is packaged with Zepp's
`zeus`. It reaches the app the way the other four do, through the capture API
under the bearer token, and can do nothing else.

- **three pieces, because the watch has no network of its own.** A background
  service on the watch reads the level; the Zepp app on the phone is the only
  thing that can make an HTTP request, so a *side service* there makes it; and
  a settings page in the Zepp app holds the address, the token, the threshold
  and the text. The watch talks to the phone over Bluetooth through Zepp's
  `@zeppos/zml`, which is the one dependency
- **the watch says the level and decides nothing.** The threshold, whether this
  discharge was already filed and where the app is are all on the phone, in
  `app-side/report.js`. A rule split across the two would have a setting that
  has to be carried to the wrist every time it moves, and a watch that believed
  it had filed something the phone never managed to send
- **a discharge is filed once, and what remembers that is the phone.** The
  inbox already drops a capture identical to one sitting in it (design.md,
  "Duplicate captures"), which is why the text is the same every time and
  carries no percentage — a level in it would make every percent a new item.
  But that only covers the time the item is in the inbox, and the first thing
  done with it is to process it into "charge the watch tonight"; the next
  percent would then file it again. So the side service keeps a `filed` mark,
  set when the app answers and cleared only by charging
- **cleared five percent above the threshold, not at it.** A resting battery
  reads a percent up and a percent down, and without the gap 20, 21, 20 is two
  captures for one discharge
- **it is marked filed only when the app has said it has the text**, `accepted`
  or `duplicate` alike. A phone away from the network the app is on, a wrong
  token, a server that is down — each leaves it unfiled, and the next level the
  watch reports tries again. That is the whole of the retry, and it is why the
  threshold wants to sit well above empty
- **the phone reaches the app directly, on the home network.** The app listens
  on `127.0.0.1` unless told otherwise, so this is the first caller that needs
  `TODOISTIK_ADDR=0.0.0.0:8390`, and with it the token crosses the LAN in plain
  HTTP. That was chosen over a relay on the internet that a program beside the
  app would poll, as the Telegram bot does: a relay works from anywhere, and it
  is a third party and a sixth program for a battery that takes weeks to empty
  and a watch that is home every night
- **a percent lost is the event, and the hour is the retry.** The service
  reports on every battery change and again on the hour. Zepp gives a
  background service no timers, only a callback each minute, and a level that
  fell while the phone was out would otherwise wait for the next percent, which
  on this watch is most of a day
- **opening the app on the watch starts the service and shows one answer** —
  the level, and what the phone said: `ok`, `sent`, `already sent`, `not set
  up`, `not reached`, `refused`. Zepp lets only a page start a background
  service, after asking once, and the service survives a restart of the watch
  from then on. The answer on screen is the one way to see from the wrist
  whether the phone reached the app; the settings page keeps the last one with
  its time
- **the rule is tested and the rest is not.** `report.js` takes its store and
  its fetch as arguments and touches nothing of Zepp's, so `npm test` runs it
  under node. The page, the service and the settings page are a few lines each
  around Zepp's APIs and can only be tried on a watch

## Keyboard

**The map is in keys.md.** Which letter presses which button, which mode a
key is live in, how a screen is left, and which of those are built yet — all of
it is there, in one place, because it was previously spread across this
section, "The processing screen", "Doing" and "The remembered lists", and a
letter could be spent twice without any one of them being wrong. What stays
here is how the key layer is wired: how a keypress is resolved, what survives
a page load, and what the bar derives itself from.

**Vim-style keys.** The UI is fully drivable without a mouse, and the frequent operations are single keystrokes:

- `j` / `k` move through the current list, `Enter` opens the selected item.
  The list wraps: `move()` takes the index modulo the row count, so the last
  row steps on to the first and the first back to the last, in a dialog's
  list as on a page, since every one of them goes through `move()`.
  Sections do not wrap — a window scrolled back to the top on one more `j` is
  a jump nobody asked for.
  While a dialog is open its own rows are the current list — the answers in
  the filter box's unknown-name dialog are moved through this way (see "Token
  boxes")
- **with no list to move through, they move the window by section instead**
  (design.md, "A screen taller than the window is read from the keyboard
  too"). `move()` is the one place that decides: no rows, and it falls through
  to `moveSection()`, so the two are the same key and not a second one to
  learn. A section is `data-kb-section` on the page, exactly as a row is
  `data-kb-row` — the key layer knows nothing about panels or headings, only
  about what the page marked. No screen marks anything today: the Dashboard
  was the one that did, and it is forms that fit the window now (see "The
  Dashboard"). Where a screen has both, the rows win
  and the sections are never reached, which is why no screen has to choose
- **which section you are on is read off the scrollbar, not remembered.** The
  screen is scrolled with the mouse as well, so an index kept between presses
  would be an index the wheel could silently invalidate — `j` after a drag
  would jump back to wherever a key last left off. Instead each section's
  offset down the pane is measured on the press and the next one is simply the
  first below the top edge. There is no state here to fall out of step with
  anything, and the two ways of moving the screen compose for free
- **the heading lands flush with the top edge, and the top of the page is the
  first section's place.** Flush, because a section that arrived with the
  previous panel's last rows still hanging over the top edge does not read as
  "this section is now at the top". And the first one is *given* the top of
  the page rather than measured, because it rests slightly lower than flush —
  `main`'s own top padding, plus the heading's margin — so measuring it
  honestly made `j` on a page at rest spend its first press scrolling that gap
  away instead of moving a section. Nothing sits above the first heading, so
  the top of the page is where it is
- **the selection survives acting on the row.** A row key posts a form and the
  answer is a whole new page — boosted or not, the list is rebuilt and the
  class marking the selection goes with the old one, so pressing `t` used to
  end with the cursor gone and `j` pressed to get back to the row you were
  already on. The row is handed to the page the response renders and claimed
  once, on arrival. Three rules keep that from selecting things nobody pointed
  at: it is claimed only on the screen it was handed from — read off the pane
  rather than the address bar, since on a boosted post the new page is in the
  DOM before htmx has finished with the URL — only for a row that was selected
  when the key was pressed, and only once, so a later `g` jump never arrives
  with something already selected. When the row itself is gone, which is what `c`
  does to it, the selection stays at that *position* instead: the item that
  moved up is under the cursor and a list can be worked straight down. This is
  the one thing the key layer keeps across a page load, and it keeps it in
  `sessionStorage` rather than on the server, because it decides nothing and
  survives nothing — losing it costs a keystroke (see "Stack")
- **"the screen it was handed from" is a list, not a view.** The view's name
  alone was the test, and it is not enough: a screen inside a view wears the
  view's name too, so the project page opened from "Next actions" called
  itself `next` exactly as the Next list does — and completing a project's
  last action from Next handed the Next cursor straight onto the project's own
  action list, where it landed on the action just completed. A selected row
  takes the screen's keys off the bar in favour of its own, and a completed
  action offers Undone rather than Done, so the project's Done disappeared
  from the key bar at the one moment it was wanted. The pane says which kind
  of screen this is with `data-step`, from the trail having a second crumb —
  the app's existing answer to that question (`step()` already turns the
  background refresh off by it) rather than a second list of screen names to
  keep true
- **a screen that cannot claim a handover does not clear it either.** It used
  to be taken out of `sessionStorage` before the screen was checked, so the
  project page threw away a cursor it was not entitled to and `b` came back to
  a Next with nothing selected. Both handovers are now cleared only where they
  are claimed — or where the stored line will not parse, which is not something
  to keep offering the next page. This is the rule a screen with no rows at all
  already followed, and for the same reason: doing is a screen you go to from a
  row and come straight back to
- **the place in the list survives it too**, and is handed on the same way and
  under the same rules. `main` is the scrollport and not the window (see
  "Screen layout"), so every answer arrives as a brand-new `main` scrolled to
  the top of itself: picking an item halfway down a "Next actions" taller than
  the window threw the screen back to the first row, which is the jump
  design.md, "Views" now rules out. The selection could not carry it — a click
  on the pick dot or the checkbox is that control's own click and deliberately
  does not take the cursor (see "Item lines") — so the offset is a second
  handover, kept in `sessionStorage` beside the first one and claimed on
  arrival, on the screen it was handed from and nowhere else. It is kept for
  *whichever* row was pressed, unlike the selection: a cursor is somewhere you
  put it and a scroll offset is not, so a dot clicked with no cursor anywhere
  is still a list you are standing halfway down. A list that is now shorter
  clamps the offset itself, which is the answer wanted — the end of what is
  left, rather than a gap past it. It is claimed before the selection is, so
  that the cursor lands on a row that is already on screen and
  `scrollIntoView({ block: "nearest" })` has nothing left to move
- **opening a row hands both on as well.** It was the one row key that did
  not: `o` went straight to the item's page, so `b` came back to a list with
  nothing selected and scrolled to its top (design.md, "Views"). Nothing new
  was needed to carry it, only the call — the item's page is a screen inside
  the view, so by the rules above it can neither claim the handover nor clear
  it, and the list finds it waiting however the page was left: Back, Save,
  Done, Delete. The key, a double click and a click on the row's title all go
  through `openRow`, so the three cannot come to differ; the title's click
  hands on the row it belongs to whether or not the cursor was on it, since
  clicking an item's name is pointing at it, and a row's project badge hands
  on nothing, since it is a link to somewhere else. It is not handed on when
  the press is stopped to ask about unsaved work — the answer may be to stay.
  What this costs is the "only once" above being looser than it reads: a page
  left by a `g` jump instead of by Back leaves the handover unclaimed, and the
  list takes it the next time it is opened. That is the row you last went
  through on that list, which is a fair place for the cursor to be
- single-key commands act on the selection. Complete, pick-for-today and doing are built; snooze, edit and tag are wanted and not yet built — keys.md, "What is built" is the ledger of which is which
- `g`-prefixed jumps switch views, Vimium-style — see "Navigation" for the overlay and the exact letters — which is what makes "Next actions one keystroke away" (design.md, "Today") literally true
- **a screen may declare keys on its own controls**, with `data-key` and
  `data-key-label` on the form, link or button the key presses. The key layer
  reads those off the page: the bar lists them in document order, and pressing
  one does exactly what clicking the control does — submit that form, follow
  that link. Nothing in the JS knows what any of them mean. This is the same
  construction as the row keys and buys the same guarantee, that a key cannot
  be advertised without working, extended to a screen whose controls are not
  rows. A declared key beats the standing map while that screen is up — the
  mechanism that used to let one letter mean two things on two screens, which
  keys.md, "One letter, one button" now rules out. It stays because the
  processing screen's six answers still need it: there the keys *are* the
  screen rather than controls on it
- **a control declares its letter and nothing else.** `data-key="d"`. There
  is no modifier to declare, because no key of the app's is a chord, and no
  `data-key-typing` any more, because no control is reached with the caret
  still in a box — keys.md, "The two modes" says why
- **a capital is a declaration too, and it means the letter with shift held.**
  `data-key="T"` is the one there is (keys.md, "The processing branches").
  `branchFor` is where it is read and `keyOf` is left alone: `keyOf` goes on
  answering with the place on the keyboard, lowercase, and a press that
  arrives with shift down asks for the capital first and falls back to the
  letter. So a shifted letter no control claims is the letter it was before
  this existed, and nothing else that reads `keyOf` — the row keys, the `g`
  map, the dialogs — had to learn about case. It is `e.shiftKey` and never the
  character: caps lock prints a capital without anybody having decided
  anything, and ЙЦУКЕН prints one that is not a `T` at all
- **the two modes are two lines of the key handler, and that is the whole of
  the mechanism.** The handler asks whether the event's target is a box that
  takes text (`typing(e)`: a textarea, a select, or an input of a textual
  type — not a radio or a checkbox, which are inputs you do not type in). If
  it is, `esc` blurs the box and every other key returns untouched: that is
  insert mode. Directly below, any key with ctrl, cmd or alt held returns
  untouched: that is "nothing is a chord". Everything after those two lines
  is command mode and may assume a bare key and no caret. Before them sit only
  the things that own the keyboard outright — a pending `g` or `m`, and the
  dialogs — and a token box's completion list, which is the box's own
- **insert mode is drawn by one class and one custom property.**
  `wearMode()` sets `kb-insert` on the document element whenever the focused
  element is a box that takes text, and it is called from `renderKeybar()` —
  not from a focus listener of its own. The bar is already redrawn on every
  `focusin`, every `focusout` and every swap of the page, and the last of
  those is the case a listener would miss: a box that is swapped away while it
  holds the caret sends no `focusout`. In the style sheet the class redefines
  `--bg` and nothing else, so everything that paints itself with the ground —
  the page, the rail, the boxes, a dialog — changes together and the page
  stays one surface. The colour is a warm one, `#fbf3dc` on the light scheme
  and `#2a2416` on the dark, because the ground is neutral in one and cool in
  the other and warm is told apart from both; `light-dark()` carries the pair
  the way it carries every other colour (see "Theme")
- `m` then a letter moves the focus to a control on the screen already open
  — see "Jumping to a control" below
- `j` / `k` are the only keys that move through a list. `ctrl-j` / `ctrl-k`
  did the same from inside the filter line, so the list could be reached
  without leaving the box; it is `esc` and then `j` now, like every other key
  that used to be reached from a box
- `⌫` (the key labelled delete here, `Backspace` to the browser; forward
  delete means the same) deletes the selected row where the row carries a
  delete that can be pressed — see keys.md, "The map" for what it reaches,
  and "The remembered lists" for the one place it reaches today
- `l` follows a link in the item under the cursor — the selected row, or the
  one item the screen is about. It was `ctrl-o`, sharing a letter with `o`,
  which opens the row; bare, the two could not share one (keys.md, "The two
  modes"). See "Links in item text" for what counts as being in the item, and
  for the settings key that narrows it to what is on the screen
- `e` is *show me the time*: the ages on every list, app-wide (see "Ages are
  hidden by default"), and the timer on the doing screen (see "Doing"). The
  one key that sets a flag rather than doing something, which is why the bar
  reads its state back out rather than naming an action. Two flags and one key,
  because the screen with a timer on it has no ages and every screen with ages
  has no timer — they can never both want it at once, and the doing screen
  renders no ages control at all so the collision cannot even be built
- `1` to `9` go to the bookmark kept under that digit, and `0` puts the nine
  of them up, which is also where the filter on the screen is kept — see
  "Bookmarked filters". `g 1` to `g 9` are the same going said the way every
  other going is said, and work on the screens with no filter line. On a
  screen with a meta line the same digits are the snippets (see "Snippets").
  They are read after the declared keys, so a list that numbers its own rows
  keeps its numbers
- plain `enter` in a one-line box submits its form, which is the browser's
  doing and not the key layer's. There is no key that finishes a form from
  inside a multi-line box: it is `esc`, then the form's own letter — see "The
  meta line"
- `?` opens the view's own help, not a key map — the key bar carries the keys, and it carries only the ones currently live, which a static list cannot. See "View help"
- **nothing advertises a key that does not exist.** The `?` panel once listed three that were never built (mark next, park, delete), left behind from a plan for them. A key map is read as a promise, and a key that does nothing when pressed reads as a broken app rather than an unbuilt feature. The bar avoids this by construction, being derived from the page rather than written down
- **and nothing advertises a key that does not work *now*.** The same promise, one step further in: with the caret in a box every key is a character, so the bar drops to the "needs …" line and `esc leave the box` — see keys.md, "The bar while you are typing". It is re-read on `focusin` and `focusout`, which is what makes the narrowing visible at the moment it becomes true. Greying the dead keys out was the other answer and is worse: a key shown with a note saying it does not work is still a key shown
- `/` is not a key any more. It focused the Archive's name box, the last filter panel left, and went with it: every view's filters are `f` now (see "Token boxes"), and a second key for the same box on one view would be a key that means something in one place only

### Which key is which

`keys.any_layout` in the settings file, on by default. Every key above is a
*place on the keyboard*, not a letter. The layer used to
read `e.key`, the character the layout produces, and that made the whole thing
go silent the moment the layout was Cyrillic: `d` arrives as `в`, no `data-key`
matches `в`, and every key in the app did nothing at once. Nothing was broken
and everything looked broken — which is worse than a key that is missing,
because a missing key is a feature not built and a dead keyboard is an app that
has stopped working.

- **`e.key` first, `e.code` only when it has no Latin answer.** `e.code` names
  the physical key and the layout cannot move it, so the key under `d` is the
  key under `в` and pressing either is pressing `d`. But a Latin layout that
  moves its letters on purpose — Dvorak, Colemak — *means* what it prints, and
  asking the position there would fight the layout instead of following it. So
  the character is believed whenever it is a Latin letter, and the position is
  the fallback for exactly the case where it is not
- **`/` and `?` come from the position too.** ЙЦУКЕН types `.` and `,` on that
  key, so the filter and the view help were not reachable at all rather than
  merely renamed — the one pair of keys the letter rule would have missed
- **one function, read at the top of every handler.** `keyOf` is the only thing
  in the file that decides what was pressed; the dialogs, the `g` map, the row
  keys and the declared `data-key` controls all ask it. A second answer living
  anywhere else is how half the keys would come to work and half would not
- **the letter itself is the last fallback.** `й` read back to the place
  ЙЦУКЕН puts it is `q` — the same answer `e.code` gives, so the table never
  fires while `e.code` has one. It is there for when it does not: an event can
  arrive with `e.code` empty, and the key that lands in that gap is the one
  that silently does nothing once and works on the second press. A key that is
  unreliable is worse to use than a key that is missing, because there is
  nothing to learn from it
- **off, it is the old behaviour exactly**: the character the layout printed
  and nothing else. That is worth being able to ask for even though nobody
  would — a setting whose "off" is some third thing is a setting you cannot
  reason about, and this one's off is "the app before this was built"
- **it changes nothing inside a text box.** Bare letters already stand down
  where something is being typed, and that guard is untouched — a Cyrillic
  letter typed into a capture box is text, exactly as before

### Which layout the keyboard is in

`keys.layout_marker` in the settings file, on by default, and independent of
`keys.any_layout` — the keys working in Russian and the bar saying you are in
Russian are two wants, and either is worth having without the other. The key
bar carries a marker — `русский`, at the far right — when the keyboard
is in a Cyrillic layout. It is not for the keys: those work either way now. It
is for the *boxes*. What goes into a capture or a description is whatever the
layout types, and noticing after the sentence is a line to delete.

- **Cyrillic and nothing else.** It is the one other layout this keyboard is
  ever in, and a second script would need a second name for a keyboard that
  does not exist — design.md, "Design principles". The marker says the language
  rather than the script for the same reason: there is one, and it has a name
- **it is up only when the answer is "the other one".** Latin shows nothing,
  and so does not-yet-known. The question is "am I in the wrong one", and the
  answer to "no" is silence; a marker that is always up is furniture rather
  than a signal, and one reading "unknown" answers a question nobody asked
- **it is loud, and it is the only loud thing in the bar.** Written in the
  bar's own muted grey it was invisible — it read as a fourth key label, which
  is exactly what it is not, and a warning nobody sees is not a warning. Yellow
  with dark ink, and fixed rather than themed: the accent already means "the
  view you are on" and the danger colour means "this went wrong", this is
  neither, and it has to look the same alarming way on both schemes
- **the keys are the only source, and the answer sticks.** A keydown carries
  both the character and the physical key, which is the comparison `keyOf`
  already makes; the character decides the layout, and that decision then holds
  until another key disagrees with it. Holding is the entire point. An
  indicator is a thing that *has* a state — the one in the menu bar sits there
  saying the same word until the word changes — and anything that lights up per
  keystroke is not an indicator, it is a flicker
- **`navigator.keyboard.getLayoutMap()` is not used, having been tried.** It
  can answer with nothing pressed, which looked like exactly what was wanted,
  and it was read on a one-second timer. But on this machine it answers
  *wrong*: it reports the ASCII layout underneath while macOS is in Russian. So
  the timer spent every second contradicting the keys it was supposed to agree
  with — the marker lit on each keystroke and went out between them, and typing
  a sentence in Russian made it blink the whole way through. A wrong answer
  arriving on a schedule is worse than no answer, because it is a fight the
  right answer keeps losing
- **it costs one keystroke after a switch.** Nothing inside a page can see the
  layout change: there is no event for it, and switching input source leaves
  the window focused, so `focus` and `visibilitychange` never fire either. The
  marker is therefore right from the first key typed in the new layout rather
  than from the switch — and since what it guards against is *typing* in the
  wrong layout, the first key is early enough to still be the first key
- **it is remembered for the tab**, in `sessionStorage`, because a `g` jump is
  a real page load and the marker must not blink off across one — blinking is
  the thing being fixed. Same store and same argument as the selection handover
  above: it decides nothing, and losing it costs one keystroke of not knowing
- **unmodified keys only.** With ctrl or cmd held a browser may report the
  Latin letter it would match an accelerator against rather than the letter the
  layout types, and believing that would put the marker out on every `cmd-v`
- **it sits outside both key groups**, past where the rule between them would
  be. The bar's promise is that everything in a group is a key that works, and
  this is not a key — putting it in one would spend that promise to save a gap
- **off, nothing is tracked at all**, not merely nothing drawn: the keydown
  stops looking at the character and nothing is written to `sessionStorage`. A
  flag that only hides its output leaves the work running and the state
  accumulating, which is a thing to be wrong about later
- **no key bar, no marker**, which means none in zen mode. The panel that
  carries it is the one that talks about the keyboard, and a screen cleared on
  purpose is not the place to put a new thing back (see "Panels")

### Jumping to a control

`g` goes to a view; `m` goes to something on the view already open. It
marks every control on the screen with a letter, the way `g` marks the rail,
and the next key pressed goes there — which means whatever that thing is for:
a box is focused, a button is pressed, and a list is arrived at by selecting
its first row.

**It reaches boxes and lists now, and hardly any buttons.** It used to be the
whole of how six rare buttons were reached, because they were the ones with no
letter of their own. They have letters now (keys.md, "The map"), and the rest
of a screen's buttons are drawn in the key bar rather than on the page — a
control with no rectangle is not a destination, which the rule about client
rects below already handled. What is left is the thing it was built for: a
form is not a list, and a screen made of boxes has no cursor to move.

`j`/`k` walk rows and the row keys act on them, but reaching the meta line
from the description meant the mouse, or tabbing past everything between.

- **bare, and so pressed from command mode.** It was `ctrl-m`, so that one
  box could be reached from inside another; with no chords in the app that is
  `esc` and then `m` (keys.md, "The two modes"). It is the main way *into*
  insert mode from the keyboard: the jump puts the caret in the box it names,
  and the caret being in a box is the mode
- **the letter is the first letter of the control's own name**, which is what
  makes it guessable without being learned: the name beside the box where
  there is one, the button's own words where there is not. Where two names
  start alike the first on the screen takes the letter and the second falls to
  its next free one. Every letter shown therefore goes somewhere, which is the
  promise the key bar already makes: a key is never advertised without working.
  The declared-letter escape hatch below stays: it costs nothing, and it is
  what stopped the letters shifting under a control when its neighbour left
  the screen
- **boxes and buttons choose their letters before lists do.** On a project's
  page "Add" and the "Actions" heading over the list both want `a`,
  and document order would give it to the list. The button gets it: it is
  pressed far more often than the list is stepped into, and the list has
  `j`/`k` reaching it from anywhere anyway. It takes `i` instead, which is
  written on it while the hints are up
- **arriving does the thing, it does not stand next to it.** A button is
  pressed rather than focused: a jump that then needs a second key to press
  what it landed on is two keys for what the key bar does in one, and every
  button here is a control the screen was about to act on anyway. A box is
  focused at the end of what is already in it — the first thing typed after a
  jump is meant to follow the text, not to land in front of it, which is the
  rule `caretToEnd` applies to a field that opens focused. A list is arrived at
  by selecting its first row, which is what puts the row keys in reach
- **a list is one destination, named by the heading over it.** Landing on it
  hands the screen to `j`/`k`, `enter`, `c` and `t` — the keys that were always
  the way through a list. An empty list is not a destination: there is no row
  to land on
- **arriving at a list takes the focus off whatever had it**, which is the one
  thing "arriving" had to be told to do. A jump made from inside a box left the
  caret in that box, so the row keys that had just been put in reach were typed
  into it instead — a jump out of an open filter line selected a row and then
  `j` wrote a `j` into the filter. Nothing else needs this: a box takes the
  focus by being focused and a button takes it by being pressed, and a list is
  the one destination that is neither
- **what nothing names is numbered.** A control with no name to take a letter
  from — the Archive's search box, its completed-when dropdown — gets `0`, `1`
  and so on in reading order, and so does one whose every letter is already
  spoken for. A letter that stands for nothing would not be the guess the
  letters are for, and dropping the hint would leave a control the key could
  not reach
- **a control that cannot be pressed is not a destination.** Disabled means
  disabled — Save carries no letter until the form has been changed, and grows
  one the moment it has. `tabindex="-1"` is how a box that is shown rather
  than filled in says the same thing, which is what keeps the project on an
  action's page out of it while leaving the picker on the processing screen in
- **the rail and a row's own controls are out.** The rail is `g`'s. A row's
  complete and pick buttons have their own keys — `c`, `t`, `enter` — and
  marking them would put eighteen letters on a nine-item list, which is what
  the list being a single destination avoids
- **the hint is placed from the control's own rectangle**, in viewport
  coordinates, rather than hung inside it the way the rail's are: a text box
  has nowhere to put a child and half of what these mark are buttons. It
  straddles the left edge so the letter stays off what is written in the box,
  and sits on the first line of a note box rather than at its middle
- **the scope is whatever owns the keyboard** — the open dialog if there is
  one, the page otherwise — so the add-action dialog and the new-project dialog
  are jumpable. A dialog that declares its own keys is skipped: the panel
  chooser is a menu of letters that already mean something, and a jump would be
  a second answer to the same key
- **`esc` puts the hints away and changes nothing else**, which the bar says
  while they are up. Inside a dialog that means the dialog stays: the browser
  would otherwise take the same key as "close me", so the key is spent here and
  not passed on. A modifier pressed on its own is not an answer and does not
  count as one — holding shift to reach a key must not throw the jump away
- **`m`, because the meta line named the key.** The letters are the controls'
  own initials, so the destination asked for far more than any other — the
  meta line — is always `m`, and the commonest jump in the app is the same
  finger twice. A prefix key is pressed for whatever follows it, so it may as
  well be cheap to reach from there. It was `ctrl-j` and then `ctrl-n` on the
  way here, while it was a chord

## Capture

Capture is a dialog summoned on demand, not a control that is always present.
The first working version kept a text box in the nav bar of every page: it held
a corner of the chrome on all 13 views for something used a handful of times a
day, which is the same permanently-open-control problem as the filter panels
(see "Interface density").

- **three ways in, one dialog**: `q` and `g g` from the keyboard, and a `+`
  leading the nav bar for the mouse. All three are global. The `+` first sat
  on the Inbox title, on the reasoning that a mouse reaches for the control
  where the item lands — but that made the one capture route a mouse can use
  the only one that was not global, and put a control inside a view's content
  that had nothing to do with that view. It belongs in the chrome, beside the
  other things reachable from anywhere
- **the field is empty and unlabelled**: one large text box, no placeholder.
  Design.md's "Capture costs nothing" is about not demanding a decision; there
  is nothing to decide here, so there is nothing to read before typing
- **the box is a textarea, and `shift-enter` is the newline.** An inbox item's
  text may run to more than one line (design.md, "Inbox item"), and a one-line
  `<input>` cannot hold one — worse, it silently flattens a paste that has
  newlines in it, which is how a body most often arrives by hand. `Enter` still
  adds: that is the whole interaction, and moving which key adds would cost
  more than the second line is worth. The newline is the one that takes a
  modifier, which is the right way round for a box where one line is the common
  case
- **the dialog looks exactly as it did, and stays one line until there is a
  second.** `rows="1"` with `data-grow` is the box every note field already
  uses (see "A box is as wide as the form, and as tall as what is in it"), so
  it opens at the height the `<input>` had and grows only when a newline or a
  pasted body actually puts something on a second line — and shrinks back if
  that is deleted. The common case is one line and nothing about it was worth
  redesigning for the uncommon one: this is a one-line box that can hold more,
  not a text area that usually holds one line. In the stylesheet
  `#capture-dialog input` becomes `#capture-dialog textarea` and keeps every
  value it had; `resize: none` and the hidden scrollbar arrive with `data-grow`
- **`Enter` adds, `Esc` discards**, and the dialog closes either way. Adding
  returns to the view you were on rather than to the inbox: a capture
  interrupts something, and should hand it straight back
- **neither an empty box nor a duplicate is an error.** `Enter` on an empty box
  closes without adding, and a text already sitting in the inbox is dropped
  silently (design.md, "Duplicate captures"). Neither is worth telling the user
  about, because in both cases what they wanted is already true. This is
  deliberately unlike `POST /api/capture`, which does report the two apart —
  a script cannot look at the inbox to see for itself (see "API authentication")
- **both keys are handled in the page's own key layer**, not left to the
  browser. A modal `<dialog>` closes itself on `Esc` and a lone text field
  submits itself on `Enter`, but those are user-agent behaviours with edge
  cases, and these two keys are the entire interaction. Centring, the backdrop
  and the focus trap are still the browser's

### Which way in a capture came by

`inbox_items.source`, one lowercase word, written by whatever made the capture
and never edited afterwards (design.md, "Where it came from").

- **each name is written in exactly one place**, which is what stops the same
  channel being counted twice under two spellings. The four the app itself
  writes are constants in `internal/app/capture.go` — `app` (the dialog),
  `api` (a caller that named none), `schedule` (a firing) and `someday` (an
  idea sent back to the inbox). The other five are constants in the programs
  that make them: `mail` in `cmd/mailsync`, `telegram` in `cmd/telegrambot`,
  `reminders` in `cmd/remindersync`, `mcp` in `cmd/todoistikmcp` and `watch` in
  `watch/app-side/report.js`. Those five talk to the running app over HTTP and
  never import the domain, by design (see "Reminders, both ways"), so a shared
  constant would be a dependency bought for one word
- **`reminders` covers both directions of that bridge**, the list moved in and
  the completion requests filed. It is the same word `request.Line.Source`
  already carries for the same reason, and one channel is what it is: a request
  arrived from Reminders like everything else there, and what makes it a request
  is the shape of its line, read where it is processed (see "A completion
  request asks one question")
- **an agent is `mcp` and not the model's name.** Which model, or which
  session, is a different answer every month, and the count exists to be read
  over a year
- **the name is folded, not validated**: lowercased, trimmed, and anything that
  is not a letter, digit, dash or underscore dropped, to 32 characters. A name
  is never a reason to refuse a capture — that would make the one rule capture
  has (it may fail on an empty text and on nothing else) depend on a field the
  person capturing never sees. A caller that misspells itself gets its thought
  in and shows up as its own row in the counts, which is where a misspelling is
  cheap to notice and cheap to fix
- **an empty source is an item captured before the field existed**, and every
  screen and format says nothing rather than guessing. The migration adds the
  column with `''` in every row; backfilling a name would put captures in a
  channel's count that the channel never made (see "Schema changes")
- **`POST /api/capture` takes `?source=` or a `"source"` beside `"text"`**, and
  falls back to `api` when what it was given folds to nothing. Both spellings
  because a caller sending JSON has a field to hand and a `curl -d` posting raw
  text does not, and neither should have to change shape to say one word. The
  accepted reply already echoes the whole item, so a script can see the name it
  was recorded under — the same reasoning that makes the endpoint report
  duplicate and accepted apart
- **a duplicate records nothing at all**, so a capture that collapsed is not
  counted against the channel that sent it (design.md, "Duplicate captures").
  `captureTx` returns before the insert, and there is deliberately no second
  table counting attempts: the number worth having is what actually landed

## Processing from the Inbox

The Inbox view holds a list and nothing else — no heading, no count of its own,
no button. The two things it can do are keys, and the key bar names both when
they apply.

- **empty, it says "Inbox zero." and stops.** It used to add *"Nothing to decide
  about."*, which is the same sentence twice: the second half explains the first
  to someone who did not write the spec, and there is no such person here — the
  argument that leaves the write boxes without placeholders (see "The meta
  line")

- **`o` or `↵` processes the selected item**, at `/process?item=<id>&one=1`,
  and returns to the list afterwards — opening an inbox item *is* processing it,
  which is why the two share one label in the bar. `p` aliased `↵` here and is
  gone: the alias was the cheapest way to hand that letter to the project
  branch, which needed it more (keys.md, "The map"). **`z` runs Inbox Zero**,
  at `/process`, which takes the oldest item, comes back for the next one
  after each answer, and ends on the inbox. `z` is exactly `↵` repeated: the
  same screen, fed the oldest item instead of the selected one. **`g z` is that same run from
  anywhere**, without stopping at the list on the way (see "Keyboard view-jump
  overlay")
- **one flag distinguishes them**, `?one=1`, carried on the screen's own URL and
  on the branch form's action. Without it the run carries on to `/process`; with
  it the answer goes back to `/inbox`. The screen itself is the same either way,
  which is what keeps `z` from being a second implementation of processing.
  The flag is stated rather than inferred from `item` being present, because
  stage two pins the item on the URL even during a run (see "Stage two") — and
  an inference that holds everywhere except one screen is worse than a
  parameter
- **`esc` leaves the screen**, back to the inbox, identically whether you got
  there by `p` or by `z`. Nothing is written on the way out and the item stays
  exactly where it was, so abandoning a run costs only the run. It is the same
  principle as processing out of order — an answer forced out of someone who
  does not have one yet is a wrong answer, not a decided item (design.md, "The
  protocol is followed, not enforced"). The screen says where leaving goes with
  `data-cancel`, rather than the key layer knowing — it is always the inbox
  now, and the attribute stays because that is how every screen answers `esc`
- **an `item` that is no longer in the inbox redirects to the list** rather than
  erroring. It means the item was processed already — in another tab, or by a
  back button — and the list is the honest answer to "then what?"
- **a run that has nothing left to answer redirects to the list too**, so both
  ways of arriving with no item end on the same screen. There used to be a done
  screen instead — *"Inbox zero ✓ / Every capture has been decided about."* over
  a link to Next actions — and it was three faults at once: it congratulated,
  it explained the empty inbox to someone who did not write the spec (the same
  argument as the removed *"Nothing to decide about."* above), and it made
  "empty inbox" look like two different places depending on how you got there.
  The inbox already renders empty perfectly well, and the link out was a
  keystroke (`g n`) dressed up as a signpost
- the button this replaced ("Process — Inbox Zero") was the view's only control
  and sat on every visit whether or not there was anything to process. A key
  costs nothing when unused, and the bar already says when it is available
- **the bar lists them `z`, `j k`, then `p`**, and that order is the point.
  Design.md settles the run as the default way through the inbox and processing
  one picked item as a deliberate escape hatch for the case where holding the
  queue would do harm (see design.md, "Inbox Zero"). Both are one keystroke and
  neither is hidden, so the ordering is the only place the app can say which is
  which — the run first, the movement keys next, and acting on the item you
  moved to last. Views with no run to work down keep the ordinary order, acting
  on the selection first

## The processing screen

One capture, and a menu of answers to "what is it?". The first working
version put the question in a heading, the run's position in a crumb above it,
and all eight branches on screen at once — three buttons and five forms in
`<details>`, every field of every branch one click from being visible.

- **the screen carries no prose.** The heading *"What is it?"*, the crumb
  (*"Inbox Zero · 4 left"*, *"Processing one inbox item"*) and the branch
  explanations were all removed. They are correct and they are read once: this
  is a screen worked through many times a day, and a sentence you have already
  learned is noise on the hundredth pass. What the screen is for is carried by
  the `?` panel, which is where every view's explanation lives (see "View
  help"), and the branch buttons keep their one-line `title` for the two that
  are not self-evident
- **the captured line is marked with an accent rule**, not boxed and not merely
  set large. Every control on the screen is a bordered, filled button, so
  unboxed text loses to its own menu; a card would have been a fifth boxed
  thing and would read as a control itself. A quotation rule marks the subject
  without enclosing it, holds a three-line capture as well as a one-line one,
  and spends an accent that nothing else on this screen is using. Chosen from
  five treatments in `research/process-subject-study.html`, which also settles
  why no *"N left"* came back with it
- **the first line leads the capture and the body follows it**, inside that
  same rule. The line is what the inbox showed and the body is what it did not,
  so they are set apart — the line at the size the old heading was, the body
  under it in the reading size — and neither is given a label, because the item
  has no fields (design.md, "Inbox item"). The body keeps its own line breaks:
  it arrived with them, they are most of what made it a body, and this is the
  one screen where they are read. The body is rendered as Markdown (see "Markdown in a
  body"), with hard wraps so that this stays true of a body that was never
  written as Markdown at all; it is a `div` and no longer a `pre-wrap`
  paragraph, because a table cannot sit inside a `p'
- **one line under the capture says when it arrived and how**, `captured
  yesterday at 17:42 · via reminders`, and it is the line that was already
  there — the age gained the hour and the channel joined it rather than either
  arriving as furniture of its own (design.md, "Where it came from"). It is
  `.cap` and not `.agetext`, so `e` does not take it away: the flag hides
  ages, and the hour and the channel are not one. An item captured before the
  field existed drops the `· via …` half and keeps the rest, because a source
  of `""` has nothing to say and a screen may not guess. The hour is written
  24-hour, in the app's one configured timezone (`clock` in
  `internal/web/server.go`), which is the only time of day this app draws
- **deciding and describing are two stages.** The question a branch answers is
  *what is this*, and that is one click. Everything a branch then needs — a
  title in valid form, a context, a definition of done — belongs to a second
  step, after the answer is given. The old screen mixed them: choosing "Project"
  and filling in a project were the same act, so the cost of *considering* a
  branch was reading its whole form. Stage two is not built yet; the branches
  that need one are the actionable ones, and they are the part still being
  designed
- **the branches are grouped into rows by what the answer costs**, one row per
  group, and the grouping is the only structure the screen has left now that
  the prose is gone:
  - **nothing changes but the audit log** — Delete and the Two-minute rule.
    The item leaves and no new object is created; the record that it existed is
    the audit entry. Reference material was the third of them and is not any
    more: it keeps what it is given now (design.md, "Reference item"), which is
    the row it left rather than a row it never belonged in
  - **it moves to a list, still unclarified** — Someday/Maybe and Reference
    material. Both open a stage two of their own (see below), and both are
    still the same free-form text they were captured as, filed with the area
    they belong to. The grouping is about what becomes of the item, not about
    what the answer costs to give, and what becomes of it in both is that it
    moves and stays unclarified. Keep incubating used to be in this row and
    went with the someday snooze (design.md, "Someday/maybe item")
  - **it is actionable** — Task, Action and Project, the three answers in this
    row and the only three that create a commitment (see "Stage two"). They
    carried *"— a step"* and *"— an outcome"* while the row was new; the gloss
    was removed once it had been read, on the same argument as the rest of the
    screen's prose. The distinction they name is in the `?` panel, which is
    where a thing that has to be explained belongs (see "View help")

  A link wearing `.button` is a button and looks like one to the pixel: five
  of these seven answers navigate rather than post, and that is an
  implementation detail no one should be able to see. The class carries the
  same fill, hover and metrics as the element
- **Task has a second control, which posts where the first one navigates.**
  "Task as is" files the capture without its form (design.md, "Inbox Zero"),
  to `POST /process/{id}/quicktask`, and sits beside Task in the row and in
  the bar because it is that answer and not another one. The handler reads
  nothing for itself: it calls `SeedCapture`, which is what fills the form in,
  and hands the three strings to `writeAction`, which is what the form's own
  submit goes through — `readAction` is now that function with the request
  read off first. One seed and one reader, so the press and the form cannot
  come to disagree about a capture. `#today` on the line is applied afterwards
  by `finishAction`, as it is for the form
- **a capture it cannot file comes back as the task form**, through the same
  `bounce` a refused form comes back through, with the seed standing in for
  what would have been posted and the reason on the line above the boxes. The
  address is still the quicktask one, which no bounce has ever minded: the
  form on the page posts to `/action`
- **its form carries `data-deaf-after`, and that attribute means more than it
  did.** The page that answers is the question again, about the next capture,
  with the same key live on it. The note in `sessionStorage` and the window on
  arrival are the ones Undone already uses ("A moment that shows itself"); what
  is new is that a declared key whose control carries the attribute is itself
  swallowed while the window is open, and is never pressed by a held key's
  repeat. Before this the window only ever stopped `d`, `⌫` and `b`
- **where those rows are drawn depends on the key bar.** Every control a
  screen carries is drawn in the bar now (see "The key bar is the buttons"),
  and the rows above are what the screen falls back to when the bar has been
  turned off by hand. That fallback used to be this screen's ordinary case,
  because `zen.views` names processing — and it no longer is, because zen draws
  no buttons at all (see "The key bar is the buttons"): arriving here the usual
  way you get the capture and what it looks like, and the seven answers are
  keys with nothing drawn for them. With zen turned off you get them along the
  bottom in the same order, and with only the bar off you get the three rows,
  exactly as described. So the grouping and the accent rule over it are now
  arguments about the rarest of the three ways this screen is seen, and they
  are kept because that way still exists
- **Someday/Maybe opens a stage two, and the tags are why.** It was one click
  for a while, carrying the text as it stood: design.md allowed a rewording and
  a `snoozeUntil` here, both were reachable on the item's own page afterwards,
  and making them fields *here* charged every filing for a rewording that is
  usually not wanted. Then an idea started carrying the area of responsibility
  it belongs to (design.md, "Someday/maybe item"), and that argument stopped
  holding: the area is not a rewording done later on second thoughts, it is
  what the answer just decided, and an idea filed without one is one the
  monthly walk can neither group nor narrow. So the branch behaves like the
  other two that produce an object — one click to answer, a form to say what
  the object is — and the form is `somedayfields`, the same partial the item's
  own page uses (`/somedayitem/{id}`)
- **the form is three fields and none of them is required.** The idea, the meta
  line, and the snooze as a date box. An idea with no area yet costs one
  `Enter`, exactly as the one-click version did — what the step adds is the
  chance to say the area while the thought is still in your hand, never the
  obligation to have one
- **Reference material opens a stage two for the same reason, and it arrived at
  it from the other direction.** That branch had no form because it had nothing
  to write to: it posted, the item left the app and only the audit entry
  remained. Now that the material is kept (design.md, "Reference item") it has
  the same two questions the someday form has — the words, which are usually
  the capture as it stands, and the area, which is what makes a pile that only
  grows findable at all. So it is the same shape of screen: `referencefields`,
  the same partial `/referenceitem/{id}` draws, one box focused and one meta
  line, and `c` creates. The two forms are separate partials rather than one
  parameterised by a noun, because the boxes are labelled for what is in them
  — "Idea" against "Material" — and a label is the one thing on those screens
  that says which of the two answers you gave
- **the screen has one source now.** It processed a someday/maybe item too,
  which is where "Keep incubating" and the `src` in every one of these URLs
  came from. Both are gone: an idea that has become worth deciding about goes
  back to the inbox first (design.md, "Reshaping items"), so the screen is
  about an inbox item, the branch forms post to `/process/{id}/{branch}`, and
  the one branch that only ever made sense for the other source went with it.
  A parameter that can hold one value is a question the code keeps asking and
  answering by itself

### The keys

Seven, one per answer, listed in the bar in the order the rows present them:
`⌫` delete, `r` reference, `d` two-minute, `y` someday, `t` task, `a` action,
`p` project, then `esc`. keys.md, "The map" owns those letters and gives the
derivation; its "What is built" says where the code stands. Each is the
branch's own first letter except someday/maybe, which took the one letter of
its name still free, and the two-minute rule, which is `d` — the branch records
something finished, which is what Done means everywhere else, and one noun with
one meaning is the rule this map is built on. It was `2`, the rule's own
number, until the match list needed the digits (see "The match list").

Five of the seven open a stage rather than posting an answer: the someday
branch went from a form's submit to a link the moment Someday/Maybe grew a
stage two, and the reference branch went the same way when it started keeping
what it was given. The key layer never noticed either time — `data-key` on a
link is a link being followed, the way `t`, `a` and `p` already are. What is
left posting directly is `⌫` and `d`, the two answers that create nothing.

- **`t` is trash here and "pick for today" on the list views that offer the
  mark** (every one but "Out of time" — see "Item lines"), and that was
  chosen with the collision in view rather than around it. Every other branch
  gets its initial, and breaking the pattern for one of them costs more than
  the collision does: the screens are disjoint, the bar names the key on both,
  and trashing is recoverable from the audit log by recapturing (design.md,
  "Audit entry"). Worth revisiting if it ever fires by accident
- **each branch writes its own audit event**, and the ones that create
  something write `became-a-task`, `became-an-action`, `became-a-project`,
  `became-someday` and `became-reference` rather than the `deleted` they
  shared
  (`internal/app/types.go`, the `Ev…` constants; `internal/app/someday.go`, the
  `consumeInboxItem` calls). The entry is written against the *inbox item's* id
  and carries the capture as it arrived as its snapshot — which is what keeps
  the channel countable after the item is gone (design.md, "Where it came
  from"). `internal/app/app_test.go` pins all seven.
  - **Task and Action write one each**, chosen on the `projectID` the form
    posted: nothing means a standalone action, which is a task, and a project
    means an action inside one. It is the same split `Match.Kind` draws on the
    screen they are answered from (see "The match list") — the item type is
    `action` either way, and the noun is where the thing is found. One event
    for both would put one word on the two things the screen is now built to
    keep apart. The two branches share a handler and a POST path for the same
    reason they share a form; what they do not share is the word the log keeps
  - **the Audit view's Recapture button follows the event rather than a rule of
    its own**, and it offers itself on `trashed`, `deleted` and
    `sent-to-reference` (`audit.html`). The five `became-…` events are
    deliberately not on that list: nothing was lost, so recapturing would put a
    second copy of a live commitment in the inbox. Before the split those rows
    *did* carry the button, because they said `deleted` — which is the clearest
    measure of how wrong the shared word was
  - **`sent-to-reference` stays on that list and stays off `became-reference`**,
    which is the same distinction one layer down. Nothing writes the old event
    any more, but the entries carrying it are captures that really did leave the
    app and are recovered the only way anything outside it can be: by
    recapturing the text (design.md, "Audit entry"). The new entries name an
    item that is sitting in the Reference view, so the button would be offering
    to file a second copy of something not lost
  - **`deleted` still means deleted** everywhere else it is written — an action,
    a project, a schedule — so the word did not have to be given up, only stopped
    being borrowed
- **there is no confirmation on `t`**, for the same reason there is none
  anywhere else — see design.md, "The protocol is followed, not enforced". The
  answer is recorded and recoverable, and a modal on the one screen worked
  hardest would be paid on every pass to protect against a rare slip
- **stage two's action form takes no keys of its own.** Your hands are in a
  text field there and the key layer stands down while you are typing, which is
  correct. What the browser already gives is enough: `Enter` submits, `esc`
  blurs the field and a second `esc` goes back to stage one. **The project form
  is the exception**, because it grew a list: `a` adds an action and the row
  keys act on the one selected (see "Writing a project"). They are live for the
  same reason they are live anywhere — the moment your hands leave a field
- **the form opens with the title focused and the caret at its end.** The
  common answer by a wide margin is an action you will do yourself, standalone,
  under the wording the capture already has — and that answer should cost one
  `Enter`, not a walk through the controls that were right by default. Focus
  lands on the one field you might actually retype. `autofocus` does the focusing on
  both paths — the browser on a full load, htmx on a boosted one — but neither
  places the caret, and a pre-filled field opening at position 0 means the
  first thing typed lands in front of the text already there. `app.js` moves it
  to the end on settle: the one thing in that file which is not the keyboard
  layer, allowed because it decides nothing and stores nothing
- **the cost is paid on the way out**, and deliberately: with a field focused
  from the start, `esc` blurs before it navigates, so abandoning stage two is
  three presses rather than two. That is the right trade in a screen worked
  many times a day — the abandon path is rare and the typing path is not

### A completion request asks one question

A captured line that is a completion request (design.md, "Completion requests")
**replaces** stage one rather than adding an eighth button to it.

- **the seven branches are not shown at all.** They answer "what is it?", and
  this line already says what it is. A screen offering both questions would be
  asking the reader to work out which question they are answering
- **the grammar of the line is `internal/request`, and what a line *means* is
  `internal/app`.** The split is the point: one program writes the line and
  another reads it, so the grammar lives where both can have it and neither
  keeps a second copy that can drift — and the utility can write one without
  linking the database driver to do it. What the line means is an action, and
  only the app can say whether that action is still there, so the resolving
  belongs there and not in the handler or the template
- **the item is resolved by id, which needs no view.** `App.Action(id)` answers
  for any action, in or out of any filter — which is what lets a request be
  filed by something that could only see one view (see "The completion
  channel")
- **the screen states the case before it offers anything**: open, so it can be
  completed; completed here already, and when; deleted; or promoted into a
  project, which is the case that looks like a bug and is not, because the
  action's identity ends at the promotion (design.md, "Reshaping items"). Only
  the first case has two answers; the rest have one, so the screen never shows
  a button that could not be pressed honestly
- **an id can be handed out twice, and the request's own time is what catches
  it.** An action's id is its rowid, given out as one past the highest in the
  table with no `AUTOINCREMENT` to reserve the ones handed back — so deleting
  the newest action, or promoting it (which deletes it and writes the project's
  own actions), gives that number to the next action created. A request filed
  before the swap would otherwise name a stranger with the same id, and the
  screen would offer to complete it. Nothing has to be stored to rule it out:
  the item a request is about existed before the work on it was finished, so an
  action whose creation date is *after* the request's moment is a different
  action, and the request is answered as one about something gone. The only way
  to fool it is to tick a reminder in the same minute its action was created.
  This was found by a test that promoted an action and watched its id come
  straight back (`internal/app/requests_test.go`)
- **completing takes the time from the request**, which needed a completion at
  a given moment: `setActionCompleted` stamped `now` and nothing could ask it
  for anything else. It takes a time now, and every other caller passes the
  moment of the click — so the ordinary path is unchanged and this one is not a
  second implementation of completing
- **the audit entry is the ordinary completion entry.** The log holds that the
  action was completed and the item as it was; that the answer came from a phone
  is in the request line, and the request's own removal is audited like any
  processed item, so the line is recoverable from the log. A second event type
  would make every reader of the log learn a kind of completion that behaves
  identically to the other one
- **completing is the default answer, and the two answers are the same size.**
  It wears the accent and takes the focus, so `Enter` gives it: a tick on the
  phone is a claim that the work is done, and confirming it is the answer that
  is right whenever the phone was right — which is nearly always, since the
  tick was deliberate. Deleting stays one keystroke away (`t`, the same branch
  it posts to) and exactly as wide, because a wider button reads as the safer
  one and which answer is safe here depends only on what actually happened. The
  pair is held to the form width and does not wrap: two answers side by side
  are the question's shape, and a wrapped pair reads as a list of options
- **the second answer is the delete branch, and now says so**, and is written
  as one: the request is deleted with its audit entry, and nothing touches the
  action. It used to be called `Ignore`, which named a mood rather than what
  the press does (see "Button labels"); a separate ignore that did the same
  thing differently would be two ways to throw away an inbox item

### The match list

What the capture looks like, between the accent rule and the answers
(design.md, "Matches while processing"). `App.Matches` does the comparing and
the screen draws two short lists: what is still open, then what is finished.

- **it is stage one's and nowhere else's.** A form that is up has been
  answered, and near-misses beside it would be asking a settled question
  again. A completion request never sees it either — that line replaces stage
  one entirely (see above). The list of same-titled open tasks the Task form
  can show is a different thing, drawn only after a Create — see "A Create
  that is asked about"
- **no matches is the ordinary case, and then the screen is exactly what it
  was.** The whole block is behind one `{{if}}`, so nothing moves and nothing
  is reserved — an empty "no duplicates found" panel would be prose on the one
  screen that carries none
- **it borrows the list rows the rest of the app uses**, and marks a finished
  one exactly as the "Archive" does: the tick and the struck-through title
  (see "Item lines"). It is the same claim, so it is the same paint — a second
  way of drawing "done" would be a second thing to learn to read
- **the age obeys `e` like every other age**, which means the dates are
  hidden until asked for. One flag with one meaning beats a flag with a list of
  exceptions (see "Ages are hidden by default"); the ordering already puts the
  most recent of equals first, so the date is confirmation rather than the way
  the list is read
- **the badge and the branch are one string, `Match.Kind`.** It answers
  `task` for a standalone action, `action` for one inside a project and
  `project` for a project — the word the row is badged with, and the `as=` on
  the copy link that row is (design.md, "Matches while processing"). They came
  apart into `Kind` and `Noun` for as long as one branch made both kinds of
  action, since the badge said `task` where the URL had to say `action`; with
  Task and Action two branches there is nothing left to translate, and the
  second method went. A badge that names the answer it opens is worth more
  than either of them was
- **the open rows are not links.** The keys on this screen cannot reach one —
  there is no row cursor at stage one — and a row only a pointer can open is a
  control the bar cannot name, which is the rule the whole bar is built on
  (see "The key bar is the buttons")
- **each finished row carries its digit and is a link**, to the same stage two
  the branch opens, with `from=<id>` on it. The digit and the link are built
  together in `matchRow` rather than derived from each other in the template:
  they are one fact said twice, and two templates saying it is where they
  would drift
- **`data-key-quiet` keeps nine copies out of the bar.** The rows are
  numbered on the screen, which is where those numbers are read, so the bar
  draws the range instead — `1…3 copy`, pressing nothing, the shape the bookmarks' `1…9`
  already has (keys.md, "What is built"). The collapse is general: a run of
  quiet keys in document order becomes one entry, and the run ends at the
  first ordinary key, so a range the bar shows is always a range that exists
- **the comparison loads every action and every project on each stage one.**
  That is a few hundred rows on one machine and it is measured against a
  screen that is opened by hand, so an index would be machinery bought for a
  cost nobody has paid. `Matches` takes the capture apart once and measures
  each candidate against that, rather than taking both apart per pair — which
  is the only part of it worth the care
- **the rule itself is in `internal/app`, not in the settings package.** How
  two titles are compared is a fact about the domain and would still be one if
  nothing ever read it out of a file; `DupRule` is handed in by the web layer,
  the way the someday review period is handed to `internal/app` at startup
  (see "Settings file")
- **`StripNotation` asks no vocabulary**, unlike the readers that seed a form.
  Seeding has to leave an unknown `#hoem` in the title, because moving a name
  the app does not know into a box would be inventing one; here nothing is
  moved, and leaving the unknown tokens in would make a capture match *less*
  the more notation was written on it — the opposite of what the notation is
  for (design.md, "Inbox item")

### A Create that is asked about

The Task form's Create stops on a title an open task already has (design.md,
"A task already open under the same title"). It is built as a bounce, the way
every other refusal on that form is, so the screen that comes back is the one
that was submitted.

- **`App.OpenTasksTitled` answers the question, `askAboutDup` asks it.** The
  comparison is the domain's — open standalone actions, title folded for case
  and spacing — and the handler only decides whether to send the form back.
  The fold is done in Go and not in SQL, because SQLite's `lower()` folds
  ASCII only and half these titles are Cyrillic
- **the answer rides on the form as a hidden `again`, holding the title it was
  given for.** The bounce sets it; the next Create passes if `again` is still
  the title on the form (`app.SameTitle`). A boolean would let an edited title
  through on an answer given about the old one, and a server-side flag would
  be state about a form the server does not otherwise remember
- **the list reuses the match list's rows**, under the `ask` caption the
  form's refusals use, with every row badged `task` and aged like any other.
  It is the same claim the question screen makes about open matches, made at
  a later moment, so it is the same paint
- **the button's word is the question.** "Create anyway" in place of "Create",
  on the same `c`, with the bar reading `c create anyway`. No line explains
  it: the list says what is open and the button says what pressing does,
  which is the whole of what a confirmation has to say
- **`T` lands on the same screen.** When the capture's title is already an
  open task, the quick-task handler hands back the seeded form with `again`
  set, exactly as it hands back a form it would refuse, and the next `c`
  files it
- **a later refusal on that form keeps the list**: `bounce` reads `again` back
  and redraws the open tasks, so a second Create is never made without them on
  screen

### Seeding a copy

`from=<id>` on a stage two URL says the form starts from a finished item
instead of from the capture (design.md, "Copying a finished one"). `App.CopyOf`
answers *what a copy is* and the handler fills the same `Vals` the capture
would have filled, so there is one form and one seeding path, and the branch
handler below it cannot tell the difference.

- **what a copy consists of is a domain question**, so `CopyOf` is in
  `internal/app` and returns a `CopySeed` — which fields describe the work and
  which described an occasion that has passed is a rule, not a rendering
  decision, and the handler's job is to put the answer in boxes (see README,
  "Working on this codebase")
- **a `from` that names nothing finished falls back to the capture**, silently:
  `CopyOf` answers nil rather than an error for both the missing id and the
  item that is still open. The only way to write such a link is by hand or by
  following a stale one, and the capture is what the screen is about either
  way — an error page would be the app making a fuss about a URL
- **`CopyMeta` is where "the work, not the occasion" is decided**, on the item
  itself rather than in `CopyOf`: it is a fact about what a copy of an action
  is. It sits beside `PromotedMeta`, which makes the same kind of decision for
  a promotion, and the two are the only places a meta line is written for a
  form rather than for an item
- **the project copy fills `Next` and `Drafts`**, the two places the project
  form keeps its actions: the first copied action in the open boxes, the rest
  as rows. That is exactly what a bounce rebuilds from what was posted, so a
  copied project and a refused one arrive at the template the same way, and the
  create gate is satisfied by the copied title being in the required box, with
  no special case
- **the DOD is seeded here and nowhere else.** Every other route leaves it
  empty on purpose, and `projectFromForm` still refuses a blank one; this one
  is the sentence you wrote for this outcome and met, which is the opposite of
  the captured prose that rule exists to keep out (design.md, "Copying a
  finished one")
- **the screen says the boxes are not the capture's words**, one line under the
  subject: *copied from a finished action*. It is state and not instruction,
  which is why it is allowed on a screen that carries no prose — and the date
  in it sits in `.agetext`, so it goes with the ages and the sentence still
  reads without it
- **the project picker is left alone.** A copy does not preselect the finished
  action's project, so `actionfields` needs no "already chosen" mode — the
  control has three shapes already (pick one, fixed, absent) and a fourth
  would be carried by every screen that writes an action to serve one of them

### The project picker

The Action branch's one question, on a screen of its own at
`/process?item=&as=action`, between the question and the form (design.md,
"Inbox Zero"). Answering it puts the project on the URL and the ordinary
action form opens.

- **it is a list of rows, not a control.** The rows are the app's own
  `data-kb-row` rows, so `j`/`k` move and `↵` opens, and nothing about this
  screen has to be learnt: the keys that work on the Inbox work here. The
  combobox this replaced had a keyboard of its own — letters filtered, the
  arrows moved, and two chords moved as well because `j` and `k` were being
  typed into it — which is a second set of rules for one control on one
  screen, and it cost the filtering to have them. What is lost with it is
  type-to-filter. What is bought is that the commonest answer is one press of
  a key that already meant that
- **each row is a link, built on the server.** `pickerData.Href` carries the
  branch, the item, the run marker and the project, so the row and the key
  press go to the same place and the template derives nothing. A `from=<id>`
  being copied rides along too, or the digit's answer would be lost on the way
  through (see "Seeding a copy")
- **the list is the active projects, newest activity first**, from
  `ProjectCandidates` with no query — the same order and the same `stalled`
  marker and open count the combobox drew. Standalone is not on it, because
  standalone is the other branch; a completed project is not on it, because it
  is not a valid home (design.md, "Inbox Zero")
- **`+ new project…` is the last row and opens the dialog.** It carries
  `data-newproject` and no `data-href`, so the row keys offer `o new project`
  instead of `o open` — a row that opens a dialog rather than going somewhere,
  which the draft rows on a project form already are (keys.md, "The map")
- **the new project is held, not created.** The dialog writes nothing: it puts
  its two fields on the next URL and the form carries them as hidden values,
  and the project and its first action are written together when the action is
  created. Anything else would need a project with no actions, which
  `CreateProject` refuses and design.md argues against — and it means an
  abandoned form leaves nothing behind
- **the dialog's Create is disabled until it can be acted on**, and stays where
  it is. It first *hid* the button, which was wrong twice over: the screen
  jumps as it appears, and while it is gone nothing says that creating is what
  happens here at all. Disabled promises nothing false — it says "not yet" —
  and the key bar names what is still blank. `↵` while incomplete moves to the
  empty field rather than doing nothing, so the key is never a dead end
- **the dialog stops both of its keys.** `esc` reaching the screen would close
  the dialog and leave the screen in one press; this was a real bug, found by
  pressing it
- **it is `data-crumb="Create project"`**, so the title bar says where you are
  while it is up: "Inbox / Processing / Pick project / Create project" (see
  "Panels")
- **an id that names nothing, or a finished project, comes back here.**
  `settleProject` leaves the answer unsettled and the picker is drawn instead
  of the form. Not an error: the only way to ask either is a stale link or a
  hand-edited URL, and this is the screen that press was going to land on
  anyway

## Stage two

Answering Task, Action, Project, Someday/Maybe or Reference material opens a
form on the same screen, at
`/process?item=&as=task|action|project|someday|reference`. Action stops at the
picker on the way (see "The project picker") and arrives here as
`&as=action&project=<id>`; the other four go straight to a form.

Task and Action share the form and the POST path, `/process/{id}/action`,
because what they write is one item: the branch names the answer and the route
names the thing created, and that is an action either way (design.md, "Inbox
Zero"). Which branch it was rides on the form as a hidden `as`, because the
route cannot say and a refusal has to come back as the screen it was refused
on. Server-rendered as its own page rather than revealed in place: the second stage has to survive a reload
and a back button — it is where the typing happens — and a URL that names the
stage is what gives it that for free. It also keeps the rule that the server is the single
source of truth (see "Stack"), which a stage that only exists in the DOM would
quietly break.

- **it starts from the capture unless a digit said otherwise.** `from=<id>` on
  the URL seeds the same form from a finished match instead — one more
  parameter and no second form, see "Seeding a copy". Everything below
  describes the ordinary case, which is the one with no `from`
- **the form starts from the captured line, read as notation.** `MetaFromText`
  for the action form and `TagsFromText` for the other three (`tokens.go`),
  called where the fields are seeded and nowhere else — a stage that bounces
  echoes what was typed instead, since by then the reading has been corrected
  by hand. The same `Vocabulary` the meta line is parsed with does the reading,
  so a name the app does not know is prose here exactly as it is there
  (design.md, "Inbox Zero")
- **the notation is read out of the first line, and the body is not read at
  all.** Both readers are handed that line alone; the rest of the text never
  meets a vocabulary. A body carries whatever its source carried — a link to a
  mail is full of `#`, the address it came from is an `@` — and keeping it out
  of the reading is a rule, rather than a bet on the remembered lists not
  holding those names
- **the body seeds a description, and which one depends on the branch**: the
  action's own on the action form; the first draft action's on the project
  form, pre-filled in the dialog that writes it and empty in every dialog
  after; and none on the two one-box forms, someday and reference, which take
  the whole capture — line and body — into the box they have. On the reference
  form that is the branch's own argument rather than a shared convenience: a
  mail capture's link and a reminder's note are usually the material being
  filed, so keeping only the first line would keep the label and drop the
  thing. The project form's DOD is left empty and stays `required` —
  `projectFromForm` refuses a blank one, and that refusal is the only thing
  standing between a captured body and a project whose definition of done
  defines nothing (design.md, "Inbox Zero"). It is the same seeding
  `promote.html` already does, which passes `"DOD" ""` for exactly this reason
  (see "Writing a project")
- **an unreadable line is left whole.** `parseTokens` hands back an error for a
  second context or a date it cannot resolve; that error means the title box
  gets the line exactly as captured and the meta box stays empty. Half a
  reading is the bad outcome — the half that moved is visible in a box and the
  half that was dropped is not
- **a `snooze:` naming an action never survives a capture.** A captured line
  belongs to no project, so there are no siblings for the name to resolve
  against and the whole line is left alone rather than half-read. Which is the
  right answer as well as the cheap one: what a new action waits on is decided
  on the form, with the project it is being filed into already chosen (see
  "The meta line")
- **the narrow forms take the tags and leave the rest in the title.** A
  project, a someday/maybe item and a reference item hold nothing else, so
  `@garage` on such a capture stays in the words — it is not dropped, and it is
  not moved into a box that would refuse it. All three are edited by hand at
  this point anyway: one has to become a reference to an outcome, and the other
  two are being reworded or left
- **the Someday/Maybe and Reference forms are the small ones**, and each is a
  stage for one reason: the meta line. Their two fields are `somedayfields` and
  `referencefields` in `_layout.html`, each shared with the item's own page —
  `/somedayitem/{id}` and `/referenceitem/{id}` — so that filing a thing and
  editing it a month later are the same two boxes in the same order (design.md,
  "Editing items"). The one box takes the focus, the way the title box does on
  the other forms: it is the field that arrives pre-filled and might be
  retyped
- **`esc` and "back" both go to stage one**, not out of the screen. Leaving is
  still one press away from there, so abandoning costs at most two — and each
  press undoes exactly the last decision, which is what a stage-two `esc`
  landing on the inbox would not do. Nothing is written on either step
- **there is no "who does it" control on either form any more.** It was a row
  of two radios that grew a name box sideways, and it went the way every other
  field went when the meta line took them over: delegation is written
  `@waitingFor(who)`, on the action it belongs to, in the same notation
  everywhere. The project form was the last screen carrying one — its first
  action's owner is now that action's own line, like every other action's
- **neither form asks which project, because both arrive knowing.** Task
  answers it by being pressed and Action answers it on the picker, so the Action
  form's Project box is the same read-only box an action's own page draws, and
  the answer travels as hidden `projectid`, `newproject` and `newdod` fields
  (`process_action.html`). There was a combobox here — the one control on the
  screen that asked a question after the question had been answered — and the
  whole of it, markup, CSS and some hundred and thirty lines of `app.js`, went
  with the branch split. `actionfields` now has one project control instead of
  two, which is one fewer thing for the five screens that write an action to
  differ by (see "Writing an action")
- **and the Task form has no Project box**, because `settleProject` leaves
  `ProjectName` empty on that branch and an empty `Fixed` draws no row. There
  was a `standaloneName` constant holding `<standalone>` for it, read in two
  places — the branch and the bounce that hands a refused form back — and the
  whole of it went with the row: "no project" is already `ProjectID == 0`, and a
  second spelling of it that only the box could read is a value the rest of the
  code had to be careful not to believe (design.md, "Editing items")
- **there is nothing left to resolve on submit.** What is posted is an id, or a
  pending new project, or neither. `processActionBranch` reads the three
  fields and writes the project and its first action together when there is a
  pending one
- **a form that comes back is not an error page.** It carries every value that
  was typed, the reason at the top, and the item still sitting in the inbox.
  This is the same non-answer as leaving the screen: the app asked a question it
  could not answer for you, and nothing was decided in the meantime. The
  project comes back with it — `bounce` reads it off what was posted rather
  than sending you through the picker again, which would throw away an answer
  given two screens ago along with the words
- **waiting on a sibling is not offered here, and cannot be.** The project is
  known by the time the meta line is read, so the siblings are known too — but
  what the action waits on is a choice among them, and offering it would be a
  second picker asked on the screen after the first. It is written on the
  action's own page afterwards, where the plan it is joining is on the screen
  to be read (see "The meta line")

## The someday item's page

`/somedayitem/{id}` — two fields and three buttons, and it is the only screen
that acts on an idea. The list it sits in carries no controls at all: a row is
opened with `Enter` and everything happens here (design.md, "Someday/Maybe").

- **it is shaped like an action's page**, because it is the same screen with
  fewer fields: the form is `somedayfields` (see "Stage two"), the buttons are
  one `.actionsbar` row under it, and Save belongs to the form above while
  sitting in that row with the rest. One row of everything this screen can do,
  in one order, is worth more than putting each control next to what it acts on
- **Save is `data-dirty-save`**, so it is dead until something differs from
  what the server sent — design.md, "Editing items" asks for exactly that
  ("saving is offered only when there is something to save"), and the mechanism
  was already there for actions. It costs nothing per screen: the gate compares
  each field with its own `defaultValue`
- **the buttons are one size because they are one row.** Save was inside the
  `.stack` form before, where a form's button is full width, so the screen had
  a page-wide primary above two small ones. In the bar they are three buttons
  with the same padding and the same metrics, and the link among them wears
  `.button` and is one to the pixel
- **Inbox is the only control that changes anything else**, and it is a plain
  button rather than the danger one. Nothing is lost that the app holds: the
  text is captured again with the tags written into it (design.md, "Reshaping
  items"). What it costs is that the inbox now has to be emptied, which is the
  point of pressing it
- **there is no Delete here.** An idea is deleted where everything else is
  deleted — in the inbox, by the branch that does that — so this screen does
  not carry a second, quieter copy of a decision the app makes in one place
- **the page says its name once, in the title bar.** It carried a crumb of its
  own — a `Someday/Maybe` link over the form — from before the title bar
  existed to say where you are; with the bar up they were the same words twice
  on one screen, and the second copy was the one that could be wrong. What that
  line was actually for was the capture age, which now sits over the buttons in
  a `.stamps` line, the way an action's page carries its dates: the last thing
  read before Inbox is pressed, and hidden by `e` with every other age
- **Cancel is a link and `esc` is the same door.** `data-cancel="/someday"` on
  the item, exactly as an action's page does it, so the key bar reads `esc
  cancel` and the mouse has a button that goes where the key goes. Neither
  spells the word: the button takes it from "Button labels" and the bar from
  the same fallback every other screen takes it from
- **the redirect after Inbox goes to the Inbox, not back to the list.** The
  item is not on the someday list any more, and the honest answer to "then
  what?" is the place it went — which is also the place that now has one more
  thing to answer

## The reference item's page

`/referenceitem/{id}` — the someday item's page with one button changed, and
that button is the whole difference between the two piles.

- **it is the same screen with a different way out.** The form is
  `referencefields` (see "Stage two"), the buttons are one `.actionsbar` row
  under it, Save is `data-dirty-save`, the capture age sits over the buttons in
  a `.stamps` line and `data-cancel="/reference"` answers `esc`. Every one of
  those is argued for one section up and none of the arguments changes here, so
  they are not made twice
- **Delete stands where Inbox stands on the other page.** A someday item goes
  back to the inbox because there is a decision left to make about it; material
  has none — it is either worth keeping or it is not (design.md, "Reference").
  So this is the one item page in the app whose destructive control is also its
  only way out, and it wears the danger styling that says so
- **there is no Inbox button, and that is not a gap.** Material that turns out
  to need doing is a new capture written as the action it now is, which the
  capture dialog already does from anywhere (`g g`). A button here would have
  been the same keystroke dressed as a conversion, and it would have taken the
  material away in order to make an action out of it — losing the thing that
  was worth keeping in the act of noticing it matters
- **the row's delete and this one post to the same path**,
  `/referenceitem/{id}/delete`, so the pile can be pruned while it is read and
  the item can be dropped while it is open, without two handlers to keep in
  step (see "Navigation")

## The weekly review screens

Two screens: the running order, and one step of it. Both are plain server
rendering like the rest of the app, with one deliberate exception noted below.

**The running order is one list with one numbering, and the number is the
key.** It used to be an `<ol>` — so the browser numbered the lines 1 to 7 —
whose titles were themselves numbered 0 to 6, which put "1. 0 · Gather" on the
first line and left the reader to work out which of the two numbers meant
anything. Now the list draws its own number, from `reviewStep.Num`, and the
same field is written into the line's `data-key`, so the number you read is the
key you press (keys.md, "The review's digits"). One field and not two: a
printed number and a declared key that were maintained separately would
eventually disagree, and the screen would be lying about its own keyboard.

- **the steps are one table, `reviewSteps`.** The index draws it and the step
  screen reads its own title out of it, so a step is named once. A step's link
  is in the table too, which is what lets Gather have none — it is a step with
  no screen (design.md, "Weekly review"), and a `data-key` is written only for
  a line that has somewhere to go, because a key bar that advertised a key
  pressing nothing is the one thing keys.md forbids outright
- **the number is drawn as its own mark**, a `.num` span rather than a list
  marker, so it can take the accent colour on the steps that still have
  something outstanding and sit in a fixed-width column beside the title
- **the bar shows the range and not the six**, `2…7 step`, through the same
  `data-key-quiet` the match list uses. A list that draws its own numbers is
  where those numbers are read; six entries in the bar repeating the six names
  already on the screen is the screen said twice, and it pushed the keys that
  are *not* on the screen — `g`, `m`, `?` — off the end of the bar. The range
  starts at 2 because the range says what can be pressed, and Gather cannot:
  the line keeps its 1, and the bar does not claim it

**A step lists everything it is about, marked or not.** It used to list only
the outstanding ones and redirect after each press, so an item left the screen
as it was walked and the list re-sorted under the cursor — the next item was
never where the hands had just been. The list is now the whole step, each row
carrying `○` or `🕹️`, and the count beside the heading is what is left to walk.

- **the walked mark is `🕹️`, not `●`.** It was `●`, and `●` is the glyph an
  action wears when it is picked for Today: a review step halfway walked looked
  like a list with half its rows picked, and the two claims — "I looked at
  this" and "I will do this today" — have nothing to do with each other. The
  mark is an emoji rather than another geometric glyph because every plain
  shape beside a title already reads as a pick or a checkbox; it keeps its own
  colours, so the accent that used to tint the walked mark has nothing left to
  tint and the row is told apart by the glyph and its quieted title. The
  unwalked `○` stays: it is hollow and muted, and it is what holds the column's
  width before anything is marked

- **the mark is the control.** The row's "Reviewed" button is gone: a button
  on every row said the same word fourteen times and pushed the titles out of
  line, while saying nothing about the row's state. The mark is a one-glyph
  button in the `kb-review` form, pressed by the pointer or by `r` (keys.md,
  "The map"), and the unmarked state is drawn rather than left blank so the
  column holds its width and nothing shifts sideways as the walk goes down
- **it is flipped in place, and it is the app's one fetch outside the token
  boxes.** `POST /review/{type}/{id}/mark` answers JSON when the key layer
  asks for it, and the row is redrawn from the answer rather than from what
  was sent. A reload would be the plainer mechanism and is the wrong one here:
  the step is sorted oldest-reviewed first, so the row just marked jumps to the
  bottom and everything below the cursor moves up a line
- **the submit is stopped in the capture phase.** The page is `hx-boost`ed, so
  letting the event reach htmx would swap the whole page back under the walk —
  `preventDefault` stops the browser, not another listener. This is the same
  reason the filter line stops its own submit there
- **the server decides which way the mark goes**, not the page: `ToggleReviewed`
  reads the item's own `lastReviewedAt` against the cadence its type answers to
  (`OutstandingFor` — a someday/maybe item is judged by the month, everything
  else by the week). A page open for a while would otherwise unmark an item on
  the strength of what it looked like when it was drawn
- **unmarking is the audit reading itself back.** `MarkReviewed` snapshots the
  stamp it replaces, and `UnmarkReviewed` puts that stamp back — no new column,
  and the recovery comes from the log that already exists for exactly this
  (design.md, "Audit entry"). With nothing recorded the item falls back to its
  creation date, which is where `lastReviewedAt` started

## Button labels

One word per act, and the same word wherever the act appears. Seventy-six
controls had grown seventy-six labels, because each was named where it was
written rather than against the ones already there: three names for writing an
action, four for finishing an item, two for leaving a screen. A label nobody
chose is a label nobody can defend, and the reader pays for it every time —
two buttons doing the same thing in different words read as two different
things.

| word | what pressing it does |
|---|---|
| `Cancel` | leaves the screen without doing anything |
| `Create` | commits the form it sits under |
| `Add` | opens the thing a new item is written in |
| `Delete` | destroys it |
| `Done` | finishes it, and `Undone` lifts that again |
| `Today` | picks it for today, and `Not today` drops the pick |
| `Save` | writes the open form's edits |

- **a state toggle is named for the state, not for the act.** `Done`/`Undone`
  and `Today`/`Not today` each say what the item becomes, so a pair reads as
  one setting with two positions. `Complete` against `Bring back` read as two
  unrelated verbs that happen to sit near each other, which is what they were
- **there were three such pairs, and `Next`/`Parked` was the third.** It went
  when `#parked` did. What it toggled was an action's availability said as a
  bare state, and a button is the wrong shape for what replaced it: the
  waiting now names its reason, and one of the two kinds of reason is a
  sibling, which no button can name. It is written on the meta line instead
  (design.md, "Time fields")
- **`Add` opens, `Create` commits.** The two had collided: the project branch
  carries a control that opens the draft dialog directly above the one that
  creates the project, and both wanted to be called the same thing. The opener
  makes nothing, so it does not get the word that means "make it"
- **`Delete` is the only word for destroying.** `Trash`, `Ignore` and `Throw
  the request away` were one act wearing three coats — all three post to the
  same branch. What the completion request's answer deletes is the request,
  which is the only thing on that screen the reader could mean: the item is
  named above it and stays open, and the screen says so (see "A completion
  request asks one question")
- **`Cancel` is the way out even where nothing is being edited.** A completed
  item opens read-only (see "Reading a completed item") and its only other
  control lifts the freeze, so there is no edit for `Cancel` to abandon. It
  still says `Cancel`, because the alternative is one screen in the app where
  leaving is called something else — which is the thing this section exists to
  stop
- **screens keep their own names.** A dialog titled "Add an action", a trail
  reading "… / Create project", a page headed "New schedule": these say where
  you are, not what a control does. Collapsing them to the control's one word
  would cost the reader the only line on the screen that says what it is for
- **the key bar follows the button.** Where a bar label named a renamed act it
  was renamed with it, keeping the bar's lowercase (see "The keys"). The bar
  and the button must never call the same press two things
- **which is why `esc` is not labelled per screen.** The bar takes its word
  from one fallback in `app.js` — `dataset.cancelLabel || "cancel"` — and no
  screen sets the attribute, so leaving is spelled in exactly one place and
  eleven screens cannot drift from it. The six that did set it were how this
  rule got broken the first time: the rename reached their buttons and not
  their attributes, and each screen then answered `esc` with a word its own
  button no longer used. A per-screen label is only worth writing where the
  press genuinely does something else — and so far none does

## Create buttons

One rule, applied wherever something is made:

- **a create button whose prerequisites are unmet is disabled, never hidden.**
  It still says that creating is what happens here and where the control is;
  hiding it moves everything below and leaves no sign the thing is possible.
  Disabled is not a control lying about what it will do — it is one saying
  "not yet", which is true and useful
- **which is why a control that can never work is absent instead.** Disabled
  means *not yet*, so it is only honest where filling something in would make
  the control work. Where the answer is *never* — removing a built-in name (see
  "The remembered lists") — the control is not drawn at all, because a dim one
  would promise a state that does not exist
- **the prerequisites are the form's own `required` fields**, so the rule needs
  no per-screen list and cannot drift from what the server will accept. A scope
  with no required fields is never gated
- **it applies to dialogs as well as forms.** A `<dialog>` is a scope like a
  form is; the button it gates is its submit button, or its primary one
- **the key bar reads the same state.** When the button can be pressed it
  is offered by its own letter, read off the button like any other declared
  key — or, in a dialog, as `↵` with the button's own words; when it cannot
  be pressed the bar says what is still
  blank, named from the field's label — *needs title and definition of done* —
  so the bar and the button never disagree and neither has to be re-checked
  against the other

### A refused post is never silent

- **htmx does not swap a 4xx, so a plain 400 shows nothing at all.** The body
  is boosted: a form posts over XHR and the page never navigates, so a handler
  answering with `httpError` leaves the screen exactly as it was. This was the
  bug — `9-23 9 2026` typed into a schedule's "When" is not a rule the app can
  read, and pressing Create looked like a dead button. The `required` gate
  above cannot catch this kind of refusal: the field was filled, and it was the
  syntax that was wrong
- **so a screen whose field can be typed wrong renders itself back.** The two
  schedule forms answer a refusal with the form again, 200: the reason in the
  page's error banner, every box still holding what was typed, and nothing
  written — an edited schedule's heading goes on reading the rule it still has.
  It is the processing screen's bounce in a second place, and the same
  non-answer as leaving the screen
- **every other refusal falls to a net in the keyboard layer.** An
  `htmx:responseError` listener puts the first line of the server's own message
  in an error banner at the top of the pane. It invents no wording and decides
  nothing, which is what keeps it inside what a script here may do; what it
  buys is that no press can ever mean nothing again. It is a net and not a
  design: a screen that refuses on purpose still owes the form back, because a
  banner over an unchanged screen says less than a form that came back with the
  reason written above it
- **a project's page bounces too, and it has the most to lose by not.** The
  actions written into its list live in the form until Save is taken, so an
  error page would throw away work that was nowhere else. `projectUpdate`
  answers a refusal with `bounceProject`: the project's page again, 200, the
  reason in the same `.ask` paragraph the processing screen uses, every box
  holding what was posted and every row still in the list. `projectPageData`
  grew a `Fields` for it — the template reads the project's three boxes off
  that and never off the saved project, so there is one path through the
  template and the bounce is not a second rendering of the same screen
- **a refused Delete or Done on that page comes back the same way.** Deleting a
  project that still has open actions, or completing one with no DOD, is
  answered by `projectVerb` with the project's page, 200, and the reason in
  that `.ask` paragraph. The net above never saw these: the delete key calls
  the form's native `submit()`, which goes past htmx, so the plain 400 became
  the whole screen — one unstyled line of text with nothing on it but the
  browser's own back. Rendered server-side rather than by teaching the key to
  post through htmx, because a refusal that depends on which way the form was
  sent is the same bug waiting for the next caller. The page comes back as
  saved, not as typed: these two forms post only where to go afterwards, so
  there is nothing typed to carry

## Unsaved work

A screen that is being written on says so, and will not be left without the
question being asked (design.md, "A screen with unsaved work on it says so, and
asks before it is left."). Both halves read one fact, and it is computed and
never stored.

- **dirty is `formDirty`, and it compares values.** Every box against its own
  `defaultValue`, which is what the server sent — the same comparison the Save
  gate already made, now the whole answer rather than half of one. Nothing
  records that a key was pressed, so a word typed and deleted again leaves the
  screen clean
- **a screen that creates says `data-dirty-new` and answers yes without
  comparing.** There is nothing behind it to be the same as. `data-dirty-save`
  is the other half and is what the editing screens already carried, so the two
  attributes are also the list of forms the guard watches — a filter line being
  typed into is not unsaved work and must not stop a press
- **the plan's rows are compared as a list, not field by field.** Two reasons
  the boxes' own comparison cannot answer for them. Their order is part of what
  the form says, so a row moved or removed is a change no single field differs
  over; and a hidden input's value *is* its default — the two are one attribute
  in the browser — so a row the dialog wrote looks untouched to the field test
  however much was typed into it. `draftShape` reads the list as text and
  `rememberDrafts` keeps what the server drew, on every settle
- **the mark is a class on `#titlebar`, and on `.pane` when there is no title
  bar.** Processing opens in zen mode, so the screen a project is created on is
  exactly the one with no chrome to wear this — and a panel is a thing shown,
  never a thing state disappears with (see "Panels"). The title bar gets the
  select wash with the accent down its leading edge; the pane gets the accent
  as a line along its top and nothing else
- **every way out goes through `goTo`.** The `b` key, a bar entry that is a
  link, a row opened with `enter` or a double click, the `g` chords, and every
  anchor on the page — the last caught in the capture phase, because hx-boost
  is listening for the same click and would have the answer on its way before
  the question could be put. One function, so there is no route out that
  forgets to ask
- **the question is `#leave-dialog`, in the layout.** Two buttons and no prose:
  what is at stake is marked in the boxes behind it, which is where it would be
  lost. The keeping button *is* the screen's own — it takes its words from
  `makeButton(form)` and presses it — so it says Save, Create or Promote
  without being told, and is disabled exactly when that button is, which is how
  a create screen with an empty required box offers only the losing answer
- **where the press was going is written into the form's `back` field** before
  it is submitted, when the form has one. Saving on the way to Today lands on
  Today; a form with no such field — the processing screens — goes where it
  always goes, which is on with the run
- **`leaving` stands the guard down** for the navigation the page itself
  started, and is set by `goTo`, by both answers in the dialog and by any
  submit. `beforeunload` reads it: a reload or a tab closing is the one way out
  the app cannot draw a dialog over, so all it does there is let the browser
  ask its own question
- **both buttons are a key, and the dialog owns both outright.** `↵` presses
  the keeping one when it is pressable, `esc` the discarding one; `onkeydown`
  stops each from reaching the page underneath, and the `esc` branch calls
  `preventDefault` as well, because a dialog's own cancel would otherwise
  close it before the handler could decide what closing means. Without this
  the app's one interruption was also the one place the keyboard stopped:
  reachable by mouse or by tab and by nothing else
- **the backdrop is how you stay.** `esc` used to be that answer and is now
  the other one, so a click that lands outside the box closes the question and
  leaves the screen standing. The test is the dialog's own rectangle rather
  than the element clicked, since `#leave-dialog` has padding and a click on
  it answers to the dialog. A modal whose every answer navigates is a trap;
  this is the one route back that costs nothing to leave unadvertised, because
  wanting it is the rare case (keys.md, "Leaving a screen")
- **the bar says the two answers while the question is up.** `keybarGroups`
  answers for `#leave-dialog` before anything else, since it is asked over
  whatever else is on the screen; the keeping entry reads its words off the
  button, so the bar says `↵ create` on a create screen and `↵ save` on one
  that saves, from the same place the button gets them
- **this replaced the second `b`.** Leaving a dirty screen used to cost two
  presses: the first marked the changed boxes and turned the bar's entry into
  `b discard`, the second went. The marking survives — it is the dialog's
  evidence now, put up when the question opens and taken down with it — and the
  arming does not. One thing doing the job, and the thing it does is offer the
  press you would otherwise have had to remember (keys.md, "Leaving a screen")

## The remembered lists

The Settings page is where a name is learned and unlearned. All three lists are
shown as clouds rather than rows: a vocabulary is read as a set, and a set of
short names in a column wastes a screen saying nothing.

- **three clouds and nothing else.** No headings — a chip starting with `#` or
  `@` says which list it is on better than a word over it would, and the third
  cloud is the one whose chips start with neither, which is exactly what a verb
  looks like in a title (design.md, "Verbs") — and a gap between them so they
  read as three. The paragraphs that explained the lists moved to the `?` panel
  (see "View help"), and the two add forms are gone: a name is created from the
  filter line, below
- **the verb cloud writes its own delete control** instead of taking the
  `namedelete` partial. That partial disables itself on a name in use, and the
  verbs mean the opposite: the count beside a verb says how many actions open
  with it, which is how a seeded word is told from one of yours, and it never
  says whether the word may go. `app.RemoveVerb` carries the same reasoning in
  the domain, where it is the rule rather than the drawing of it
- **the filter line is the view's `filterbar`, in mode `filter-names`.** The
  server narrows with `app.NarrowNames`, which is design.md's "Filtering the
  remembered lists" as code, and the count is names and parameters on screen
  out of all of them. The line is kept in state under `filters:settings` like
  any view's filter set, but as the line itself: there is no `Filters` for a
  list of names to parse into, and the address also carries `err` and `made`,
  which say what just happened rather than what is being looked at. The page
  sets the line as the name filter only so the bar opens on a filtered visit,
  which is the one thing the partial reads it for
- **the line never asks about a name.** `filter-names` makes `problemsIn`
  answer nothing, so there is no unknown-name dialog here: on every other line
  an unknown name is a question, and on this one it is the name being created
- **Create is a form under the bar holding the line as it stands**, posted to
  `/settings/create`, and shown only while the typed line is one `#name` or
  `@name` that is on neither list, or one bare word that is not already a verb.
  The button names the list when the word does not: `Create #bike` needs no
  help and `Create verb call` does, since a bare word on its own could be
  anything. The page knows the lists from `data-names`,
  every name as the line writes it whatever the filter hides, compared without
  case — `#Car` beside `#car` is not offered. It follows the typing rather than
  the applied line, so `#bike` does not have to be applied first to find out
  it matches nothing; `c` presses it once the box is left, and the button is
  disabled as well as hidden while there is nothing to create, since a declared
  key presses whatever carries it. Whether `@shop(Lidl)` has a context to go under
  the page cannot tell, and the server's refusal says so on the page it
  redirects back to
- **`app.CreateName` takes the notation**, not a kind and a name, since the
  sigil is the only thing on the screen that says which list is meant — and the
  absence of one is a third thing it says, which is why a bare word reaches
  `AddVerb` from here rather than needing a control of its own. The refusals it
  adds to `AddTag` / `AddContext` / `AddVerb` are the ones only this path
  meets: a tag with a parameter, a case variant of a name or a parameter
  already there, and a parameter under a context that does not exist. The meta line's create in the unknown-name dialog still goes through
  `/settings/{kind}/add`, which learns a context with its parameter in one go —
  there the context was typed deliberately too
- **the screen comes back filtered by what was created**, `?f=1&q=…&made=…`,
  and the chip `made` names is marked `data-kb-arrive` and selected on arrival
  when nothing else claimed the cursor — so the key after creating it is
  already about the new name. Only after a create: a chip selected just
  because the line matched it would put `⌫` one keystroke from a mistaken
  delete every time a filter was applied
- **every chip is a row, and so is every parameter.** `data-kb-row` on both,
  so `j` / `k` walk them in reading order, a context's parameters straight
  after it. The selection is drawn on the chip. The delete control is the
  row's `form.kb-delete`, read with `:scope >` because a context's chip holds
  its parameters' chips and their deletes are not its own. `⌫` submits it and
  hands the selection on by position, as `c` does; the bar offers it only
  where the button is enabled, so a name in use and a built-in never show it

- **every name carries its count**, built-in ones included. The count comes
  from wherever the name actually lives, which for a built-in is a column
  rather than the tag table — `#short` counts actions whose duration is short,
  `#focus` those that need quiet. design.md says why that is worth showing
  rather than merely possible
- **built-in names are drawn differently and never removable**: dashed outline,
  muted, with the reason on the control. They are fields wearing a name
- **a name in use keeps its remove control, disabled; a built-in has none at
  all.** The two are different answers and are drawn differently: *not yet*,
  which the dim control explains — still carried by 3 items — and *never*,
  which no control says better than a dim one, since a dim one implies a state
  in which it would work. The dashed outline is what marks a built-in; the
  absent control is what stops you looking for the way to remove it
- **the server refuses independently.** A disabled button is a hint; the domain
  checks both conditions itself. This mattered: a structural name is carried by
  no row in `item_tags`, so the in-use check alone would have passed it and the
  delete would have quietly done nothing at all

## Interface density

The first working version rendered every view's filter controls open, all the time, on every page — which meant scanning past a wall of checkboxes and selects to find the list itself. The fix is progressive disclosure on the filter controls, not on the item rows.

- **the fix was not a collapsed panel but no panel**, which took two goes to
  see. The first plan was to fold each view's controls away behind `/` and
  leave them otherwise unchanged; the second replaced them on the Next view
  with a line you type (see below). The open question the collapse left — how
  a view says it is filtered while its controls are folded away — is answered
  by the line rather than worked around: the bar carries the count, and a
  filtered view cannot have its bar closed (design.md, "The filter line")

### The Next view's controls are a line, not a panel

The panel of checkboxes and selects that this section is about was widest on
the one screen the app is actually used from, and it sat between the nav and
the list on every visit. What replaced it is a line you type, summoned by a
key and gone otherwise — the progressive disclosure this section argues for,
taken as far as it goes: not a collapsed panel but no panel at all. See "Token
boxes" for how it is built, and design.md, "The filter line" for why.

- **the Archive was the last view with a panel**, open on every visit, and
  took the line the way the Scheduler did: `{{template "filterbar" .}}` in
  place of the form, and `Shown`, `Total`, `Query` and `FilterMode` in its
  handler. Its mode is `filter-completed`. What only the panel used went with
  it — the `/` key, `data-autosubmit`, the page's tag cloud (`TagCloud`,
  `TagsInUse`, the `has` template function) and the `filterloud` banner,
  since the bar's count is what says a view is filtered now. Nothing left in
  the app filters any other way
- **the Scheduler was the cheap half of that**, and went the way the partial
  promised: `{{template "filterbar" .}}` in place of the old form, four lines
  in its handler for `Shown`, `Total`, `Query` and `FilterMode`. It takes
  `filter-name`, the mode Someday used at the time — which is what turned that
  mode's refusal from "these are raw captures with nothing on them yet" into
  something true of both boxes, since a schedule is not a capture but carries
  no names either. Someday has since moved to `filter-tags`, its items having
  grown one kind of name to narrow by (design.md, "Filtering by tag"), and
  `filter-name` is the Scheduler's alone — the wording it was widened into is
  still the right one, and is now simply the truth about schedules
- **an item row keeps its full information** — title, context, duration, tags,
  due date, project, focus, snoozed/waiting state — shown inline, all at once.
  This was considered and deliberately kept as-is: density on a row is not the
  clutter problem, a permanently-open control panel above the list was
- **open question, not yet decided:** the per-row controls (the
  complete-checkbox, the today pick-dot) were also flagged as clutter, present
  on every row whether or not it is about to be used. No direction chosen yet
  — noted here so it is not lost

### What the Next view leaves out, it leaves out in the query

- **the filter lives in `NextActions`, not in the handler or the template.**
  The view, the nav badge and the read API's `next` all read that one
  function, so filtering any further out would leave a count disagreeing with
  the list it counts — which is the disagreement design.md, "Next actions"
  exists to prevent. It tests with `Action.IsSnoozed`, the same one the row
  styling uses, so "snoozed" keeps a single definition
- **the same function drops the actions that are not their project's next one**,
  by the same argument: one place decides what the view is, so the badge cannot
  count rows the list does not draw. It cannot be a WHERE clause — what a next
  action is is a pointing where that still stands and a walk of the plan's tree
  where it does not (see `Project.NextAction`) — so `nextActionIDs` derives one
  id per active project and the query filters against that map. A standalone
  action skips the test: there is no plan for it to be at the front of
- **that map costs a read of every active project and its actions**, which is
  the honest price of the answer being derived rather than stored, and is
  nothing at this size. What it buys is that a snooze running out needs no
  write anywhere: the morning an action wakes up, its project has a next action
  again because the question was asked that morning
- **the weekly review calls `NextActionsWithSnoozed` instead**, which is now the
  whole pool rather than the same query with one filter lifted: every open
  action that is yours, snoozed or not, at the front of its plan or behind it.
  Step 5 has to walk the snoozed ones — their date is one of the claims being
  checked (design.md, "Weekly review") — and it has to walk the ones further
  down a plan, which are in no view that is worked from and would otherwise be
  read again by nobody. The step's count was never built on the view's query:
  `ReviewCounts` is its own SQL over the same pool, so the count and the list
  still agree
- **nothing else moved.** The stalled project check has its own opinion, and it
  is now plainly a different one (design.md: a snoozed action is work in hand
  and is not what is next), Tasks and the project page still list them, and the
  `zzz until` badge and the dimmed row stay exactly as they are for every view
  that still shows one

### A field's name sits beside its box, not above it

`.stack label` used to be a column: the name on one line, the box on the next.
An action's page has four of them, so a fifth of that screen's height was four
lines carrying one word each, read for the hundredth time by the person who
chose the words. The name now sits in a right-aligned gutter to the left of its
box — `label.gutter`, with the word in a `.lb` span — which took the page from
429 px of content to 341 px with every field, every name and the reading order
untouched. See `research/action-page-study.html` for the five layouts this was
measured against, and for the ledger of where the height actually goes.

- **the gutter is one width for the whole app**, 7.5rem, rather than sized per
  form. A project, one of its actions and the screen that writes a new one are
  three screens read one after another, and a per-form width would give each of
  them a different indent — it would also tie that indent to which fields a form
  happens to have, so adding one could move every box on the screen. 7.5rem is
  what the longest field name in the app needs — "Definition of done" — so no
  name wraps anywhere and every box everywhere starts in the same place
- **the stack keeps its 34rem**, so the trade is 7.5rem of box width for four
  lines of height. It is the same trade the rail makes and it is made for the
  same reason: height is the axis these screens are short of ("Screen layout")
- **the name had to become an element.** Flex cannot size a bare text node, so
  `<label>Title <input>` could not put "Title" in a gutter however the label
  was laid out. It is a `<span class="lb">` now — which is also what the create
  gate reads the field's name off, so the bar still says "needs a definition of
  done" in the screen's own words (see "Create buttons"). `missing` in `app.js`
  takes the span where there is one and the leading text node where there is
  not, because the forms below have not moved
- **it reaches every screen that writes an action or a project**, because both
  are written through one partial each and both partials moved: the action's
  page, the project's page, the screen a project adds an action on, both
  branches of the processing screen, promoting, and the two dialogs — the
  add-action dialog and the new-project dialog, whose two fields are the one
  hand-written copy of `projectfields` in the app
- **the schedule forms still stack their names.** They are neither an action
  nor a project, so they were outside what this change was for; their names all
  fit the same 7.5rem, so joining them is one class each whenever that is
  wanted. **The someday item joined**, and it joined because it stopped being a
  form of its own: its fields are a partial now, shared with a processing stage
  that sits beside the action and project forms, and three screens read one
  after another cannot each indent their boxes differently. **The reference item
  was built into it**, having never been a form of its own at all
- **nothing about the fields moved** — not which they are, not their order, not
  their validation, not what they mean. This is presentation, so design.md says
  nothing new about it

### A box is as wide as the form, and as tall as what is in it

Two things the gutter left behind, and one it did not.

- **a form is 48rem.** It was 34rem, chosen for the layout where each name sat
  on a line of its own — so when the names moved into a 7.5rem gutter, that
  width came off the boxes rather than off the page, leaving them a third
  narrower than the column they sit in has room for. `--form-width` is the one
  number, beside `--main-pad-top`, because a form is one shape wherever it is
  written. The processing screen still clamps to its own 40rem column, which
  is sized for reading one captured sentence and is not this decision's to
  spend (see `research/process-subject-study.html`)
- **every control in a gutter label is a flex item, and none carries a width of
  its own.** `flex: 1 1 auto; min-width: 0` on the plain boxes, the textareas
  and the meta line's wrapper: the label sizes them, so every field on a screen
  is the same width and a cap on one box could only make that one narrower than
  the rest. The project picker used to carry `max-width: 34rem` from before the
  gutter, and lost it for exactly this reason.

  That declaration then hung off `.picker` — the last selector of the list, and
  the combobox the project box replaced. Deleting the picker deleted the width
  with it, and the orphaned list ran on into the next rule, so Title,
  Definition of done and every description box opened default-width in the
  muted, smaller type meant for a completed item's read-only fields. The
  declaration sits on `.fbox` now, which nothing is about to delete; the
  lesson is that a shared rule must not hang off the one selector in its list
  that names a control
- **a note box opens at one line and grows as it is written in.** Every
  textarea opened at a fixed several rows, which is the wrong height twice: a
  hole under the many actions that carry no note, and still too small for the
  few that carry a real one. `rows="1"` with `data-grow` is the honest starting
  size — the same height as the title box above it — and `growBox` in `app.js`
  sets the height from the content on every input
- **the height is read off the content, not counted in newlines.** A line that
  wrapped grows the box exactly as a line that was typed does, which is what
  the eye means by "another line" whichever way it arrived. It shrinks back the
  same way, because the height is set to `auto` before it is measured —
  otherwise `scrollHeight` can only ever report the height the box already has
- **no resize handle and no scrollbar.** The height is not a thing to set any
  more, and the box never holds more than it shows
- **a dialog's boxes are grown again when it opens.** A closed `<dialog>`
  measures zero, so growing at page load would set its boxes to nothing at all;
  the two dialogs that fill their fields by hand call `growAll(dlg)` right
  after `showModal`, which is also where a draft being edited gets its note
  sized to what is in it
- **the someday item's idea box grows like every other note box now.** It
  opened at a fixed three rows while it was a form of its own — the same line
  the gutter drew — which was the wrong height twice for the same reason every
  other fixed box was: a hole under the one-line ideas, too small for the few
  that run long. `rows="1"` with `data-grow` is the honest starting size, and
  it is what the shared partial gives both screens that write an idea — and
  what `referencefields` gives the two that write material, where a long box is
  the ordinary case rather than the rare one: material is what a capture's body
  usually was

## Token boxes

The filter line and the three meta lines are one control (`tokenbox` in
`_layout.html`): a line of `@names` and `#names`, completed as it is typed and
marked where the app does not know one. design.md, "The filter line" asks for
the first and "Writing an action" for the second, and they are the same
question asked twice — so they are the same box, and `data-tokenbox` says
which notation this one accepts.

- **one mode per line, one table.** `BOX_RULES` in `app.js` says how many
  contexts a line may name, which `#names` stand for fields here, which date notations are
  allowed, and whether a word that is not notation is a problem: the filter
  line matches titles by its leftover words, a meta line refuses them
  (design.md, "Writing an action"). Everything else in that section of the file
  does not know which box it is looking at
- **the remembered lists ride on the pane**, `data-contexts` and `data-tags`,
  filled by `newPage` for every page. They used to sit on the filter form,
  which was enough while one screen had a box; a meta line is on five screens
  and two dialogs. Two short lists on every render is cheaper than an endpoint
  and a round trip per keystroke — the argument the project picker already made
- **the filter bar is still a partial of its own** (`filterbar`), because it is
  more than the box: the count belongs to it. Adding the line to
  another view is one `{{template "filterbar" .}}`, once that view's handler
  fills in the same fields — `Shown`, `Total`, `Query` and `FilterMode`. The
  Projects view was the first to take it that way, and it took three lines
- **a view says which notation its line may use**, `page.FilterMode`, because
  the filters a view offers are not the same everywhere. Next actions asks
  "what can I do now" and takes the lot; Projects, Tasks and Waiting for
  filter by tag and by name and by nothing else (design.md gives each view its
  subset), so `@home` on those three is a question rather than a token quietly
  ignored. The server keeps its old rule — each view applies the subset it
  offers, whether the filters arrived as a line or as parameters — and the box
  is what says so out loud
- **a `key:value` notation says what its value may be**, per mode: one small
  object per key saying whether an ISO date is allowed, whether a count of days
  is, and which words are — `WHEN_DUE`, `WHEN_SNOOZE`, `WHEN_WINDOW` and
  `WHEN_DONE`.
  `due:thisweek` is a word rather than a date because the question is what is
  coming at me and the answer moves with the day — and `snooze:` is recognised
  on a filter line only so that it can be refused, rather than silently matched
  as a word by the name filter. The two meta-line lists differ by one word:
  `WHEN_SNOOZE` is marked `ahead`, which is what turns `snooze:today` into its
  own refusal ("names today, which is not a snooze") instead of the generic
  unreadable-date one. The browser does not resolve any of these — it has no
  business knowing which day the app is on — so it checks the shape and lets
  the server say what date the word came to
- **`completed:` is read by one function, `CompletedRange` in `query.go`**,
  which turns a value into the first and last day it covers. `ParseQuery`
  asks it whether a value is readable and `Archive` asks it which days to
  keep, so the line and the list cannot disagree about what `3months` means.
  The browser's `WHEN_DONE` knows only the shape — a date, one of the words,
  or `PERIODS_OK` — for the same reason it does not resolve `due:friday`: it
  has no business knowing which day the app is on. Two things differ from
  the other date keys. The value is read in any case and written back
  lowercased, because `Monday` is how a day is written in prose and the codec
  already normalises everything else it writes back. And a number completes
  to `3weeks`, `3months` and `3years` rather than `3days`, a count of days
  being the rolling window this filter deliberately does not have
- **a `snooze:` also completes the actions it may name**, after the dates
  rather than among them: a date is what a snooze usually is and the list is
  read from the top, so the actions are last because they are the longer
  answer, not the rarer one. Four things had to be settled to make that work,
  and each is a rule the dates did not need:

  - **the list hangs on the box, not on the pane.** The remembered names are
    the same on every screen and ride on `.pane` because any page may hold a
    box; what a `snooze:` may name depends on which project's action *this*
    box is writing. So `data-siblings` is an attribute of the input, filled by
    `siblingsJSON` in `ui.go` from the same `app.Siblings` the parser resolves
    against — one answer to "what may this name", read by both. JSON rather
    than the space-separated form the other lists use, because a title has
    spaces in it and an id is a second field.
  - **it carries the ids as well as the titles**, for the one decision a title
    cannot settle: two open actions may share a name, and completing to
    `snooze:(…)` would then write a line the server refuses as ambiguous.
    Knowing the ids, the box writes `snooze:#42` for exactly those — and the
    row still reads the title with the id after it, because two rows saying
    `snooze:#1` and `snooze:#2` are a choice between two things you cannot
    tell apart, which is the ambiguity moved rather than answered.
  - **the two halves are capped separately.** Nine rows of dates as before,
    six of actions. Sharing one cap meant a bare `snooze:` spent every row on
    dates and showed a single action, which is the list not being there at all
    on the keystroke most likely to open it. The panel grew from 14rem to
    19rem for the same reason: 14 fitted the eight date words exactly, so the
    actions sat below the fold.
  - **an open bracket is a token being typed.** `snooze:(buy the fr` needs its
    own typing regex, every other half-typed value being one word, and it
    needs the marks suppressed from the bracket to the caret: until it is
    closed the line honestly reads as an unreadable date followed by loose
    prose, and would be underlined three or four times while you spell one
    action's name. The marks come back when the bracket closes, which is also
    when the line means anything.

  What this does *not* reach is the processing screen, whose project is chosen
  on the screen itself: the siblings are not known until it has been, and the
  notation still works if typed. The screens where a plan is actually ordered
  are an action's own page and the project's add-action screen, and those are
  the two that carry the list.

- **a value that stopped being a window is dropped, not kept.**
  `parseFilters` clears a `completed` it cannot read, which is what a filter
  set remembered from before this saying `lastweek` arrives as. Kept, it would
  match nothing — `matchCompleted` refuses what it cannot read rather than
  matching everything — and come back into the box as a filter that empties
  the view for no visible reason
- **a box may put a problem in its own words.** "A project has no context" and
  "this view filters by tag and by name" are the same refusal with different
  reasons behind it, and the reason is the useful half. `BOX_SAYS` overrides
  the general wording per mode, and falls back to it for everything else

- **the line is parsed in Go** — `internal/app/query.go`, `ParseQuery` — and
  the filter set is what the server keeps. The box is a codec, the same way the
  meta line is a codec for an action's columns (see `tokens.go`): the line is
  read into `Filters` on apply and written back out of them on render, so what
  the box shows is what the app is actually filtering by rather than what was
  last typed. That is also why the applied line comes back in one fixed order —
  it is not the text you sent, it is your filter set spelled out
- **the same rules are stated twice, on purpose.** The browser has to know
  which names are unknown before it submits, or it could not ask about them,
  so `problemsIn` in `app.js` repeats the three refusals `ParseQuery` makes: a
  name on no remembered list, a second `@context`, and a `key:` the line does
  not take. The Go side is the one that decides; the JS side
  only asks. The duplication is small and the alternative — a round trip per
  keystroke to find out whether a word is a name — is the thing the project
  picker was rebuilt to avoid (see "Stage two")
- **`q` beats the discrete parameters.** `/next?q=@home #car` and
  `/next?context=home&tag=car` mean the same thing; given both, the line wins
  and the rest are ignored, because two ways to ask one question need a rule
  and "the newer, more specific one" is the only one worth remembering. Sort
  and order are outside the line and are read either way. The read API gets
  the same parameter for free, since both share `parseFilters`
- **the box is monospace**, both layers of it. What is typed into it is
  notation rather than prose, and a wavy line under three characters wants
  them to be where they look like they are
- **the line is one input with a mirror behind it.** A `contenteditable`
  would have given styled text directly and taken the caret, the undo stack
  and paste behaviour with it; instead the input keeps all of that and a
  `.fmirror` behind it holds the same text with the bad tokens wrapped, its own
  text transparent so only the wavy underline shows. The two must agree on
  every property that moves a glyph, so font, padding and border are set on
  both in one rule, and the mirror's `scrollLeft` follows the input's
- **completion is built from the page**, off `data-contexts` and `data-tags`
  on the form. The remembered lists are a few dozen short words, so a round
  trip per keystroke would be slower than the typing — the same argument the
  project picker makes. It offers what the app *knows*, not what this view
  happens to hold: the box's job is to help you write a name it will accept,
  and a filter that matches nothing says so immediately in the count
- **a date key completes like a name does.** `due:` and `snooze:` open the same
  list, offering the words that key takes — the two differ by `today`, and a
  filter's `due:` offers its windows instead. A date word is exactly as hard to
  remember as a context is, and the panel it is written down in is folded away
  behind `?`, so the box says the list rather than making you go and read it.
  A half-typed key is a token like any other to `typingToken`; its sigil is
  `due:` rather than one character, which is the only thing `takeSuggest` and
  the list would have had to care about, and neither does. Typing a number
  offers `3days`, since the unit is all that is left to say — and not on a
  snooze when the number is zero, because that is the one count a snooze
  refuses. The list holds nine rather than eight now, because the date list is
  nine long and cutting Sunday off the end costs more than one more row
- **`↓`/`↑` move, `↵` or `tab` takes, `esc` closes the list**, and `esc` never
  closes the box — that is `f`, and it would take the filters with it.
  One unwind at a time, the way the project picker's `esc` behaves
- **`esc` leaves the box and `j` then finds the first row.** Two chords,
  `ctrl-j` and `ctrl-k`, used to do both at once from inside the line; they
  went with every other chord (keys.md, "The two modes"). Not the arrows
  instead: `↓` already opens the completion list, and taking it would cost the
  box its suggestions
- **`esc` in the list goes back to the line**, while the bar is up: it drops
  the selection, as `esc` in a list always did, and puts the caret at the end
  of the line. It is the way back from the list, and the same one step out that
  `esc` in the box already is, so `esc` means "out a level" on both sides of
  the bar. With the bar down it only drops the selection, since there is no
  line to go back to; and no filtered view has a `data-cancel`, so there was
  no other meaning for the key to take the place of. Dropping the selection
  still hands the background refresh back its turn — the box being focused
  holds it instead, for as long as the typing does
- **`f`, for filter and for find.** It was `ctrl-f`, the key every other
  program uses for finding things, and what this app has to find is its own
  list rather than the page; the letter stayed when the chord went.
  Pressed again it closes the box and clears the filters in one act, which is
  design.md's rule that a view cannot be quietly narrowed by a box that is not
  on the screen. Nothing to clear is no round trip; a filter set to clear is
  the same `?f=1` reset the old panels used
- **whether the box is open is kept in the browser**, in `sessionStorage`
  keyed by view, and a view that is filtered opens with the box up whatever
  that says. Openness decides nothing and stores nothing — the filters are the
  state, and they are the server's — which is the same test the selection
  handover had to pass (see "Keyboard")
- **the list follows the typing, and the server still does the filtering.**
  150 ms after the last change the page asks for itself with the line —
  exactly the `?f=1&q=` request Apply used to submit, so the filter set is
  saved as it always was — and puts the new `main` around the bar rather than
  replacing the bar, which is where the caret is. A response to a line that
  has since been typed past is dropped by sequence number. The page takes the
  whole view back rather than a fragment for the same reason the background
  refresh does: an endpoint per view would have to be kept in step with it
- **what is sent is the line as far as it can be read** (`readableLine`):
  every problem `problemsIn` finds is taken out, and so are the pieces that
  are not a token until the next key — a bare `@`, a `due:` with nothing
  after it, a parameter whose bracket is still open. `@ho` therefore leaves
  the list as it was, and `@home` narrows it. What was sent is kept on the bar
  (`data-sent`), so a keystroke that leaves the readable line unchanged —
  typing the rest of an unknown name — asks nothing
- **three things follow the line besides the list**: the input's
  `defaultValue`, which is how closing the bar knows there is something to
  clear; the address, with `replaceState`, so a reload finds the same line;
  and the background refresh's `hx-get`, re-processed with `htmx.process`
  (htmx 2 re-binds an element whose attributes changed). Without the last one
  the next idle tick would ask for the old line and save it back
- **the question about an unknown name waits for Enter or for leaving the
  box.** Leaving is read a tick after `focusout`, so the focus has landed: a
  dialog opening over the box, the window losing focus and the bar being
  closed are not leaving the line. Closing hides the bar before navigating
  for that reason. The bar offers `↵` only while there is something to ask
  about, and names it
- **the unknown-name dialog is filled in by the key layer**, one problem at a
  time, and every route out of it ends in the same apply. Near names are plain
  edit distance over the remembered list, at most three and only close ones:
  what it is up against is a typo, and a longer list would just be the
  remembered list again
- **its answers are a list, moved through with `j`/`k` and taken with `↵`**,
  and each one also has a letter of its own — `1`–`3` for the near names, `r`
  to take the token out, `n` to create it. Both, because they are answers to
  different questions: the letters are for when you already know which one you
  want, and `j`/`k` are for reading them first. It is the same pair a row in
  any list offers (see "Keyboard"), and it costs nothing to offer here since
  nothing is being typed while the dialog is up
- **a dialog's rows are the only rows while it is open**, which is what lets
  `j`/`k` work in it at all: `rows()` and `selected()` are scoped the way
  declared keys are (`keyLive`), so the list behind the dialog keeps its own
  selection and does not move under it. Marked with the same `data-kb-row` and
  the same `kb-selected` class as a list row, so it looks like what it is
- **creating goes through the Settings endpoint and stays where it is.** One
  place learns a name (see "The remembered lists"), but a meta line is usually
  standing in a form full of unsaved edits, and navigating away to Settings and
  back would throw them away. So it is a `fetch` that says `Accept:
  application/json`, and the same handler answers `204` or `400` instead of a
  redirect; on success the page's own copy of the list is extended and the line
  is re-checked. The write is still the server's — this is the one request in
  the app the browser makes on its own, and it makes it because the alternative
  loses work
- **answering the question resumes what it interrupted.** Enter on the filter
  line and Save are the same press either way: the dialog is opened with what to do next, and
  that runs as soon as the line comes out clean, however many problems were in
  it. Without it, being asked about a name would cost the press that asked
- **every form holding a box is checked on the way out**, in the capture phase
  of `submit` — so a bad meta line is a question rather than the 400 page it
  used to be. The draft-action dialog checks itself, because it is confirmed by
  a button rather than by a submit and there is no submit event to catch
- **the dialog on top wins the keyboard.** The unknown-name dialog can open
  over the draft dialog, so `keyLive` and `rowScope` take the *last* open
  dialog in document order rather than the first: the dialogs that interrupt
  another one live in the layout, after everything a page holds
- **the count is server-rendered**, `Shown` and `Total` on the page, because
  only the server knows how many the view holds unfiltered — it is the same
  extra query the filtered line already made. One number when they are equal
  (design.md, "The filter line"), which is the rule the nav badges and the
  title bar follow for zero, applied to a different pair of numbers

## Item lines

Every list in the app shares one row template, so this is one decision, not a
per-view one.

- **no rule under a row.** The age used to be pinned to the right edge, which
  needed a line under every item to carry the eye across the gap. The age sits
  beside its title now, so the line has nothing left to do, and an inbox of nine
  items stopped looking like a table with nothing in it
- **an inbox row is the item's first line and no more**, and says nothing about
  there being anything after it (design.md, "Inbox item"). A body is the one
  thing an item can carry that no row has ever shown, and showing it would make
  inbox rows several times the height of every other list's — for text that is
  about to be read in full on the processing screen anyway. A link *in* that
  first line is live where it stands; a link in the body is not brought up into
  the row to be shown — see "Links in item text"
- **the age is a chip, not small grey text.** Grey text beside black text still
  parses as a continuation of the title — "call the dentist yesterday" reads as
  a phrase before it reads as two fields. The enclosing shape is what makes it a
  separate field, and it is the shape the app already uses for context, duration
  and tags. The cost, accepted: on a Next actions row the age is a fifth chip,
  the least important of them and the most constant — see
  `research/item-line-study.html` for the four treatments this beat
- **the today-pick opens the row, beside the complete box.** It used to hold the
  right edge — first carried there by the age's `margin-left: auto`, then by its
  own. That put the one mark that answers *is this for today* as far from the
  title as a row can manage, and on a list of short titles it floated alone in
  an empty column with nothing between it and the words. In front of the
  checkbox it reads as what it is: the two things you do to a row, together, and
  a colour that scans straight down the list before any title is read
- **the third mark is `▶`, and only one list has it.** On the rows of a
  project's plan it says which action is the project's next one, and `▷` on a
  row that could be is a `kb-next` form posting `/action/{id}/next` (design.md,
  "Project"). The template takes a `Plan` flag for it, so the mark exists where
  there is a project for it to mean something and nowhere else: every other
  list in the app is an answer to a question, and pressing it there would change
  a project you cannot see from where you are standing. It is a triangle
  because it is the one the plan is played from; the `↑` it replaced sent the
  action up into boxes over the list, which are gone (see "The project's page")
  - **the next action wears it; it is a state there and an offer elsewhere.**
    `▶` in the accent on the one row, and no form behind it, since making the
    next action next has nothing to do. `▷` pale like the unpicked dot on the
    rest, the same filled-and-hollow pair the pick dot is
  - **a row that cannot take it keeps the place and offers nothing.** A snoozed
    row draws `span.tonext.gap`, hidden like the pick dot's gap: the titles stay
    in one column, and the key bar cannot advertise `n` on a row whose form is
    not there. Which is also the whole of how the eligibility rule reaches the
    keyboard — the server draws the mark or it does not, and `canBeNext` is the
    one thing that decides. A completed action is not in the plan's list at all
- **the "Out of time" rows carry no pick at all** — design.md, "Today" says why.
  It is dropped from the row rather than drawn disabled, and `t` goes with it:
  the key bar builds itself from the forms a row actually has, so that row
  simply never offers *today*. The rows in that group therefore start one dot
  narrower than the picked ones below them, which is left as it is — the column
  is missing because that list has no such column, and reserving the gap would
  claim a control is there and unavailable
- **a click selects a row, a double click opens it.** Selection used to be
  reachable only from `j`/`k`, which left the row keys the bar was offering
  unreachable without the keyboard — and on the Inbox, whose rows carry no link
  of their own, a mouse could not touch a row at all. Double click is the
  mouse's `Enter`: it follows the row's `data-href`, which on the Inbox means
  processing that item and elsewhere means opening it
- **controls inside a row keep their own jobs.** A click that lands on the title
  link, the complete checkbox or the today-pick does what that control does and
  does not also move the selection. Anything else in the row — a badge, the age,
  the gaps between them — selects

### Ages are written out, not coded

`3 weeks ago`, not `3w`. The scale, in days:

| Age | Reads |
|---|---|
| 0 | today |
| 1 | yesterday |
| 2–6 | `n` days ago |
| 7–13 | a week ago |
| 14–27 | `n` weeks ago |
| 28–59 | a month ago |
| 60–364 | `n` months ago |
| 365–729 | a year ago |
| 730+ | `n` years ago |

- **a month is 30 days and a year is 365.** Calendar-accurate arithmetic would
  make "2 months ago" cover different spans in different seasons, for no gain on
  a label that is approximate by design
- **two boundaries exist only to close gaps**, and both are easy to reintroduce
  by accident. The `n` days range starts at **2**, because "yesterday" covers
  only day 1. "A month ago" runs to **59** rather than to eight weeks, so it
  ends exactly where "2 months ago" begins. The month count also stops at 11:
  360 days is twelve thirty-day months but not yet a year
- every boundary is pinned in `internal/web/age_test.go`, which is the whole
  reason that file exists

### Ages are hidden by default

The flag design.md, "Views" asks for: ages off until `e` turns them on,
one flag for the whole app.

- **`e`, for elapsed, because `t` is the word and `t` is taken.** A bare `t`
  picks the selected row for today (keys.md, "The map")
- **it is a declared key on a real form**, `data-key="e"` in the layout, so the
  key layer reaches it the way it reaches every other screen key and nothing in
  the JS knows what ages are. The form is hidden: the bar already says
  everything it would have to show
- **the bar's entry says which way the flag is set, not what the key does.**
  `ages shown` / `ages hidden`, in the right-hand group and last in it, which is
  the corner. Right, because the flag belongs to the app and not to the view;
  last, because it is the one entry whose label changes and it must not shift
  the keys beside it when it does. `data-global` on the control is what moves it
  there — the same read-the-page construction, one attribute wider
- **the class sits on the pane, not on `<body>` or `<html>`.** `hx-boost` swaps
  the body's `innerHTML`, so an attribute on either of those would still hold
  whatever it held on the first full load, and the flag would appear to stop
  working the moment you moved between views
- **one CSS rule against `.age` settles every list at once**, the "Archive" and
  the "Audit" included, where the age is closer to the record than to
  decoration. One flag with one meaning beats a flag with a list of exceptions
  nobody can remember, and it is one keypress back
- **a second rule, against `.agetext`, settles the detail pages the same way.**
  The dates written into prose there — `created … · next for …`, `captured 3
  days ago` — used to be left alone, on the argument that you went to that
  screen to look. That argument was wrong twice over: it is not why an action
  is opened (you go there for the title and the meta line, design.md, "Editing
  items"), and it made "ages hidden" a claim with a footnote, which is the one
  thing the bullet above says the flag must never become. Two selectors rather
  than one class on both, because they are two different things wearing the
  same flag: `.age` is a chip beside a title, `.agetext` is a run of words
  inside a sentence, and giving the prose the chip's padding and background
  would put a badge in the middle of a line
- **only the ages go, not the line they sit in.** `.agetext` wraps the dates
  and nothing else, so the crumb still says `Edit someday`, a schedule still
  says `never fired` and `next 2026-09-09`, and a completed action still says
  `completed`. A rule that has never fired is not an age, and the date it fires
  next is the one thing on that line worth coming for
- **it is stored in `app_state` beside the per-view filter sets**, which is
  where this app already keeps remembered screen state, and the toggle writes
  the flip of what is stored rather than a value sent by the page — two presses
  in flight cannot leave the flag saying the opposite of what the last one meant

### The year is the one field that is not cron

`internal/cron` is standard cron's three calendar fields plus a fourth of its
own. design.md, "Schedule" argues for the field; what it costs to have is
here.

- **it is optional, and absent means every year.** Every rule already stored
  parses unchanged and goes on meaning what it meant, which is why the field
  went on the end rather than anywhere it would read better. Quartz puts its
  year last for the same reason
- **the years are a list, not a bitmask.** The other three fields are `uint64`
  bitmasks over values that fit in one; a century does not. Nothing here needs
  the speed — a rule is matched once a day — so the year is a sorted `[]int`
  and the syntax the other fields share is what fills it: `eachValue` walks
  `*`, lists, ranges and steps in one place, and `parseField` is now a
  bitmask-shaped caller of it. Stating the syntax twice was the alternative
- **the search for the next occurrence is bounded by the rule, not by a
  constant.** An open rule gets ~8 years, after which it is impossible rather
  than distant (`31 2 *`). A rule that names its years is searched to the end
  of the last one, so `1 1 * 2035` still finds its day — with the old fixed
  window it would have reported no next fire and the Scheduler would have
  shown nothing beside a rule that is perfectly fine
- **"can it fire again" replaced "is it a one-shot".** `fireSchedules` used to
  ask whether the rule was a single date and whether that date had passed;
  it now asks `nextFire(rule, tomorrow) == ""`, which is the same answer for
  a date and the right one for a rule whose years have run out. The
  one-shot-shaped condition was the general rule wearing the only clothes it
  had at the time. An unparseable rule is still never deleted — that path
  bails out before this — so the only things that go are the ones that
  genuinely have nothing ahead of them

### A rule reads back as a phrase

The Scheduler shows a cron rule in words, `Readable()` in `internal/cron`. It
is the same argument the ages table makes one section up: the stored form is
notation, and a list is read, not decoded.

- **a run reads as a run.** `9-23 9 *` said "the 9th, 10th, 11th, 12th, 13th,
  14th, 15th, 16th, 17th, 18th, 19th, 20th, 21st, 22nd, 23rd of every month in
  September" — fifteen ordinals for a fortnight, which is a badge nobody reads
  to the end of. It now says "the 9th-23rd of September". Two in a row stay a
  list: "the 9th-10th" is longer to read than "the 9th, 10th" and no clearer
- **named months replace "every month" rather than stacking onto it.** The old
  phrasing hung the days off "every month" and then bolted the months on with
  "in", so a rule restricted to September claimed both. The months are where
  the days are hung — "of every month" with none named, "of September" with
  one — and only one of those can be said at a time
- **a rule restricting both day-of-month and day-of-week still shows raw.**
  Those fire on either match (design.md, "Schedule"), and no short phrase says
  that without lying about it. The expression itself is the honest answer, and
  it is the one thing here that is not prose on purpose

### A rule can be written in words

design.md, "Schedule" lists the phrases a "When" takes in place of a cron
expression. They are read by `parsePhrase` in `internal/cron/phrase.go`.

- **a phrase fills in the same `Expr` the fields do.** `cron.Parse` tries the
  phrase first and falls through to the fields, and what either hands back is
  one type. So nothing outside the package changed: `Matches`, `NextAfter`,
  the firing loop and "can it fire again" all work on a phrase without knowing
  one was involved. A second rule type beside `Expr` would have meant a second
  branch at every one of those callers, for rules that are the same rules
- **the stored rule is the typed text, not a translation.** The `rule` column
  holds `workdays`, and the phrase is parsed on every read exactly as a cron
  expression already is. Translating on save was the alternative and it loses
  twice: the form would hand back `* * 1-5` to someone who wrote a word to
  avoid it, and `last day of month` has nothing to be translated into. It also
  means no migration and no new column — a phrase is one more thing the
  existing column may hold
- **the last day of the month is a flag on `Expr`, not a new field value.**
  The day-of-month bitmask holds dates, and "last" is not a date until the
  month is known, so `domLast` is asked of the day being matched: it is the
  last day if tomorrow is the 1st. Quartz spells this `L` in the day-of-month
  field; that was left out deliberately, because it would add a non-standard
  token to the three fields whose whole argument is that they are standard,
  to say something the phrase already says better
- **a phrase carries its own reading.** `Readable()` works from the raw fields,
  which a phrase does not have, so the parser sets the words alongside the
  masks and `Readable()` returns them. The day-of-week and day-of-month ones
  come out in the wording a cron rule gets — `every Monday`, `the 15th of every
  month` — so a list mixing both reads as one list; `workdays` and `weekends`
  stay those words, since "every Monday-Friday" is the decoding the phrase was
  written to skip
- **what is plainly a phrase and wrong is refused as a phrase.** Left to fall
  through, `every funday` reaches the field parser and comes back as "want 3
  or 4 fields", which answers a question nobody asked. So anything starting
  `every` or ending `day of month` is the phrase parser's to refuse, naming the
  word it could not read. Cron fields never contain either, which is what
  makes it safe to decide on them
- **the phrases are also in the `?` panel on both schedule forms**, above the
  cron notation, because that panel is the one place "When" is explained
  (see "View help")

### A firing is what the inbox accepted, not what the loop attempted

`fireSchedules` walks the outstanding occurrences and captures one text per
occurrence; `captureTx` answers with whether the inbox took it. That answer
was thrown away, so a firing whose capture collapsed as a duplicate still
stamped `lastFiredAt` and still wrote a `fired` row to the audit log — a
schedule recording that it had put something somewhere when it had not.

- **`lastFiredAt` is a claim about the inbox, not about the loop.** design.md,
  "Schedule" gives it two jobs: the floor that closes a day the schedule has
  already fired on, and the evidence at review time that a schedule is
  actually working. Stamping it for a capture that collapsed made it lie in
  the second job to do a first one it did not need doing — a schedule firing
  every day into an inbox that never emptied would have carried a fresh
  timestamp the whole time, which is precisely the state it exists to expose
- **the audit log is the same claim, kept.** `EvFired` rows are what "when did
  this last actually reach me" is answered from once the schedule itself is
  gone (it deletes itself when it can fire no more), so a row that stands for
  nothing is worse there than anywhere else
- **the occurrence stays outstanding, and that is free.** Nothing tracks
  instances, so an occurrence not recorded is simply offered again at the next
  day start. The texts that collapsed are identical by definition, so a run of
  outstanding ones produces exactly one item whenever the inbox is next empty
  — the same arithmetic "every missed occurrence fires" already relies on
- **the condition is `fired = fired || accepted`, not the last capture's
  answer.** A run can be part accepted and part collapsed — a suffixed
  schedule catching up across a day whose item is still in the inbox — and one
  item having landed is a firing

## Links in item text

design.md, "Following a link" asks for a link in an item's text to be pressable
wherever that text is shown. `internal/web/links.go` is the whole of it, plus
three template functions and one shared partial.

- **it lives in internal/web and not in internal/app.** The usual rule sends
  anything that reads item text to the domain package — the meta line is parsed
  there because what it says becomes columns. Nothing here becomes anything: no
  field is set, no text is rewritten, the database never sees it, and the
  output is HTML. It is how text is drawn, which is this package's one job
- **what counts as a link is one regexp**, `https://` followed by everything
  that is not whitespace, `<`, `>`, `"` or `'`. Deliberately no `www.` case, no
  bare domain and no `http://` — design.md says why. The excluded characters
  are the ones that would end the attribute or the tag it is about to be
  written into, which is also why a URL containing them was never going to
  survive being written down in the first place
- **the `s` is not optional and there is a test saying so.** `https?://` is
  what the pattern wants to be and what a later hand will "fix" it back to, so
  `TestLinksLeavesPlainHTTPAsWords` pins it: a plain `http://` address renders
  as the characters it is, unlinked and unchanged. It is a policy, not a limit
  of the parser
- **the sentence gets its punctuation back.** A trailing `.`, `,`, `;`, `:`,
  `!`, `?`, `'` or `"` is prose, not URL, and is handed back. A trailing `)`,
  `]` or `}` is handed back only when the text never opened one — otherwise
  `…/wiki/Go_(programming_language)` would lose the half that identifies it
- **`linkify` is the text with its links live**, and the words it shows are the
  URL exactly as written. Nothing is shortened or relabelled inline: the screen
  is showing that text, and a link whose label differs from its destination is
  the one thing a link may never be. It escapes everything around the link
  itself, so it is the only place in the app that hands a template
  `template.HTML`
- **`links` and `linkLabel` are for the two places `linkify` cannot go**: under
  a `textarea`, which holds characters and no markup, and inside a row whose
  title is already an `<a>` to the item's own page. Both get a strip of chips
  instead — `.badge ext`, the same badge vocabulary the row already uses for
  tags and contexts
- **the chip is cut in the middle, not at the end.** Both ends of a link carry:
  the host says where the chip goes, and the tail is what tells two of them
  apart — every Gmail permalink is identical for its first forty characters.
  The whole URL is on the chip's `title`, so nothing is hidden, only shortened
- **the chips are built from the saved text, not from the box.** No JavaScript
  watches the field. A URL pasted in goes live on save, which is a half-second
  away, and the alternative is a second definition of what a link is — in
  another language, drifting against the first
- **`target="_blank"` with `rel="noopener noreferrer"`**, which is design.md's
  "a place of its own" plus the two words that keep the opened page from
  reaching back through `window.opener`
- **`--ext`, purple, underlined, with a `↗`.** Every other link on a screen is
  `--accent` blue and unadorned, so three signals separate them at a glance and
  none of them requires reading the URL. Underlined at rest as well as on
  hover, because the arrow is small; a colour of its own rather than borrowing
  `--ok`, whose green already means "context" on a badge
- **`overflow-wrap: anywhere` where a link sits in prose.** A Gmail permalink is
  longer than the column it is read in, and the alternative is a page that
  scrolls sideways

Which screens get which:

| where | how |
|---|---|
| processing screen — the capture's line and its body | inline |
| an inbox row's first line | inline (the row is not a link; the whole row opens the item) |
| description, definition of done, idea — under the box | chips |
| a Someday/Maybe row | chips (its title already links to the item's page) |
| a Reference row | chips, for the same reason — and it is the row where they are pressed most, an article to come back to being a link and nothing else |

The four field strips are one `{{template "extlinks"}}` inside `actionfields`,
`somedayfields`, `referencefields` and `projectfields`, so every screen those
partials serve —
the item's own page, the processing branches, promoting, adding an action to a
project — gets it from the one definition, for the reason the partials exist.

### Following one from the keyboard

design.md, "Following a link" gives `l` the link belonging to whatever the
cursor is on. Four pieces: an attribute the server writes, a scope the key
layer resolves out of it, a chooser for when there is more than one, and one
settings key saying how far the key sees.

- **`data-links` is the item's links, written on every element an item appears
  as** — each list row, and the wrapper of every screen that is about one item.
  Space-separated, which costs nothing to read back and cannot be ambiguous,
  since a link with a space in it is not one (see the pattern above). It is
  written by `itemlinks`, which is `links` with a `strings.Join` around it, so
  the attribute and the chips can never come to disagree about what a text
  holds — being one function was what `links` was for
- **the attribute is left off when there is nothing to say**, `{{with itemlinks
  …}}`, so its presence is already the answer to "does this item hold a link".
  That is what lets the key bar offer `l` only where it does something,
  without a second rule saying when
- **the scope is the row under the cursor, and otherwise the screen's own
  item**: `selected()`, else `[data-links]:not([data-kb-row])`. A list with
  nothing selected has no scope at all, which is the honest answer — "which
  item" has not been asked yet, and answering it with the first row would be
  the app picking one
- **the reach is a filter on that scope, never a second scope.** `links.reach =
  any` reads the attribute; `shown` reads the `a.ext` inside the same element
  instead, in document order, deduplicated. Both are the item you are standing
  on, and they differ only in whether the screen had to draw the link first
- **`href` is read with `getAttribute`** and not off `a.href`, which the
  browser normalises. The URL followed has to be the URL written, character for
  character — the same reason the inline rendering shows it unshortened
- **one link is opened by clicking it, and so is every other.** The chooser's
  rows are real `<a target="_blank" rel="noopener noreferrer">`, and a lone
  link is followed by building its row and clicking it without ever showing the
  dialog. One way a link opens in this whole app — an anchor being clicked —
  rather than a `window.open` beside it carrying its own popup-blocker rules
  and its own chance of losing `noopener`
- **`press` learned about `target`.** A declared key already did "whatever
  clicking this control does", except that for a link it did
  `window.location.href` — which for an external one is the app replacing
  itself with the reference, exactly what "a place of its own" forbids. An
  `<a target="_blank">` is clicked now, and everything else is unchanged
- **the chooser is the unknown-name dialog's shape**: a `.choices` column, one
  `data-kb-row` per answer, a letter on each, `j`/`k` and Enter alongside them,
  esc to leave. That dialog settled how a question with a short list of answers
  is asked here, and a second vocabulary for the same shape is how two dialogs
  come to behave differently
- **and it has no title over it.** The unknown-name dialog states a problem
  before it offers answers; this one is a list of links, and a line reading
  "which link?" above them would be the app narrating what is already in front
  of you
- **the letters skip `j` and `k`**, which move through the list here as they do
  everywhere else. Past the letters — twenty-four links in one item — a row has
  no key of its own, and `j`/`k` with Enter still reach it
- **the whole URL is on the row, wrapped rather than cut.** A chip is shortened
  because it sits in a line of badges; the chooser is a column with a dialog's
  width to spend, and this is the moment the address is actually being decided
  about. Nothing about that choice should need a hover to see


## Markdown in a body
design.md, "Formatted bodies" asks for the text under an item's first line to be
read as Markdown on the screens that show an item whole. `internal/web/
markdown.go` is all of it, three template functions (`markdown`, `formatted`,
`body`) and a block of `.md` rules in `style.css`.

- **[goldmark](https://github.com/yuin/goldmark), with the GFM table and
  strikethrough extensions and nothing else.** It is the CommonMark
  implementation Go has settled on, pure Go like the rest of the build, and its
  renderer takes per-node overrides — which is what the four departures below
  are, rather than a fork or a second pass over its output. No autolink
  extension: it would make `www.` and `http://` live, both of which links.go
  refuses on purpose. No task-list extension either: `[ ]` reads perfectly well
  as the characters it is, and a checkbox on a screen that cannot tick it is a
  control that does nothing
- **`html.WithHardWraps`**, so one newline is one `<br>`. Every body captured
  before this existed was written as plain lines, and this is what keeps them
  looking exactly as they did
- **the Text node is rendered by `linkify`**, after goldmark's escapes are
  resolved, so a bare `https://` in prose goes live by the same regexp and the
  same trimming as everywhere else. Code spans and code blocks are rendered by
  goldmark itself and never reach it, so an address quoted as code stays code
- **Link and Image render as the label, then a chip** — the same `badge ext`
  the links beside a box get, shortened by `linkLabel` with the full URL as its
  title. A destination that is not `https://` renders as muted words. An image
  never becomes an `<img>`, so a body cannot make the app fetch anything
- **RawHTML and HTMLBlock render escaped.** goldmark's own default is to drop
  them for a comment, which would make an agent's stray `<br>` vanish silently;
  shown, it is a visible mistake in the capture
- **`formatted` walks the parsed tree** and says whether it holds anything but
  paragraphs, text and bare links. It decides whether an item's page draws the
  `mdview` block under its box, and walking the tree rather than comparing two
  renderings is what lets a bare link — which is live either way — count as not
  formatting
- **the `mdview` template is the rendering under a box**, lined up with the box
  at the gutter like `extlinks`, and only on an item's own page: the field
  templates take `Saved`, which `action.html`, `referenceitem.html` and
  `somedayitem.html` set and the processing branches do not, since there the
  capture is already rendered at the top of the screen. An idea and a piece of
  material pass `body .Text`, the text under the first line; a description
  passes all of itself
- **a completed action's description is rendered in place**, in
  `actionread`, because there is no box there to sit under; its row became a
  `div.gutter` for the same reason the capture body became a `div`
- **a table scrolls inside itself** (`display: block; overflow-x: auto`) rather
  than widening the page, rules only between rows, figures tabular so a column
  of amounts lines up. Alignment comes from the table's own `---:` row, which
  goldmark writes as an inline `text-align`; the app sends no CSP that would
  refuse it

## Doing

design.md, "Doing one action" asks for the selected action alone on an
otherwise empty screen. `d` opens it, `c` completes, `esc` leaves — becoming
`w` opens it, `d` completes, `b` leaves, since `d` is Done everywhere now and
`esc` no longer navigates. keys.md owns those letters; what follows is why the
screen is shaped the way it is.

- **it is a page: `GET /doing/{id}`.** The first version built it in the
  browser out of the row, on the argument that it was not a view and held
  nothing the row did not — and a `/doing/{id}` route would be a second way to
  complete an action. Both halves stopped being true. Zen mode gives every view
  the bareness that was the whole point of the mode (see "Panels"), so there is
  nothing left for a mode to be; and completing here posts the *same* form to
  the same handler as a row does, project check and all, so there is one way to
  complete an action and this is a screen that uses it. What the URL buys is
  what a DOM-only mode could not have: a reload, a back button, and a name that
  `zen.views` can put in a settings file
- **`d`, and it collides with nothing.** The only other `d` in the app moves a
  draft action down its list, and a draft is an action that does not exist yet
  — there is nothing there to do. The two share the case and can never both
  apply to one row
- **the row says whether it can be done**, with `data-doing` on the shared row
  template, written only for an action that is not completed — and it now
  carries the URL rather than being a bare marker, so the key layer navigates
  to what the page said rather than assembling a route of its own. Read from
  the page like every other key, so the bar offers `d doing` exactly where it
  works. This is why the test is an attribute and not "has a complete form":
  a form on a row is not evidence of what the row is — the weekly review's
  rows carry one of their own, and what it presses is the review mark rather
  than anything this screen would be advertising (see "The weekly review
  screens")
- **where "back" goes rides on the URL**, `?from=/next`, and not on the
  Referer: the URL is the part that survives a reload, which is the whole
  reason this is a page. The key layer writes it from the path it was pressed
  on, the screen carries it as `data-cancel`, and the complete form posts it as
  a `back` field so that finishing the action lands where leaving it would —
  `back()` prefers an explicit destination to the header. A `from` that is not
  a local path falls back to `/next`
- **`c` and `esc` are declared keys, not a special case.** The complete form
  carries `data-key="c"` and the section carries `data-cancel`, so the bar
  reads `c done · esc cancel` off the page and the handler presses the control.
  The way out is not labelled here, because this screen leaves the way every
  other screen does and the fallback already says so
- **the app's keys keep working**, which is the visible half of the mode going
  away. It used to swallow every unmodified key; now `q`, `g`, `?` and the rest
  are live, and the bar's right-hand group is populated like anywhere else.
  Nothing here is being typed and nothing is half-written, so there was never
  anything for the swallowing to protect
- **the selection is handed back.** `d` stores the row the way a row key does
  (see "Keyboard"), and a page with no rows neither claims that handover nor
  swallows it — so `esc` lands on the list with the same row under the cursor,
  and `c` lands on it with the next one, since the row it was showing is gone
- **it opens in zen because the settings file names it**, not because the
  screen has furniture settings of its own. `doing.show_nav` and
  `doing.show_keybar` are gone: they were this one screen's private version of
  a question every screen has, and `zen.views = doing, processing` is the
  general answer (see "Settings file")
- **the timer is always ticking, and `e` is what shows it.**
  `zen.show_timer` decides how the screen opens; the key flips it after that,
  and the bar reads back `e timer shown` / `e timer hidden` the way the
  global entry reads back the ages. The element exists either way, because a
  timer created on demand would start counting from the moment it was asked
  for — which is not the number anyone means by "how long have I been on this".
  The flip is a variable in the keyboard layer: it outlives every boosted
  navigation and a reload puts the settings file back in charge
- **this screen renders no ages control at all**, which is what lets `e`
  mean one thing. Two hidden controls declaring the same key would be a race
  decided by document order; the layout skips the ages form when the page says
  it counts its own minutes (`page.Timer`), and the timer's own hidden button
  is then the only `e` on the page. The bar picks it up as a global key
  because the button says `data-global` — nothing in the key layer knows what a
  timer is beyond flipping the element it points at
- **the timer keeps the bottom-right corner**, in the title's own size and at
  `opacity: .15` — the size says it is not a lesser kind of information, the
  opacity keeps it from being read unless it is looked for. A corner and not a
  line under the title, so the title sits exactly where it sits with no timer at
  all and nothing moves when the digits change width (`tabular-nums` finishes
  that job). It ticks on a one-second interval that writes only when the minute
  has actually turned, and the interval is cleared when the page is swapped
  away. Six placements and three opacities were rendered before this one —
  `research/doing-timer-study.html`
- **the format comes from the file and is applied in the browser.** The pattern
  rides on the pane as `data-zen-timer-format` and the key layer renders it;
  the server checks it and otherwise passes it through, which keeps the one
  place that knows what a minute looks like next to the one thing that counts
  them

## Settings file

The choices that are not items, not screen state and not worth a screen: read
once at startup from a `key = value` file (`internal/conf`).

```
# todoistik.conf
zen.views = doing, processing  # these screens open with every panel off
zen.show_timer = false         # the timer starts hidden; e shows it
zen.timer_format = auto        # or a pattern: H:MM, HH:MM, M
backup.days = 2                # days of hourly snapshots kept; 0 keeps none
review.someday_days = 30       # days before a someday/maybe item is back on the review
links.reach = any              # l follows any link the item holds; "shown" only the drawn ones
keys.any_layout = true         # a shortcut is a place on the keyboard, so the keys work in Russian
keys.layout_marker = true      # the key bar says "русский" while the keyboard is in Cyrillic
keys.bar_style = chip          # how a pressable key bar entry is painted
anim.done = strike             # what `d` looks like on the way out
anim.delete = collapse         # ...and `⌫`
anim.back = sweep              # ...and `b`
anim.ms = 160                  # how long any of them runs; 0 is no motion at all
theme = auto                   # the palette the app opens with; light, dark, or the system's
duplicates.match = overlap     # how a capture is compared with what exists; similar, or none
duplicates.overlap = 70        # percent of the shorter title's words that must be shared
duplicates.similar = 75        # percent of the characters, when match = similar
claude.root = ~/todoistik      # where each item's own folder is made, for q
claude.space = todoistik       # the Herdr space q opens its tab in
```

- **one pair per line, `#` to the end of the line for comments, and nothing
  else** — no sections, no nesting, and the one list there is is written with
  commas on one line. A comment may trail a value,
  since no value this format can hold contains a `#`. A setting is then one line found by grep and rewritten in
  place, by a person or by an agent, which is the whole reason this is a file
  and not another screen
- **missing is fine, wrong is fatal.** No file at all is the ordinary case and
  gives the defaults. A file that exists and has an unknown key, a line without
  an `=`, or a value that is not `true`/`false` stops startup, naming the file,
  the line number and what was wrong. It is read exactly once, so a line quietly
  ignored would look set for as long as the process lives — the one failure this
  format can have, and the reason it is loud
- **every key is written as what you get, never as what is taken away.**
  `zen.show_timer` says when the timer is up and `zen.views` says which screens
  are bare, so no setting has to be read through a negation to know what it
  does. The panel keys are gone from this file entirely: what a screen wears is
  screen state now, remembered where screen state is remembered (see "Panels"),
  and the file only says which screens start with none of it
- **the defaults are doing and processing bare, and no timer.** Both are
  screens you are in the middle of one item on, where the rail is a list of
  other places you could be and the bar a list of other things you could press;
  and a clock on the wall is a thing you ask for, not a thing a screen for
  concentrating on one job should volunteer. Both are one line from the opposite
- **an empty list is an answer.** `zen.views =` means no screen opens bare,
  which the defaults cannot say — a key left out falls back to the default, so
  "none" has to be writable
- **the two keyboard keys are on by default**, unlike every other flag here,
  and the asymmetry is the point: they are not preferences about how the app
  should behave, they are a keyboard that works. A key that dies when the
  layout changes is a bug, and the fix for a bug does not wait to be asked for.
  They are in the file at all so that either can be taken back out of the way
  — if the position-reading ever guesses wrong on a layout not thought of here,
  the answer should be a line in a file rather than a wait for a patch (see
  "Which key is which" and "Which layout the keyboard is in")
- **a flag reaches the browser as an attribute on the pane**, never as a script
  block: `data-keys-any-layout` and `data-keys-layout-marker` sit beside
  `data-links-reach`, and the key layer reads the page like it reads everything
  else. One source of truth and it is the server's (see "Stack"). A page with
  no pane — the login screen — reads as the default, which is the only answer
  that could be right for a screen the key layer is not on
- **`zen.views` is checked against the app's screens, but not here.** conf
  checks the shape and `internal/web` checks the names, which is where the list
  of screens lives (see "Panels"). Wrong either way still stops startup
- **a setting that takes words brings its own check.** `true`/`false` checks
  itself; a string does not, and a settings file read once at startup is exactly
  where an unchecked typo lives forever. `zen.timer_format` is either the word
  `auto` — minutes while there are only minutes, `H:MM` after that, which no
  single pattern can express — or a pattern in which uppercase `H`/`HH` is the
  hours and `M`/`MM` the minutes, within the hour when the pattern asks for
  hours and the whole elapsed time when it does not. Everything else is literal,
  so `H:MM`, `HH:MM`, `M` and `H h MM` all work. Any *other* capital is refused
  rather than printed: a capital in a pattern reads as a field, and `HH:NN`
  quietly rendering as `01:NN` is the failure this file cannot afford
- **`links.reach` takes one of two words, and the wider one is the default.**
  `any` is every link the item's text holds, `shown` only the ones the screen
  has drawn — design.md, "Following a link" argues both, which is why this is
  a key and not a rule. It brings its own check like every other word setting,
  so `links.reach = all` stops startup naming the two words rather than
  quietly reading as one of them; and like every other key it says what you
  get, since both words name what `l` will follow rather than what it
  will not
- **a setting that takes a number brings its own check too.** `backup.days =
  two` stops startup rather than reading as zero — the same failure the string
  settings have, except that this one would quietly keep no backups at all.
  Each number key also brings its own range, because the two disagree about
  zero: `backup.days` runs 0 to 365, where 0 means keep none, and its ceiling
  is there because a year of hourly snapshots is 8760 files beside the
  database, which is a hoard rather than a backup scheme — past that the
  answer is something that copies the directory off the machine.
  `review.someday_days` runs 1 to 365: a review period of no days means
  nothing, so its floor is 1, which means back on every review, and past a
  year the number is not a cadence but a way of writing "never reviewed",
  which is the failure the review exists to prevent
- **`review.someday_days` is the one review period that is a setting.** The
  weekly review counts an item as outstanding when its `lastReviewedAt` is
  older than a week; someday/maybe items age against this number instead — a
  month by default, per design.md, "Weekly review". The week is deliberately
  not a key: it is the protocol, while how long an idea may sit parked
  unasked-about is a choice about patience, which is exactly the kind of
  choice this file holds. `main` hands the value to `internal/app` at
  startup; `app.Open` seeds the same default, so tools and tests that read no
  settings file still get the rule
- **zero is an answer here as well.** `backup.days = 0` is how the file turns
  backups off, in the same shape `zen.views =` uses to say "no screen" — and
  like that one it says what you get rather than what is taken away
- **`-config`, or `TODOISTIK_CONFIG`, defaulting to `todoistik.conf` in the
  working directory**, like every other setting the app takes. The file is
  git-ignored: it is one machine's answer, the same way the database is
- **nothing is written back to it.** Everything the app itself remembers —
  filter sets, the ages flag — lives in `app_state` in the database. A file the
  app rewrites is a file you cannot keep comments in
- **the three `duplicates.` keys are one question and its two dials.**
  `duplicates.match` says how a capture being processed is compared with the
  actions and projects that already exist — `overlap`, `similar`, or `none`,
  which asks nothing and shows nothing (design.md, "What counts as a match").
  It is a key rather than a rule because the two ways of comparing are wrong in
  different directions and only a month of use settles which is worse: words
  miss a rewording, characters miss the short capture against the long title
- **each way of comparing brings its own threshold**, `duplicates.overlap` and
  `duplicates.similar`, and they are two keys and not one number used by both.
  A share of words and a share of characters are not the same quantity — 75
  means "three words of four" on one and "three characters in four" on the
  other — so a single key would move the threshold you are not tuning every
  time you tune the one you are. Both run 1 to 100 and neither takes zero: a
  share of nothing would make everything in the app a match for every capture,
  which is not more answers but no answer, and turning the question off is
  `duplicates.match = none`, in the key that is about whether it is asked at
  all. The unused threshold is still read and still checked, since a typo that
  only bites the day you change your mind is the failure this file is loud
  about
- **`theme` is the one key the app can be told otherwise about, and the file
  still never changes.** Every other key here is the whole answer, because
  nothing on any screen presses it; the palette is pressed, on the Settings
  screen, and what is pressed is remembered where everything pressed is
  remembered. So this key says what the app opens with before anything has
  been chosen, which is exactly what `zen.views` says about the panels (see
  "Theme")
- **the two `claude.` keys say where `q` puts things, and both are
  checked.** `claude.root` has to start with `/` or `~/`: a relative path
  would be a different folder for every directory the server was started
  from, and research notes that moved with the shell are notes lost.
  `claude.space` cannot be empty, since an empty name matches no space and
  would make a new unnamed one on every press. They are settings because
  where research belongs is a fact about the machine — beside the code, in a
  synced folder — and not about the app (see "A Claude session about an
  item")

## A moment that shows itself

`d`, `⌫` and `b` each leave a screen and bring another one of the same shape
back, and nothing about the answer said the press had landed — so the press got
made again, and on the two that destroy something the second one landed on an
item nobody had read (design.md, "A moment that shows itself"). The settings
file says what each of the three looks like on the way out; the keyboard layer
wears it.

- **three keys, three settings, and not the same answers on each.**
  `anim.done` takes all eight effects, `anim.delete` takes seven, `anim.back`
  takes five. `strike` is not offered on a delete, because a line drawn through
  a title is the mark for *finished* and putting it on a thing being thrown
  away is the app saying the wrong word about what it did. `collapse` and
  `flash` are not offered on back, because nothing is removed and nothing new
  is acted on — the screen is simply somewhere else, and an effect that says
  "this one, here" would be pointing at an item that had nothing done to it.
  The lists are `animTakes` in `internal/conf`, and a value that is not on its
  key's list refuses startup like any other typo: the file is read once, so one
  quietly ignored would look set for the life of the process
- **one duration for all three.** `anim.ms` is not a fact about the moment, it
  is a fact about the hand. It runs 0 to 600: past about a third of a second an
  effect stops reading as the answer to a press and starts reading as the app
  being slow, which design.md's principles say it may not be. **Zero is an
  answer**, the way it is for `backup.days`, and it is how the file turns the
  whole of it off in one line — including the deaf window, because a file that
  said "no motion" and still swallowed presses would be lying about what it
  turned off
- **three families, and the family is the whole of the difference.** A
  *leaving* effect — `fade`, `strike`, `collapse`, `sweep` — plays on the item
  that was acted on, before the request goes: the item is still on the screen
  while it runs. An *arriving* effect — `rise`, `flash` — plays on the page
  that comes back, and costs nothing on the clock because that page is already
  there. `stamp` is neither: a wordless ✓ ✕ ← over the pane, and the only one
  of the eight that says *which* key was pressed
- **the deaf window is the fix; the motion is the explanation for it.** While
  an effect is running, `d`, `⌫` and `b` answer and do nothing — `actOn`,
  `deleteHere` and `leave` each check `deaf()` first, so the key and the key
  bar's own button both go through the same guard rather than two that could
  come to disagree. A leaving effect gets that window for free; an arriving one
  has to be given one on arrival, because by the time it plays the second press
  has already been sent. The window then runs on until the answer replaces the
  page: a leaving effect ends with the item at zero opacity and still in the
  DOM, and a press landing in the milliseconds the request is in flight would
  find the same form and post it twice
- **the effect runs first and the request goes after it, not alongside.** A
  browser goes on painting the old page until the answer commits, so firing
  both at once would cut the effect off after the few milliseconds a server on
  this machine takes — the one arrangement where the motion is paid for and
  never seen. The cost is therefore `anim.ms` plus the request, and the reason
  that is affordable is that the request is local
- **what the effect is about is read off the page.** The row under the cursor
  is the item that was acted on; with no row it is whatever block the screen is
  already *about* — `.process .subject` on the processing screen, `.item` on an
  item's own page, the single `<p>` on the doing screen — and `main` for
  anything else. `b` is always `main`: leaving is about the screen and not
  about an item on it, and there is no item it could honestly point at
- **`strike` needs a line of text, and says so.** The rule is drawn on the
  item's `.title` or `.capture-text`, or on an element marked `data-anim-line`
  — which is how the doing screen's one line declares itself. A screen with
  none of those is a form, and a 2px rule across a form means nothing, so
  `strike` there falls back to the fade half of itself
- **`collapse` is the one effect that is not a class.** An element folding shut
  has to be animated from the height it happens to have, and only the browser
  knows that — so it is the Web Animations API in `app.js`, zeroing the
  padding and margins along with the height, since any of those left standing
  holds the gap open after the box itself has closed
- **an arriving moment travels the way the cursor does.** `sessionStorage`,
  claimed once on arrival and cleared — the same shape as `kb-row-handover` and
  `kb-place-handover`, and claimed after them, because an arriving effect plays
  on the item under the cursor and the cursor is only just there. A refused
  post clears it: no page is arriving, so a moment handed to one must not sit
  waiting for whatever screen is reached next
- **the pane is clipped only while something is moving.** A sweep translates an
  item 2rem sideways, and `main` said `overflow-y: auto` and nothing about the
  other axis — which computes to `auto` as well, so a row sliding answered with
  a scrollbar. `main` is now `overflow-x: clip` permanently; the pane gets
  `overflow: clip` from a class the keyboard layer adds for the duration,
  because `main` itself is what sweeps when `b` is pressed and its own clip
  cannot hold it. A standing clip on the pane would be a permanent rule about
  every dropdown in the app, bought to pay for a sixth of a second
- **the mouse clicking a row's own checkbox is not covered, on purpose.** That
  gesture posts the row's form directly and never reaches `actOn`. It is also
  not the failure this exists for: a pointer lands somewhere deliberate, and
  the repeat press is a keyboard's — the hand is already on the key and the
  screen looks unchanged
- **the system's "reduce motion" is not consulted.** This is one app on one
  desk, and a file that says `anim.done = strike` is a more specific answer
  than a preference set once for everything on the machine. `anim.ms = 0` is
  the same switch, one line, and it is in the file where every other answer
  about this app is

## Screen layout

A title bar across the top of the window, a fixed key bar along the bottom of
it, and between them a rail down the left with the view's content scrolling
beside it. The chrome never scrolls away, so where you are and what you can
press are always on screen, however long the list is — and each of the three
can be taken off it (see "Panels").

- **the two bars run the width of the window, and the rail takes the height
  they leave.** The rail used to run the whole height with the bars beside it,
  which left a corner of rail above the first group that held nothing and
  lined up with the title bar without being part of it, and cut the key bar
  off at the rail when the key bar is the one strip here that runs out of
  width. A bar that spans the window reads as the window's own edge; the rail
  between them reads as one of the two things the window holds
- **it is one grid on `.pane`, and the rail is inside it.** Two columns —
  `auto` for the rail, the rest for `main` — and four rows: the error banner,
  the title bar, the middle, the key bar. Every piece is placed by name, so a
  panel that is off leaves an empty `auto` track, which is no track: no rule
  has to know which panels are on. `<nav>` moved into the pane for this, after
  the title bar in the markup, which is also the order it is now read in

- **the nav is a rail rather than a line across the top.** Main caps its column
  at 62rem and the rail is 11.5rem wide, so on a window wider than about 76rem
  the rail costs nothing: it spends margin that was already empty. A bar across
  the top spent 3rem of height on every screen instead, and height is the axis a
  list is actually short of. Below about 76rem it becomes a trade of width for
  height, and below about 48rem it does not work at all — there is no second
  layout for that case, because design.md's "Design principles" say the app is
  used at a desk. See `research/left-nav-study.html` for the four variants and
  the arithmetic
- **the key bar runs under the rail, and its keys still start at the content's
  left edge** when there is room for that. It answers "what can I press here",
  which is a question about what is on screen and not about where else I could
  go, so the keys line up with the column they are naming: `.pane` carries
  `--rail`, the rail's width or zero, and both bars add it to their left
  padding. On a window too narrow for the margin the keys start at the window's
  edge instead, which is the width the bar was short of. The title bar uses
  the same variable to stay centred over the view rather than over the window
- **a view's header line, where it still has one, is fixed too**, not just the
  nav — what it carries is worth no less at item 200 than at item 1. It carries
  neither the view's *name* nor its count any more: the title bar says both on
  every screen
  (see "Panels"), and the `?` panel is where the full name is spelled out where
  the nav abbreviates it — "Next actions" for "Next", "Someday/Maybe" for
  "Someday"
- **a count of zero is not written.** `0` beside a heading reads as a number
  worth looking at, and it is never the answer to anything: the empty line under
  it already says the list is empty, in words that also say *why* it being empty
  is fine. It lives in one partial in `_layout.html` (`count`), so the places
  that still carry a count of their own — the Today sections, a review step —
  cannot drift apart on it, and it is the rule the nav badges have always
  followed (see "Navigation")
- **no view carries a count header of its own any more.** Seven of them had one
  holding nothing else, and the title bar now says the view's name and its count
  on every screen (see "Panels"). Two headers saying the same number is one too
  many, and the one that goes is the one that only some screens had. The partial
  that rendered them (`counthead`) went with them; `pagehead` is left to the
  headers that carry something else — a review step, which is the one place a
  count is still a heading's own business
- **and no view draws a way to make a new item.** The Scheduler's create
  button did, sitting in a `pagehead` that the move into the key bar (see "The
  key bar is the buttons") had not reached. A header holding one button is the
  bar's left half drawn a second time, in the place the eye lands first — the
  very thing that move was about — and it made the Scheduler the one list in
  the app showing a way to make a new one, when Projects, Tasks and
  Someday/Maybe all leave that to `c` and the bar. It is an `actionsbar` now,
  so it is hidden with the rest and comes back under the list on a screen
  wearing no bar. What is still drawn in a `pagehead` is a review step's
  `Back`, which is the way *out* of a screen rather than something the view
  does — not an argued exception so much as the next thing to look at
- **the key bar is tinted away from the page colour** and separated by a rule.
  It is chrome, and must not read as the last row of the list
- **the bar offers only keys that will currently do something.** It is built
  from the page itself — is anything selected, are there rows to move through,
  does this view have a name filter — rather than from a per-view table that
  would drift from what the key layer actually does. Selecting a row adds
  open/done/today; a view with no rows never offers `j`/`k`
- **two groups, held apart by alignment**: the keys this view offers sit left,
  the three that work everywhere — `q`, `g`, `?` — sit right, both aligned to
  the content column rather than the window edge. The right half is then fixed
  furniture: only the left half has to be re-read when the view or the
  selection changes. A thin rule divides them, and disappears when the view
  has no keys of its own
- **the layout marker rides past both groups**, on the right edge, and only
  when the keyboard is in a Cyrillic layout — see "Which layout the keyboard is
  in". It is the one thing in the bar that is not a key, which is why it is
  outside the groups rather than the last entry in one, and the one thing in
  the bar that is loud, because everything else here is chrome and this is a
  warning
- **modes replace the bar rather than extending it.** While the capture dialog
  is up it reads `↵ add · esc cancel` and nothing else, because nothing else is
  reachable; the `g` overlay and the `?` panel do the same. A bar that listed
  unreachable keys would be worse than no bar
- this is the same progressive-disclosure argument as the filter panels (see
  "Interface density"), pointed the other way: the keys are always shown
  because they are always small, and always *true*

## Panels

design.md, "Panels" asks for three pieces of chrome that can each be taken off
the screen, and one answer that takes all three. This is how they are built.

- **a panel that is off is not on the page.** The template renders the rail,
  the title bar and the key bar only when the state says so, rather than
  hiding them with a rule. Nothing then has to be written twice — no
  `display:none` per panel, no `:has()` reaching from the pane to a sibling —
  and a page that is not carrying a panel cannot be read as one that is
- **the state lives in `app_state`, beside the filter sets and the ages flag**
  (`internal/web/panels.go`). It is remembered screen state of exactly the same
  kind, and a single-user app has one place for that. It is one row holding one
  query string, so a press writes it in one go: three flags, zen, whether zen
  was the app's idea, and which zen screen is currently open
- **zen is a state, not a fourth panel.** The three flags say what is on in the
  ordinary way of working and are untouched while zen is up; `shown()` resolves
  the pair into what the templates get. That is the whole of "leaving zen gives
  the same screen back", and it is four lines rather than a saved copy to keep
  in step
- **asking for one panel while zen is up ends zen**, and then does what was
  asked. "Show me the title bar" and "show me nothing" cannot both be true, and
  the newer answer wins. The other two come back as they were, so a panel key
  is the zen key plus one panel
- **the chooser is four real forms in a dialog**, one per answer, each carrying
  `data-key` — so pressing `t` there is pressing the control, the same read-off-
  the-page construction as every other declared key (see "The keys"), and the
  bar in the dialog lists them without knowing what a panel is. The post writes
  the new state and comes back to the page it was pressed on, which is what
  closes the dialog. No client-side state anywhere in it
- **a key a dialog declares is live exactly while that dialog is open, and
  while one is open no key outside it is.** This had to be made explicit: the
  chooser sits in the layout, so its `t`/`n`/`k`/`z` are on every page in the
  app, and without the rule `t` would have stopped meaning "pick for today" the
  moment the chooser existed. It is the rule dialogs already followed in the
  key handler, moved down to where keys are found so it holds for the bar as
  well
- **`v`, and a second `v` presses zen.** `v` for *view*, and free on every
  screen in the app, which this key needs because it has to work on all of
  them. The second press answers with the option wanted most often, which
  keeps the whole of "clear the screen" at two presses of one key. It is read
  in the dialog's own branch of the handler, since the dialog owns the keyboard
  while it is up
- **it is centred, tinted like the key bar and one size up from it.** The key
  bar's left edge lines up with the content column because it names the keys
  for what is in that column; the title bar names the *screen*, so it belongs
  over the pane rather than over the list — centred, it reads as a caption and
  cannot be taken for the first row. The tint is the same argument the key bar
  makes (see "Screen layout"): it is chrome, and must not read as part of the
  page. The extra size is the one thing it does not share with the bar, because
  it is read at a glance and the bar is read on purpose
- **it never shrinks: it sits in an `auto` row of the pane's grid, like the
  key bar.** As a flex item it was cut on the Archive. The bar scrolls
  sideways so a long trail stays reachable, and a box that scrolls has a
  minimum height of zero — so when a list was much taller than the window,
  the pane's column shrank the bar in proportion to its own height alongside
  `main`. Every view lost a little; the Archive, the longest list, lost most
  of the bar. An `auto` row is sized before the `1fr` row is given what is
  left, so only the middle row may give up height, because its two boxes are
  the things here that scroll to get it back (see "Screen layout")
- **the title bar is a trail, and the server builds it.** Every page carries a
  list of steps (`page.Trail`): the view — with the same count the nav badge
  shows, read from `NavCounts.For` so the two numbers cannot come to differ —
  then whatever is being done inside it. `newPage` writes the first step from
  the view slug and a handler adds the rest with `step()`, which is why the
  processing screens read "Inbox / Processing / Create task"
- **the app leads the window's path and is not on the bar's.** `page.Crumbs`
  is the trail and `page.DocTitle` is the app's name and then those same
  names, joined with the same `/` the bar draws between them — so `<title>`
  reads "todoistik / Inbox / Processing" rather than the old "Processing ·
  todoistik", which named the innermost thing first, and the bar under it
  reads "Inbox / Processing" (design.md, "Panels"). The app is prepended at
  drawing time and not stored in `Trail`, because everything else reading the
  trail counts steps *inside* a view: `data-step`, `zenScreen` and the Back
  button would each have had to learn to skip a crumb that is not a screen.
  `page.Title` is nothing's caption any more — it is only the name `newPage`
  falls back to for a view the nav has none for. `trail_test.go` renders the
  window and the bar together and fails if they differ by anything but the
  app
- **a filtered view's count is a pair, and `Crumbs` is where it becomes one.**
  `newPage` writes the view's crumb before the handler has filtered anything,
  so the crumb is stored with the nav's number and `Crumbs` rewrites it at
  drawing time when `Shown` is less than `Total` — the two fields the filter
  bar's own count is rendered from, so the bar and the filter bar cannot say
  different numbers about one list (design.md, "Panels"). It is a flag
  (`Narrowed`) rather than a non-zero `Shown`, because "0 / 23" has to be
  drawn and a zero count is otherwise not written. The live filter replaces
  the view's crumb from the same answer it takes the list and the filter
  bar's count from — only that crumb, since the rest of the bar may be
  wearing a step or an unsaved mark the answer knows nothing about
- **a screen inside the view counts the pair off the remembered filter.** A
  detail page draws no list, so it has no `Shown` of its own: `render` calls
  `narrowStep`, which for a trail of more than one step reads the view's saved
  filter set and asks `App.ViewCount` for the view filtered and unfiltered.
  That is two list queries on every item opened from a filtered view and none
  otherwise, which is the price of not caching a number that any edit on that
  very page can change. `ViewCount` lives in `internal/app` beside
  `NavCounts`, because which list a view's name means is a domain fact. It
  was missing at first, and the bar read "3 / 20" on the list and "20" one
  step in
- **the trail is a path, so the screens on the way are steps of it too.** A
  handler adds them with `under()`, ahead of its own `step()`: an action opened
  from its project reads "Projects / Edit project / Edit action". `openedFrom()`
  is `under()` with the name read off the address the screen was opened from —
  `screenName` is that table, six entries, and the name a screen wears in
  somebody else's trail is the name it wears in its own, because a second list
  of names for the same screens is a second thing to keep in step. An action is
  "Edit action" there and never "Edit task": which of the two depends on the
  item and not on the address, and the one screen that sits under an action is
  Promote, which names its parent itself
- **the trail and the Back button are built from the same address.** The step
  before the last one is the screen's own `Back` — `parentView` for a detail
  page, the picker for the action form, stage one for the other processing
  forms — and `under()` takes the name off exactly that value rather than
  deriving it some other way. A trail that named a screen the way out did not
  go to would look right, work wrong and go unnoticed for months, which is the
  failure worth spending a rule on (design.md, "Panels"). A root view has one
  crumb and no Back button; `internal/web/trail_test.go` pins both halves
- **a screen says which of two things it is holding, not which item.** An
  action's page is "Edit action" or "Edit task" on whether it has a project,
  and "Completed action" or "Completed task" once it is finished — the same
  distinction the match list badges and the processing branches make (design.md,
  "Tasks"). What it never says is the item's own title: that is the biggest
  thing on the page already, and the crumb answers "where am I". A schedule
  and a someday item used to put their text in the crumb and now read "Edit
  scheduler" and "Edit someday", which is the same rule finally applied to the
  two screens that were left out of it
- **the inbox count is red here too.** It is the one count design.md asks the
  app to say loudly, and the rail was the only place saying it — which stops
  being enough the moment the rail is a thing you can turn off. Every other
  crumb count is the outlined badge the nav uses (see "Navigation")
- **a step that is a screen you can be sent to carries its slug; every other
  step does not.** The slug is what `zen.views` names, so "processing" and
  "doing" are names the settings file can use and "Create task" is not — the
  stages of a screen are not places the file may open in zen, they are the
  middle of the one that is. It also means those stages inherit the answer
  given for the run: zen is decided by *any* step of the trail matching, and a
  screen reached from inside a zen screen is the middle of the same one thing
- **the separators are drawn by CSS**, not written into the markup, so a step
  the browser adds is punctuated like the ones the server wrote. A dialog that
  is a step rather than a question says so with `data-crumb` and the key layer
  appends it while it is open — that is where "Inbox / Processing / Pick
  project / Create project" comes from, and adding another one is an attribute.
  The draft dialog on a project form sets its own as it opens, `Create action`
  or `Edit action` on whether it was opened over a row, which is the same
  distinction its heading already made (see "Writing a project")
- **the screen only gets its say on arrival.** `zen.views` is applied when the
  trail's screen is not the one already recorded as open, so turning zen off by
  hand on a screen the settings file names stays off — through stage two, a
  reload, a bounced form. Without that, "zen can be toggled manually" would be
  false exactly where the setting applies. Leaving for a screen the file does
  not name puts the panels back, but only if the app was the one that took them
  away: a zen you asked for is yours
- **the decision happens in `render`**, not in `newPage`, because a handler
  adds its steps in between and the trail is what the answer is read from
- **unknown names in `zen.views` stop startup.** `internal/conf` checks the
  shape of the list and `internal/web` checks the names against the screens it
  has, which is where that list actually lives. Splitting it that way keeps
  `conf` from holding a copy of the app's screens, and still fails loudly — a
  settings file is read once, so a name that quietly matched nothing would look
  set forever
- **the page says which view it is on the pane**, `data-view`, because the key
  layer needs the answer and the nav can be off. It is also the more honest
  source: on a boosted post the new page is in the DOM before htmx has finished
  with the URL, so the address bar is a step behind at exactly the wrong moment

### The key bar is the buttons

Every control a screen carries declares a key, and the key bar lists the keys
— so a row of buttons under a form was the bar's left half drawn a second
time, in the place the eye lands first. The row is not drawn any more. The bar
is where a control is pressed, by letter or by pointer, and the keyboard is
the default way through rather than the alternative to a row of buttons.

- **the control is still on the page; the layout is what changed.** The forms,
  their buttons and their `data-key` declarations are exactly where they were
  in the templates, and `.actionsbar` / `.branches` are simply not displayed.
  That is not a coy way of saying "hidden": the bar's entry *clicks that very
  button*, through the same `press()` the letter goes through, so the pointer
  and the key cannot come to mean different things. It also lets the bar go on
  deriving itself from the page rather than from a list somebody has to keep
  in step — which is the promise everything else in "Keyboard" rests on
- **the rule that hides them is the last word on `display`, and has to be.**
  `.actionsbar` and `.branches` are both styled elsewhere in the sheet as the
  flex rows they are when they *are* drawn, and a `display` in one of those
  shape rules is read after the hide and quietly undoes it — which is exactly
  what happened to `.branches`, leaving every processing screen still wearing
  the row of answers this section says is gone. The shape rules carry gap,
  wrapping and margin only: whether the row is drawn is decided in one place,
  and what it looks like when it is, in another
- **the app already did this once.** The ages flag is a hidden form whose one
  control is reached only from the bar (`_layout.html`), with the note that it
  "has nothing to show that the bar does not already say". This is that,
  generalised from one control to all of them
- **an entry that presses something is a `<button>`; one that steers is a
  `<span>`.** `j k`, a `g` prefix, `m`, the "needs …" line — none of these
  press a control, and none of them is pressable. The element differs rather
  than only the class, so no style sheet can blur the line and the rule does
  not depend on being remembered. This is the bar's old promise (it advertises
  only keys that work) made about targets as well
- **the entry inherits the control's own tone.** A `.primary` button gives a
  primary entry and a `.danger` one a danger entry, read off the control the
  way the label already is — so the bar keeps saying what the button said,
  with no second list to drift
- **delete moved to the end of the view group, beside the way out.** It was
  last in the row this bar replaces, for a reason that outlives the row: it is
  the one control where being wrong is expensive. Left where the bar used to
  put it, `s save` and the screen's own answers would now follow it and leave
  it among the keys pressed all day — and an entry a pointer can reach is
  worse to have there than a letter was
- **the bar never takes the caret.** A bar button cancels the focus move on
  `mousedown` and keeps the click. Without that, a click on the bar would
  move the focus out of the box, and the bar narrows to `esc` whenever a
  box has the caret (keys.md, "The bar while you are typing") — so the click
  would rewrite the bar out from under itself. For the same reason focus
  arriving *in* the bar does not re-render it: a Tab into the bar would
  otherwise rebuild the button it had just reached
- **it is no longer `aria-hidden`.** It was chrome describing the page; it is
  now the page's controls, and a button inside an `aria-hidden` container is a
  control nothing can reach
- **a screen with its key bar turned off draws the row again, and a zen
  screen does not.** The pane says `barless` when the server rendered no bar,
  and the row comes back under the form: design.md, "Panels" promises that
  nothing else changes when a panel goes, and a panel that took the buttons
  with it would break that promise rather than keep a smaller one. The rule is
  `.pane.barless:not(.zen)`, because zen is a bare screen asked for as such
  and the row would be the bar drawn again in the middle of it — the pane
  already wears `zen`, so the exception is one selector and no new state. The
  buttons stay in the page either way, which is what keeps their keys live:
  a key presses the control, and the control never left
- **dialogs keep their buttons.** A dialog is a question and its buttons are
  the answers; take those away and what is left is a box that does not say
  what it is for. The bar lists them there too, exactly as it always did
- **a control outside an `actionsbar` was missed, and the Scheduler's create
  button was it.** The rule above is written about `.actionsbar` and
  `.branches`, which is what the row under a form is made of — so a control
  sitting anywhere else went on being drawn, and one was: the Scheduler's
  `Create`, in a `pagehead` of its own. It was the only list in the app
  offering a visible way to make a new item, which is how it was noticed. A
  screen-level control goes in an `actionsbar` wherever on the page it sits —
  the Scheduler's is after the list, so a barless screen draws it under the
  thing it is about, the way a form's row does. That is the thing to check
  when adding one: a control the hide rule does not name is a control drawn
  twice

#### keys.bar_style

Five paints for a pressable entry, and nothing else differs between them —
every one makes the same entries pressable, and none may paint an entry that
presses nothing, which is enforced by the element rather than by the rule.

| Value | What it draws |
| --- | --- |
| `plain` | nothing: an entry that looks like the text it used to be |
| `hover` | a tinted pill under the pointer, and the padding paid back to the row so an untouched bar is exactly `plain` |
| `chip` | a bordered pill at rest, on the pressable entries only — **the default** |
| `keycap` | the letter drawn as a key, on every entry; the hover is what tells the controls apart |
| `button` | the form's own styling, primary and danger included, shrunk to bar size |

`chip` is the default because the bar now holds two kinds of entry and that is
the one thing it newly has to say; `chip` is the quietest answer that says it
with nothing hovered. The other four are here because how loud the controls should be is a question about a week of use,
not one to settle by argument. Six were rendered and compared first, in
`research/keybar-buttons-study.html`; the sixth, a segmented toolbar, was
rejected on looks.

## Theme

design.md, "Theme" asks for two palettes and three answers — light, dark, and
whichever the system is set to. Both palettes already existed; what is new is
that the app can be told which, and that being told is remembered.

- **`light-dark()` carries the palette, one line per colour.** `--bg:
  light-dark(#ffffff, #16181d)` says both answers, and a single
  `color-scheme` declaration on the root picks between them. What this
  replaced was a second copy of every custom property inside `@media
  (prefers-color-scheme: dark)`, which worked while the system was the only
  thing that got a say: a selector list cannot span a media query, so "dark
  because the system says so" and "dark because the app was told" would have
  been two blocks saying the same fourteen colours. Two copies of a palette is
  one copy that silently falls behind
- **`color-scheme` is the reason it is that property and not a class.** It
  paints the scrollbars, the form controls and the caret as well — the parts
  of the page the app does not draw and a set of custom properties can never
  reach. A theme that left a white scrollbar down the side of a dark screen
  would be a theme in the content and not in the window
- **it needs a browser that knows `light-dark()`** — Safari 17.5, Chrome 123,
  Firefox 120 and after. That is a real floor and it is accepted knowingly:
  this is one person's app on one current browser (design.md, "Design
  principles"), and the alternative is the duplicated block above, kept in
  step by hand, for browsers this app is never opened in
- **the word rides on the document element, and the pane carries a copy.**
  `<html data-theme="dark">` is rendered by the server, so the first paint is
  already the right colour rather than a flash of the other one. But `hx-boost`
  swaps the *body*, and nothing above it arrives with the new page — so the
  pane carries the same word the way it carries every other answer of the
  server's, and the key layer copies it back up after a swap. One source of
  truth and it is the server's (see "Stack" and "Settings file")
- **what was chosen lives in `app_state`, beside the panels and the ages
  flag.** It is remembered display state of exactly the same kind, and a
  single-user app has one place for that. It also means the answer is the
  app's rather than a browser's, which `localStorage` would have made it —
  the same app opened from a different browser is the same app
- **the settings file is the default and the screen has the last word.**
  `theme = dark` says what the app opens with before anything has been chosen;
  a choice made on the screen beats it from then on, and `auto` is how the
  screen says "back to the system". This is the arrangement `zen.views` and
  the panel state already have, and for the same reason: a file cannot be
  rewritten by a keypress, and nothing is written back to it (see "Settings
  file"). A stored word the app no longer knows falls back to the file rather
  than painting nothing, since a stored value outlives the code that wrote it
- **one control per answer, not one control that cycles.** `POST
  /theme/{name}` names the answer, because the row offers all three and the
  pointer may pick any of them; a `/theme/next` endpoint would be a second
  idea of what "next" means, living in the server, disagreeing with the row
  the moment a fourth answer is added. The letter is what cycles, by sitting
  on the next answer round — which is also what lets the key bar say `h theme
  dark`, the answer the press lands on, rather than the name of the row
- **the row is on the Settings screen and set as chips**, like the names under
  it: a small set read as a set, starting at the same left edge, with the one
  in force wearing the selection colours a chosen chip wears everywhere else.
  It is the one thing on that screen the filter line does not narrow, being
  the one thing on it that is not a name
- **the login screen has no theme and reads as `auto`.** It is rendered
  outside the page machinery and carries no pane, which is the same answer it
  gives to every other flag the file sets — and the only one that could be
  right for a screen the app has not been unlocked from yet

## Bookmarked filters

design.md, "Bookmarked filters" asks for nine bookmarks under the digits — a
view and a line each — kept and reached by one key each way, and keys.md has
the keys. This is the wiring (`internal/web/bookmarks.go`, and the section of
the same name in `app.js`).

- **they live in `app_state`, beside the panels and the per-view filter sets.**
  One row holding one query string, `1=@home+%23car&v1=next&7=%23car&v7=archive`,
  so nine slots are one read and one write and a slot nobody has filled costs
  nothing. It is the same argument the panels make: a single-user app has one
  place for screen state, and a bookmark kept in the browser would go with the
  tab it was made in, which is not what the word promises
- **the digit holds the line and `v` plus the digit holds the view**, side by
  side in that one query string rather than one nested inside the other. A
  nested encoding would have to be escaped twice to be read once, and the point
  of the notation is that the stored value can be read at a glance. It also
  makes the old shape a case of the new one: a slot kept before a bookmark knew
  its view has no `v`, and decodes as a line with no view — which is what it
  is. The key layer still applies such a slot to the screen it is standing on,
  where it always did, and `g`+digit passes over it when that screen has no
  filter line either
- **what is stored is the filter set written back out**, not the keystrokes:
  the line is parsed, narrowed to the bookmark's own view and written again by
  `Filters.Query()` (`readableLine`), so a name the app cannot read — or one
  that view does not filter by — is dropped once, on the way in, rather than on
  every use, and the same filter always reads the same way whatever order it
  was typed in. That is the codec rule the box already follows (see "Token
  boxes"), applied at the one other place a line is kept. The narrowing is
  belt-and-braces where the line came off that view's own box, and it is what
  makes the stored line true of the slot rather than of the screen it came from
- **one endpoint, `POST /bookmark`, with `slot`, `view` and `q`.** An empty `q`
  clears the slot, because storing and clearing are the same write with a
  different value; a second route would be a second place to get the numbering
  wrong. A slot outside 1–9 is a 404 rather than a silently ignored write, and
  so is a `view` the app does not filter by (`app.Filterable`) — a bookmark
  pointing at a view with no filter line is an address that leads nowhere. That
  refusal is decided from the raw `q`, before the line is narrowed: narrowing
  to such a view empties any line at all, and a refusal must never arrive
  looking like a slot being cleared
- **the view comes from the page, in the hidden form.** `{{.View}}` is
  rendered into it, so the key layer posts which view it is on without
  working it out from the filter bar's `action` — the server already answers
  that question for everything else on the page
- **it answers JSON when the caller asks for it**, and the key layer does. The
  caret is usually still in the filter line when the digit is pressed, and a
  redirect back to the page would throw away the line being typed — the same
  answer, and for the same reason, that learning a name from a token box gets
  (see "The remembered lists"). The row in the dialog is then filled in from
  what the server stored rather than from what was sent, so the screen never
  shows a line the app would not filter by
- **the dialog is rendered on every page**, like the panel chooser, and holds
  all nine rows whatever is in them. Each row carries `data-view` beside
  `data-line` and reads as the view's full name and then the line, the name
  muted: the line is what is read down the list and the view is what qualifies
  it. The key layer reads both off the row — no copy of the nine in the browser
  — and `0` only opens it where the screen has a filter line, since keeping
  the filter that is up is half of what the list is for. It is the only place
  a filter is kept: a bare digit outside it goes and never writes (keys.md,
  "The map")
- **going to one is the request typing the line would make, on the view the
  slot names**: `/<view>?f=1&q=<line>`. Nothing about applying a filter is
  special-cased for bookmarks, so a bookmark leaves the view exactly as a typed
  filter leaves it — narrowed, remembered for the view, bar up
- **`g`+digit goes to one, and is the half that works anywhere.** The bare
  digit is offered only where there is a filter bar, which is where the nine
  are otherwise spoken for by nothing else; a bookmark that names
  its own view needs nothing from the screen it is pressed on, so it belongs
  with the other goings (see "Navigation"). An empty slot is spent silently:
  the pending `g` is cleared and nothing happens, which is what `g` and any
  other unbound letter already does
- **the view still narrows the line in `viewFilters`.** The UI drops what a
  view does not offer the way the read API always has (`NarrowToView`, see
  design.md, "The filter line"). Nothing the keys send arrives in that shape
  any more — a bookmark is narrowed where it is kept — but a hand-written URL
  and a slot kept before bookmarks knew their view both do, so the rule stays
  where it can catch them. What keeps it honest is that the box is written back
  out of the filters — the token is not left sitting in the line doing nothing
- **the clear mark is out of the tab order and the list takes the focus.** A
  browser opening a dialog focuses the first focusable thing inside it, which
  here is the one control that destroys something; a focus ring on `⌫` says
  "this is what you are about to press", and it is not. `autofocus` on the
  list moves it, and the list wears no ring for it — the cursor is the row
  highlight, and a box drawn round all nine says nothing
- **a row inside a shut dialog is not a row.** These nine stay in the page
  between openings, and `rows()` — which is what `j`/`k` walk — would have
  stepped through nine invisible rows on every list in the app. It now skips
  any row whose dialog is closed, which also catches the answers left behind
  in the unknown-name and link choosers
- **and `selected()` reads the cursor out of `rows()`**, not off the document.
  Skipping shut rows when walking was half of it: an answered chooser keeps
  `kb-selected` on the answer it was on, and a screen that is about one item
  and has no row of its own — processing, an action's page, the doing screen —
  found that leftover as its selection. `l` then asked a link in a closed
  dialog what links it held, got none, and vanished from the bar after the
  first link followed out of an item holding two; the screen's own `d` and `t`
  went with it, being offered only when nothing is under the cursor. One
  definition of what a row is, used by both, is what stops the next dialog
  from reopening this. `tkIdle` asks the same function, because the leftover
  also read as "the cursor is on a row" and switched the background refresh
  off until the next page load

## Snippets

design.md, "Snippets" asks for nine runs of notation under the digits, stamped
onto the meta line in front of you by one press, and keys.md has the keys. This
is the wiring (`internal/web/snippets.go`, `ParseSnippet` in
`internal/app/tokens.go`, and the section of the same name in `app.js`). It is
the bookmarks' twin throughout, deliberately — where a rule here is the same
rule, it is the same code or the same selector rather than a second copy of it.

- **they live in `app_state` beside the bookmarks**, one row holding one query
  string, `1=%40home+%23short&3=%40calls+%23car`. Same argument, same shape: a
  slot nobody has filled costs nothing, and a shorthand kept in the browser
  would go with the tab it was made in
- **there is no second half.** A bookmark is a view and a line, because going
  to one has to land somewhere; a snippet is a line, because it is written into
  whatever screen you are standing on. So the stored value is flat where the
  bookmarks' has `v`+digit beside the digit, and the hidden save form carries
  no view
- **what is stored is the line written back out of the fields it parsed to**
  (`readableSnippet` → `app.ParseSnippet` → `MetaFields.String`), which is the
  codec rule the meta line and the bookmarks both already follow. A slot
  therefore always reads back in the one fixed order whatever order it was
  typed in, and — the half that matters here — a name no remembered list holds
  can never reach a slot at all
- **`ParseSnippet` is the widest of the narrowed lines and refuses the dates.**
  `ParseMeta` takes everything, `ParseProjectMeta` and `ParseSomedayMeta` drop
  to tags (`nonTagField` names what they dropped); this one takes everything
  *by name* and drops the moments, which `dateField` names — the opposite half
  of the same question. A snippet is stamped on many items and a date belongs
  to one (design.md, "Snippets"), and refusing it on the way in is what keeps
  the browser's `BOX_RULES.snippet`, which allows no `dates` either, from being
  the only thing saying so
- **one endpoint, `POST /snippet`, with `slot` and `q`**, an empty `q`
  clearing, a slot outside 1–9 a 404 — the bookmark endpoint's shape. It
  differs in one way: an unreadable line is a 400 naming the problem rather
  than a line quietly stored minus what could not be read. A filter that lost a
  token narrows a list slightly differently and you see the count; a snippet
  that lost one writes a different thing onto an item every day from now on
- **it answers JSON, and nothing here navigates.** The dialog is standing over
  a form full of unsaved words — which is the whole reason this is a dialog and
  not a section of the Settings screen — so the write is a `fetch` and the row
  is filled in from what the server stored
- **the dialog is rendered on every page**, like the bookmarks', and which of
  the two `0` opens is the key layer's answer: `metaBox()` is non-null
  here, so it is the snippets. `META_MODES` is the list it asks against, and a
  reference item's line is in it: material is written on a meta line like
  anything else, and what a snippet holds that the line has no room for is
  dropped exactly as it is on a project's (design.md, "Snippets") — so the
  tags land and the rest does not arrive. That function is also the whole of design.md's
  rule about a screen with two meta lines — the focused box if the caret is in
  one, the first in document order otherwise, which on both project screens is
  the project's — and it is scoped to the open dialog where there is one, so
  the add-action dialog's row is the line in front of you rather than the
  project's behind it. The snippets dialog itself is never that scope
- **a row opens into a real token box and closes back into text.** The box is
  built by the key layer when a row is pressed and removed when it is left,
  rather than nine of them drawn and hidden: a hidden token box is a mirror, a
  completion list and a set of marks that all have to be kept right while
  nobody can see them. The `.line` and the `⌫` are hidden rather than rebuilt,
  because a row is a place and the place does not move because it is being
  written in. One box at a time is what leaves the bare digits meaning what
  they mean outside — the slot's own address — and what keeps one completion
  list on the screen instead of nine
- **while a row is being written, the dialog answers two keys and passes the
  rest down.** `esc` and a bare `↵` close the box; everything else falls
  through to the `[data-tokenbox]` branch below it, so the completion list, the
  marks and the arrow keys are the box's own and are not written twice. The
  branch is placed after the bookmarks' and guards on `topDialog()`, which is
  what lets the unknown-name dialog open over it
- **an unreadable line asks before it closes.** `closeSnippetBox` runs
  `problemsIn` and hands the first problem to `askAbout` with itself as the
  continuation — the same mechanism the filter line uses on `↵`, so a name
  that was simply never created is one press from being created. Both callers
  that could close over that question — opening another row, and closing the
  dialog — check `writingRow()` afterwards and stand down if the question is
  still up
- **the stamp goes through an `input` event.** `stampSnippet` sets
  `box.value` and dispatches one, rather than calling `paintBox` itself: the
  mirror, the marks, the `#today` dot, the project `#↓` mark and the Save gate
  all hang off that one listener, and a second path into them is how one of
  them comes to be missed. What it appends is what the target line has room
  for, counted against that box's own `BOX_RULES` row — so the dropping rule
  is the box's table and not a list of screens
- **the CSS is the bookmarks' rule with a second selector on it.** Two dialogs
  of nine numbered slots are one shape, and a second copy of the width, the
  digit column and the clear mark is how they would come to differ for no
  reason anybody could name. The one rule that is the snippets' alone is the
  box inside a row

The four shapes this was chosen from — nine live boxes, this one, a gutter form
and a section on the Settings screen — are in
`research/snippets-dialog-study.html`.

## View help

`?` opens one centred panel: the view's full name and a single line on what
that view is for. It replaced the global key map, which the key bar had made
redundant — and unlike the map, it says something the bar cannot.

- **it holds what the header used to say.** Nine views carried a muted line of
  explanation under their title ("the ball is not in your court; age is the
  delegation date"). That is worth having and worth reading once, not on every
  visit forever, which is what a permanent line under the title amounts to
- **the text is one line per view, keyed by nav slug** in `viewHelp`
  (internal/web/ui.go), so a detail page shows the help of the view it sits
  under. A page under no view — a single action — has no entry, gets no panel,
  and the key bar drops `?` rather than offering a key that opens nothing
- **a screen with no nav slug of its own asks for its entry by name.** The
  process screen sits under the Inbox in the nav — that is where it is reached
  from and where the highlight belongs — but it is not the Inbox, and showing
  the Inbox's help there answered a question nobody had asked. `page.help()`
  overrides what the slug picked, so the nav highlight and the help panel can
  disagree where they should
- **centred, not tucked in a corner.** It is asked for by name, so it should
  land where the eye already is. The earlier corner placement was right for a
  reference card being consulted while working, and wrong for an answer to a
  question just asked
- the four views that had no such line got one written for them (Inbox, Next
  actions, Projects, Settings), each drawn from what design.md already says
  about that view rather than invented separately — the panel must not become
  a second, quietly diverging description of the app

- **the panel is also where a screen puts anything else it has to explain.**
  The description notation lives there rather than beside the box it describes
  (see "The meta line"), and that is the rule rather than the
  exception: one place per screen, reached by one key that is the same key
  everywhere. A second explanation somewhere on the page would compete with it
  and win, being nearer — and then the panel is furniture nobody opens
- **the schedule syntax is the second thing carried that way** (`page.When`,
  the `whennotation` partial): what "When" takes, what a field may say, three
  worked examples, and what a suffix does. It is on the Scheduler and on both
  schedule forms — the view because the rules are on every row there, the
  forms because that is where the question is asked. Applying the rule cost
  the screens their prose: the New-schedule form used to end in a paragraph
  about one-shots and collapsing, and the edit form in a line about the
  occurrence count restarting. Both said something true, both said it on every
  visit forever, and both now live in the panel. What is left in front of the
  boxes is one placeholder holding the two shapes a rule can take

## Navigation

The rail opens with the `+` capture control (see "Capture"), then lists all 15 views (design.md's "Views", plus the two implementation-level screens Audit and Settings) in one fixed order, under five captions:

| | |
|---|---|
| Capture | Inbox |
| Do | Today, Next actions |
| Committed | Projects, Tasks, Waiting for, Calendar |
| Later | Someday/Maybe, Scheduler, Review |
| Records | Reference, Archive, Audit, Dashboard, Settings |

- **the captions say what a row could only imply.** The order inside them is the order the bar had and nothing collapses or hides: the grouping is a claim about what *kind* of place each view is, not a way to show fewer of them. It costs the height of five captions, which a column has and a row did not — a bar could only put the fourteen in a line and leave adjacency to do the work. "Records" earns its keep twice over, being the same five views that carry no count, for the same reason: they are not open loops to work through

- **Reference is a record and not a "Later".** "Later" is the group of things waiting to be decided or done at some point — a parked idea, a rule that has not fired, a walk that is due. Nothing in the reference pile is waiting for anything (design.md, "Reference"), and filing it under "Later" would have put a permanent pile among three temporary ones and quietly promised that it too would eventually be worked through. It sits first in "Records" because it is the one of those five that is read to find something rather than to look back at what happened

- **item-count badges** sit at the right-hand end of a view's row, for every view except **Reference**, **Archive**, **Audit**, **Dashboard** and **Settings** — those five are not open loops to work through, so a running count adds nothing actionable. The reference pile is the sharpest case of the rule: its number only ever goes up, and a number that only goes up reads as a backlog (design.md, "Reference"). Outlined in the badge palette rather than filled with a colour: the nav already spends red on "the inbox needs emptying" and the accent on "this is the view you are on", and ten filled badges would spend both on something else — see `research/nav-badge-study.html` for the variants this was chosen from
- **the count sits on the row's right edge because the rail gives it one.** It used to hang off the label's top-right corner, and both halves of that reasoning were about a horizontal bar: an inline count there read as a second word in the view's *name*, and it shifted every label after it whenever the number changed. Rows one fixed width wide have neither problem, so the count can sit where a sidebar count belongs. The blanking rule went with it: the jump letters used to land in the same strip of space and had to be given it, and now they have a gutter of their own (see "Keyboard view-jump overlay")
- **where a row is both the current view and the alert, the alert wins the badge.** Standing on the Inbox is not the same as having emptied it, so its count stays red-on-white rather than turning accent — the label already resolves this way, and a badge disagreeing with the label beside it would be saying two things at once
- **a badge is omitted entirely when its count is 0**, never shown as a bare "0". A wall of empty badges is exactly the noise a badge exists to cut through
- **Inbox is the one exception to how the signal is carried**: when its count is non-zero, the nav *label itself* changes color, not just its badge. Design.md treats a non-empty inbox as the one state with a non-negotiable response ("Inbox Zero" run "regularly, and always as part of the weekly review"), so it gets a stronger signal than a small badge can give it
- **while the processing screen is up, the Inbox slot reads "Processing…"** — for an Inbox Zero run or for a single picked item (design.md, "Inbox Zero"). The screen has no nav entry of its own and gets none: it is reached only from a list, and a fifteenth permanent entry for a mode you are either in or not would be furniture that is wrong most of the time. Saying nothing was worse though — the nav marked you as being *on* the Inbox while no inbox was on screen. A label the mode borrows costs no space and puts the phase in the one place that already answers "where am I". Someday/Maybe borrowed the same label for a while, for items processed from that list; it stopped needing it when the inbox became the only source
- **that slot drops its badge and its red for as long as it reads "Processing…"**. The count means the inbox needs emptying and the red says it loudly (see the exception above); both are answered by the fact that you are emptying it at that moment, and an alarm about the thing you are currently doing is noise. Nothing else carries the number at the moment either: the line that read *"Inbox Zero · N left"* was removed with the rest of the screen's prose (see "The processing screen"), so a run currently counts down invisibly. Whether it comes back, and where, is the open question in `research/process-subject-study.html` — and "nowhere" is a live answer, because a count you cannot see is also a count you cannot be discouraged by. The slot stays a link with its `g i` intact: `esc` is the way out (see "Processing from the Inbox") and the nav must not be the one route that quietly stops working

- **doing does not borrow the slot; it highlights the view it was opened
  from.** It used to read "Doing…" there, taken and put back in the browser,
  because the mode was built out of the row and had nowhere else to say what it
  was. It is a page now, and there is a panel whose whole job is saying where
  you are: the title bar reads "Next actions / Doing" and the rail says which
  view that is (see "Panels"). One place answers it, and the nav is left saying
  the thing it always says
- **the slot stays a link.** Every key works on both screens now — the
  processing screen and doing alike — so `g n` is a way out of either, and the
  rail is another. A screen that could only be left one way would be a trap the
  moment that way was forgotten

#### Keyboard view-jump overlay

Vimium-style. Pressing `g` overlays a one-letter tag in the left gutter of
every nav row — a strip the rail keeps permanently empty for it, so nothing has
to move or blank to make room, which is what the top bar had to do to its
counts; pressing that letter jumps to the view; `Esc` clears the overlay
without navigating.

**Which letter belongs to which view is in keys.md, "The map", and used to be
here.** A letter spent on a view is spent exactly as hard as a letter spent on
a button — `d` is the Dashboard and it is Done — and while the fifteen sat in
this file, no single place held both halves of that, which is the split keys.md
exists to prevent. What stays here is how the overlay is drawn and why the rail
carries an empty gutter for it; the letters themselves are keys.

The tag is drawn as an uppercase badge, which is styling rather than the key:
`.ghint` sets `text-transform: uppercase` so that one letter reads as a marker
and not as the first letter of a word. What is pressed is the lowercase letter
keys.md writes down, and what the code holds in `jumps`.

- **the pending `g` is answered before every other key on the page**, beside
  the `m` jump and for the same reason (see "Jumping to a control"). Four of
  the fifteen letters are also buttons, and the prefix is the whole of what
  makes that safe — which it can only be from in front of the keys it is
  protecting. It was read after them until now, so with a row under the cursor
  `g d` completed the row and went nowhere. The
  ordering is not readable from any screen or any rendered page, so it is
  pinned by a test — `internal/web/jumpkeys_test.go`, which reads app.js out of
  the embedded files and checks the two offsets. That is the only place Go
  tests the keyboard layer, and it is here because this is the one invariant
  whose breaking left the app looking entirely correct.
- **a chord pressed while the overlay is up is spent taking it away**, and
  presses nothing. Navigation is bare in every mode (keys.md, "The map"), so a
  modified key is not a jump — and answering it as a button instead would put
  the overlay's letters and the screen's letters on the keyboard at the same
  time, which is the state the prefix exists to prevent.

Three `g` sequences do not jump to a view:

- **`g g` opens the capture dialog** (see "Capture"). The `+` at the head of the
  nav carries a `G` tag of its own while the overlay is up, so the sequence is
  discoverable in the same glance as the jumps, on every view
- **`g z` starts an Inbox Zero run**, at `/process` — exactly `g i` then `z`,
  which is the pair pressed most often, the inbox being the one list the app
  asks to be emptied regularly and always at the weekly review (design.md,
  "Inbox Zero"). It gets no tag of its own, because there is nothing on screen
  to pin one to: the processing screen has no nav entry and gets none (see
  "Navigation"), and the Inbox slot is already wearing `I`. **The key bar
  carries it instead**, beside *"press a marked key"* while the overlay is up,
  and only while the inbox is non-empty — so the bar still never offers a key
  with nothing to do. That state is read off the nav's own alert, which is on
  every page
- **`g 1`…`g 9` go to a bookmark**, which names its own view and so is a
  destination like the fourteen (design.md, "Bookmarked filters"). A digit is
  free after `g` for the reason it is free on the match list: the jumps are
  letters, one per view, and there is no view left wanting a number. It
  gets no tag of its own either — the nine are drawn in a dialog that is shut
  while the overlay is up — so **the bar carries them as a range**, `1…9 a
  bookmark`, and only while some slot is full: the same shape and the same
  rule as the bare `1…9`. A digit with nothing under it clears the pending `g` and
  does nothing else

## The Dashboard

Three forms, one on the screen, one template. `dashboardPage` reads the address's `form` and calls the one read that form needs — `app.Traffic()`, `app.Queue()` or `app.InboxZeroYear()` in `internal/app/dashboard.go` — so the handler is a call and a render like every other one here.

- **a form is a page, and its address says which.** `/dashboard?form=queue`, with Traffic as the form an address that names none (or names nonsense) gets, which is also what the rail's link opens. Not a client-side tab strip: every other screen in the app is a request and a render, a form you can link to and reload is one fewer special case, and the key layer then needs no knowledge of forms at all (see the keys bullet below). The cost is a round trip per switch, on a screen whose slowest read is a few milliseconds
- **one read per form and not one for the screen.** The long page read all nine panels in one call so that two of them could not disagree about the same moment. Only one form is ever on the screen now, so there is nothing for it to disagree with, and reading the other two would be paying for what is not shown
- **the keys are links the page declares, and app.js was not touched.** Each form's name on the line at the top is an `<a>` carrying `data-key="1"`…`"3"` with `data-key-quiet`, exactly as the weekly review numbers its steps, so the bar says `1…3 form` and the digits press the links. `j` and `k` are two more links, `hidden`, pointing at the next and the previous form and wrapping at the ends — `keyUsable` asks whether a control is live and enabled, not whether it is drawn, so a link nobody needs to see is still a key. A declared key is read before the standing map (see "Keyboard"), which is what takes `j` and `k` away from the row and section movement on this screen without a line of script saying so. `internal/web/dashboard_test.go` pins the five links and where each `j` and `k` lands
- **nothing on the screen scrolls, and that is three CSS decisions.** `main:has(> .dash)` stops being the scrollport and becomes a flex box with `overflow: hidden`; the form is a column; and a mirrored form's rows are `flex: 1 1 0` with a `max-height`, so twenty rows share whatever height is left and close up on a short window instead of pushing the page longer. The Inbox zero grid is 31 equal columns of square cells, so its height follows from its width and twelve rows of it stay inside the window at any width the app is used at. `:has()` rather than a class on `main`, because the layout owns `main` and no other screen needed to say anything about it
- **Traffic and Queue are one shape and one function.** `mirror()` takes one number per series per day and lays out the twenty rows — seven days, twelve months, the year — as the *mean of each row's days*. For a count of events that mean is the rate a day and for a level it is the average level, so the two forms are the same sum over different day functions and neither has arithmetic of its own to get wrong. Only days from the record's first day to today are in the mean, which is what keeps the month in progress and the month the app was first used in from being drawn as a collapse (design.md, "Dashboard")
- **`Known` is what tells an empty row from a zero.** A row with no day on record gets no total and no segments; the template writes nothing in the figure's place and draws the bare track. The record's first day is `MIN(at)` over the audit log, and an empty log starts today, so a new database shows today as a row of zeros and everything before it as unknown
- **a bar's length is a flex weight, not a width, and it is a whole number.** `html/template` sanitises every style it writes and silently replaces what it will not vouch for with `ZgotmplZ` — which draws the bar at nothing and looks exactly like "there is no data", the worst thing a dashboard can look like by accident. So `Seg.Weight` is an integer, thousandths of the form's longest bar, written as `flex-grow`, and the track ends in a `<b>` whose weight is the thousandths left over. Weights rather than percentage widths because the track has 2px gaps between segments: widths would add the gaps on top and the longest bar would overrun its track, while flex takes them out of the space it shares. `internal/web/dashboard_test.go` fails on the string `ZgotmplZ` anywhere in any form, and checks the longest bar is written at 1000
- **the left side is the same markup as the right, reversed in CSS.** `.track.l` is `flex-direction: row-reverse`, so both sides list their segments nearest-the-date first and the template has one track partial for both
- **a segment's own figure is its `title`.** The hover layer is the browser's tooltip and nothing else — no script, no positioned element — because the total is already written beside the bar and the segment's figure is the confirmation of a split that was read by eye (design.md, "Dashboard"). A day of the Inbox zero grid says when it emptied the same way
- **there are eight series colours, `--s1`…`--s8`, and they are a fixed order.** They are `light-dark()` pairs on `:root` like every other colour (see "Theme"), each stepped separately for the light and the dark ground. The order is the part that matters: it was checked so that neighbours in a bar stay apart under the common colour-vision deficiencies as well as in full colour, against both `--bg` values, and three of the light steps sit under 3:1 against white — which is acceptable only because no segment is identified by colour alone: the legend names each, and its `title` says its name and figure. Incoming takes slots 1–4, Outgoing 5–8, Queue 1–2 and Kept 3–5; a slot is never generated, so a ninth series is "other" rather than a ninth hue
- **which channels get a colour is decided per read, and the colours go out alphabetically.** `Traffic()` counts the window's captures by `json_extract(snapshot,'$.source')` — the channel is not carried onto whatever the item became (design.md, "Where it came from"), so the snapshot on the `created` entry is the only place a year of them exists. More than `maxSources` (four) and the largest three keep their names while the rest are one segment, "other". Slots are then handed out in alphabetical order of the names that survived, so a channel overtaking another does not repaint either
- **the days are bucketed in Go, against the configured timezone.** SQLite stores every timestamp as UTC RFC3339, so grouping by day in SQL would group by UTC days and put a late-evening capture on tomorrow. The queries return bare timestamps and the forms bucket them through `a.loc`, which is the same rule `Today()` obeys and the only zone allowed to decide what day something was on
- **the rows are built newest-first in Go, not reversed in the template.** `spans()` counts backwards from today, so the slice the template gets is already in reading order and `Now` is the first row it emits rather than something a reader has to look for at the end
- **Queue is counted off the items and not replayed.** A day's figure is "created on or before the day's end and not completed by then", read straight from `actions`, `projects`, `someday_items` and `reference_items`; a next action is a project that is open at that moment and has an open action in it, counted once. That makes the form "what I still have, seen day by day" rather than a reconstruction — something deleted since is missing from the days it was open on, and an action's `project_id` is the one it has now. Accepted, and said out loud in design.md. The cost is days x items in memory per read, which at a year and a few thousand items is under a millisecond
- **the inbox's level is replayed backwards from what it holds now.** `InboxZeroYear()` sums the log's `+1` for a capture and `-1` for every answer, and sets the level before the first entry to *the inbox's real count minus that sum* — so the replay ends on the truth by construction. Run forwards from zero, one entry missing anywhere in the log's past would leave every later day off by one and no day would ever read empty again; anchored on today, the same fault spoils the days before it and leaves the recent ones right, which is the right way round for a screen read from today. The level is clamped at zero where it is read, not where it is kept
- **the two marks are inline SVG symbols, drawn once and used per cell.** A `<symbol>` each for the tick and the face, `currentColor` throughout so `--ok` and `--danger` on the cell paint them, and the tick's stroke is `--bg` so it is cut out of its square in either theme. The classes are `hit` and `miss` rather than `empty` and `open`, because `.empty` is already the stylesheet's word for a list with nothing in it
- **`pct`, `dur`, `Bar` and `HumanDuration` went with the panels that used them.** Nothing else in the app drew a percentage bar or worded a duration, and a helper kept for a caller that no longer exists is a claim about the code that is not true. `countBy` stays variadic; the remembered lists still use it

### What is not built

- **the six panels the long page had beside these.** What the inbox became, the ages, the practice, how much of Next is workable, the oldest thing in each view and the backlog are in none of the three forms (design.md, "Dashboard"). Their queries are in the history of `internal/app/dashboard.go` and each would come back as a form of its own
- **the database's one index was earned by a panel that is gone.** `idx_audit_item` exists because the ages panel paired every leaving event with its creation as a correlated subquery (see "Storage"). Nothing does that now. It is left in place: the forms still read the log by `item_type`, which is its leading column, dropping it would be a schema change made to save nothing measurable, and the first panel to come back would want it again
- **the read API does not carry any of it.** design.md's "The read API" is "any view, with the caller's own filters", and the Dashboard is not a view in that sense — it has no items to answer with and no filters to take. So an agent asked "is my system keeping up?" still cannot answer it, which is a gap in the design principle about being AI friendly rather than an oversight here
- **a form does not remember itself.** The rail's link and `g d` always open Traffic, whichever form was left. Remembering would be one more piece of state for a screen that is one keypress wide

## Keeping an open page current

A rendered page is a snapshot of the moment it was asked for, and two things
put items in without asking it again: `fireSchedules` at the day boundary, run
lazily from the request middleware, and `POST /api/capture` — remindersync, a
phone shortcut, or any other caller. Both used to leave the badge and the list
saying the number from before until something was navigated, which is the one
thing a count in the corner of the screen must never do.

- **two polls, each asking for the page's own URL and taking one piece of the
  answer.** `hx-select` lifts the rail out of one response and `<main>` out of
  the other, so there is no fragment endpoint rendering the same counts a
  second time and no second thing to keep in step with the page it summarises.
  It costs one extra render every 30 seconds, which on a single-user app is a
  handful of SQLite reads
- **the rail refreshes unconditionally; the list only while the screen is
  idle.** A badge is a number in a corner and replacing it can interrupt
  nothing. Rows are the thing being worked through, and the keyboard cursor is
  a class on one of them — a refresh mid-processing would drop it and move what
  was under it. `tkIdle()` is the whole condition: nothing selected, nothing
  being typed into, no dialog up
- **a cursor therefore holds the list still, and `esc` lets it go.** That is
  the rule design.md states, and it is deliberate rather than a side effect of
  where the condition landed: it is a way to say "leave this alone" without a
  setting, and the badge climbing beside a held list still says something
  arrived. A focused *button* is pointedly not busy — it is where the last
  click left the focus, and counting it would switch the refresh off for the
  rest of the page's life
- **the title bar rides on the rail's poll, out of band.** Its view crumb
  carries the count the badge does (see "Panels", and design.md, "Panels"),
  and it sits outside both `<nav>` and `<main>` — a
  refresh that left it alone would have the two panels disagreeing about one
  fact, which is a worse state than the staleness this exists to fix
- **the rail carries `data-inbox`, so the pane's flag can follow it.** "The
  inbox needs emptying" is read off the pane and not off the rail, because the
  rail is a panel and can be off (see "Navigation"); the fresh count arrives on
  the rail and the swap hands it across the last step. Without it the badge
  would go red while the key bar went on not offering `z`
- **`htmx:afterSwap` returns early on a rail swap.** That handler was written
  for `hx-boost`, which replaces the whole body, and it restarts the doing
  timer from zero — left to run on a timer, a doing screen would count the same
  half-minute over and over. A rail swap re-reads the two things above and
  nothing else
- **a poll only swaps a response that is a page.** A session that has gone
  follows the redirect to the login screen, which has no `<main>` at all, and a
  select that matches nothing swaps in nothing. Leaving the screen as it was
  beats blanking it
- **a poll is recognised by what it swaps, not by the element that asked.**
  `htmx:beforeSwap` is dispatched on the target and htmx's own `triggerEvent`
  overwrites `detail.elt` with whatever it dispatches on, so the test above
  read `data-poll` off `<main>` or `<nav>`, never found it, and let every
  response through — including the login page, which duly blanked the screen
  the test was written to protect. The targets answer it exactly instead:
  `main` is the list poll, `nav` is the rail's, and everything else on the page
  is `hx-boost` and swaps the body
- **and it leaves the screen where it stands.** The list poll swaps `<main>`
  itself, which is the scrollport, so the same list arriving again arrived at
  the top of itself — on a list taller than the window, standing still for 30
  seconds was enough to lose your place in it. The offset is handed across the
  swap by the same handover a row action uses (see "Keyboard"), which is the
  same argument twice: a page change nobody asked for must move the screen
  least of all
- **a screen that is a step inside a view never refreshes its `<main>`**, and
  the answer comes off the trail rather than off a second list of view names: a
  second crumb *is* what "this is a step, not a list" means, so the two cannot
  drift apart. That is what keeps the processing screen out of it while it is
  borrowing the Inbox's slot
- **30 seconds**, and no push. SSE would make it instant and would add a
  connection to hold open, reconnect and reason about behind a proxy, for a
  delay nobody in a one-person app is sitting and waiting on
- **and an item's own screen asks when the window comes back.** A Claude
  session changes the item a screen is about while you are in Herdr, and the
  screen has no poll, being a step. So every page carries `data-mark`, where
  the audit log ended when it was drawn, and on `focus` the key layer asks
  `GET /mark` where it ends now and reloads if the two differ. Switching back
  is the moment the change matters, and that is the one moment this costs a
  request. It is still no push, for the reason above. Not over unsaved work
  and not under an open dialog, by the rule every refresh here keeps; a list
  that its own poll has already brought up to date also reloads once, which
  is a redraw too many and not worth a second rule

## The meta line

An action's form is a title, a project, a meta line and a description
(design.md, "Writing an action"). `internal/app/tokens.go` is the codec between
what is written on that line and the columns behind it; the description goes to
its column exactly as typed and is never read.

- **the meta line sits under the title, above the description.** On the
  processing screen the project control keeps its place between them: the first
  two fields are what this is and where it lives, which are the two decisions
  being made there, and metadata is not one of them
- **the box is set in the monospace face the notation is set in everywhere
  else** — the `?` panel's terms, the audit log. It also stops `@home` and
  `#short` reading as words in a sentence, which is half of what they were
  doing wrong inside the description
- **the columns stay the truth; the text is parsed into them and rendered back
  out of them**, not the other way around. The app changes those fields from
  outside the box — picking for today, a finished action waking whatever was
  waiting on it, a delegation restamping the clock — and if the text owned
  them, every one of those would have to rewrite prose. This way each is a
  column update, and the box shows the new truth next time it is opened
- **a `snooze:` naming an action stores the action, never the words.** The
  title is resolved to a row id on the way in and the line is written back out
  of that row's *current* title, so renaming the blocker cannot leave the line
  naming something that no longer exists — the same rule a date word follows,
  and for the same reason. It is also why both spellings can be accepted and
  only one written: `snooze:#42` and `snooze:(Buy the frame)` reach the same
  column, and the column is what the line is rendered from
- **resolving it needs the siblings, so they travel on the `Vocabulary`.**
  That type already carries what a name means right now — the remembered
  lists, and the day a relative date word counts off from — and a sibling
  title is one more name whose meaning is current. `VocabularyIn(projectID,
  self)` is the constructor that fills it; with no project there are no
  siblings, which is what makes a sibling snooze refuse itself on a standalone
  action rather than needing a rule written for that case
- **the notation resolves, the domain validates.** `resolveSibling` answers
  "which action is this", and `checkBlockerTx` answers the questions that need
  the graph and the transaction: same project, still open, and no ring. Two
  layers because the parser has no database and the database has no opinion
  about spelling
- **`#today` is applied by comparison, not written over.** It sits behind
  `ToggleTag` rather than being a field on `ActionFields`, because writing it
  over would restamp a clock nothing asked to restamp
- **a token has to start a word and carry a known name.** The word boundary
  alone already excludes `andres@home.example`; the vocabulary check excludes
  `invoice #12345` and everything else. They are design.md's anti-drift rule
  rather than a new invention — what has changed is what happens to the
  remainder
- **what the parser did not take is refused, and this is the one rule the split
  moved.** `ParseMeta` hands back a leftover and treats a non-empty one as an
  error, so nothing is saved. While prose and notation shared a box the
  leftover *was* the description, so an unknown name needed no answer; now
  there is nowhere for it to go that is not a lie. `parseTokens` stays
  underneath, returning what it could not read, because the round-trip test
  needs to look at a leftover without the refusal in the way
- **an unknown name still cannot be created from here.** design.md, "Contexts",
  says the app should offer to add it behind a confirm; it does not, and never
  did — `settingsAdd` is the only place a name is learned. The refusal names
  what it did not recognise, which is as far as this goes for now
- **dates use a third notation**, `due:2026-09-20` and `snooze:2026-09-20`.
  Neither is a name off a list, so neither is an `@` or a `#`; spelling the key
  out keeps them readable without a fourth sigil to learn
- **a date may also be written as a word**, and `resolveDate` turns it into the
  date it names before anything is stored: `tomorrow`, the seven day names, and
  a count of days spelled `3days` — with `3d`, `1day` and `3day` accepted
  alongside it, because refusing a number followed by the word "day" is being
  pedantic about grammar the app understood perfectly well. Resolving on the
  way in rather than keeping the word is what stops the field having two
  answers (design.md, "Time fields"), and it is why `WriteMeta` needs no say in
  this at all — it has only ever had a date to write. A day name counts
  forward 1–7 days, never 0; `snooze:today` and `snooze:0days` are refused by
  name, while `due:today` is not
- **the day the line is read on rides on the `Vocabulary`.** A relative word is
  a word whose meaning is a day, so it belongs where everything else a name
  means right now already lives, rather than as a fourth parameter threaded
  through `ParseMeta`, `ParseProjectMeta` and `parseTokens`. `App.Vocabulary()`
  fills it in from `App.Today()`, so the words resolve against the app's single
  clock and not the browser's — and because the vocabulary is rebuilt per
  request, a page left open overnight cannot resolve yesterday's Friday
- **a project's line goes through the same codec, narrowed.** `ParseProjectMeta`
  runs the same parser and then refuses, by name, everything a project does not
  have — a context, a size, a due date, `@waitingFor`, `#focus`, `#today`, and
  a snooze naming an action. Narrowing after the fact rather than writing a
  second parser is
  what stops a project's line becoming a second dialect of the same notation,
  and `WriteProjectMeta` goes back out through the same writer for the same
  reason
- **one definition of the fields an action is written in.** The `actionfields`
  template is used by an action's own page, the processing screen, the
  add-action dialog on a project form and the screen a project adds an action
  on. The project control is the only difference between them — a picker, a
  fixed name, or nothing where the screen has already answered it — because
  four copies of a form is exactly how the meta line would have ended up on
  three of them
- **the meta line has a fixed order** — context, waiting-for, size, focus,
  today, tags, then the dates, and last of all the snooze that names an action.
  It is pinned by a test, because a codec that reorders on every save would
  churn the field forever. The sibling snooze sits at the end because it is
  the only token that carries a whole title, and a long bracket in the middle
  of a line of short names is what makes the rest of them hard to find
- **neither box carries a placeholder.** This app has one user, who wrote the
  spec: there is no first pass to onboard and no stranger to reassure, so a
  line of instruction under a control is read for the hundredth time by the
  person who decided the behaviour. Explanation goes in the `?` panel, which
  is opt-in, or nowhere
- **the notation is documented in the `?` panel**, not beside the box. Extra
  explanation has one home in this app, and a fold under the field was a second
  one — a screen that answers "how does this work?" in two places has neither
  answer where you look first. The panel carries the syntax and the remembered
  names together, because a name that is not on those lists stays prose: the
  list *is* the difference between metadata and text
- **an action's own page gained a help entry to carry it.** A detail page sits
  under no view and so had no panel at all (see "View help"), which was right
  while it had nothing of its own to say — it now holds the line an action's
  metadata is written on, and that is exactly what the panel explains
- **a refused line is handed back differently in the two places it can be
  written.** The processing screen bounces: everything typed comes back with
  the reason above it, nothing is written and the item is untouched, which is
  the same non-answer as leaving. An action's own page returns the error as a
  plain 400, which is what every parse error there has always done. The reason
  given here used to be that the form is one browser Back away — that was
  wrong, and the schedule form is where it showed: under `hx-boost` nothing
  navigates, so there is no Back to press and a 400 is simply invisible. What
  makes the plain 400 honest now is the net that renders it as a banner (see
  "A refused post is never silent"); a second render path here is still not
  worth it, because the line comes back untouched in the box you typed it in
- **nothing finishes a form from inside a multi-line box.** Plain Enter in a
  textarea is a newline, and the description box is a textarea; `ctrl-enter`
  used to be the key that finished a form from there, and from a list row
  inside one. It went with the other chords: the form's own letter does it
  from command mode — `esc`, then `s` or `c` — and with a row of a project's
  draft list selected the same letter still means the form, since `enter`
  there belongs to the row. `submitScope` remains, for the unsaved-work
  question, which presses the screen's own button on the way out

## Writing an action

One form, wherever an action is written (design.md, "Editing items"): the
fields live in the `actionfields` partial and every screen that writes one
uses it — the processing screen, the add-action dialog on a project being
made, the next action open inside a project form, the screen a project that
already exists adds one on, and the action's own page. The project control is
now the same on all of them: `Fixed` says which project this action belongs to
and cannot be changed, and no `Fixed` at all means the screen has answered it
elsewhere. There was a third answer, `Picker`, on the processing screen's form
alone — where an action lives is a question of its own now, asked before any
of these boxes exist (design.md, "Inbox Zero"), so the partial has one project
control instead of two and the screens differ by one thing fewer.

Three of the partial's parameters are about the form around the fields rather
than about the action, and all three exist so that a project form can hold one
without a second copy of the fields (see "Writing a project"): `Prefix` goes in
front of every name, because a project form already owns `title` and `meta`;
`Form` names the form the boxes belong to when they do not sit inside it; and
`Required` says whether a title has to be there, which it does not for the
empty boxes of a project with no next action — one that is stalled, or one
whose every open action is asleep.

- **adding a *further* action to a project is the dialog, on the page.** The
  first is not added at all — it is the boxes the page already carries under
  "Next action" (see "Writing a project"), so this control and its key belong
  to the actions after it. It has been three things. A `<details>` under the
  action list, which was the app's four fields in the one shape that had to be
  unfolded before it could be written in. Then a screen of its own,
  `action_new.html` at `GET /project/{id}/addaction` — the form as a page,
  which is what the form is everywhere else. Now the same `draftdialog` the
  screens that create a project use, writing a row the page's one Save commits.
  What moved the second time was not the form but what the page around it
  holds: once the project's page says out loud that it is carrying unsaved
  work, a control under the list whose job is to navigate away is the one thing
  on the screen that throws that work out
- **the screen is still there and nothing links to it.** `GET
  /project/{id}/addaction` and the `addaction` verb both answer as they did, so
  a bookmark or an old link lands on a working form; the button under the list
  no longer points at it. Kept rather than deleted because it costs one route
  and one template, and a URL that used to work and now 404s is a worse answer
  than a screen nobody opens
- **the button carries `a`**, the same key the project branch of processing
  gives the same act, and it is a `<button type="button">` on all three screens
  now rather than a link on one of them. The key bar advertises a control only
  if the control is on the page, so nothing had to be added for the key to
  appear under a project and nowhere else (see "Keyboard")
- **the dialog's create button is gated like every other**, by the title being
  required — so it opens dead and the bar offers `↵` only once there
  is something to create, with no rule of its own (see "Create buttons")
- **the "no next action left" ask no longer opens anything** — and, since it
  stopped being a panel at all, no longer says anything either. It used to
  unfold the box; then it said a sentence over the same button, one press
  away; now the marked `Next action` heading over an empty box is the whole of
  it, and there is no press at all — the box is on the screen (see "Writing a
  project"). A screen that opens with a form already
  open is a screen that has decided what you came to do, and the ask is a
  question, not an instruction
- **a refused meta line is a plain 400 here**, the way it is on an action's own
  page rather than the way it is on the processing screen: nothing is written,
  the reason arrives as a banner (see "A refused post is never silent"), and
  the line comes back in the box you typed it in
- **a completed action reads with no control on the screen at all.** Its one
  button, Undone, is in the bar wearing `d`, and the page is what design.md,
  "Completion" asks for: text, and a way to lift the freeze

- **each field's name sits beside its box**, in the app-wide gutter rather than
  on a line of its own — see "A field's name sits beside its box, not above it".
  The partial is where the `.gutter` label and its `.lb` span are written, so no
  screen that writes an action can drift out of the alignment
- **an action opened from a list shows its project and cannot change it.**
  `Fixed` with the project's title. It is not a missing control: moving an
  action between projects is Detach and Attach (design.md, "Reshaping items"),
  and a picker here would be a second way to do it that skips the rules those
  two carry
- **`Fixed` empty draws no row at all**, and that is how a task's page has no
  Project line: the template passes `ProjectTitle` straight through, so the
  field is there exactly when there is a name for it and the branch is the
  absence of one rather than a test for a placeholder (design.md, "Editing
  items"). It used to be `or $a.ProjectTitle "<standalone>"` on both halves of
  the page, which is how "none" came to be spelled as a value — a string
  invented in the template and then needed again in `ui.go` for the Task
  branch, so that a word for nothing existed twice and looked like data. The
  read-only half now drops the row for being empty, the way it already drops an
  empty Meta and an empty Description
- **Save stands in the same row as Complete and Delete**, though each of those
  is a form of its own and Save belongs to the form above them. HTML's `form`
  attribute is what allows it: a button outside a form can name the form it
  submits. The alternative was nesting forms, which is not allowed, or a Save
  button on its own somewhere else, which is the layout the row exists to
  avoid. `submitButton` looks for the outside button by that attribute, so the
  gate and the unsaved-work question find it the way they find any other
- **and that row is in the key bar now**, not under the dates — see "The key
  bar is the buttons". The row still exists in the template and is still what
  gets pressed; what changed is where it is drawn. Every argument above
  survives it, because all of them are about which controls belong together
  and in what order, and the bar draws them in that order. The one thing that
  moved within the row is Delete, which is now last, beside Back: `s save` and
  the screen's own answers follow the screen keys in the bar, and Delete left
  where it was would have sat among them
- **Save is dead until something has changed.** `data-dirty-save` on the form
  and a comparison against each field's own `defaultValue` — which is what the
  server rendered, so nothing has to be remembered. It composes with the
  existing gate: a form that is both incomplete and unchanged is disabled for
  both reasons, and the bar simply does not offer `s` while the button is
  disabled (a key on a control that cannot be pressed is not a key)
- **`esc` leaves without saving**, through the `data-cancel` every abandonable
  screen already carries, and the label beside it says `back` rather than
  `cancel` because that is what it is here. The fields do not open focused, on
  purpose: an action is opened to look at at least as often as to change, and
  a focused box would cost a press on the way out and take `j`/`k` with it
- **saving goes back where the screen was opened from**, the same place `esc`
  goes — the difference between them is only whether the changes were kept.
  Where that is comes from the URL if the screen was asked to carry it, and
  from the Referer otherwise (`parentView`), which is what a list link leaves
  behind. It rides on the form as a hidden `back` field so it survives the post
- **delete says where to go.** This was the bug that started this: the delete
  form posted and `back()` sent the browser to the Referer, which was the page
  of the action that had just stopped existing — a 400 that htmx does not swap,
  so the screen sat there looking untouched while the item was gone and the
  nav badge stale. It carries `back` now, like every other form on the screen
- **so does Complete, for the same reason one level along.** It carried no
  `back` either, so `back()` fell to the Referer — this page — and completing
  an action left you standing on it: first as the edit form with the button
  flipped to "Undone", and since the freeze as the read-only record of what
  you had just finished (see "Reading a completed item"). Either way the press
  read as having failed while the action really was done, and either way the
  screen you were left on was not the one you were working in (design.md,
  "Editing items"). The doing screen's complete form carries `back` for exactly
  this reason (see "Doing"), and it is the same form posting to the same verb —
  so this is the page catching up rather than a new rule. It also makes
  `Undone` the one form on these screens that carries no destination, which
  is what "Reading a completed item" says of it
- **the project ask carries the destination on.** When the completion leaves
  the project with nothing open, the redirect to `/project/{id}` adds
  `?from=` the `back` that was posted, so the screen asking the question hands
  the way out along and Back there still reaches the view the action was opened
  from. Without it the chain broke at the ask: a project's page reads its Back
  off the Referer, and the Referer at that point is the action's page, which is
  not a view — so it fell back to `/projects`. The one `back` it does not pass
  on is the project's own page, which is where an action opened from its
  project comes back to: a screen cannot be its own way out
- **promoting is a screen, not a fold-out.** It was a `<details>` on the action
  page holding a second, smaller project form — a fourth way to write a project
  and the only one without the drafts list. It is the project form now
  (`promote.html`), seeded with the action's title, its description on the
  first draft and its tags on the project's meta line, and read by the same
  `projectFromForm` the Project branch of processing uses — which seeds a
  captured body the same way, into the first draft and never into the DOD (see
  "Stage two"). `promoteFromForm`
  and its `paction` fields are gone
- **the trail says which screen this is, not which item is on it.** "Next
  actions / Edit action", not the action's title: the title is the biggest
  thing on the page already, and the crumb answers "where am I". The item's
  own name is still the browser tab's title, which is where a name belongs
  when the app is not the thing on screen. Which of the two nouns it uses —
  "Edit action" or "Edit task" — is read off the action's project, and the
  screen above it, when the action was opened from one, is a step of the same
  trail (see "Panels")
- **the dates sit under the form, over the buttons.** `created … · next for …`
  opened the page for a long time, which put the one line on the screen that
  cannot be edited where the eye lands first and pushed the Title field down
  a row for it. They are read, not written, and nothing on the form is decided
  by them — so they go where reading them pays: directly above Complete,
  Delete and Back, which are the buttons that want to know how long this has
  been sitting there before they are pressed
- **`completed` moved with them and is not an age.** It leads the line rather
  than trailing it, because it says what this action *is* and the dates only
  say how long it has been that way — and it stays on the screen when `e`
  takes the dates off (see "Ages are hidden by default")
- **the line is a flex row, so it disappears rather than emptying.** With the
  ages hidden the `<p>` has no flex items left and takes no height, and the
  form sits straight on top of the buttons with no gap where a line used to be
- **all of this is the page an *open* action gets.** A completed one is frozen
  and opens with no form on it at all — see "Reading a completed item"

## The verb a title opens with

design.md, "Verbs" is the rule; this is what it is built out of. The short
version: a remembered list, a suffix rule for Russian, a class on the input,
and no server-side validation anywhere, because nothing here refuses anything.

- **it lives in `app.js` and only in `app.js`.** The whole feature is a border
  colour, so there is nothing for the server to decide and no second copy of
  the rule to drift against the first. The list reaches the page the way the
  contexts and tags do — `data-verbs` on the `.pane`, from `p.Vocab.Verbs`,
  on every page because any page may hold the box. What the server owes this
  is exactly two things, and `internal/web/verbs_test.go` pins both: the list
  on the page, and `data-verbcheck` on the box. Either one missing is a check
  that never fires, which looks identical to a check that passes
- **`data-verbcheck` is on the action title and nothing else.** One attribute
  on the shared `actionfields` partial, so all five screens that write an
  action get it and no other box in the app can. A project's title box is
  deliberately not marked — design.md says why, and a `.notverb` there would
  be asking for the one kind of title a project must not have
- **the same attribute is on a review row, and the mark is a badge there.**
  `markVerb` reads the value of an input and the text of a row's `.title`, and
  says it in a border on the one and in a `.noverb` badge on the other — a box
  has no room for a word beside it, and a row has no border to colour. It is
  one rule with two ways of being drawn rather than two checks; adding the row
  needed no change to `startsWithVerb` at all
- **the badge is rendered hidden and unhidden by the key layer**, rather than
  being added to the row when the script runs. Two reasons, and the first is
  that a row which grows a word after the page has settled moves the line
  under the cursor. The second is that the check is client-side, so a page
  whose script never ran has to say *nothing* — markup added by the server and
  shown by the server would flag every row, and the honest failure here is
  silence. `[hidden]` is `!important` at the top of `style.css`, so the
  attribute decides and no class of ours can draw the badge anyway
- **only an `action` row gets it**, decided in `review_step.html` by the
  item's `Type`. `reviewItem` already carries one, so nothing new had to be
  computed; a project, a someday item and a schedule are not actions and have
  no verb to miss. `internal/web/verbs_test.go` pins both halves of design.md's
  rule: the badge is on `/review/next`, and `/next` — the same actions, worked
  from rather than walked — has no trace of it
- **Russian is a suffix rule and English is the list**, which is the whole
  reason the list is the design rather than a library. A Go part-of-speech
  tagger would be English-only, would need a second process for Russian, and
  would still accept `milk` — the tagger is right about the language and wrong
  about the title. `RU_INFINITIVE` is `(ть|ти|чь)(ся|сь)?$`; the reflexive tail
  rides behind the ending rather than replacing it, which `Разобраться с
  договором` found
- **the Russian rule fails towards silence, on purpose.** The nouns that end
  the way an infinitive does are excluded by `ость$` plus a named list, and
  the named list is deliberately short. A noun slipping through is a mark that
  does not appear; a rule that overreaches marks a title that was written
  correctly, and that is the failure that teaches you to ignore the border.
  `есть$` was a rule for exactly as long as it took `Прочесть отчёт` to walk
  into it
- **an empty box and a box opening with a digit are different answers.**
  `startsWithVerb` tests the raw value for emptiness *before* taking the first
  word, because stripping punctuation off `2 letters` leaves the same empty
  string an untouched box does — and `2 letters` is as far from a verb as
  `milk` is
- **`app.FirstWord` is the second copy of the tokenising, and only of that.**
  The rule is not duplicated; the server needs the first word solely to count
  how many actions open with each verb, which is what makes a hundred seeded
  words prunable. Both copies are kept deliberately dumb — trim, split, strip
  non-letters, lower — so there is little in them to drift
- **the seed runs once, guarded by `app_state.verbs_seeded`.** A seed applied
  on every start is a set of defaults, and a word you cannot take off the list
  is not one you keep. The seed is English only: the infinitive rule already
  answers for ordinary Russian, and seeding a language the rule handles would
  put a hundred chips on Settings to no effect
- **`--warn`, and themed.** Solid rather than dashed, because dashed already
  means "not written down yet" on an unsaved field and this is about what *is*
  written; and 2px, because a 1px border in a colour is a border one screen
  away from being the same border. Not `--danger`, since nothing here went
  wrong, and not the key bar's fixed yellow, which means "you are typing in
  Russian" and has to shout across a page — this one is a border on the box
  the eye is already resting on (design.md, "Theme")
- **the mark is repainted where every other box state is**: on `input` for
  the box being typed in, and in the three places that rebuild a screen —
  first paint, an htmx swap, and the filter line replacing `main`. Painting it
  on load is what makes ignoring it cost something, because that is the press
  that puts the border back the next time the action is opened

## Reading a completed item

A completed item is frozen (design.md, "A completed item is frozen"), so its
page reads and does not write. The screens are the ones it already had, in a
second shape.

- **the freeze is in `internal/app`, not in the templates.** `ErrCompleted` is
  what `UpdateAction`, `CompleteAction`, `DeleteAction`, `SetNext`,
  `SnoozeAction`, `Detach`, `ToggleTag`, `Promote`, `UpdateProject`,
  `CompleteProject` and `DeleteProject` refuse with, through two loaders —
  `openActionTx` and `openProjectRowTx` — that every write goes through
  instead of the plain ones. A rule kept only in the templates is a rule a
  second tab walks around, and the buttons are the smallest part of it: the
  API, a page left open since yesterday and whatever the next way in turns out
  to be all arrive at these functions
- **`UncompleteAction` and `UncompleteProject` are deliberately not guarded.**
  Clearing `completedAt` is what lifts the freeze, so a guard there would make
  it permanent. They are the only two writes that take a completed item
- **`ToggleTag` gets its own check** (`refuseCompletedTx`), because it is the
  one write that touches an item without loading it — it knows a type and an
  id and nothing else. It is also what `pick` posts, so `t` on a row is
  covered by the same line
- **the fields are set in text by `actionread` and `projectread`**, partials
  beside `actionfields` and `projectfields` and carrying the same labels in the
  same gutter and the same order. Not the form with its boxes disabled: a
  dead box still looks like something you could type in, and four of them are
  four boxes tall for two lines of content. Empty fields are dropped
  altogether — an empty box says "nothing here yet", an empty line says nothing
- **the description is prose here and nowhere else.** Everywhere it is
  written it is a `<textarea>`, which can hold no links, so the links it holds
  are chips beside it ("Links in item text"). With no box there is no need:
  `linkify` makes them live in the words themselves
- **one button, and it is `Undone`.** It carries no `back` field, unlike
  every other form on these screens: the point of pressing it is to have the
  item open and editable, so the redirect falls through to the Referer and
  leaves you on the page you pressed it on — which has just become the form.
  The view it was opened from no longer holds it anyway
- **and the form it becomes has Done on the key that was just pressed.** Undone
  is `d` (keys.md, "The map"), so a doubled press would bring the item back
  and finish it again with today's date on it. The form carries
  `data-deaf-after`: its submit leaves a note in `sessionStorage`, and the
  page that arrives is deaf to `d`, `⌫` and `b` for `anim.ms` — the arriving
  half of the mechanism in "A moment that shows itself", with no effect
  attached to it, because nothing left the screen for one to be about
- **the crumb says "Completed task" / "Completed action" / "Completed
  project"** rather than "Edit …", because the crumb has always said what this
  screen is, and the `?` panel's notation section is left off with the meta box
  it explains. The task/action half is the same question an open action's crumb
  asks — whether it has a project (see "Panels")
- **a completed action's row is marks, not controls.** The `actionrow` partial
  renders `☑` as a span where the checkbox form would be — the same span the
  Archive's own rows have always used — because that form posts `/complete`,
  and pressing it, or `c`, would restamp the moment the work was done. With no
  form in the row, `submitIn` finds nothing and the row keys are inert without
  needing to know anything about completion
- **the pick dot's place is held open and hidden** (`.pick.gap`) rather than
  dropped, so a finished action in a list of open ones keeps its title in the
  same column. This is the opposite of what the "Out of time" rows do, and for
  the opposite reason: there, the whole list has no such column, and reserving
  the gap would claim a control is there and unavailable; here, the row beside
  it has one
- **the screens behind the removed controls turn a completed item away** —
  `promotePage`, `projectAddAction` and `doingPage` redirect rather than
  render. A bookmark or a stale tab would otherwise open a form whose submit
  the app refuses, which is a worse answer than not opening it

## Writing a project

A project and its actions are created in one submit, because until that submit
there is nothing for an action to belong to — design.md will not make a project
without one. So the screen holds the actions itself: the first in boxes of its
own, and the rest as rows of hidden fields inside the form.

- **the first action is `actionfields`, open under a "Next action" heading**,
  and the rows are what follows it under "More actions". design.md will not
  make a project without an action, so the one action that is mandatory is
  written rather than added — it was behind the Add button, which said "add"
  about the only answer on the screen that could not be left out
- **it posts as the first of the repeated fields the rows carry** —
  `atitle`, `ameta`, `adescription` — so the server reads one list of actions
  and the plan's order is the order they are on the screen. One reader, and
  the open boxes are not a second shape for the same thing
- **the names are `a`-prefixed because a project form already owns `title` and
  `meta`.** `actionfields` takes a `Prefix` for it, so there is still one
  definition of the fields an action is written in rather than a fourth copy
  with different names (see "Writing an action")
- **the fields are `projectfields`, and their names sit in the same gutter**
  every other form uses — including "Definition of done", which is the longest
  name in the app and so the one that sets the gutter's width (see "A field's
  name sits beside its box, not above it")
- **an empty DOD on an existing project draws a red border on the box**, from
  `data-dodcheck` and a `.nodod` class, both built exactly like the verb mark:
  the whole of it is a border colour, so it lives in `app.js` and the server
  only owes the attribute (see "The verb a title opens with"). Two pixels solid
  like `.notverb`, in `--danger` rather than `--warn`, because this is the error
  state design.md names and not a wording the app would prefer — and `.nodod`
  beats `.unsaved` on specificity, so a DOD just cleared reads as wrong rather
  than as unsaved, which is the more useful of the two things it is
- **the attribute is the `Required` branch read the other way.** `projectfields`
  puts `required` on the box where a project is being created and `data-dodcheck`
  where one is being edited, from the same parameter — so the two can never both
  be on, and no screen can acquire the mark by being added later without saying
  which kind of screen it is. On a create form the gate is what speaks, and it
  already does (see "Create buttons")
- **an action written here is a row, not a saved thing.** Three hidden fields —
  `atitle`, `ameta`, `adescription` — zipped by index on the server. Plain form
  fields rather than state held in the keyboard layer, because that is what
  makes a refused form able to hand them back: the bounce re-renders the rows
  from what was posted, and nothing typed is lost to a rejected meta line
- **the rows are built from one definition.** The server renders them from the
  `draftrow` template on a bounce; the keyboard layer clones that same template
  from a `<template>` element when an action is added. A row it had to assemble
  out of parts would be a second answer to what a row is, and the two would
  drift the first time one changed
- **the create button is gated on there being an action through the ordinary
  route**: the open title box is `required`, so the gate that reads what is
  missing off a form's required fields (see "Create buttons") finds a missing
  action the way it finds a missing DOD. It used to be a hidden `hasaction`
  field with no box of its own, kept in step by the keyboard layer — a
  stand-in that existed only because the action had nothing to be missing
  *from*. The box carries `data-label="a next action"`, because there are two
  required titles on this form now and "needs title" would not say which
- **the add-action dialog is the processing screen's own form**, with no Project
  row on it: it passes no `Fixed`, so the dialog is the four fields and nothing
  else. It read `<this project>` in the same box the picker uses, on the
  argument that a control which cannot change anything should still say what the
  answer is — and the answer it said was the form it is open on top of, which is
  the one thing the screen cannot be confused about (design.md, "Editing
  items"). Dropping it also lines the dialog up with the next action open on the
  same screen, which has never had a Project row, so an action added to a plan
  and the first one of it are now written in the same four boxes. The
  `#draft-dialog .pickerbox[readonly]` rule went with it, having nothing left to
  style. It is the `draftdialog` partial, carried by all three screens that
  write a plan, and it opens blank to add and filled to edit — one dialog,
  because writing an action and correcting one are the same four fields. On
  the project's own page it is live, and posts what it confirms (see "The
  project's page")
- **the project's own fields are a partial too** (`projectfields`), used by
  this screen, by promoting an action and by the project's page, with one set
  of names — `title`, `dod`, `meta` — read by one function. They were `ptitle`
  and `pmeta` on two of the three screens and plain `title`/`meta` on the
  third, with two readers doing the same job; the prefix was left over from a
  form that once held both a project and its first action. `Required` is the
  only difference the partial takes: a project cannot be *created* without a
  DOD, and one that has lost its DOD is in design.md's error state and still
  has to be saveable
- **`#today` on one of them is applied after creation**, by index against the
  actions that came back — the open boxes are the first of that list, so the
  index still lines up. It is not an `ActionFields` value — the tag is the
  app's to manage (see "The meta line") — and there is no action to hang it on
  until the project exists
- **the keys are the list's, not the screen's.** `a` adds, declared on the
  button itself like any other screen key (see "Keyboard"), so the bar offers it
  because the button is there. This is a form, and your hands are in one of
  its boxes most of the time, so the letter is pressed after `esc` — the same
  step every key on a form takes. With a row selected `enter` edits it in the
  same dialog, `u` and `d` move it, `r` removes it, and the form's own `c`
  still creates the project from there: plain `enter` belongs to the row you
  are pointing at, and the letter is the form's. `u` is offered only
  when there is something above and `d` only when there is something below —
  the bar cannot advertise a key that would do nothing
- **a draft row is the action row it is about to be.** `draftrow` draws the
  same `li.row` with the same two marks' worth of gutter — both places kept and
  left blank, since a row that cannot be picked or completed must not offer
  either — and the same badges. It is dashed, and that is the only difference:
  the dash says the one thing that is true of it and not of the rows beside it,
  which is that none of it is written down
- **the badges are painted by the keyboard layer, off the meta line.** There is
  no action behind an unsaved row to ask for a `ContextLabel` or a
  `SnoozeLabel`, so `paintDraft` reads the tokens and writes the same classes
  with the same words `actionrow` writes. A token the notation does not know is
  left out rather than shown: the box it was typed in has already marked it,
  and a row is not where an unreadable line gets fixed. This is the one place
  in the app where what a row looks like is answered twice, and it is worth
  saying why the alternative is worse — the server could render these rows
  through `actionrow` by parsing each line into an unsaved `Action`, but only
  for the rows it drew, and the dialog writes rows without asking the server
  anything
- **the `#↓` mark writes a box and posts nothing.** It is a bare
  `<button type="button">` carrying `data-copy-meta="itemform"`, on the heading
  over the open first action, and the keyboard layer does the work — the same
  arrangement the review mark has, and for the same reason: the answer is this
  page redrawn where it stands, and the screen's one Create is what commits
  it. Two glyphs where every mark in the app is one, because it is the only
  mark on that heading that is not the action's state: `#` is the cargo and
  `↓` is the direction, and the alternatives are written up in
  `research/next-action-meta-study.html`
- **it reads both lines off `form.elements`**, not off the DOM around the
  button, and through `firstNamed`: `form.elements.namedItem` hands back a list
  once the plan has a row and there is more than one `ameta`, and a list's own
  `.value` is the radio-group answer — `""` for boxes like these. `projectTags`
  keeps the tokens beginning `#` and drops the rest, which is how a project's
  snooze is left behind — design.md says why
- **which way the press goes is derived, never stored.** `metaCopyMode` answers
  `take`, `drop` or nothing at all by comparing the two lines, so the mark's
  `title` and its `data-key-label` say the answer this press lands on — the
  rule the theme row's `h theme dark` already follows. Nothing is remembered
  about where a tag came from, which is what keeps the second press honest
- **`disabled` is rendered by the server and then kept by the key layer.**
  `syncMetaCopy` re-reads the live box on every keystroke and on every gate
  pass, so a tag typed onto the project brings the mark alive before anything
  is saved. `keyUsable` already drops a disabled control from the bar, so the
  key goes with it and nothing had to be added for that
- **it does not fill the box through a synthetic `input` event**, though that
  would have reused the whole listener: the listener also opens the completion
  list, and nothing here is being typed. It calls the four things that do apply
  — repaint the box, disarm the discard marks, re-read the mark, re-gate the
  form — and leaves the suggest list shut
- **the today dot is the same arrangement, on the screens that have no action
  to post against.** `●` on a saved action's row is a form against
  `/action/{id}/pick`; on every screen that *writes* an action there is no id,
  so `actionfields` draws a bare button carrying `data-today-meta` — the name
  of the meta box beside it — and `todayMark` flips `#today` in that box, which
  is the whole of what the tag is (design.md, "#today"). One parameter, `Pick`,
  says which kind of screen this is. The box is found through `form.elements`
  where the fields belong to a form and through the surrounding `.stack` in the
  draft dialog, which has no form element at all; `syncToday` rides along with
  `syncMetaCopy` on every keystroke and every gate pass, so `#today` typed by
  hand lights the dot and rubbing it out puts it back. A draft row in a
  project's list wears it as a badge rather than a button — the row is an
  action that does not exist yet, so there is nothing for a press to reach
- **the capture's body is rendered into the open description box** rather than
  seeded into the dialog when it first opens. It went in through a
  `data-draft-seed` attribute the keyboard layer read, which was the only way
  to put it in a field that did not exist until a dialog was opened; the field
  is on the page now, so the server writes it there and a bounce hands back
  what was posted like any other box

### The project's page

The project's own page is the project's fields and then its plan: one list of
every open action, in the plan's order, with the next one marked where it
stands, and a second list of the completed ones under it (design.md, "Editing
items"). It shares `projectfields` and `draftdialog` with the two screens that
create a project, and nothing else: there every action is a draft held by the
form until Create, and here every action is saved, so every press on one is
written as it is made.

- **the order is a column, `actions.position`.** An integer, ordered ascending
  within a project, with `id` as the tie-break. It was `id` alone, which made
  the order the order of writing and nothing else (design.md, "The order of a
  plan is yours"). The migration adds the column where it is missing and seeds
  it from `id`, so an existing plan keeps the order it was drawn in.
  `insertActionTx` gives a new action the project's largest position plus one,
  which is what puts it at the end
  - **a reorder reuses the positions the open actions already hold.**
    `writeOrderTx` sorts those numbers and hands them out in the new order, so a
    completed action keeps the number it was done at, and one brought back
    returns to the place in the plan it was done from. Renumbering from 1 would
    have moved every completed action without anything about it changing
  - **an order that is the one already standing writes nothing and is not
    audited.** A step for undo is a press that wrote an audit entry (design.md,
    "Undo"), so a drag dropped where it started is not a step to be taken back
  - **`ReorderActions` refuses an order that is not a permutation of the open
    actions**, with `ErrStalePlan`. The page posts the whole list as it stands
    after the drop; if an action has been added, completed or deleted since the
    page was drawn, writing that list would put rows nobody saw into places
    nobody chose. `MoveAction` swaps with the open neighbour and steps over
    completed rows, which are not in the plan
- **`Project.Plan()` and `Project.Finished()` are the two lists**, answered in
  internal/app rather than by the template: open actions in position order, and
  completed ones newest first by `completed_at`. The tree the plan used to be
  drawn as — `ActionTree`, `RestTree`, the `--depth` indent — is gone with the
  nesting; the badge says what a row waits on (design.md, "The order of a plan
  is yours")
- **which action is next is `Project.NextAction`** — the action the project's
  `next_action_id` names while that action is open and awake, and otherwise the
  first open, unsnoozed one in `Plan()` order. Nil when there is none. A
  domain question, so it is answered in internal/app rather than by the page: a
  project has one next action (design.md, "Project"), and which one it is is the
  project's own answer
  - **the pointing is stored and the answer is derived, and the two are not the
    same thing.** `next_action_id` is nullable, null meaning nobody has pointed;
    the method reads it, checks it can still be next, and falls through to the
    plan when it cannot. That is what makes a date snooze running out need no
    write: nothing happens at midnight, and the next read of the project simply
    answers differently. A stored answer would have had to be fixed up by every
    completion and every edit that touches a snooze, and the one case nothing
    can hook is the one that happens by itself
  - **`ON DELETE SET NULL`, like `snooze_action_id`.** Deleting the action a
    project points at is one of the ways it stops having a next one, and the
    column says so rather than leaving a dangling id for the derivation to step
    over. Detaching leaves the id in place and harmless — the action is no
    longer among `p.Actions`, so the pointing matches nothing and the plan
    answers
  - **`canBeNext` is the one definition of eligible**, read by the derivation
    and by `MakeNext` before it writes. Two copies would have let a row offer a
    mark the writer refuses, or the reverse
- **`MakeNext` writes the pointing and touches nothing else.** No restamp of
  `became_next_at` on either action, no reordering of the plan: being next is
  the project's claim about which step is on you now, and the clock on an action
  is how long the work has been waiting (design.md, "Time fields"). It refuses a
  task — there is no project to be next of — and a snoozed action, and it audits
  the project with the row as it was, which is what makes the previous pointing
  recoverable
- **the rows are `actionrow` with `Plan` set.** That draws a third mark beside
  the two every action row has: `▶` in the accent on the next action, a pale
  `▷` form against `/action/{id}/next` on a row that could be made next, and a
  blank of the same width on the rest, so the titles line up whichever rows
  carry what. The row also carries `data-plan`, `draggable`, its three fields
  as `data-plan-*` attributes for the dialog to be filled from, and hidden
  `kb-up`, `kb-down` and `kb-delete` forms for the keys (keys.md). Hidden forms
  rather than script-built posts, because a row key presses a form the row
  already has, and that is how the cursor is handed back on the same row after
  the reload (see "Keyboard")
- **the dialog is live here.** `draftdialog` takes `Live`, the address an added
  action is posted to, and sets it as `data-live`; `openDraft` then posts what
  the dialog confirms instead of writing a draft row — an edit to
  `/action/{id}`, an add to `/project/{id}/addaction` — through `postPlan`, a
  form built for the press, with `back` set to the page as it stands so the
  view it was opened from comes along. The draft-row `<template>` is not drawn
  where the dialog is live, because nothing there is a draft. A line the app
  cannot read comes back as the project's page with the reason on it
  (`refusePlan`; see "A refused post is never silent")
- **a drag is native HTML drag and drop on the list.** The row in the pointer's
  hand is moved among its siblings as it travels, so the list shows the order
  letting go will write, and `dragend` posts the whole list to
  `/project/{id}/reorder` as one comma-separated `order` field — one press, one
  step for undo, however far it went. A drop that leaves the order unchanged
  posts nothing. The row is faded while it is held, with a grab cursor on every
  row that can be
- **completing a row keeps the cursor in the plan.** The action leaves for the
  Completed list, and the hand-over after a row key would otherwise follow it
  there by its address; `submitIn` drops that hand-over for a completed plan
  row, so the cursor lands on whatever took its place and the next `d` finishes
  the next step
- **Save writes the project's own fields and nothing else.** `projectUpdate`
  reads the title, the DOD and the meta line; every action on the page is saved
  by its own press. The form carries no `nextid` any more — there are no
  action boxes on it for a stale page to write into
- **the `#↓` mark is in the dialog's meta line here.** `actionfields` takes
  `CopyFrom`, the id of the project's form, and draws the mark beside the today
  dot with `data-copy-into` naming the dialog's own meta box. `metaBoxes` reads
  the project's line off that form and writes the box it is named, found
  through the dialog's `.stack` the way the dot finds its own, and re-gates the
  dialog rather than the form. `openDraft` re-reads both marks when it fills
  the dialog, since writing a box from script raises no `input`. The dialog
  carries it on the create screens too, beside the open first action's own
  mark on its heading; the scoping of keys to the top dialog (`keyLive`) is
  what keeps the two `#` keys apart
- **the project's own Done is drawn only when `OpenActions` is empty**, which is
  the same condition `internal/app` enforces: `CompleteProject` answers
  `ErrOpenActions` while any action is open, so the button spent most of its
  life offering something the app refuses. Dropped rather than disabled, which
  is what the list rows already do with the marks a completed action cannot
  press. `d` on a row completes that row; with no row selected it finds the
  project's Done, which is there only when nothing is open — so there are never
  two Dones for one key to choose between
  - **`OpenActions` and not `NextAction`.** A project can hold nothing but
    snoozed work: it has no next action, and it may not be completed itself.
    Asking `NextAction` would have drawn the project's Done there and had the
    app refuse the press — a button that lies about what it does being strictly
    worse than one that is absent (keys.md)
- **completing or deleting the project leaves the page**, to the `back` the
  form posts (design.md, "Editing items"). Both went to `/projects`
  unconditionally, which was right about leaving and wrong about where: a
  project opened from the Calendar, the Archive or the weekly review sent you
  to a view you were not working in, and the delete form had been carrying a
  `back` field that nothing read
- **`/projects` is the fallback rather than the Referer.** `back()` would pick
  the Referer when no destination is posted, and here that is the page of the
  project that has just been completed or deleted — the bug delete on an
  action's page had. `projectGone` says the pile the project was in instead,
  which is the honest answer to "then what" when nothing said where you came
  from
- **stalled is marked on the `Actions` heading**, ringed in red, and nowhere
  else on the page. The Add under it is where the missing action is written, so
  the mark lands on the thing that is short of something (see design.md,
  "Stalled projects"). It sat on a `Next action` heading over open boxes while
  those were where the writing happened; the boxes are gone, and the ring came
  back to the plan's heading. It is a ring the width of the word, pulled left
  by its own padding so the word does not move as the mark comes and goes — a
  heading that shifted sideways would say "something changed here" every time
  the last action was completed
  - **the ring asks `$p.Stalled` and not whether the list is empty.** A project
    whose every open action is snoozed has rows and is not stalled; one with no
    open action has none and is. The class is the project's own answer, so the
    two can never be confused by the template
- **the error banners stay at the top.** They are about the fields right under
  them — a project with no DOD — and that is where they are fixed. Two marks
  in two places is not two ways of saying the same thing: each one points at
  its own half of the screen
- **there is no "no next action left" panel, and no `?ask=1`.** The check that
  runs on completing an action redirects to the project's page and nothing
  more (design.md, "Completing a next action"); the page is rendered the same
  way however it was reached. The panel it replaces carried a heading, the DOD
  quoted back, and a Done of its own — all three already on the page below it,
  the Done twice over. What the redirect still carries is `from`: the screen
  it opens is on the way back to the view the action was completed in, and
  that destination has to survive the one press (see "Writing an action")
  - **the redirect fires on `IsFinishable` and not on "has no next action".** A
    project left holding nothing but snoozed actions has no next action and is
    asked nothing: there is no decision to make about a project that is waiting
    on a date, and being sent to its page to look at an empty box would be the
    app asking a question it has just answered itself (design.md, "Completing a
    next action"). The old `ProjectState` carried both answers, and the handler
    read the wrong one of the two the moment they came apart — so what
    internal/app hands back now is the single question being asked, the same one
    `CompleteProject` refuses on, asked before the press instead of after
- **where each resolution lands is pinned by a test**
  (`internal/web/leaving_test.go`), because it is invisible in the templates:
  a missing hidden field looks like nothing at all, and the page it fails to
  leave renders perfectly well

## Specified, not yet built

Places where design.md states a rule the code does not yet apply. Kept as a
register so a gap reads as scheduled rather than as an oversight — a reader who
finds one of these and takes it for a bug will "fix" a decision that was made
on purpose.

- **the keyboard map** — every gap between keys.md and the code is registered
  in that file's own "What is built" rather than duplicated here, since the
  rule and the gap have to be read together to make sense of either
- **an action's title is self-descriptive.** The verb half of that rule is
  built (see "The verb a title opens with"); this half is not, and will not
  be by anything mechanical — no check can see whether a title makes sense
  read cold in a week. It stays registered here rather than dropped, because
  the placeholder still says both halves and a reader who finds only one of
  them enforced should find out here that the silence is the point
- **a name can only be added in Settings.** design.md says a name that matches
  nothing should be offered for creation where it was written, behind an
  explicit confirm — "deliberate enough to stop drift, cheap enough not to
  fight capture" (see "Contexts"). What is built is the deliberate half only:
  writing `@garage` when `garage` is unknown leaves it as text, and the name
  has to be added on the Settings page first. The confirm belongs on the action
  forms and is the next thing this needs; until it is there, the round trip
  through Settings is the cost of the anti-drift rule
- **snooze, edit, tag and park/unpark have no keys yet** (see "Keyboard").
  Complete and pick-for-today are built; the rest are settled a view at a time
  as each is worked on

## Deferred, by decision

Rough edges that were looked at, understood, and left as they are for now. Kept
so the next pass starts from the reasoning rather than rediscovering it — and
so none of them reads as something nobody noticed.

- **`Inbox` on the someday item's page**, which is a destination used as a
  verb. It is the one control in the app named for where the item lands rather
  than for what happens to it, and the honest alternatives all describe a
  decision — "reconsider", "decide again" — that the app has no other word for
  yet
- **the remove control on a remembered name is still `×`**, and the
  unknown-name dialog still offers "Take @home out of the line". Neither is a
  word, so neither is reachable by the rule above; they are the two places the
  app removes something that is not an item
- **the Scheduler's create button.** The Inbox's equivalent was
  replaced by keys (`p` and `z`, see "Processing from the Inbox"); the
  Scheduler's is the same shape of control and has not been through that yet
- **the list views' header is still a bare number when there is one.** Dropping
  the duplicated view name (see "Screen layout") left just the item count above
  the list, which reads oddly on its own. Half of it is settled: at zero there
  is no number and no header (see "Screen layout"). What that number *is* still
  is not — the header count is the **filtered** count while the nav badge is the
  unfiltered one, and saying so is part of the filtering pass rather than a
  cosmetic fix. `nav.go` says why the badge deliberately ignores filters
- **the Audit view.** Its rows carry the item's identity as `inbox #7`, which
  reads as a count until you know it is an id, and the view has had none of the
  attention the others have. Its help line and its row layout are both first
  drafts

## Schema changes

There are no migration files and no version number. `migrate()` runs the
`CREATE TABLE IF NOT EXISTS` schema, then a short list of steps each written to
be a no-op the second time it runs — a column dropped only if `pragma_table_info`
still reports it, a value rewritten only where the old value is still there.

- **that is enough because there is one database.** A numbered migration table
  earns its keep when you cannot see every deployment; here there is one file
  on one machine, and a step that checks the database rather than a version
  counter cannot get out of step with it
- **the audit log is not rewritten, ever.** Its snapshots are JSON of the item
  as it was, so a field dropped from the schema is still there, in the entries
  written while it existed — which is the same property design.md relies on for
  recovering a trashed item, applied to a dropped field. Migrating out the
  project description did not destroy a single one; they are all still readable
  in `audit_log.snapshot`. The same goes for the someday/maybe snooze, dropped
  when an idea stopped having one (design.md, "Someday/maybe item"): the dates
  that were live at the time are still in the entries that recorded them, which
  is the only place a dropped column can honestly be kept
- **a column that stops being nullable is backfilled, not redeclared.**
  `became_next_at` used to mean "parked" when it was NULL; with the parked
  state gone (design.md, "Deliberate omissions") every action has one, so the
  step stamps the rows that had none. An open one is stamped with the moment
  the parking was lifted — becoming available is an event and it is happening
  now, which is what a detach already did — and a completed one with its own
  `completed_at`, its clock being closed and no event reaching it. One
  `COALESCE` says both. The column stays nullable in the schema because
  rewriting a table to tighten a constraint is a bigger move than the
  invariant is worth, and the code is the thing that holds it
- **`snooze_action_id` carries its rule as `ON DELETE SET NULL`.** Deleting the
  blocker is one of the two things that wakes what was waiting on it, so that
  is the database's own behaviour rather than a tidy-up the app has to
  remember at every delete path — project deletion included. Completion is the
  other, and it cannot be a constraint, so `setActionCompleted` clears the
  dependents explicitly in the same transaction
- **`projects.next_action_id` is the same shape, and null is not a gap.** It is
  which action the project has been pointed at as next (design.md, "Project"),
  added the way every column here is added and deliberately not backfilled: null
  means nobody has pointed, and a project that has never been pointed at answers
  from its plan exactly as it did before the column existed. So there is nothing
  to write into the rows that predate it, and a backfill would have invented a
  decision for every project in the database. `ON DELETE SET NULL` for the
  reason above — deleting the action is one of the ways a project stops having a
  next one
- **`ALTER TABLE ... DROP COLUMN`** is used directly rather than the
  rename-copy-drop dance. SQLite has supported it since 3.35 and the driver is
  current
- **a column added is added with the value that says it was never set**, and
  never with a backfill. `inbox_items.source` arrives as `''` in every row that
  existed before it, and `''` reads everywhere as "captured before this was
  recorded" (see "Which way in a capture came by"). A guessed backfill would be
  indistinguishable from a recorded fact, which is the one thing a field kept
  for counting may not be — and the column is added only when
  `pragma_table_info` says it is missing, like every other step here
- **`claude_grants` is created like any table, and `session` is added like any
  column.** `audit_log.session` and `undo_steps.session` arrive as 0 in every
  row that predates them, and 0 means "done at the keyboard", which is true of
  every one of those rows: no session could write before there was one. The
  grants table is left out of `undoTables` on purpose — a grant is not an item,
  and a `q` press is not a slip (see "What a session may change, as built"). A
  session's version needed no column at all: it is read off the audit log
- **a seed is a migration step, and is guarded by state rather than by the
  schema.** `verbs` is created empty like any other table and then filled once,
  behind `app_state.verbs_seeded` — the table being non-empty is not the guard,
  because a list emptied on purpose would refill itself and the one thing this
  list has to support is taking a word off it (see "The verb a title opens
  with")
- **`inbox_items` is the one table that was rebuilt, and the reason is the one
  thing `ALTER TABLE` cannot add.** Its id is `AUTOINCREMENT` now (see "Undo"
  for why an inbox id may never be handed out twice), and SQLite takes that
  only at creation. So the step copies the rows into a table that has it, ids
  kept because the audit log names them, drops the old one and renames — in
  one transaction, guarded by reading the table's own `CREATE` out of
  `sqlite_master`. It is the rename-copy-drop dance the bullet above declines,
  done here because there was no other way to say it, and it is safe to do on
  this table alone: nothing holds a foreign key into the inbox

## Undo

design.md, "Undo" is the rule; this is what it is built out of, and the short
version is that the database writes down its own way back.

- **three triggers on every item table record the inverse of each write.** An
  insert records the `DELETE` that removes the row, a delete records the
  `INSERT` of the whole row, an update records an `UPDATE` setting back the
  columns that changed. Each is one row of `undo_log`, a line of SQL built
  with `quote()`, and taking a step back is running its lines newest first.
  Nothing in it knows what a project is. The alternative was an inverse
  written by hand beside each of the thirty-odd writes in `internal/app`, and
  that fails in the worst way available: the write added next year without
  its inverse is an undo that half works, on the one feature whose whole
  claim is that the item comes back as it was
- **which is how it gets the hard cases without being told about them.**
  Deleting an action clears the project's pointer at it as next, and wakes
  whatever was snoozed on it, through `ON DELETE SET NULL` — no statement of
  the app's. SQLite fires the triggers for those too, so the pointer and the
  snooze go back with the action. A hand-written inverse would have had to
  know the schema's side effects; this one is made of them
- **the triggers are written from the table, at every start.**
  `createUndoTriggers` reads each table's columns and key out of
  `pragma_table_info` and writes the three statements from that, so a column
  a migration adds is recorded from the next start with nothing to keep in
  step. They are dropped at the top of `migrate()` and made again at its end,
  because SQLite refuses to drop a column a trigger names, and dropped again
  on `Close` — a database nobody has open is plain tables, alterable by hand.
  A process that dies without closing leaves them, and the next start
  replaces them either way
- **an update takes back only the columns that moved.** Putting the whole old
  row back would also put back whatever something else has written to it
  since, and something else does write: the day boundary stamps a schedule as
  fired. Undoing yesterday's edit of that schedule's text must not unstamp it
- **a row keyed by a name comes back with `INSERT OR IGNORE`, a row keyed by
  an id with a plain `INSERT`.** A tag on the remembered list is the same row
  whoever puts it back, and may be there already. An item is one particular
  item, and finding another in its place has to fail the whole undo — which
  runs in one transaction — rather than quietly keep one of the two
- **a step is a gesture, and a gesture is a post.** `App.Gesture(fn)` marks
  everything written while `fn` runs as one step; `Handler` wraps every POST
  from the UI in one, so a handler that takes three transactions to do one
  press still makes one step. `internal/app` knows nothing of HTTP for it: a
  gesture is "one thing a person did", and a test or a CLI makes one the same
  way
- **`tx()` settles it.** Every write goes through `App.tx`, which on the way
  out looks at what the triggers recorded. Outside a gesture the lines are
  deleted. Inside one they are given to the gesture's step — a row of
  `undo_steps`, made the first time the gesture writes an audit entry, which
  is the test design.md sets — and until then they wait, so that a pick for
  today made in the same press as a Save rides with the Save and a pick made
  alone is thrown away when the gesture ends
- **the step keeps the ids of its audit entries, and those are the question.**
  `tx()` reads where the audit log ended before the transaction and which
  entries exist after it. Nothing is written for the dialog to say: it shows
  the entries, and an entry whose snapshot holds no name — a review mark, a
  toggled tag — is given the item's own
- **what is nobody's gesture takes the same lock.** `Gesture` holds a mutex
  for as long as it runs; `App.Outside`, which `Handler` wraps the API's
  posts in, and `DayStart` take it too. Without that a mail captured while a
  Save was between its transactions would be written into the Save's step,
  and undoing the Save would delete the mail
- **a Claude session's call is a gesture, and its step says whose.** The one
  API post that is not `Outside` is `POST /api/session/edit`: `SessionEdit`
  runs it as `sessionGesture`, under the same lock, and the gesture's grant is
  written into `audit_log.session` by `audit` and into `undo_steps.session` by
  `settleUndo`. `u` takes it back like a press; the question reads it out with
  "by Claude Code" (design.md, "Undo")
- **a session is taken back out of turn, behind one check.** `Undo` refuses
  any step but the last, and `UndoSession` is the one way past that: it
  replays every remaining step of one session with `takeBackTx`, the part of
  `Undo` that is not the question, after checking that no later step outside
  the session touched an item the session touched (see "What a session may
  change, as built")
- **inbox ids are never reused, because the inbox is written from outside.**
  Every other table is only ever written in steps, and steps are taken back
  strictly newest first, so by the time a row is put back nothing can be
  sitting on its id. The inbox is the exception: empty it at the desk, let a
  mail arrive, and a plain rowid hands the mail the id of the capture just
  trashed — whose return would then collide. `AUTOINCREMENT` is SQLite's own
  way of saying an id is used once (see "Schema changes" for the rebuild)
- **foreign keys are checked at the end of an undo, not during it.** The lines
  run in the reverse of the order they were recorded in, and half-way through
  that a project is back before the action it points at. `PRAGMA
  defer_foreign_keys` moves the check to the commit, where the whole of it is
  there
- **two things are tidied after a replay, both left by writes that are not
  steps.** A pick made on an item whose creation is then undone points at
  nothing, and the next item given that id would be born picked, so tags on
  items that do not exist are removed. And a name can be taken off a
  remembered list in Settings — not audited, so not a step — after a step
  that removed it from its last item; undoing that step hands the tag back to
  the item, so every name an item carries is put back on its list
- **the audit log is added to.** `Undo` writes one entry, event `undo`, whose
  snapshot lists what it took back and carries a `text` saying so in a line,
  which is the field the Audit screen already reads a row's name from. The
  step's own entries stay ("Schema changes": the log is not rewritten, ever)
- **the question is fetched at the press, not drawn with the page.** `GET
  /undo` answers the last step as a fragment — the Audit screen's own rows —
  and the key layer writes it into a dialog the layout carries empty. A page
  is as old as its last render and one write does not redraw it: a review
  mark is flipped where it stands. A question drawn in advance could read out
  one step and take back another
- **and the answer names the step it was asked about.** The form posts the
  step's id, and `Undo` refuses an id that is no longer the last — a second
  window, mostly. The handler does not show that as an error: it redraws the
  screen, and the next press asks about whatever is last now. Step ids are
  `AUTOINCREMENT` for this alone, so that a stale question can never match a
  newer step that happened to be given the same number
- **the key is a control, like every key.** A hidden button in the layout
  carries `data-key="u"` and `data-global`, the way the ages flag is
  declared, and is `disabled` while there is nothing to take back — so the
  bar offers `u undo` exactly when a press would open a question, by the rule
  that already governs every other entry. The one write that makes a step
  without redrawing the page enables it by hand
- **it comes back to the screen it was asked on**, which the form says in
  `back`. If that screen was the page of the item the step made, the item is
  gone and so is the page, and the redirect goes to the view the item
  belonged to instead — `projectGone`'s answer to the same question

## Wanted, not specified

A third list, `todo.md`, and it is deliberately unlike the two registers above.
Those two are about the gap between this repo's documents and its code:
"Specified, not yet built" is a rule design.md states and the code does not yet
apply, and "Deferred, by decision" is a rough edge that was looked at and left.
Both are commitments — something is owed, and the entry says what.

`todo.md` owes nothing. It holds ideas for after the MVP — AI help during
processing, a TUI, more palettes than the two, localization, configuration in a
file. The verb checker was one of them and has left, which is what graduating
looks like: it is now a rule in design.md ("Verbs") and a section here. None of them has been designed, argued for or promised, and design.md
is deliberately silent on all of them: writing a rule for something nobody has
decided to build would make the spec a wish list, and a spec that cannot be
trusted to describe the app is worse than a short one.

The point of keeping the three apart is that they are read differently. An entry
in a register is a thing to finish; a line in `todo.md` is a thing to consider.
An idea graduates by leaving `todo.md` — becoming a rule in design.md, or a
decision here — not by being implemented while still sitting in it.
