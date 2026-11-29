# todoistik
Describes todo application, intended for my purposes only. This app is not
intended as a generic todo app.

The document is organised in four parts:
- **Principles** - what I want out of this, and the rules that decide what gets
  built
- **Items** - the objects I work with, and their fields
- **Views** - the ways items are shown to me. Every list the app shows is one of
  these
- **Processes** - the rituals that guide me through items

Every heading in it, in order — `./doctoc.sh` rewrites this list:

<!-- toc -->

- [Principles](#principles) — what the app is for, and the rules that decide what gets built
  - [Goals](#goals) — nothing is held in my head, and nothing dies silently
  - [Design principles](#design-principles) — only what I will use, keyboard-only, and the app never nags
- [Items](#items) — the objects the app works with, and the fields each one carries
  - [Inbox item](#inbox-item) — the raw capture, near-schemaless so that capturing costs no decision
  - [Schedule](#schedule) — a piece of text and a rule for when to put it back in the inbox
  - [Someday/maybe item](#somedaymaybe-item) — an idea worth revisiting, that you are not ready to work on
  - [Reference item](#reference-item) — what is kept and not done, and why the app keeps it now
  - [Action](#action) — one non-breakable task with a visible effect
  - [Project](#project) — a result needing more than one step, and its definition of done
  - [Time fields](#time-fields) — creation, due, snooze and completion, and which items take which
  - [Contexts](#contexts) — `@name`, the physical prerequisite for doing an action at all
  - [Tags](#tags) — `#name`, what an item is about rather than what it needs
  - [Verbs](#verbs) — an action's title is asked to open with one, and never made to
  - [Completion](#completion) — the two ways an item is resolved, and why nothing is implicit
  - [Error state](#error-state) — fields that contradict each other, kept loudly visible until fixed
  - [Audit entry](#audit-entry) — what every write records, so that nothing dies silently
  - [Following a link](#following-a-link) — a link in an item's text is pressable wherever the text is shown
  - [Formatted bodies](#formatted-bodies) — the text under the first line reads as Markdown, on an item's own screen only
  - [Researching an item with Claude](#researching-an-item-with-claude) — one press opens a Claude session about the item, in a folder of its own
  - [A session can change what it was opened about](#a-session-can-change-what-it-was-opened-about) — q is the approval: the session edits its item, or its project, and nothing else
  - [Writing an action](#writing-an-action) — one form wherever an action is written, in one partial
  - [Writing a project](#writing-a-project) — a project and its first actions are created in one submit
- [Views](#views) — every list is a query, and none can be created, renamed or deleted
  - [Panels](#panels) — the title bar, the key bar and the rail, each removable
  - [Theme](#theme) — `light-dark()`, and how being told which palette is remembered
  - [A moment that shows itself](#a-moment-that-shows-itself) — the animation that proves a destructive press landed
  - [The filter line](#the-filter-line) — one typed line, absent until a key asks for it
  - [Bookmarked filters](#bookmarked-filters) — `internal/web/bookmarks.go`, the wiring under the nine digits
  - [Snippets](#snippets) — nine runs of notation under the same digits, stamped onto a meta line
  - [Filtering by name](#filtering-by-name) — the same name filter on every view that can grow long
  - [Filtering by tag](#filtering-by-tag) — `#car` in the line, as many tags as you like
  - [Filtering by context](#filtering-by-context) — Next actions only, and one context at a time
  - [Filtering the remembered lists](#filtering-the-remembered-lists) — tags, contexts and verbs shown as three clouds
  - [Inbox](#inbox) — undecided captures, oldest first, and the one view with a rule attached
  - [Someday/Maybe](#somedaymaybe) — ideas, on their own longer review cadence
  - [Reference](#reference) — the pile of material, newest first, read by narrowing it
  - [Projects](#projects) — the active ones, with stalled loudly marked and snoozed set apart
  - [Tasks](#tasks) — the standalone actions: no project, not yet done
  - [Next actions](#next-actions) — the working view, and what is on you to act on
  - [Today](#today) — what has run out of time, and what was picked this morning
  - [Waiting for](#waiting-for) — the delegated actions, where the ball is in someone else's court
  - [Calendar](#calendar) — everything with a real deadline, soonest first
  - [Archive](#archive) — the completed commitments, newest first
  - [Scheduler](#scheduler) — the schedules, ordered by when they next fire
  - [Dashboard](#dashboard) — what the app counts about itself, and the one view showing no item
  - [The read API](#the-read-api) — the views readable from outside, so that an AI can look
- [Processes](#processes) — the rituals that carry items through the app
  - [Inbox Zero](#inbox-zero) — one capture at a time, oldest first, and the answers it may be given
  - [Doing one action](#doing-one-action) — the selected action alone on an otherwise empty screen
  - [Completing a next action](#completing-a-next-action) — the moment with the most context about what comes next
  - [Weekly review](#weekly-review) — the ritual every view's trustworthiness rests on
  - [Editing items](#editing-items) — editable while open, frozen once finished, audited either way
  - [Reshaping items](#reshaping-items) — nothing is retyped: detach, promote, and send back to the inbox
  - [Undo](#undo) — the last thing done taken back, one step at a time, after being asked
- [Out of scope](#out-of-scope) — what will not be built, written down so it stops coming back
  - [Deliberate omissions](#deliberate-omissions) — priority, sub-projects and the rest, each with its reason

<!-- /toc -->

## Principles

### Goals
- **Nothing is held in my head.** Every open loop lives in the app, so that
  remembering is not a job I have to do.
- **Nothing dies silently.** The failure mode worth designing against is not a
  forgotten task, it is a commitment that stays on screen looking alive while
  nothing about it moves.
- **The views are trustworthy.** A view that is not trusted to be complete is a
  view that stops being used. The weekly review is what keeps them trustworthy,
  and everything else in this document is bookkeeping in service of it.
- **Capture costs nothing.** Deciding what something means is a separate
  deliberate act, performed later. Friction at capture time is what makes a
  system get abandoned.
- **The protocol is followed, not enforced.** GTD is a discipline kept by the
  person. The app's job is to make the state of things impossible to misread and
  the right move cheap - never to be the thing that compels it. It says loudly
  that the inbox is full and never blocks the way past it; it asks for the
  weekly review and withholds nothing until one has been done; it lets an item
  be processed out of turn, and lets the processing screen be left without an
  answer given. A rule the software enforces is a rule you learn to work around,
  and working around your own system is how you stop trusting it, which costs
  more than the rule was worth.

  This is about **when and whether you practise**, and not about what gets
  recorded. The app does refuse things, and the line is that it declines to
  record what would make a view lie: a project with no definition of done,
  completing a project whose actions are still open, removing a tag that items
  still carry. Those refusals serve "The views are trustworthy" and are a
  different question from this one. Where the two could be confused, the rule
  that decides is whether the thing being refused is a step of the practice or a
  false statement about the world.

  **An action's title is asked to start with a verb, and never made to** (see
  "Inbox Zero" and "Verbs"). This stood here for a long time as the one
  deliberate exception to the rule above, on the understanding that the check,
  when it came, would refuse a title without one. It does not. The title box is
  drawn in a warning colour and the save goes through untouched - the app saying
  something loudly and blocking nothing, which is what it already does about a
  full inbox and an overdue review. So there is no exception to name, and it is
  withdrawn rather than kept as a formality: a principle that quietly holds a
  standing exemption open is one you stop reading.

  The mark is still worth drawing, and this is the test for adding another like
  it. It says and does not stop. Getting it wrong is expensive later in a way
  that is invisible now - a "Next actions" view full of "milk" and "the bank" is
  a list you cannot act from, which is "The views are trustworthy" again. It is
  cheap to answer: write the verb, or teach the app the verb once and it never
  asks about that word again, so the marks thin out as the list fills and a rule
  that removes itself is the only kind worth adding. And writing it anyway is
  allowed but not free - the mark is outrun rather than dismissed, so the box is
  yellow again the next time that action is opened, because the title is still
  the title it was. A mark that a single press clears for good would be asking
  nothing; one that refuses would be the app compelling the practice.

  Note where this lands, which is the reason it is drawn at all. Nothing compels
  you to make the item an action, or to decide about it now, or to decide about
  it in any particular order - only to say what doing it looks like, once you
  have already chosen to make it one. The push is on the writing, never on the
  deciding.

### Design principles
- add only functionality that I will use, don't add anything for future
  development
- app should be fast, it usage should not be obstacle
- the keyboard only support should be provided - every key in the app, and the
  rules that decide what a key may be, are in keys.md
- **the app is used at a desk.** Every screen assumes a window wide enough to
  hold the navigation beside the list rather than above it, and keyboard only
  assumes a keyboard. The phone **captures and reads, and never processes or
  reviews.** Capturing is the one way in that was ever meant to be used away
  from the desk (see "External capture"). Reading is the other thing a phone is
  honestly for: whether the thing in front of me is on "Today", what is waiting
  on `@grocery` while I am in the shop. A list read on a phone does not ask the
  phone to be a place where work is decided, which is what processing and
  reviewing are, and those stay at the desk. So what reaches the phone is a view
  as a list of lines - a Reminders list, a chat reply (see implementation.md,
  "Reminders, both ways" and "Telegram") - and never the app's screens:
  designing those for a small screen would mean a second layout of every screen
  that has to be kept true against the first, for a way of working I do not do
- the app should be AI friendly, so AI could get info from it for analysis and
  control the info send to it (using inbox) - see "The read API" and "External
  capture"
- the design of the app should allow to follow principles described in David
  Allen's book "GTD - Getting Things Done"

## Items
The objects the app works with:
- **inbox item**: a raw, unprocessed capture, that has not been decided about
  yet
- **someday/maybe item**: a raw capture that is worth revisiting some time, but
  not now
- **reference item**: a raw capture that is not actionable and is worth
  keeping - a manual, an account number, an article to come back to
- **action**: a single non-breakable task, that can be done and have visible
  output effect
- **project**: when end result can't be achieved in result of single action it
  is called a project, it contains a list of actions, and has a "definition of
  done"
- **schedule**: a piece of text and a rule for when to put it in the inbox
- **audit entry**: the record that something happened

An item is stored as itself. Nothing is stored "inside" a screen - every screen
is a query over these items, see "Views".

### Inbox item
Raw, unprocessed capture. Deliberately near-schemaless - the point is zero
friction at capture time.
Capture must never require a decision: deciding what an item actually means is a
separate deliberate act (see "Inbox Zero"), performed later.
An inbox item is never something to be done, it is something to be decided
about.
Inbox item has following fields:
- Text: (required) free-form, whatever was captured - one line or several, of
  which the first is the item as the inbox shows it
- Source: (required) which way in the capture arrived by - the app's own dialog,
  a schedule firing, mail, a chat bot, a phone's reminders, an agent, a script.
  It is asserted by whatever made the capture and is never edited afterwards
- Creation time: (required) the moment of capture, not the day of it - the one
  field in this app that carries a time of day, see "Time fields"

An inbox item can not be snoozed - see "Time fields".

**The text may run to more than one line, and the first line is the item.**
Every list of inbox items shows that line and nothing else, because the inbox is
read as a list and a list is read by its lines. The rest is carried with the
item, unshown, until the item is processed - which is the moment it is being
looked at deliberately, and the only moment the rest is worth seeing.

What the rest is for is a capture that arrives with a body already attached - a
reminder's note, a link to the mail a loop came in on, anything the program
capturing it had in hand and would otherwise have to mash into one line (see
implementation.md, "move: a list into the inbox"). It is not a second field with
a name and a meaning: nothing says what it holds, it is whatever was captured
exactly as the first line is, and it is decided about along with the rest of the
item.
It is shown formatted, as Markdown, wherever the item is shown whole, so that a
program can send something meant to be read - a table of the day's spending -
and have it arrive as a table (see "Formatted bodies").

**Nothing marks a listed item as carrying more.** Knowing before you look buys
nothing, for the same reason a completion request is not marked either: the
inbox is emptied whole and every item is opened, so a mark could only say that
you are about to see something (see "Completion requests").

#### Where it came from
**A capture says which way in it arrived by, and that is a field and not a
tag.** There are several ways into this inbox - the app's own dialog, a
schedule, mail, a chat bot, a phone's reminders, an agent, any script with the
token - and the one thing none of them says today is which it was. Two questions
want that answer, and they want it for different reasons:

- **which channel the captures actually come from.** Over a year that is a fact
  about how you work, and it is the only honest way to decide which way in is
  worth keeping and which was a good idea nobody used. Nothing else in the app
  can answer it, because by the time an item is anything it has stopped being a
  capture
- **what a thin capture meant.** `milk, the good coffee` is barely a sentence,
  and *captured from the phone's reminders, at 17:42* very nearly finishes it
  for you: that was the shop. The capture is deliberately near-schemaless, so
  the circumstances of its arrival are most of what is left to recognise it by,
  and the one moment that is worth anything is the moment it is being looked at
  deliberately

**It is a field because a tag would be a claim of a different kind.** A tag says
what an item is *about*, it is applied and removed by hand, and it comes from
the remembered list of areas of responsibility, which is read at review time to
ask which part of your life is being starved (see "Tags"). A channel is none of
those things: it is asserted by the program that captured the item, it must not
be editable or a year of counts means nothing, and a capture has exactly one
origin where tags are zero or several. Worse, the only way a tag reaches a
capture at all is as notation in its text - which would put the channel's name
inside the string that duplicate collapse compares, so the same chore arriving
by two routes would stop collapsing, and the branch forms would read it into the
created item's tags (see "Duplicate captures" and "Inbox Zero").

**It is recorded and never refused.** Capture may fail for an empty text and for
nothing else, so a name this app has not seen before is written down as sent
rather than argued with: a script that misspells itself still gets the thought
in, and the misspelling shows up as its own row in the counts, where it is
obvious and cheap to fix. Names are folded to one spelling, so a channel shouted
is the same channel as one whispered.

**It is read on the processing screen and nowhere else.** This is the same rule
the body and the completion request already obey: the inbox is emptied whole and
every item is opened, so marking a row with its channel could only tell you
something you are about to be told anyway (see "Inbox item", above). It is not
carried onto what the item becomes, either - an action is a commitment, and
where the thought arrived from is a fact about the capture, not about the work.
What keeps it answerable afterwards is the audit log, which snapshots every item
as it was (see "Audit entry"): that is where the year of captures is, long after
the items themselves were decided about and gone.

The read API is not a screen and carries it in both spellings, along with the
hour (see "The read API"). That is not an exception to the rule above but the
point of it: a field kept off the screens because knowing early buys nothing is
still a field of the item, and anything counting captures reads them the way
everything outside the app reads anything - through the one way out, rather than
by going near the database.

**The text may be written with notation in it** - `Book the tyre change @garage #car #short` -
and it stays text: the item has no context, no tags and no size, and nothing
reads the line until it is processed. This is not a second way to create things,
it is the shortest way to write down what you already knew at the moment of
capture. Stopping to open a form is exactly what capture must never require, and
a thought that arrives with its area and its size attached loses both if the
only place to put them is a screen you are not on. What the notation is worth is
claimed in Inbox Zero, where the branches that create something read its first
line and start their form from it (see "Inbox Zero").

#### External capture
Adding items to the inbox must be possible from outside the app.
The app exposes a simple consuming API for this - a single endpoint accepting a
text payload - so that captures can arrive from scripts, CLI, a mobile share
sheet, email or any other tool without opening the app.

**A caller names the channel it is**, beside the text, and that is what the
item's source records (see "Where it came from"). It names itself rather than
being recognised, because every caller holds the same token and a token says who
you are and not what you are; and a caller that names nothing is recorded as the
API it came through, which is true and is a row in the counts like any other.

#### Duplicate captures
A capture whose text is exactly identical to an item **already sitting in the
inbox** is dropped. This holds for every way in: typed by hand, the capture API,
a schedule.

- the comparison is against the open inbox only, never against history. Checking
  everything ever captured would mean a repeating chore arrived once and never
  again, because the first one was processed weeks ago
- matching is exact and not fuzzy, for the reason the name filter is exact: it
  should always be obvious why something matched
- **the whole text is compared, every line of it, not the first.** Two captures
  that lead with the same line and carry different bodies are two different
  things - two mails sharing a subject, two reminders whose notes differ - and
  collapsing them would throw one away on the strength of a line that was never
  meant to identify anything. The first line is what the inbox shows, not what
  the item is (see "Inbox item")
- nothing is lost when a duplicate is dropped, since the loop it describes is
  already in the inbox waiting to be decided about. It is not audited, for the
  same reason
- **a duplicate arriving by another channel is still a duplicate, and the item
  keeps the channel it was captured under.** The second attempt put nothing
  anywhere, so there is nothing for it to have a source on. What that makes the
  counts is "which channel puts items in this inbox" rather than "which channel
  I reached for", and that is the number worth having: a route whose captures
  always collapse into something already there is not carrying anything, however
  often it is used (see "Where it came from")
- the capture API says so in its response rather than simply succeeding, so that
  a script cannot mistake "silently vanished" for "accepted" - see "External
  capture"

This is what makes capture **idempotent**, which is worth having on its own: a
script retrying after a timeout, a share sheet tapped twice, and a schedule
replaying the occurrences missed during three weeks away all stop being able to
flood the inbox. Emptying the inbox is the one rule with no exceptions, so
anything able to pile up in it without limit is a threat to that rule.

Collapsing is lossy wherever instances genuinely count - two months away would
otherwise mean "Pay the rent" firing twice and being seen once. That is what a
schedule's suffix is for: it makes each occurrence produce a different string,
so nothing collapses that should not. The default is to collapse, and saying
otherwise is one field - see "Schedule".

#### Completion requests
A capture may be a report from another program instead of a thought of your own.
Something that mirrors items out of the app - a Reminders list carried onto a
phone, say (see implementation.md, "Reminders, both ways") - can find that an
item looks done over there, and it says so by capturing a line in one specific
shape: which item, when it was finished, and what it was called.

- **it is a capture, not a completion.** The program reporting it completes
  nothing: it puts a line in the inbox and a person answers it. That is what
  keeps capture the only way in for a program nobody is watching (see
  "External capture", and "A session can change what it was opened about" for
  the one that is watched) and keeps one answer to what is done - a program
  allowed to complete things would be recording commitments met that nobody
  confirmed, and the audit log would hold them as if someone had
- **it does not make the phone a place where work is managed.** What comes back
  is a capture, which is the one thing the phone was ever for (see "Design
  principles"). What a phone away from the desk can honestly say is "this looks
  done", and it says so through the one way in, exactly as a share sheet does
- **it carries the item's name as well as its identity.** The identity is what
  the answer acts on; the name is what makes the request answerable at all,
  because the item may be gone by the time the line is read, and a request that
  can then only say that something you no longer have was finished has nothing
  to say to you
- **it is text until it is processed**, like every other capture. Nothing reads
  the line to dress it up in the inbox: it is shown exactly as it arrived, the
  same as a thought captured in notation (see "Inbox item"). Knowing which lines
  are requests before looking at them buys nothing - the inbox is emptied whole
  either way, and a second kind of row in it would be a second thing to learn to
  read
- **an item waiting on a request is not mirrored back out as open.** A program
  that finds a request about an item still unanswered in the inbox leaves the
  item off its copy until the request is answered. Showing it as undone would
  contradict the claim before anyone has judged it, and on a phone it reads as
  the tick not having worked, which invites ticking it again. The inbox is where
  that is found out, so nothing outside it has to remember that a request was
  made: answering it is what lets the item come back, or completes it
- **the same request arriving twice while the first is unanswered is dropped**,
  by the ordinary duplicate rule (see "Duplicate captures"). That is what makes
  reporting one safe to repeat, which matters because the program reporting it
  cannot know whether the last one got through
- what happens when one is read is in "Inbox Zero"

### Schedule
A piece of text and a rule for when to put it in the inbox. It exists so that
the things which have to come back - a chore that repeats, or an obligation that
has to be looked at weeks before it falls due - are not held in your head in the
meantime.

A schedule is not a commitment and never becomes one by itself. What it produces
is a **capture**: raw text arriving in the inbox, decided about by hand in Inbox
Zero like anything else. Nothing reaches "Projects", "Tasks" or "Next actions"
without having been accepted there. This is also what covers recurring actions
and projects.

Fields:
- Text: (required) free-form, what will land in the inbox. It is a capture, so
  it stays raw - not a title, not an action, not a project
- When: (required) a single **date**, one of a handful of **phrases** (below),
  or a **cron expression** at day
  granularity - day of month, month, day of week, and an optional fourth field,
  the year. No times: nothing in this app has an hour, so neither does this. The
  first three are the calendar fields of standard cron, with standard syntax and
  semantics - `*`, lists, ranges, steps, and the standard rule that when both
  day-of-month and day-of-week are restricted, either one matching fires.
  Standard where it can be, so that the behaviour of an expression can be looked
  up rather than guessed. The expression is validated when the schedule is
  saved, and the "Scheduler" shows it in readable form - the way it was written,
  so that a run reads as a run: `9-23 9 *` comes back as "the 9th-23rd of
  September", not as a fortnight of ordinals
- **the year field is deliberately not standard cron.** Standard cron has no
  year, because it describes a machine's recurring work and machines are not
  told when to stop. A person's is: "chase this every day until the 23rd of
  September" is a real thing to want, and without a year the only two shapes on
  offer were a single day and forever. `9-23 9 * 2026` is the fortnight; `9-23 9
  *` is that fortnight every year, which is what leaving the field off still
  means - so every rule written before the field existed goes on meaning exactly
  what it meant. The syntax of the field is the same syntax the other three use,
  and the years it may name run 2000-2099: a schedule is something you will
  actually be reminded of, so outside that range a four-digit number is a typo
  and being told so is worth more than being able to schedule 2317
- **the commonest rules can be written in words instead.** A cron expression
  can say nearly anything, and that is the cost of it: `* * 1-5` has to be
  worked out when it is written and worked out again every time it is read, for
  a rule that already has a name. So the rules that are most of what a schedule
  is ever asked for have one:
  - `every day`
  - `workdays` - Monday to Friday
  - `weekends` - Saturday and Sunday
  - `every Monday` - any day of the week, or several: `every Monday, Thursday`
  - `first day of month`
  - `last day of month`
  - `15 day of month` - any day from 1 to 31

  Capitals and spacing do not matter, a day may be shortened to the three
  letters cron takes, and `15th`, a leading `the` and `of the month` are all
  read as what they obviously mean. The list is short on purpose: it is not a
  language, and anything it does not cover is what the cron expression is still
  there for. A phrase that is nearly one of these is refused like any other rule
  the app cannot read, saying what it tripped on
- **a phrase is kept the way it was written.** It is not turned into a cron
  expression on the way in: "When" shows `workdays` when the schedule is opened
  again, because a rule written in words to avoid reading cron should not come
  back as cron. The "Scheduler" says it in the same words it uses for any other
  rule
- **`last day of month` is the one phrase cron has no expression for.** The
  last day is the 28th, 29th, 30th or 31st depending on the month and the year,
  and three calendar fields cannot say "whichever it is". `31 * *` is not it -
  that fires in seven months of the twelve, and so does `31 day of month`, which
  means exactly what it says. Every other phrase is a second spelling of a rule
  that could already be written; this one is a rule that could not
- Suffix: (optional, empty by default) appended to the text when the capture is
  made. `YYYY`, `MM` and `DD` are replaced with the date of the occurrence being
  fired; everything else is literal, including any leading space. An empty
  suffix makes every occurrence produce the same string, which is what collapses
  a repeated chore to a single inbox item; ` YYYY-MM` on the rent makes each
  month produce its own
- Creation date: (required)
- lastFiredAt: (optional) when it last put something in the inbox, empty until
  it first does. It is what shows at review time that a schedule is actually
  working, and it is also the record that stops an occurrence firing twice - see
  the rules below
- lastReviewedAt: (required) see "Time fields"

Rules:
- **it fires lazily**, on the first use of the app on a day whose occurrence has
  passed. This is the rule `#today` clearing already uses, for the same reason:
  a scheduler that works only while a process happens to be running is one that
  cannot be trusted, and a firing that did not happen is invisible
- **a schedule with nothing left to fire deletes itself.** A single date is the
  ordinary case - it fires once and goes - but it is not a special case: a rule
  that named its years does the same the day after its last occurrence, and so
  does one that can never fire at all. Anything left in the list forever would
  turn the "Scheduler" into a graveyard of things that already happened. The
  deletion is audited like any other, so what fired and when is still answerable
  from the "Audit log"
- **a cron schedule with no year persists** and keeps firing
- **every missed occurrence fires**, oldest first. After an absence a schedule
  does not have to be careful about how many went by: without a suffix the
  captures are identical and collapse in the inbox to one item, and with one
  they stay distinct, because a suffix is how you said the instances count - see
  "Duplicate captures"
- **an occurrence that has fired never fires again.** `lastFiredAt` is what says
  so: firing resumes from the day *after* it, so a day the schedule has already
  fired on is closed to it for good. Without that floor, "every missed
  occurrence fires" would mean every occurrence since the schedule was created,
  every single morning. The floor is a boundary between days and is read against
  the one clock every other date here is read against (see "Time fields") - a
  schedule that fires a minute after midnight has fired *today*, and the next
  day's firing starts from the next day
- **an occurrence whose capture collapsed has not fired.** A capture dropped as
  a duplicate put nothing anywhere - see "Duplicate captures" - so the schedule
  does not record it and the occurrence stays outstanding until one of them
  lands. It costs nothing, because the captures that collapsed are identical:
  however many are outstanding when the inbox is next empty, one item arrives.
  What it buys is `lastFiredAt` meaning what it says, which matters because that
  field is the evidence at review time that a schedule is working, and a
  schedule quietly firing into an inbox it never reaches would be recording
  success for exactly the failure it is there to expose
- **an occurrence only counts if the rule was in force when it fell.**
  Occurrences are counted from the creation date, so a schedule created today
  does not back-fire for dates before it existed, and editing "When" restarts
  the count from the edit: past occurrences of a rule that was not yet in place
  were never missed
- **a rule the app cannot read is refused, and the form comes back saying why.**
  Nothing is written, and a schedule being edited keeps the rule it had. "When"
  is the one field in this app you can get wrong by typing something entirely
  reasonable - a date written in the wrong order, or three cron fields that mean
  something other than what they look like - so a refusal that said nothing
  would read as a Create button that does not work, which is exactly how this
  was found
- it is edited and deleted like anything else - see "Editing items"

The three parts compose deliberately, and each stays dumb on its own. The
schedule fires per occurrence and knows nothing else. The inbox drops a capture
identical to one already waiting. The suffix is the one place where you declare
that instances are distinct, and it is visible in the text that arrives, so two
rent items say which month each is for. Nothing anywhere tracks instances.

The cost lands where you put it: a suffix on a daily schedule is how you ask to
be told about every single day you were away. Use one only where the instances
genuinely count.

Instances are not linked to each other. A schedule knows when it last fired and
nothing about what became of what it produced, so "when did I last change the
tyres" is answered by searching the "Archive" for the action, not by asking the
schedule. That is the right place for it: what you did is a completed
commitment, and the schedule only ever made the reminder.

A schedule can not express "again three days after I last did it". Cron
describes the calendar and not your last completion, and that case is already
covered without it: complete the action, and put a `snoozeUntil` on the next
one.

### Someday/maybe item
A raw idea that is worth looking at some time, but that you are not ready to
work on now.

A someday/maybe item is not a project and not an action - it is the same
unclarified capture as an inbox item, carrying the area of responsibility it
belongs to and nothing more. Clarifying it would mean defining an outcome and a
next action for something you have deliberately decided not to commit to, which
is wasted work and is exactly the friction that makes a someday/maybe go unused.
It therefore stays unclarified until you decide to move on it, and a tag does
not clarify anything: it says what an idea is *about*, never what you have
undertaken to do about it. What it buys is the only thing a list of parked ideas
is ever read for - which part of your life this pile is quietly filling up with
(see "Tags").

Fields:
- Text: (required) free-form, the idea as captured, editable
- Tags: (optional) the areas of responsibility the idea belongs to
- Creation date: (required) it shows the age of the idea
- lastReviewedAt - see "Time fields"

Nothing else an action carries is here - no context, no size, no deadline,
nobody it is waiting on. Every one of those describes doing something, and this
is precisely the thing you have decided not to do yet; the item takes them on
when it becomes an action, and not before.

**There is no `snoozeUntil` either**, and that is the one omission worth arguing
for, since projects and actions both have one. A snooze says "this is already a
commitment, do not bother me about it until then" - and a someday/maybe item is
the opposite of a commitment, so there is nothing here to be shelved. What a
date on one would actually do is hide an idea from the walk that exists to look
at ideas, on a list nobody is bothered by in the first place: this view is
opened deliberately and never nags. The date also asked a question the item
cannot answer honestly - "when does this become worth looking at" is exactly
what you do not know about something you have not committed to. So the list is
walked whole, on its own cadence, and an idea that is not worth a second of that
walk is trashed instead of postponed.

Rules:
- items become someday/maybe items from the inbox, as one of the outcomes of
  Inbox Zero, and the wording and the tags are settled there, as part of that
  answer (see Inbox Zero)
- both stay editable afterwards, on the item's own page. Rewording an idea and
  moving it to the area it turns out to belong to are things noticed while
  reading the list it sits in, and neither is a commitment being made
- **there is one way out, and it is the inbox.** When an idea stops being
  something for later - because you have decided to move on it, or decided it is
  worthless - it goes back to the inbox and is answered there, by the same
  branches every other capture is answered by, trash included (see "Reshaping
  items"). Deciding about it *here* would be a second processing screen, reached
  from a list of things explicitly not being decided about, offering answers
  that only make sense for one kind of item. One place where decisions are made
  is worth more than a shortcut
- someday/maybe items are reviewed on their own, longer cadence - a month by
  default rather than the week everything else gets (see "Weekly review")

### Reference item
Material that is worth keeping and is not worth doing: the boiler's model
number, an account number, an article to come back to.

A reference item is the same unclarified capture a someday/maybe item is, and it
is here for the opposite reason. An idea on the someday list is a commitment not
made *yet*; this is a capture with no commitment in it at all - the question
"what is it?" was answered with "nothing to do, but do not lose it". Clarifying
it would be inventing an outcome for something that has none.

**The app keeps this material now, and used to keep none of it.** The branch
sent the item out to wherever material was kept and the audit entry was the
whole record it had ever existed, which made the one answer of Inbox Zero that
says "worth keeping" the one answer that kept nothing. Whatever the material was
then living in, it was reached by leaving the app, searched by a different
search, and filed by hand a second time - so in practice the branch was pressed
as a politer Delete. Material and commitments are captured in one place and by
one keystroke, and the pile that answers "where did I write that down" is worth
no less than the pile that answers "what should I do".

Fields:
- Text: (required) free-form, the material as captured, editable
- Tags: (optional) the areas of responsibility the material is about
- Creation date: (required) how long it has been kept

Nothing else. No context, no size, no deadline, nobody it is waiting on: every
one of those describes doing something, and this is the answer given when there
is nothing to do. **And no `lastReviewedAt`**, which is the omission that
separates this from a someday/maybe item: an idea is walked on a cadence because
a parked commitment goes stale, and material does not - the boiler's model
number is as true in a year as it is today. A pile nobody is obliged to walk is
exactly what makes it cheap to keep.

Rules:
- items become reference items from the inbox, as one of the outcomes of Inbox
  Zero, and the wording and the tags are settled there, as part of that answer
  (see "Inbox Zero")
- both stay editable afterwards, on the item's own page. Material is *added to*
  as more of it is found out - the account number today, the portal it is typed
  into next month - and a note that cannot be corrected is one you stop trusting,
  which is the whole value of the pile
- **the tags are what make it findable**, and they are the only structure there
  is. No folders and no second dimension: a pile this long is read by narrowing
  it (see "Reference"), and an area of responsibility is the narrowing that is
  already written down everywhere else in the app (see "Tags")
- **it is never reviewed**, and never appears in the weekly review. There is no
  commitment here to have gone quietly wrong
- **there is one way out, and it is the delete.** Material that turns out not to
  be worth keeping is not a decision waiting to be made, so it leaves here
  rather than going back to the inbox the way an idea does (see "Reshaping
  items"). Material that turns out to *need* something done about it is a new
  capture, written as the action it now is - the item is not what has changed,
  what you know about it is

### Action
An action is a single (non-breakable into smaller parts) task, that should be
done in order to move to the desired goal.
The action should have visible effect. So "thinking about design" is not an
action. Use "Write draft a MD with design" instead.
Action has following fields:
- Title: ideally it should start with a verb and be fully self-descriptive,
  avoiding letting something to be in context. So when looking at the action
  title you don't have to think before you start doing it. The app asks for the
  verb and marks the box when it is missing - it never refuses the title, and it
  says nothing at all about the self-descriptive half, which no check can see.
  See "Verbs".
- Context: (optional) the physical prerequisite for doing the action, at most
  one - see "Contexts"
- Duration: (optional) how big the action is, as one of three sizes: `short`,
  `medium`, `long`. Sizes and not minutes, and deliberately with no unit named
  anywhere: a bucket labelled with a number is still asking how long something
  takes, which is a question with no honest answer and one you have to stop and
  work out - where "is this a small thing or a big thing" is something you
  already know when you look at it. Three and not more for the same reason: the
  moment two buckets sit next to each other on the same scale, choosing between
  them is a decision, and this field is only worth having if it costs nothing to
  fill in. `long` also carries the original meaning: do not start this unless
  there is enough time to finish it in one sitting, like reading a long article.
- Needs focus: (optional) marks an action that can not be done while tired.
  Deliberately a single flag rather than a low / normal / high scale - having to
  grade the energy of every action puts pressure on capture, which is exactly
  the friction worth avoiding.
- Description: (optional) any extra materials needed to be referenced (like URL,
  link to email, reference to PDF etc) that could be useful during the action. A
  URL written here is followed from the screen, not copied out of it - see
  "Following a link".
- Tags: (optional) zero, one or several labels - see "Tags"
- Assigned to: (optional) free text. If not set, it is assumed that you are the
  one who should do it. If set, the action is waiting on somebody or something
  else, and appears in the "Waiting for" view.

#### Standalone actions
An action does not have to belong to a project, and most do not. A single action
that fully achieves its outcome stands on its own and is never wrapped in a
project just to give it a parent - that bureaucracy is what makes a system get
abandoned.

An action that belongs to no project is a **standalone action**. Standalone
actions are shown together in the "Tasks" view, which is simply where every
parentless action is found. Tasks is a view and not a container: nothing is
moved into it, an action is in it exactly as long as it has no project.

**The two are told apart by name wherever one is being made or read.** A
standalone action is a *task* and one inside a project is an *action*: those
are the two answers processing offers (see "Inbox Zero"), the two words the
match list badges a row with (see "Matches while processing"), and the two
names the title bar gives the same screen depending on which it is holding.
The item type is untouched by any of it - an action is still an action, and
"task" is what one with no project is called.

**A standalone action is always its own next action.** It is not in a plan, so
there is nothing it could be behind: deciding it is worth doing is the whole of
what makes it next, and every one of them is on "Next actions" from that moment.
This is the one place the two kinds part company - an action inside a project is
next only while the project says it is (see "Project") - and it parts company
because a pile of small commitments has no front. Naming one of them "the next
task" would be inventing an order over things that have none.

An action that cannot be started yet says so with a snooze, which names *why* -
a date, or the action it comes after - rather than with a state that only says
*not now*. The stalled project check does not apply to standalone actions.

The one thing a standalone action cannot do is wait on another action, because
waiting on one is a claim about the order of a plan and a standalone action is
not in one. It waits on a date instead, or goes to someday/maybe if it is not a
commitment yet. There is no third state.

### Project
Project is a desired result, that requires more than one step to complete.
Project has following fields:
- Title: name that helps to reference the result
- DOD (definition of done): required when the project is created, since it helps
  to define what is the expected outcome of the project, and used during review
  and decision what is the next action. An existing project can be left without
  one, which puts it in an error state - see "Editing items"
- Tags: (optional) zero, one or several labels - see "Tags"
- Actions: a list of actions required to complete a project. In most cases it is
  enough to have only one next action to move the project forward. But in some
  cases listing more steps in advance during the planning phase is helpful.

A project has no due date. A deadline belongs to an action - see "Deliberate
omissions".

Projects and standalone actions together are every commitment in the app. An
action either sits under a project or is standalone; there is no third place,
and nothing is loose.

#### The next action is one, and it is chosen
**A project has exactly one next action, or none.** It is the step that is on
you now, and it is what the project contributes to "Next actions" - one line
there, never a list. A project that put every available step on that view would
be answering *what do I do next* with a plan, and the answer to that question
has to be a thing you can start, not a set to choose from. Several projects each
offering their one step is a list you read down; several projects each offering
four is the same pile the inbox is, arriving in the one view that is supposed to
be worked from.

This is a change of mind, and what it gives up is worth naming: a project can no
longer show a parallel plan as several simultaneously available actions (booking
the flight, renewing the passport and asking for time off all at once). The plan
still holds all three, and any of them can be made the next one in a keystroke -
what is gone is all three being *next* together. A plan is still parallel; what
is serial is the attention paid to it, which is the honest half.

**Which one it is, is a choice and not a position.** Which step to take today
is a different question from where that step sits in the plan, and it is asked
on a different day. So one of them is pointed at, with `n` on its row
(keys.md), and the pointing stands until it is pointed somewhere else. Moving
rows does not move it: a reorder is a statement about the plan, and the
pointing is a statement about today.

**The order of a plan is yours.** The actions stand in the order you put them
in, and that order changes by hand and only by hand: a row moved up or down a
place, or dragged to where it belongs (keys.md). It is what came out of
thinking about the outcome - which step leans on which, what is worth doing
first - and a list that sorted itself by date or by dependency would be
overwriting that thinking with a guess about it. A new action goes at the end,
because a step thought of later belongs after the ones already planned until
you say otherwise.

- **a reorder is a step of its own for undo.** It changes nothing about any
  action but its place, and it is still something done to the plan, so a drag
  you did not mean is taken back like any other press (see "Undo"). A drag is
  one step however far the row travelled, and a move that leaves the order as
  it was writes nothing.
- **the plan is drawn flat.** An action waiting on a sibling used to be drawn
  under it, one step in. With an order set by hand, an indent the app works out
  for itself would contradict that order on the same screen, so the row says
  which sibling it waits on with its badge instead (see "Time fields").

- **until something is pointed at, the plan's own order answers.** The first
  open, workable action in the list is the next one - and since that order is
  yours, moving a row to the top makes it next too, for as long as nothing is
  pointed at. It is also what a project
  created a minute ago has without anybody deciding anything - and a project
  whose next action has just been completed likewise. Nothing has to be chosen
  for a project to have a next action, or the choosing would be a tax on
  finishing things.
- **a snoozed action is never the next one.** It cannot be started, and being
  next is a claim that it can - so the mark is not offered on a snoozed row, and
  a pointing is dropped for as long as the action it names is asleep. It comes
  back when the action does: the pointing is remembered, and what it *means* is
  worked out afresh every time the project is read, because a snooze runs out
  with the calendar and nothing is written down when it does.
- **a waiting for action can be the next one.** The next move on the project
  really is somebody else's, and saying so is what keeps a delegated project out
  of the stalled check. It does not appear in "Next actions" - nothing waiting on
  someone else does - so such a project is one that shows up in "Waiting for"
  and nowhere else, which is exactly what is true of it.
- **an action further down the plan is in no view that is worked from**, and
  that is the cost of one-per-project. What answers it is the weekly review,
  which walks every open action and not only the ones at the front (step 5), and
  the dashboard, which counts how many are sitting behind one ("How much of Next
  is workable"). Without both of those this rule would be a way of losing work
  quietly, which is the one thing this document is built against.

#### Stalled projects
An active project is stalled when it holds no open action at all.

This is the single most common way things silently die: the project stays
visible, looks alive, and nothing ever moves. Catching it is the highest value
check in the app, and it costs nothing - it is derived, never stored.

**Nothing open, and not "no next action" - the two are no longer the same
sentence.** They were while every available step counted as a next action; now a
project can have work in hand and nothing that is next, and the distinction is
the whole point of the check. A project whose every open action is snoozed is
*waiting* - on a date, or on a sibling that is itself open - and waiting is a
plan. Stalled is the absence of one. Shouting at a project that is waiting would
teach you to ignore the colour, which costs the check the only thing it has.

- a project is exempt while it is snoozed, and once it is completed
- a project whose only open actions are snoozed is **not** stalled. Its next
  action is none of them, and that is a different fact, said in a different
  place: no row of its plan wears the ▶ and its Actions heading is unmarked, with
  Add under it offering a step that could be done now to whoever wants to write
  one
- a project whose next action is a waiting for action is **not** stalled
- the check applies to projects only. Standalone actions are not covered by it,
  and neither is the Tasks view - see "Tasks"

Stalled projects stay visible in the normal views, clearly marked as stalled
(red, or similarly loud). They are not hidden away in a dedicated screen, and
they are not something only the weekly review surfaces.

**On the project's own page the mark is on the Actions heading, not across the
top.** The plan is where the missing action is written - its Add is under that
heading - so that is where the app says it is missing, the same rule the error
state follows, which marks the field it is about. The mark asks the project and
not the list: the project that is waiting has a plan of sleeping rows and no
mark on it.

A banner over the whole screen was louder without being clearer: it shouted at a
page you had opened *because* you already knew, and it said in a sentence what a
mark by the plan says by being there. For a while it sat over the boxes the next
action was written in; those boxes are gone and the plan is where every action
is added, so the mark came back to the plan's heading. Loud belongs in the
views, where a stalled project is one line among many and has to catch an eye
that is not looking for it; on the page about that one project, the question is
only *which part of it is wrong*.

The app never prevents a project from being stalled. Forcing a next action to be
invented at a moment when there is no time or energy for it produces a bad
action, and a bad action is worse than a stalled project that is shouting about
itself and will be dealt with at the weekly review or sooner.

### Time fields
Time related fields, and the items each one applies to:
- creation date: (required, all items) when the item was created, used to
  calculate its age. On an inbox item it is a moment and not a day - see below
- due date: (optional, **actions only**) a real, externally imposed deadline,
  after which there are consequences outside your control. It is not a way to
  hide an item until a date and not a self-imposed target - invented deadlines
  are what makes the real ones stop working. Deferring something to a date is
  what `snoozeUntil` is for. It is what the "Calendar" view is built on, and it
  is shown wherever the item appears
- lastReviewedAt: (required, projects, actions, someday/maybe items and
  schedules) when the item was last reviewed. Stamped with the creation date
  when the item is created - creating an item is always a conscious act, so
  creation counts as its first review, and the field is never empty. It drives
  the weekly review: it shows what has already been walked through and what is
  still outstanding, which is what makes an interrupted review resumable
- becameNextActionAt: (required, actions only) when the action became available
  to be worked on, which is when it was created. It is the age the working views
  sort and count by: how long this has been there to be done and has not been
  done, which is what shows an action going stale.

  **It is not restamped when the action becomes the one a project points at**,
  and that is deliberate rather than an omission. An action that has sat in a
  plan for three weeks and is pointed at this morning has been waiting three
  weeks, and resetting its clock would hide exactly the thing the number exists
  to show - step 5 of the weekly review goes looking for actions that have been
  available for a long time without moving, and a clock that restarted every time
  attention moved would answer that question with "all of them are new". The
  field says how long the work has been waiting, never how long the decision has
  stood.

  For actions with "assigned to" set it is also the delegation date, and that is
  the one thing that does restamp it: delegating an action starts a new clock -
  you stopped waiting on yourself and started waiting on them - and taking an
  action back restamps it again for the same reason in reverse. Without the
  restamp, an action that had been waiting three weeks and was then delegated
  would look three weeks stale in the "Waiting for" view on day one.
- snoozeUntil: (optional, projects and actions) marks the item as not yet ready
  to be worked on, until that date passes
- snoozeOnAction: (optional, **actions only**) the action of the same project
  this one waits on. It is the other half of the snooze and an action carries at
  most one of the two: a date says *when* this becomes workable, an action says
  *what has to happen first*
- completedAt: (optional, projects and actions) when the item was completed.
  Being set is what makes the item done - there is no separate status flag

Every one of these is a date and never a time of day, with one exception argued
below, and they are all read against a single clock: the timezone the app is
configured with. "Today" therefore means the same day everywhere it is asked -
the `#today` clearing, lazy schedule firing, "due today" and overdue all share
the one boundary, and a capture sent from a phone in another timezone lands on
the app's day, not the phone's. Two clocks would mean two opinions about whether
something is overdue, which is the kind of disagreement that makes a view stop
being trusted.

**An inbox item's creation stamp is the exception: it is a moment, and it
carries the hour.** Every other field here is a *claim about a day* - this falls
due then, do not bother me until then, this was walked through that day - and a
day is the honest resolution for a claim, since an hour on one of those would be
precision nobody wrote and nobody could act on. An inbox item's stamp is not a
claim at all: it is the record of something arriving, and the hour is part of
what identifies what arrived. `milk, the good coffee` captured at 17:42 is a
thought you can place; the same line dated only to the day is one you cannot. It
costs nothing - it is one field on one kind of item, read on one screen - and it
introduces no second clock, because it is read against the same configured
timezone as everything else. Ages are still counted in days: how long something
has sat in the inbox is a question about days, and it is asked of this field
exactly as it is asked of every other.

A due date and a `snoozeUntil` may be **written as a word** rather than as a
date: `tomorrow`, a day name, or a number of days. Every one of them is counted
off against that same clock and stored as the date it lands on - the app knows
what day it is, and making you work out that Friday is the 18th is exactly the
friction that ends with the date not being written at all. The word is resolved
on the way in and never kept, because a field that still said "friday" a week
later would be a second opinion about when this is, and the whole point of one
clock is that there is only ever one.

- **a day name means the next day of that name, never the day being stood on.**
  "Snooze until Monday" typed on a Monday is about the week ahead; resolving it
  to today would answer a question nobody asked and quietly leave the item
  awake.
- **`today` is a real answer to a deadline and no answer at all to a snooze.** A
  snooze is a claim that this is not worth looking at yet, so it names a day
  that is still ahead; `snooze:today` is refused by name rather than stored as a
  date that has already arrived and means nothing.
- **an explicit date in the past is not refused**, on either field. That is a
  claim that went stale rather than one that was never meant, and catching a
  stale claim is what the weekly review is for - see "Weekly review".

`snoozeUntil` means the same thing everywhere it appears - on projects and on
actions: do not bother me about this until that date. It is how an already
clarified commitment is shelved for a while without losing its DOD, its actions
and the material collected in it. It belongs to commitments only: a
someday/maybe item has none, for the reason given in "Someday/maybe item", and
an inbox item has none, for the reason given below.

`snoozeUntil` is also what covers deferral - "there is no point looking at this
before Tuesday" - so there is no separate defer date.

**A snooze may name an action instead of a date.** `snooze:(buy the frame)` says
what a date cannot: this is not workable until that one is done. It is the same
field answering the same question - when does this become workable - with the
other kind of answer, so an action carries one of the two and never both, and
every view treats them identically.

This is what replaced the parked state. Parking said an action inside a project
was written down in advance and not yet available; it said it as a bare fact
with no reason attached, which meant nothing could wake it, nothing could check
it, and unparking was a second deliberate act you had to remember to perform.
Naming the blocker says the same thing and says why, and the why is something
the app can watch.

- **it wakes itself.** Completing the named action clears the waiting, and so
  does deleting it - both are the thing that was being waited for. The action
  rejoins "Next actions" at that moment, with nothing to remember and nothing to
  press.
- **bringing the blocker back does not put it to sleep again.** The ordering was
  settled the moment the blocker was finished, and undoing a completion is about
  the blocker rather than about what it released. Re-snoozing on an undo would
  quietly pull work out of the working view, which is the failure this whole
  document is built against.
- **only a sibling, and only an open one.** An action waits on another action of
  the same project: a link out of a project would be a plan that reads wrong
  from both ends, and detaching an action clears the waiting in both directions
  for that reason. Waiting on something already finished is waiting on nothing,
  and is refused.
- **a ring is refused outright.** An action may not wait on itself, nor on
  anything already waiting on it, directly or further down the chain. This is
  the one contradiction the app refuses rather than marks, and it earns the
  exception: a project may be stalled and say so loudly, but a ring of actions
  each waiting on the next can never be started *and* leaves the project holding
  open actions, so it does not read as stalled either. It goes quiet, which is
  the exact death the stalled check exists to catch.
- **refusing rings is also what keeps the check honest.** With none of them
  possible the waiting graph is a forest, so every chain ends at an action
  waiting on nothing - which means a project with open actions always has at
  least one that can eventually be started. That is why an action waiting on a
  sibling can count as work in hand for the stalled check without the check
  losing its meaning.

A snoozed item is **not hidden** where what it belongs to is read. A snoozed
action stays in its project's action list, shown differently to say that it is
not yet ready to be worked on: that list is the project's plan, and an action
missing from it would make the plan look like something it is not - a project
whose only action had become invisible would look stalled while the app insists
it is not. The same holds for a snoozed project in the projects list.

What a snooze actually does:
- a snoozed **project** is exempt from the stalled project check
- a snoozed **action** still counts as work its project has in hand, so
  deferring a single action does not make the whole project look stalled. The
  stalled project check knows about snoozed actions. This is the same exemption
  a waiting for action gets, and for the same reason. An action waiting on a
  sibling counts the same way, and safely: the sibling it waits on is itself
  open, so the project has a move available
- a snoozed **action** can not be what its project points at as next. Counting
  against the stalled check and being the next action came apart here, and the
  two readings are both right: the project has something in hand, and none of it
  can be started today. So a project holding nothing but snoozed actions is not
  stalled *and* has an empty next action field - see "Stalled projects"
- a snoozed **action** is left out of the "Next actions" view, and out of that
  view only - whichever half of the snooze it carries. That view answers "what
  do I do next", and an action that cannot be done yet is not an answer to that
  question, so it does not belong on that list. It is deferred rather than lost:
  it is still in its project's action list, in Tasks and in the Calendar, and
  the weekly review still walks it, which is where a snooze date that turned out
  wrong is caught

What a snooze does **not** do is exempt the item from the weekly review. The
snooze date is a claim about the future, and claims go stale like everything
else: a wrong one either wakes the item at a moment that no longer means
anything or keeps it asleep past the moment that did. The review is the only
place that can be noticed, so a snoozed item is walked like any other - and
checking its date is part of what walking it means.

An inbox item has no `snoozeUntil` at all: snoozing one is the same thing as
making it a someday/maybe item. Emptying the inbox is a non-negotiable rule and
must not be avoidable by snoozing.

### Contexts
A context is a physical prerequisite for doing an action: something that has to
be true before the action is possible at all. If the action could be done
without it, it is not a context.

Contexts apply to **actions only**. A project is not something you do, so it has
no context.

An action has **at most one** context. Notation is `@name`: `@home`, `@garage`,
`@online` (an internet connection is needed, on any device), `@computer` (a real
computer is needed, a phone will not do).

Context names come from a remembered list - never typed fresh, otherwise `@home`
and `@Home` drift into two contexts. Writing `@home` on an action's meta line
sets the context only if `home` is on that list; if it is not, the line is
refused rather than saved with the name quietly ignored (see "Writing an
action"). Adding a new name is therefore a deliberate act, and it should be
offered where it is wanted rather than as a trip to another screen: when what
was written matches nothing, the app offers to create it there, behind an
explicit confirm - deliberate enough to stop drift, cheap enough not to fight
capture. The list is editable, so that a context no longer used can be removed;
one still carried by actions can not be, since removing it would be editing
those actions behind their back. See "Filtering the remembered lists" for the
screen that does both.

#### Parameters
A context may carry a parameter: `@person(Andres)`, `@grocery(Selver)`. This
keeps the context namespace small and scannable, which is the only reason
contexts are useful at all - putting every person and every shop chain at the
top level would destroy that.

- the parameterised form is **narrower** than the bare one. An action written
  `@grocery` can be done in Selver, one written `@grocery(Prisma)` can not. It
  runs the same way through the filter, where `@grocery(Selver)` finds the
  Selver errands and the shop-agnostic ones, and the bare `@grocery` finds every
  errand under the type - see "Filtering by context"
- the bare form is not always meaningful. Bare `@grocery` is useful ("buy milk,
  any shop"), bare `@person` is not. Some context types will in practice always
  carry a parameter, and that is fine
- parameter values are picked from a remembered list per context type, never
  typed fresh, otherwise `@person(Andres)`, `@person(andres)` and
  `@person(Andres P.)` become three different contexts
- that set of values has to be editable, so that values that are no longer used
  can be removed

#### Filtering
The "Next actions" view filters by context, one at a time - see "Filtering by
context" for the control and what it hides. An action carries a single context,
so "where am I" has a single answer, and the question the filter asks is "which
actions can be done here" - or, when the line names a type without a parameter,
"which actions belong to this kind of place".

The filter itself takes several and combines them with **OR** - at home, with a
computer and an internet connection is `@home OR @computer OR @online` - but
that is now only reachable through the read API, where the caller states its own
situation and may well be in more than one of them at once. The screen offers
one, because a row of exclusive answers is read at a glance and a set of
checkboxes has to be interpreted. The cost of the single context on an action is
that one needing two prerequisites at once has to name the scarcer one; this is
accepted.

### Tags
A tag is a label used to filter and categorise. Unlike a context it is not a
precondition - it says nothing about whether an item can be done, only about
what it is about.

Notation is `#name`: `#car`, `#finance`, `#hobby`, `#programming`.

- tags apply to **projects, actions and someday/maybe items**. The first two are
  commitments and the third is not, and it carries them anyway: an area you have
  parked six ideas about and committed to none of is exactly the kind of thing
  the review is there to notice, and a someday list that can only be read whole
  is a list that ends up not being read
- an item can have zero, one or several tags
- in practice these are not arbitrary keywords but the standing areas of
  responsibility that work belongs to. That makes them the thing that answers
  the review question "which part of my life am I starving?". The single
  exception is `#today`
- tags follow the same rule context names do: from a remembered list, never
  typed fresh, added deliberately, and removable from the list only while no
  item carries them - see "Contexts". Writing `#car` on a meta line makes it a
  tag only if `car` is on the list. Areas of responsibility are few and stable,
  so a list that is deliberate to grow costs nothing here
- `#today` is built in, and so are the tags that are not tags at all but fields
  wearing a tag's notation: `#short`, `#medium`, `#long` and `#focus`, along
  with the `@waitingFor` context. None of them can be removed, because removing
  one would not take away a label - it would take away a field
- the lists are shown with **how many items carry each name**, built-in ones
  included. For a built-in that count is not bookkeeping: it is the only place
  the app says how much of the work is short and how much of it needs quiet -
  which is a review question, asked where the vocabulary is kept

#### #today
`#today` marks an action as picked for the day - see "Today". It is an ordinary
tag in every respect but one: it expires.

- it is applied and removed by hand, like any other tag, from anywhere a tag can
  be edited
- it is cleared from every item on the first use of the app on a new day, by the
  **local** day. A read through the read API counts as use, whichever comes
  first: the API returns what the screen would show, so a caller that saw
  yesterday's picks would be seeing a view the app itself would never render -
  the same boundary "due today" uses. The clearing is deliberately not a
  scheduled sweep: a sweep only runs if something is up to run it, and a "Today"
  still showing yesterday's picks because a machine was asleep is the view being
  quietly wrong in the direction that matters most. Clearing on arrival cannot
  be observed stale, because nothing looks at the view before you do
- it is never audited, neither when applied nor when it expires. The audit log
  is what makes commitments recoverable, and a pick is not a commitment: there
  is nothing in it to recover, and a few picks every morning would bury the
  entries that are worth finding
- on a **project** it is inert. It is not special cased on assignment - a tag
  that behaves differently depending on what it is attached to is worse than one
  that does nothing - and a project is not something you do, so there is nothing
  for it to narrow
- it is the one tag that is not an area of responsibility, and the only one that
  says *when* rather than *what about*
- **it is set by the same mark wherever an action is written, including before
  that action exists.** The dot on a row of a project's plan is a press
  against an item already saved; on the screens that *make* an action - the
  processing forms, the screen a project is created on, Create action, the
  add-action dialog - there is nothing yet to press against, so the mark writes the tag into the line being
  typed and the Create makes an action that is already picked. The tag is the
  only thing that carries it either way, so nothing new can drift: typing
  `#today` in the line does exactly what pressing the dot does, and a draft
  action waiting in a project's list wears the dot as a mark rather than a
  button, having no id for a press to reach. Before this, picking a new action
  for today was the one way of setting it that needed the notation to be
  remembered

### Verbs
An action's title is asked to open with a verb - see "Action" for why, and "The
protocol is followed, not enforced" for why it is asked and not required. The
verbs are a remembered list, the third one beside the contexts and the tags, and
the app carries the check itself: a title whose first word is not one is drawn
with a warning-coloured border, in the box, as it is written.

- **the mark is the whole of the enforcement.** Nothing is refused, nothing has
  to be dismissed, and the action saves exactly as typed. What it costs to
  ignore is that it does not go away: the border is there again the next time
  that action is opened, because nothing about the title changed
- **it is asked on an action's title and nowhere else.** A project's title is a
  reference to an outcome and deliberately *not* a thing to do (see "Project"),
  so the same mark there would be pushing for the one kind of title the app does
  not want. An inbox capture is not asked either - capture costs nothing, and
  this is a question for the moment the item becomes an action
- **the lists say nothing, and the weekly review does.** Everywhere an action is
  *worked from* - Next actions, Today, Tasks, Waiting for - the title stands as
  written and unremarked on, because a list you are picking your next move out
  of is not a place to be argued with about wording, and a flag repeated down a
  column is one you stop seeing. The review is the opposite situation: there you
  are reading the titles rather than acting on them, and "is this still a real
  physical next action" is already the question being asked of each one, so an
  action whose title never opened with a verb is flagged on its row there (see
  "Weekly review"). Same rule, said in the one place it is worth hearing
- **an empty box is not marked.** A title not written yet is not a title written
  badly, and a box that is already yellow before anything is typed in it is
  furniture
- **English is a list and Russian is a rule**, because the two languages answer
  "is this a verb" in completely different ways. A Russian title is an
  infinitive - *Позвонить маме*, *Купить молоко* - and an infinitive is
  recognisable by its ending, so nothing about Russian has to be remembered. An
  English imperative is the bare stem and has no shape at all, so only a list
  can tell. This is why localisation of the app and this check are separate
  questions: what decides here is the language *the item* was written in, one
  item at a time, and not the language the interface is in
- **it is your vocabulary and not the language's**, which is what makes a list
  better here than something that knows English. "Milk" is a real English verb,
  and *milk* is this rule's own example of the title it exists to catch; the
  list you keep never has it on it, because you never start an action with it
- **a word is learned the way a name is**, on the Settings screen and written
  plainly - no sigil, because a verb carries none in a title either, and `@` and
  `#` already mean the other two lists (see "Filtering the remembered lists").
  Learning a word is what makes the mark stop appearing for it, so the list is
  how the check quietly retires itself
- **it starts seeded and is yours after that.** A new database begins with a
  hundred or so ordinary English verbs, so that the first weeks are a few
  additions rather than a hundred; nothing in the seed is built in, every word
  of it can be removed, and what is removed stays removed
- **a verb is removed whatever is using it**, unlike a tag or a context.
  Removing a name would be editing the items carrying it behind their back;
  removing a verb edits nothing at all - the titles that open with it stay
  exactly as they are, and the only difference is that the box goes yellow the
  next time one of them is opened. The list shows how many actions open with
  each word, which is how you tell the ones that are yours from the ones that
  came with the seed

### Completion
An item is resolved explicitly, and only in one of two ways: it is completed, or
it is deleted. There are no shortcuts and nothing is resolved implicitly.

- a completed action leaves the "Next actions" view and stops counting as a next
  action for its project, which may leave the project stalled
- a project can not be completed **or deleted** while it still has open actions.
  Every one of them is resolved explicitly first: completed, deleted, or
  detached into a standalone action (see "Reshaping items")
- a project with no DOD can not be completed until it has one. Completing is the
  moment the DOD is confirmed to be met, and there is nothing to confirm - see
  "Error state"
- completing a project is therefore always a deliberate act, and the moment the
  DOD is confirmed to be met. A project is never completed automatically just
  because it ran out of actions
- a completed item leaves the active views and is found in the "Archive". That
  view and the audit log are not the same record: the Archive holds finished
  **commitments**, the audit log holds **events** - every creation, edit,
  completion and deletion, including the ones that never became items at all
- **the moment recorded is the moment the work was finished**, which is all but
  always the moment of the answer and is not the same thing. Accepting a
  completion request stamps the time the item was ticked off elsewhere rather
  than now (see "Completion requests", "Inbox Zero"): the Archive and the
  completed filters exist to say when work happened, so answering Tuesday's tick
  on Friday has to leave them saying Tuesday. This is the only path where the
  two moments come apart, which is why it is the only one that has to say which
  of them it means

#### A completed item is frozen
Completing an item ends it, and what it was when it ended is what is kept. A
completed action or project is read from then on: opening it shows every field
it has, and none of them can be changed.

This is the Archive earning the name. It exists to answer "what did I do about
X" (see "Archive"), and an answer that can be rewritten in place is not a record -
a finished commitment edited afterwards says whatever it was last edited to say,
and nothing distinguishes fixing the record from describing work that was never
done. The audit log would still hold the edit, but the thing the Archive shows
would already be wrong, and the one view built to be trusted about the past is
the wrong place to spend that trust.

- **the one thing a completed item accepts is being brought back**, which clears
  `completedAt` and returns it to the active views. It is not an exception to
  the freeze, it is the way out of it: brought back, the item is ordinary again
  and every edit it ever had is available. Everything else - renaming it,
  retagging it, snoozing it, detaching it, promoting it, deleting it, completing
  it a second time - is reached that way and not around it
- **deleting is a change like any other.** An item completed by mistake and then
  deleted from the Archive would leave nothing where the work was, which is the
  one outcome this view exists to prevent. Deleting a finished item means
  bringing it back first and then deciding it was never a commitment at all -
  which is exactly the thought that should have to be had out loud
- **a finished project takes no new action.** The commitment it named is met, so
  work added under it is work nobody is tracking - it would sit in a project no
  view walks, which is the silent death this whole document is built against
- **the refusal is the app's, not the screen's.** The controls are not on the
  page, and the operations behind them refuse as well: the freeze has to survive
  a second tab, a page left open since yesterday, a bookmark and the next way
  in, or it is only a hidden button

### Error state
An item that is not in a state you would have accepted is in an error state: its
fields contradict each other, or something it can not do without is missing. It
stays highly visible until it is fixed, the same way a stalled project does, and
is dealt with at the weekly review or whenever there is time.

The known cases:
- `snoozeUntil` set past the due date. The item would stay marked as not yet
  ready to be worked on until after the moment it was supposed to be finished,
  which is never what was meant.
- a project with no DOD. Reached by clearing the DOD of an existing project -
  the save is never blocked, for the same reason a project is never prevented
  from being stalled: being unable to say what done means is information worth
  showing, not a reason to refuse the edit. Such a project can not be completed
  until it has one again - see "Completion".
  - **and the empty box itself is marked, not only the screen.** The banner over
    the form says what is wrong; the box says where it is fixed, which is the
    same division the stalled mark follows on the heading of an empty plan. A banner alone names a field and then leaves the eye to find it,
    and on a form of three boxes that is a sentence doing the work a border
    does. The mark is on the box only where the project exists: on the screens
    that *create* one the DOD is required and the create button is simply dead
    until it is there, so a form that opened already marked would be shouting
    about the state every new project starts in.
- "assigned to" set while `becameNextActionAt` is empty. A delegated action with
  no clock on it has no age in "Waiting for", which is the one number that view
  is read for. The normal flows cannot produce this - setting "assigned to"
  restamps `becameNextActionAt` - so this state means data got in past the normal
  flows, and it is flagged rather than reinterpreted.

Such a state is not silently resolved by letting one field win over the other -
that would hide the mistake instead of the item. The app makes an effort to
avoid the situation when the dates are entered, and if it still occurs, the item
is marked as being in error rather than quietly reinterpreted.

### Audit entry
Every action performed in the app is audited. An audit entry contains at
minimum:
- timestamp
- what happened (item created, edited, completed, trashed, reshaped, ...)
- the item it refers to
- **which Claude session made it**, when one did (see "A session can change
  what it was opened about"). A change made for you is still a change you are
  answerable for, and the log is where you find out afterwards what the
  session actually did - so it says so on every entry rather than leaving the
  session's work to look like your own

This keeps destructive operations (trashing an inbox item) and instant ones
(completing an item under the two minute rule) reviewable and recoverable,
without keeping those items among the active ones.

**What happened is named as precisely as the act that did it.** An entry saying
something weaker than what was decided is not a shorter record, it is a wrong
one - and the place this was wrong was Inbox Zero, where the branches that
create something all recorded the capture as *deleted*. Nothing was deleted: the
item became a task, a step of a project, a project or an idea for later, and the
log said the opposite about the commonest answers of a normal week, in the one
place the app keeps to be read back. Each branch now records its own answer, as
Delete and the two minute rule always did.

Two things follow from that, and both are why it is worth the six event names
rather than one:

- **the log is the only place that knows what an inbox turns into.** By the time
  a capture is anything it has stopped being a capture, and the item it became
  carries no memory of having been one (see "Where it came from", which says the
  same about the channel). So "most of what I write down is thrown away" and
  "most of it becomes a project" are claims only the entries can settle, and
  they cannot settle them while three answers share a word
- **recovery means something different for each.** A trashed item is recovered
  by recapturing its text; an item that became a task is not lost and has
  nothing to recover. An entry that said *deleted* about both was offering to
  put a live commitment back in the inbox as a second copy of itself
- **Task and Action record one answer each, because they are two answers.**
  One makes a standalone action - a task, everywhere it is afterwards read -
  and the other an action inside a project, and those are found in different
  views under different nouns (see "Tasks" and "Projects"). One event for both
  would put the same word on two things the rest of the app is careful to keep
  apart, which is the thing the screen they are answered on was itself fixed
  for

Entries written before are not rewritten and keep the word they were written
with. An old log therefore has one bucket where a new one has three, which is a
gap in what can be counted and not a wrong answer: nothing claims the log says
more about the past than it does.

**The reference branch is the second place this has happened, and it is the same
rule doing the same work.** It recorded "sent to reference" while that is what
it did, and records having made a reference item now that it keeps one - two
words, because the two are different things to have happened and differ in
exactly the way that matters here: an item that was sent out of the app is
recovered by recapturing its text, and one that became a reference item is not
lost and has nothing to recover. So the old entries still offer to put their
text back in the inbox and the new ones do not, which is the only honest pair of
answers.

The one exception is `#today`, which is never audited - see "#today".

**Taking something back is itself something that happened, and is recorded as
one.** An undo writes an entry of its own, naming the entries of the step it
took back, and removes none of them (see "Undo").

### Following a link
An item's text often holds a link. Mail capture writes one into every item it
makes (see "External capture"), a reminder's note can arrive with one, and an
action's description is named for exactly this - "any extra materials needed to
be referenced (like URL, link to email...)", see "Action". Wherever that text is
shown, its links are **followed by pressing them**, not by selecting, copying,
switching window and pasting. Four moves is enough to stop the link being
followed at all, which makes carrying it with the item pointless - and the
moment it is wanted is the moment the item is being decided about or done, which
is precisely when leaving the app to fetch it costs most.

- **only what is written as a link is one.** `https://`, and everything up to
  the next space. Never a bare `example.com`, never an address like
  `marju@gmail.com`. This is the rule the meta line already follows for names
  (see "Writing an action"): the app does not invent notation out of prose. A
  rule that guessed would guess wrong on the first sentence that merely mentions
  a domain, and prose that turned itself into a control is worse than prose that
  stayed prose
- **`http://` is not a link.** This is a judgement and not an omission. A
  plain-text address today is either a mistake or bait, and the app has no way
  to tell which - so making it pressable would be the app vouching for something
  it knows nothing about, at the one moment its guard is down: a link arrives
  inside an item captured out of a mail nobody has read yet. Left as words it is
  still readable, still selectable, still followable by anyone who has decided
  to - which is exactly the amount of work something worth looking at twice
  should cost
- **nothing is stored and nothing is rewritten.** The text is exactly what was
  captured or typed, character for character. A link is a way of *reading* that
  text, not a field parsed out of it - so there is no second copy to keep in
  step, editing the words edits the link, and deleting them deletes it
- **a link opens in a place of its own** and never in the middle of the app. An
  item is followed while something else is in progress - an inbox being emptied,
  a review being walked - and a reference that replaced the screen you were on
  would cost the thing you were doing
- **a link out of the app never looks like a link inside it.** Nearly every link
  on a screen moves between views, and those two acts have nothing in common:
  one keeps you here, the other hands you to a browser tab and a mail client.
  Which one a word is has to be visible before it is pressed, and without
  reading the address first
- **a link is offered even where the text is only ever written in.** An action's
  description is a box wherever it is open, and a box is characters and nothing
  else - the rendering under it appears only when the text is formatted (see
  "Formatted bodies") - and it is also the field most likely to be
  holding the link. So the links a field holds are listed beside the field. They
  are the links in the *saved* text: one just pasted is being written rather
  than followed, and it goes live when the item is saved
- **the inbox list still shows the first line and no more.** A mail capture
  keeps its link in the body, which no list has ever shown (see "Inbox item"),
  and that does not change here. The link is live on the screen the item is read
  in full on, which is the processing screen - one keystroke away, and the
  screen where the decision is being made anyway
- **the keyboard follows one too, with a key of its own.** Pressing a link is a thing
  done with a pointer, and most of the screens an item is read on are walked
  with `j` and `k` - so the key follows the link belonging to whatever the
  cursor is on: the row selected on a list, or the one item a screen is about.
  A key of its own rather than the one that opens the row, because the two go
  opposite ways - one into the item's page, one out to a browser tab - from the
  same row at the same moment (keys.md, "The two modes" has the letter)
- **the key reaches what the item holds, not only what the screen drew.** It is
  on the screens showing least of an item that its link is wanted most: a next
  action is a title and some badges, the doing screen is a title alone, and a
  mail capture keeps its link in a body no list has ever shown. A key that could
  follow only what was already drawn would be missing from precisely the screens
  the link is carried for. Nothing is shown that was not shown before - the
  lists still show what they showed, and the rule above still holds - the key
  simply knows which item it is standing on
- **and `links.reach` narrows it back to the screen.** Both readings are
  defensible: a key that opens something you cannot see first is a key you have
  to trust, and trusting a link is the one thing this whole section says not to
  do without looking. `shown` is that answer - the key follows only what is on
  the screen, and on a next-actions row or the doing screen it then does nothing
  at all. The default is `any`, because a key that is missing on the two screens
  it exists for is not worth the key
- **more than one link is a question, and it is asked.** One link opens straight
  away, which is nearly always what an item holds. Where there are several they
  are put up as a list, lettered in the order they read, and the next key opens
  one - nothing is opened until it has been chosen, because a key that opened
  four tabs would not be a key you press to find out what an item is carrying.
  The letters go on a list of their own rather than beside the links themselves,
  since under the default reach most of them are not on the screen to be marked
- **the key is not offered where the item holds no link**, the way no key here
  is ever offered without working (see implementation.md, "The keys"). An item
  with nothing to follow is most items, so a key that was always advertised
  would be advertising nothing most of the time

### Formatted bodies
The inbox is also where a program sends something it wants read: the day's
spending set against the month, a week of geocaching. Most of it is looked at
and deleted, some of it is filed as reference, and now and then it is acted on -
which is the ordinary Inbox Zero, with no branch of its own, because a report is
a capture and deciding what a capture means is exactly what the inbox is for.
What such a capture needs is to be readable when it is opened, and a table typed
as rows of `|` is not. So **the text under an item's first line is read as
Markdown** on the screens that show an item whole.

- **Markdown, and not a format of the app's own.** It is what an agent writes
  without being taught, and it is the one format that still reads as text
  everywhere it is not rendered - a Telegram reply, a mail, the filter line, the
  read API. A table set in Markdown is legible raw; one set in HTML or a block
  of JSON is not, and the text is stored as it arrived and read in all of those
  places
- **the first line is never Markdown.** It is the item's name everywhere it is
  shown, and most of those places - every list, the filter, a chat reply - draw
  plain text and nothing else (see "Inbox item"). A `#` written at the start of
  it is shown as the `#` it is: it is a mistake in whatever wrote the capture,
  and hiding it would only hide where to fix it. A description has no first line
  of its own to protect - the action's title is its name - so all of it renders
- **rendered only on an item's own screen, never in a list.** The processing
  screen, and the page an action, an idea or a piece of material is opened on.
  A list is read by its lines, and a table inside a line is a row as tall as the
  table; the Reference list, which shows the whole text, shows it as it was
  written, which is also the only way the filter matching it can be checked
  against what the row shows (see "Reference")
- **wherever a body can end up, it renders there.** A report processed into a
  task keeps its table in the description, and one filed as reference keeps it
  in the material. Rendering it while it is being decided about and dropping
  back to rows of `|` the moment something is done with it would make the table
  readable exactly once
- **on an item's page the rendered text is shown under the box, and only when
  it differs from it.** The page is where the item is edited, so the box stays;
  the rendering is the saved text set out for reading beside it, as the links a
  box holds are (see "Following a link"). An account number or a two-line note
  looks the same either way, and drawing it twice would be clutter - so the
  rendering appears only for a table, a list, emphasis, a heading or a labelled
  link
- **a line break stays a line break.** A body keeps the breaks it arrived with,
  and a reminder's note written as three lines must not run into one paragraph
  because it is now parsed as Markdown
- **nothing in the text is obeyed.** HTML written into it is shown as the
  characters it is. The text arrives from mail, a chat bot and any script that
  holds the token, so markup in it is either a mistake or an attack, and showing
  it is the right answer to both
- **links follow the rules every link here follows** (see "Following a link"):
  only `https://` is live, and a link written with a label shows the label and
  then where it goes, because a link whose words differ from its destination is
  the one thing a link here may never be
- **an image is never fetched.** It reads as its description and a link to it.
  A remote image in a body is a request made on the sender's behalf every time
  the item is opened, and a report that needs a picture to be read is one that
  can link to it

### Researching an item with Claude
Some items cannot be decided about or done until something has been found out
first - which heat pump, what the visa needs, whether the old contract can be
cancelled early. That finding-out is work about the item, and the place it
starts is the item's own screen. So every item's own screen opens **a Claude
session about that item**, in one press: an inbox capture on the processing
question, a task, an action, a project, a someday/maybe item and a reference
item. The key is in keys.md, "The map".

- **each item has a folder of its own, and the session runs in it.** Research
  leaves things behind - notes, a comparison, a downloaded PDF - and they belong
  with the item they were for, not in whichever folder the last session
  happened to run in. The folder is made the first time it is asked for and
  found again every time after, so the second session about an item starts
  beside what the first one left
- **the folder follows the item, not its title.** It is found by what kind of
  item it is and its number, and the title is only there so that a person
  reading the list of folders can tell them apart. A title is the thing most
  often rewritten about an item, and a folder that moved with it would leave
  last week's notes behind every time. The cost is that the folder keeps the
  title the item had when the folder was made
- **the session is told what the item says, at the moment of the press.** Its
  first message is the item as its screen shows it - the title, the meta line,
  the body, a project's definition of done and its open actions. It is a
  starting point and not a copy to be kept: the item lives in the app, and the
  session reads it again from the app (see "The read API") rather than from a
  file in the folder that would go stale
- **a second press goes back to the session already open.** A session that
  has been reading about this item for an hour is the one wanted, and two
  sessions about one item would be two conversations that each know half of
  it. A new one is started only when none is open in the item's folder
- **nothing about the item changes, and the session may change it.** Opening
  a session is not an edit: it writes nothing to the item, records nothing in
  the audit log and leaves nothing for undo to take back. The screen it was
  pressed on stays as it was, half-written edits included. What the press does
  give is permission - the session it opens may change the item it is about
  (see "A session can change what it was opened about"). That is not a step
  for undo either: it is a decision about how to work, not a change to
  anything, and undo is for the slip (see "Undo")
- **a completed item has no such press.** Its screen is frozen and carries one
  control, the one that brings it back (see "Completion"). Research is about
  something still to be decided or done, and the rare look back at a finished
  one can start from bringing it back
- **an item that becomes another kind leaves its folder behind.** A capture
  processed into a project is a new item with a new number, and its folder is a
  new folder. Carrying the old one across would need the app to remember which
  item each one came from, which nothing else in it does. The one session that
  outlives the change is the one that made it: an action its session turned
  into a project goes on being worked on there, in the action's folder, until
  that session ends

### A session can change what it was opened about
Pressing `q` on an item is a decision: this item, worked on with Claude, now. So
the press is also the approval. The session it opens may change the item it was
opened about, directly and with no second question - no proposal to confirm, no
change waiting in the inbox to be answered. A second approval of something
already chosen by pressing a key adds nothing, and a change that had to come
back through Inbox Zero would turn an hour of research into a pile of captures
about one item.

What keeps that safe is the scope, and the scope is decided by the app, on every
change, never by the session:

- **a project session reaches the project and everything linked to it.** Its own
  fields, and every action in it whatever list the action is on - next, waiting,
  snoozed, on the calendar, completed - because a project is worked on as one
  thing and its actions are its parts (see "Editing items"). It may add actions
  to the project, put the plan in order, point the project at its next action,
  and take an action out of the project, which takes it out of reach at that
  moment
- **every other session reaches its own item and nothing else** - an action or
  task, an inbox capture, a someday/maybe item, a reference item. A session
  about tyre pressure cannot touch the bank tasks, which is the whole of what
  the scope is for
- **the scope is checked when each change is made, not when the session began.**
  An action taken out of the project is out of reach for the rest of the
  session; one added to it is in reach from the moment it exists
- **everything outside the scope is still read.** The session sees the whole
  situation through the read API, and whatever it finds about other items goes
  to the inbox as a capture, like any other suggestion from outside (see "The
  read API")

Some changes are never a session's, whatever its scope:

- **nothing is deleted.** A finished action or project is completed, which the
  session may do and undo may take back; a thing that should go away is the
  user's to delete
- **an inbox capture is not processed, and a someday/maybe item is not
  promoted.** The session may reword a capture - a clearer first line, what the
  research found underneath - but deciding what it *is* is the step Inbox Zero
  exists for (see "Inbox Zero"), and moving an idea off the someday list is a
  weekly review's decision. Reference material stays material
- **the remembered lists, the schedules and the settings do not move.** A change
  that names a context or a tag the app does not have is refused and the name is
  given back, because a session that coined tags would grow the lists by every
  spelling a model tried
- **a completed item is frozen here too.** The session can bring it back first,
  as anyone can (see "A completed item is frozen")

An action that turns out to be several steps may become a project, in the
session that was opened about it: the same reshaping as Promote, with the same
requirements - a definition of done and at least one action - and from then on
the session reaches the project and its actions. The session goes on in the
action's folder; a `q` on the new project opens the project's own (see
"Researching an item with Claude").

A session's changes arrive a batch at a time, and **a batch is applied whole or
not at all** - half of a reshaping is a state nobody asked for. Each change may
name the version of the item the session read, and **a change made against an
item that has moved since is refused** and told how the item reads now, because
the person at the desk may have been editing the same item while the session was
thinking.

A session ends when the user says they are done and Claude ends it, or when the
user ends it in the app. Completing the item does not end it, so the session can
still bring the item back or correct a slip. An item deleted at the desk leaves
its session with nothing to change - until undo brings the item back, and then
it has the item again. Ending a session takes nothing back.

Everything a session changes is recorded like any other edit, and says who made
it: the audit log names the session, the Audit screen shows "by Claude Code",
and every change can be undone (see "Undo"). An item with a session that may
still change it wears a small **Claude** mark, and the mark opens the session:
what it changed, when, the summary it left, and the two things to do about it -
end it, or take all of it back.

The scope is a guard against mistakes - an id misread, a list "tidied" that
nobody asked about - and not against a hostile program on the same machine. The
protection is in three things together: the app decides the scope, sessions end,
and everything they did is in the log and can be taken back.

This is not a second way in for programs. A bridge that mirrors items onto a
phone still completes nothing (see "Completion requests"): it acts with nobody
watching, about whichever item it finds. A session is one the user opened, about
one item, and is talking to while it works.

### Writing an action
An action is written in four fields and no more: its **title**, its **project**,
a **meta** line and a **description**. Everything it carries beyond the first
two is written on the meta line, in notation:

| written | means |
|---|---|
| `@name` | its context |
| `@name(parameter)` | a context that needs naming, e.g. `@person(Marju)` |
| `@waitingFor(who)` | "assigned to" - it is not yours to move, and it appears in "Waiting for" |
| `#short` `#medium` `#long` | how big it is |
| `#focus` | needs undivided attention |
| `#today` | picked for today |
| `#name` | a tag |
| `due:2026-09-20` | a real deadline |
| `snooze:2026-09-20` | not ready to be worked on until then |
| `due:tomorrow` `snooze:friday` `due:3days` | either date, counted off from today |
| `snooze:(buy the frame)` | waits on another action of this project rather than on a date |
| `snooze:#42` | the same, named by id |

The point is that the form asks for nothing that has to be decided. A row of
controls asks every question of every action, and most of them have no answer
worth giving - a line asks one question, and you write only what is true. It is
also the same gesture capture already is, so the two ends of the process are
typed the same way.

- **the project is shown and never chosen.** Where an action lives is settled
  before the form is drawn, everywhere an action is written: by which branch
  was pressed while processing, by the picker the Action branch opens, by the
  project whose page the action is being added to, or by the action already
  having one. So the box says which and cannot be changed. Moving an action
  between projects afterwards is Detach and Attach, which is a different act
  with its own consequences (see "Reshaping items"). There was a picker in the
  form on one screen, and having it in only one place is what was wrong with
  it: the same form asked a question on the screen where it was walked past and
  did not ask it on the four where it had already been answered.
- **the meta line and the description are two fields because they are read for
  two different reasons.** The description is read to remember what an action is
  about; the meta line is read to see what the app thinks it is. They shared one
  box until it became clear that neither could be looked at without the other in
  the way: the notation had to be found again at the bottom of the prose on
  every edit, and the prose could not be rewritten without editing notation by
  accident.
- **a name is notation only if it is already known.** `@name` and `#name` are
  read as metadata when the name is on the remembered list (see "Contexts" and
  "Tags"). This is the same rule that already said names are never typed fresh -
  without it a written field is the widest possible door for `@home` and `@Home`
  to walk through separately.
- **the meta line and the filter line are the same box.** They are the same
  notation asking two different questions - what is this, and which of these do
  I want - so they behave the same way: the app completes the names it knows -
  and the words a date takes, and on an action the siblings its snooze may name -
  as they are typed, marks the ones it does not where they are written, and asks
  about each of those before anything is saved or applied (see "The filter
  line"). What each box accepts differs, because an action carries things a
  project does not and a filter can ask for things neither carries; being told
  which is which is the box's job, not something to remember.
- **the meta line refuses what it cannot read.** Whatever is left on it once the
  notation has been taken out is reported and nothing is saved, whether that is
  an unknown name, a typo or a sentence. While the two shared a box this
  question did not arise - anything unknown stayed prose, which is what kept
  `marju@gmail.com` from becoming a context and `invoice #12345` from becoming a
  tag. On a line that holds nothing but names there is no prose left for it to
  stay as, so the choice is between saying so and swallowing it silently, and
  being told that `#hobbies` is not `#hobby` is worth more than a tag that
  quietly did not apply.
- **the description is prose, and nothing is read out of it.** `@home` written
  there is a word like any other. Nothing an action carries can be changed by
  editing it, which is what makes it safe to write in freely - and it is why it,
  not the meta line, is where a sentence that happens to mention a context
  belongs.
- **the fields are still fields.** What is written on the meta line is read into
  them when the action is saved, and written back out of them when it is opened.
  Every view, filter and sort works on the fields exactly as before - nothing
  queries text. This is also why the app can still change them on its own:
  picking for today, a finished action waking whatever was waiting on it, a
  delegation restamping the clock all move a field, and the box simply shows the
  new truth next time it is opened.
- **a contradiction is refused, never guessed at.** Two contexts, two sizes,
  `@waitingFor` with nobody named, a snooze naming both a date and an action -
  each is reported and nothing is saved. Guessing which one was meant would be
  the app deciding something the person is in the middle of deciding.
- **the actions a snooze may name are offered, not remembered.** An action's
  title is not a name off a remembered list - it is a sentence, written once,
  about one piece of work - so asking you to recall and retype one exactly would
  be asking for the one kind of name this app never asks you to type from
  memory. The box lists them after the dates, and taking one writes the whole
  token. They come last because a snooze is usually a date and the list is read
  from the top; the dates are a fixed vocabulary you learn once, while the
  actions are what this particular screen is about.
- **a snooze naming an action names one that exists, or it is refused.** The
  name is matched against the project's open actions the same way the name
  filter matches (see "Filtering by name"): one hit is the answer, several is
  reported with the candidates listed, and none is reported as none.
  `snooze:#42` is the way past the one case a title cannot settle, which is two
  open actions called the same thing. What is stored is the action, never the
  words, so renaming it cannot leave the line pointing at nothing - and the line
  always reads back as that action's current title, whichever of the two
  spellings it was typed in.
- **a date may be written as a word, and reads back as a date.** `tomorrow`, a
  day name and `3days` are the dates you actually pick when writing an action,
  and they are the ones a calendar is needed for; the word is resolved when the
  line is saved, so the line you open tomorrow says the day rather than the word
  that chose it - see "Time fields".
- **the notation is written back in a fixed order.** Opening and saving an
  action twice cannot shuffle or lose anything, which is what makes the line
  safe to keep editing.

### Writing a project
A project is written in three fields: its **title**, its **definition of done**,
and a **meta** line - plus the actions under it, which are written as actions
and not as part of the project (see below). The meta line is the same notation
read the same way, narrowed to what a project has:

| written | means |
|---|---|
| `#name` | a tag |
| `snooze:2026-09-20` | not ready to be worked on until then |
| `snooze:friday` | the same, counted off from today |

- **a project's line is short because a project carries little.** It has no
  context, no size, no deadline and nobody it is waiting on: those describe
  doing something, and a project is not something you do - it is the outcome
  that a list of actions is aimed at. Writing one of them here is **refused by
  name** rather than dropped, because a size written on a project is a mistake
  about where the thing belongs, and a silent drop would leave that mistake
  believed.
- **it is the same line in both places it is written.** The project screen of
  Inbox Zero and a project's own page use it identically, so a project's tags
  are not written one way while it is being made and another way afterwards.
- **the actions are written as actions.** Adding one opens the same form an
  action is written in anywhere else, with the project already answered, and
  each carries its own meta line - which is how a delegated action is delegated
  here, with `@waitingFor(who)`, exactly as it would be anywhere else.
- **an action added to the plan can be opened again and changed.** It is a row
  in the list like any other, and opening it is the form it was written in,
  filled in. An action you could write but not correct was the one place in the
  app where a typo cost you the whole line and a retype, and it was so only
  because the row had not been saved yet - which is a fact about the database
  and not about what a plan is.
- **the first of them is open on the form, under "Next action", and is not
  added.** A project cannot be made without one, so on this screen it is never a
  thing you *might* add: it is a thing you are writing, as much a required field
  as the definition of done. Behind a button it was the one mandatory answer in
  the app that you had to go and find, and the button said "Add" about something
  that was not optional. Everything after it is added, under "More actions",
  because most projects have nothing there - one next action is enough to move a
  project forward, and the further steps are written when planning them now is
  worth it (see "Project").
- **the two screens that create a project are the same screen**: the Project
  branch of Inbox Zero and promoting an action. The same fields in the same
  order, the first action open under the same heading, the rest of the plan in
  the same list, and actions added to that list the same way. What differs is
  the step the trail names and what is answered already. Two screens that were
  nearly the same were two screens to learn and two to keep true, and the
  difference between them was never about projects.
- **the project's own page is not a third copy of them.** It used to be, with
  its next action open in the same boxes; but once the project exists every
  action in its plan is a saved one, and a press on a saved action is written
  as it is made (see "Editing items"). Boxes holding one action open, and a Save
  that wrote it with the project, made that one action the exception on a page
  where everything else was already saved - which is a difference about whether
  this project existed yet, carried onto a page where it always does.
- **an action written while the project is being made cannot wait on a
  sibling**, and this needs no rule of its own: `snooze:(...)` names one of the
  project's actions, and until the project is created there are none to name, so
  it refuses itself. The ordering inside a plan is written once there is a plan
  to write it in, which is a moment later and on the project's own page.


## Views
Every list the app shows is a view: a query over the items. No **item** is ever
stored in a view, and a view can not be created, renamed or deleted - which is
what makes the ones below permanent fixtures, and what makes each of them free.

**One of them counts the items instead of listing them, and that is the
exception the rest of this section is written against.** The "Dashboard" shows
no item at all: it is a query over the same items like everything else here, but
what it returns is how many and how fast rather than which. That does
not make it a different kind of object - nothing is stored in it, it cannot be
created or deleted, and turning it off would lose nothing but the reading - but
it does mean the rules below about rows, filters and ages are about the thirteen
views that list things, and the "Dashboard" says which of them it keeps as it
goes.

Opening a single item to work on it is not a view, and not an exception to this
either: an item shown in full is the item, holding exactly what it held in the
list, and nothing is kept there - see "Editing items". The guided processes are
the same, showing one item at a time - see "Processes".

A due date is shown in every view the item carrying it appears in, and an
overdue one is marked loudly, the same way a stalled project is. A deadline is
the one thing that can not wait for the right screen to be opened, which is why
it is not left to the "Calendar" alone - that view is where deadlines are
ordered and asked about, not where they are learned of.

Filters are the one piece of state a view remembers, and they are not items:
they decide which items a query returns, and never what exists. Nothing is
created, moved or lost by filtering, and turning every filter off gives the
complete list back. A filtered view says so loudly - it shows the line it is
filtered by and how many of its items are on the screen, with taking it all off
one keystroke away - because a view quietly showing part of itself is exactly
how a view stops being trusted. See "The filter line".

**Ages are hidden until they are asked for.** Every list can say how old the
things on it are - how long an action has been next, how long an idea has sat,
when an entry was written - and that answer decides something two or three times
a week and is noise on every other read. So the app carries one flag for it, and
one for the whole app rather than one per view: ages off, which is how it
starts, or ages on. It is not a filter and must not be read as one. Filtering
changes which items the view returns and is therefore something the view has to
confess to; this leaves a field off rows that are all still there, and hides
nothing that could be acted on. Where the flag stands is written in the corner
of the key bar, because a screen that can be either way has to say which way it
is, and it is remembered the way a filter set is - the answer to "show me the
dates" should not have to be given again after every jump between views.

The flag covers an item opened in full as well as the lists, because an item
shown in full is the item and not a different place (see above): an action's
`created` and `next for`, an idea's `captured`, a schedule's `created` and `last
fired`. A flag that says "ages hidden" while two of them are still on the screen
you are looking at is not one flag, it is a flag and a list of exceptions. What
it does not cover is anything that is not an age: a completed marker, a schedule
that has never fired, and the date a schedule fires next are facts about the
item rather than answers to "how old", and a date in the future is not an age at
all.

**An item's dates are the last thing on its page, not the first.** They sit
under the fields and directly above the buttons that operate on it. An item is
opened to change what it says, and the dates are the one part of it that cannot
be changed there - putting them first spends the top of the screen on the line
that answers the question you did not come with. Above the buttons they are
still read before the item is completed or deleted, which is the moment "next
for three weeks" is worth knowing.

**A view that is open keeps itself current.** Items arrive without the app being
asked for them: a schedule fires at the day boundary, and anything holding the
capture API can put a line in the inbox from outside - a phone, a script, the
Reminders import. A screen that went on showing the number it was rendered with
would be answering "how much is waiting there" with how much *was* waiting,
which is the one thing the navigation's counts exist to say. So the counts come
current on their own, and the list under them with them.

**Except while you are working in it.** A list that reordered itself under a
cursor, or replaced a row halfway through a decision about it, costs more than a
stale number ever does - so the list holds still for as long as something is
selected, being typed into, or being asked about in a dialog, and only the
counts move. Letting the cursor go is what lets the list catch up, which makes
holding it still something you can choose rather than something that happens to
you.

**And nothing moves the screen but you.** A list taller than the window is
worked from wherever it has been scrolled to, and every mark put on a row there -
picked for today, completed - is answered by the whole list being drawn again.
The place in the list is kept across that answer rather than re-found: a screen
that snapped back to the first row on every pick would make the tenth item down
cost a scroll to reach and another to get back to, and would punish exactly the
long lists the marks exist for. The refresh above is held to the same rule and
more strictly, because nobody asked for it - a list that catches up must catch
up where it stands.

**Opening an item and coming back is not a move either.** An item's page is a
step inside the list it was opened from, and the way out of it - leaving,
saving, completing, deleting - ends on that list (see "Resolving an item leaves
its page"). It ends on the row it left through, at the place the list was
scrolled to: a list is read by opening one item after another, and a return
that dropped the cursor would make every item looked at cost finding it again
before the next one down could be reached. An item that is gone by then -
completed or deleted on its own page - leaves the cursor on whatever took its
place, which is the same answer completing it from the list gives.

### Panels
Around every view sit three pieces of the app's own furniture, and each one
answers a different question:

- **the title bar** - *where am I*. The view's name with the same count the
  navigation shows beside it, and then every step taken inside it: "Inbox /
  Processing / Create project / Create action". A screen reached from inside
  another one is not a new place, it is a deeper one, and the trail is the
  only thing that says which. It matters most on the screens that have no nav
  entry of their own - processing, doing - which without it can only be told
  apart by what happens to be on them

  **The window says the same path, and only the window starts it at the app.**
  A path is read from the outside in, and the outermost step is the one thing
  the window is left holding when the app is not what is being looked at: in a
  tab strip, a switcher, a dock, "Create action" on its own names nothing and
  an app name on its own names every screen alike. So the window's title is
  the app and then the bar's path, in the bar's order - "todoistik / Inbox /
  Processing" - rather than the screen with the app's name tacked on the end,
  which read inside out. One trail behind both, because a window and a bar
  that disagreed about where you are would be a bug nobody would think to look
  for.

  The bar itself does not say the app. It used to, on the reasoning that a
  path has one outermost step and both places should draw it; but the bar is
  only ever read from inside the app, where that step is the one word that is
  the same on every screen and so tells none of them apart. It was a crumb
  that was a name and not a step - nothing under it to walk back to, and the
  Back button already started counting at the view - and the bar is now only
  steps.

  **While a filter hides part of the view, the count is a pair**: "Tasks 3 /
  23", how many are on the screen of how many the view holds. Unfiltered it is
  the one number, as before. A filtered list is the one case where the count
  beside the view's name and the list under it disagree, and a bar that went
  on saying 23 over three rows was saying something true about the view and
  misleading about the screen. The second number is still the navigation's:
  the badge never follows a filter (see "Filtering"), so the two panels go on
  agreeing about how much the view holds, and the bar adds how much of it you
  are looking at. It is a pair even when nothing matches - "0 / 23" is the
  answer, not an absence of one - and it is said on every view that can be
  filtered, including the ones whose unfiltered count is not worth a badge.

  The pair stays on the bar for every step inside the view. An item opened
  from a filtered list is still inside a filtered view - the filter is
  remembered, and Back returns to the same three rows - so a bar that fell
  back to "Tasks 23" one step in would read as the filter having been
  cleared by opening something.

  **It is a path and not a label, and the way out walks it one step at a
  time.** Every screen you passed through to get here is on it, so an action
  opened from its project reads "Projects / Edit project / Edit action" and not
  "Projects / Edit action" - the second said where the action *lives*, which
  the page says anyway, and left out how you arrived, which is the question a
  trail exists to answer. Back is then the step before the last one rather than
  a jump to the view: leaving the form for an action written into a plan comes
  back to the plan, and leaving that comes back to the list. The two are built
  from the same address on purpose. A trail that named a screen the Back button
  did not go to would be describing a different app, and nobody would notice
  for months.

  A root view has no step before it, so nothing is offered: Inbox, Next, Tasks
  and the rest are where the path starts, and "back" from one of them would
  have to invent a destination
- **the navigation** - *where else could I be*, and how much is waiting there
- **the key bar** - *what can I press here*, and the place you press it

Each of the three is shown or hidden on its own, and how they stand is
remembered the way a filter set is: it is an answer about how you want to work,
not about this screen, so it survives leaving the view. One key opens the
chooser and one letter each turns them on and off - a panel that is awkward to
bring back is a panel nobody dares turn off in the first place.

**Zen mode is all three off at once, and it is one answer rather than three.**
Turning them off by hand costs three presses and turning them back on costs
remembering which of them were on, which is exactly the friction that stops a
screen from ever being cleared. So the app carries a single state for "none of
it, for now", it remembers the screen you had, and leaving zen gives that screen
back exactly - including a panel that was already off.

Some screens open in zen without being asked, because they are screens you are
in the middle of one item on: doing and processing, by default, and which ones
is a setting. The rail is a list of other places you could be and the bar is a
list of other things you could press, and neither is the question being answered
while one item is in front of you. It is not a lock: zen can be turned off by
hand on those screens like anywhere else, and it stays off for as long as you
are there. And a zen that *you* asked for is never undone by the app - it is put
back only when the app was the one that put it up.

**The bar holds the buttons, it does not describe them.** A view used to carry a
row of buttons under its form and the bar used to list the keys those buttons
answered to, which is one set of controls drawn twice - once where the eye lands
first and once along the bottom - and the copy under the form is the one that
taught the hand to reach for the mouse. Now every control a screen has is in the
bar, pressed by its letter or, if a pointer is what is in your hand, by pointing
at it. The keyboard is the way through and the pointer is the fallback, rather
than the other way round with the keys as an expert shortcut nobody discovers.

**Which means the bar now holds two kinds of thing, and has to tell them
apart.** Most of what it lists presses a control: Done, Today, Save, Delete. The
rest is how you steer - moving through a list, the `g` that arms a jump - and
those press nothing and cannot be pressed. A bar that looked uniform would be
inviting a click on half of its entries that does nothing, which is the same
broken-app feeling as a key that is advertised and dead. So an entry that
presses something is a thing you can press, and an entry that steers is not, and
nothing about how loudly that is drawn is allowed to blur it. How loudly it *is*
drawn is a setting, because it is a question about a week of use.

**Nothing on the screen is reachable only by pointing.** That is the older half
of the same rule and it did not change: every control has a key. What changed is
that it no longer has a button on the form as well.

**A screen taller than the window is read from the keyboard too**, which is the
same promise one step out from the controls. On a list it was never a gap: the
keys that move between rows move the window with them, so working down the list
and scrolling it are the same act. A screen that is not a list has no such key,
so a screen with no rows moves by **section** instead, a heading at a time, the
section arrived at landing at the top of the window because the top is where
reading starts. Which key does that is keys.md's, like every other key; that it
is the same key as the one that moves between rows is the point, since both are
"show me the next thing down".

No screen needs it today. The rule was written for the "Dashboard" when that was
one page several windows tall, and the "Dashboard" has since been cut into forms
that each fit the window - the better answer to the same problem, since a screen
that is only ever read should not have to be travelled through at all. The rule
stands for the next screen that is tall and holds no row, and a new one should
be asked first whether it can be forms instead.

**A key is a place on the keyboard, not a letter.** The keys are the same keys
whatever language the keyboard is typing in: on a Cyrillic layout `d` is still
the key `в` is printed on, and pressing it still means what `d` means. Anything
else makes the app die whole the moment the layout changes - not one key
missing, all of them at once, which reads as a broken app rather than a foreign
one. This is why the key bar can keep saying `d`, `j`, `g t`: it is naming the
key, and the key has not moved.

**Which key presses what is in keys.md, not here.** A key is both a decision
about how the app is worked and a fact about what a browser will let a letter do
while a box is being typed in, and splitting the map across this file and
implementation.md is how the same letter came to be spent twice. The rules that
letters have to obey - one letter one button, which mode a key is live in, how
a screen is left - live there with the map they govern.

**The keyboard has two modes, and the page always says which.** With the caret
in a box every key is typed; with it out of one every key is a command, and
none of them needs a modifier held. `esc` is the way from the first to the
second. The whole page changes its ground while a box is being typed in, so
the question "will this letter be written or obeyed" never has to be asked of
a corner of the screen - the mistake a modal keyboard makes possible is acting
on a list when you meant to write, or writing when you meant to act, and the
only defence against it is knowing the mode without looking for it (keys.md,
"The two modes").

**The key bar says when the keyboard is in Russian.** Not for the keys - those
work either way - but for the boxes: what gets typed into a capture or a
description is whatever the layout types, and finding out at the end of the
sentence costs the sentence. It is shown only when the answer is the unusual
one; a Latin layout is silence, because the question being asked is "am I in the
other one" and a marker that is always up says nothing. And it has to be *seen*
to be worth having, so it is the one loud thing in a bar that is otherwise
deliberately quiet - it is a warning sitting among labels, and a warning nobody
notices is not one.

**It holds its state, the way the one in the menu bar does.** It is not a thing
that lights up while a key is down; it is a thing that says which layout you are
in and keeps saying it until you switch. Anything else flickers through a
sentence and is worse than nothing, because a marker that comes and goes teaches
you to stop looking at it. The app cannot see the moment the layout changes - no
page can - so the marker turns over on the first key typed in the new one. That
is one keystroke late, and it is early enough: what it is guarding is the
typing, and the first key is where the typing starts. Both of these - the keys
reading the place, and the bar naming the layout - are settings, and both are on
unasked: a keyboard that works is not a preference. They exist in the file only
so either can be taken back out of the way.

**Nothing else changes when a panel goes.** Every key still works with the bar
hidden, every view is still reachable with the rail hidden: hiding a list of
where you could go does not close the doors. A panel is a thing shown, never a
thing enabled - which is what makes turning them off safe enough to be worth
offering.

This is why a screen whose key bar was turned off puts the row of buttons back
under its form. The bar owns the keys no more than the rail owns the views, but
it *is* where the controls are drawn, and a panel that took the controls away
with it would be a panel that disabled something. So the buttons go wherever
there is room for them: in the bar when there is a bar, and under whatever the
screen is about when there is not - the form on an item's page, the list on a
view that carries a control of its own.

**Zen mode draws no buttons at all.** It used to count as the case above, and
the case that mattered, since two screens open in it unasked. But zen is not
"the bar is off", it is "none of it, for now" - and a row of buttons under the
item is the bar come back, in the middle of the one screen that was cleared on
purpose. Nothing is disabled by it: every key still presses what it pressed, so
the half of the promise that was about what you can *do* holds, and only the
half about what is *drawn* gives way, which is the half zen exists to give up.
The cost is that a pointer has nothing to point at there, and that is accepted:
the keyboard is the way through this app, and whoever wants the buttons is one
key from having the bar back.

### Theme
The app is painted in one of two palettes, light or dark, and which one is in
force has three answers: either palette, or the machine's.

- **the machine's answer is the default, and it is not a palette.** A laptop
  that turns its own screen dark in the evening has already been told which of
  the two this is, and an app that ignored it is the one bright window at
  midnight. This is also what the app did before any of this was a question, so
  making the choice sayable does not change what it does until something is
  said.
- **the other two exist because the system's answer is about the machine and
  this one is about the room.** A screen read in sunlight wants the light
  palette whatever the clock says, and a dark room at noon wants the dark one.
  Neither is a mistake the system made; it is answering a different question,
  and the app has to be able to be told the one it is being asked.
- **it is chosen on the Settings screen**, where the choices that are neither an
  item nor a view live. Not a key from everywhere, the way the panels are: the
  panels are turned off and on many times a day and around whatever is in front
  of you, and the palette is set when the light in the room changes. A standing
  chord for something pressed a few times a month is a chord spent on nothing.
- **all three answers are on the screen at once, with the one in force lit.**
  The answers you are not on are part of what the row says - the same reason the
  nine bookmarked slots are all listed whatever is in them. A single word that
  cycled would say the state and hide the choice, so the only way to find out
  what else there is would be to press it and see.
- **the choice outlives the press.** It is remembered where every other answer
  about how the screen stands is remembered, so closing the browser, or opening
  the app from a different one, finds the palette that was chosen rather than
  the default again. A theme that had to be set per browser would be a setting
  that is never set.
- **nothing changes with it except the colours.** No layout moves, nothing
  appears or disappears, and the one thing that is deliberately the same
  alarming yellow on both schemes - the key bar's Russian marker - stays that
  colour, because what it says is not about the palette. The verb mark (see
  "Verbs") is the app's other yellow and is *not* that one: it is themed like
  everything else, because it is a border on the box you are already looking at
  rather than something that has to be noticed from across the page.

### A moment that shows itself
Three keys leave a screen and bring another one of the same shape back: `d`
finishes an item, `⌫` throws one away, `b` leaves. On the screens where those
are pressed over and over - working down a list, emptying the inbox - the answer
is the screen that was there with a different item in it, and nothing about it
said the press had landed.

**So the press was made again, and on the two keys that destroy something the
second one landed on an item nobody had read.** That is the failure this exists
for. It is not a misreading of the app or a slip of the hand: the screen
genuinely did not change in any way a glance could catch, and the honest
response to "nothing happened" is to press again.

**Each of the three shows itself happening, and each shows itself differently.**
A thing finished, a thing thrown away and a place left are three different
claims, and a motion that says one of them says the other two wrong - a line
drawn through a title means *finished*, and putting it on something being
deleted is the app saying the wrong word about what it just did. So the three
are set separately, and they do not even offer the same answers: the choices
each one takes are the ones that could be true of it.

**The guarantee is that the key goes deaf, not that something moved.** For as
long as the moment is being shown, the key that started it does nothing - so the
second press cannot land, whether or not it was looked at. The motion is the
explanation for the deaf window rather than the mechanism of it: it is what
stops the press from being wanted a second time, and the deafness is what makes
it harmless when it comes anyway.

**It is a setting, and it can be none.** How much an app should move is not a
thing to be reasoned out at a desk; it is a thing to be worked in for a week
(the same reason the key modes and the key bar's paint are settings). One line
turns the whole of it off, and then the app behaves exactly as it did before -
including the deaf window, because a file that said "no motion" and still
swallowed presses would be lying about what it turned off.

**Nothing says anything in words.** No toast, no "Deleted", no banner. The app
does not narrate itself anywhere else and does not start here: what the motion
says is said by the item being visibly finished, visibly removed, or by the
screen visibly sliding aside.

### The filter line
Filtering is one line, typed, and there is nothing on the screen until it is
asked for. A view opens as its list and nothing else; one key puts up a bar
above it, and the same key takes the bar away and every filter with it.

The bar holds two things and no labels: **how many items are on the screen**,
and the **line**. The list follows the line as it is typed.

- **the count is the first thing, and it is one number when nothing is
  filtered.** Filtered, it reads `3 of 41` - what you are looking at, out of
  what the view holds. That is the loudness "Views" asks for, said in the place
  you are already looking rather than in a sentence underneath
- **the line is written in the notation an item is written in** (see "Writing an
  action"): `@home` for the context, `#car` for a tag, `#short` and `#focus` for
  the fields that wear a tag's notation, `due:thisweek` or `completed:month` for
  a window of time, and everything else is words to match the name by. One
  notation for describing a thing and for asking for it, so there is nothing
  extra to learn and no second set of names
- **a line may only say what its view filters by.** Each view offers a subset
  (see the view's own section), and the line offers exactly that subset: `@home`
  on "Tasks" is a question rather than a token quietly ignored, because a filter
  that silently did nothing would be a list you cannot trust for the same reason
  a hidden filter is
- **there is no apply.** The list is narrowed by what is typed, a moment after
  it is typed, so what is on the screen is always the line as far as the app can
  read it. There was an apply button first, dead until the line changed, which
  said honestly whether the list matched the line - and made every filter two
  acts, typing and then confirming a thing already typed. A list that follows
  the typing says the same thing with no second act: the count moves while you
  watch
- **the app completes the names it knows**, because they are the names it will
  accept - see "Contexts" and "Tags", where the rule that a name comes off a
  remembered list rather than being typed fresh comes from
- **a name it does not know is left out of the filter and asked about**, marked
  where it is written. It is either a name that is new or a name that is
  mistyped, and only the person typing knows which, so the app asks: create it,
  use one of at most three near ones, or take it out. It does not ask mid-word -
  every name is unknown for all but its last letter, and a question at each
  keystroke would be a line nobody could type - but on Enter, or when the typing
  leaves the box. Until then the list is narrowed by the rest of the line and
  the unknown name is marked as not part of it, because a filter with a name in
  it that means nothing is a list you cannot trust, and the mark is what says
  this one is not in it. The same question is asked of the meta line an item is
  written in (see "Writing an action"), because it is the same box asking about
  the same names - and answering it does not cost the thing that was
  interrupted: what you pressed happens as soon as the line is clean. The one
  line that does not ask is the one that filters the remembered lists
  themselves, where a name nobody has heard of is not a mistake but the name
  about to be created - see "Filtering the remembered lists"
- **closing the bar clears the filters.** A view narrowed by a box that is not
  on the screen is the quiet, untrustworthy filtering this document exists to
  avoid, and it is the reason the bar is the *only* thing that can hide filters -
  a view that is filtered opens with its bar up, whatever you left it as

The filter set is still remembered per view (see "Views"), so coming back to a
view finds it as you left it, filtered and saying so. What is remembered is the
filters, not the line: the line is written back out of them, in one fixed order,
so the same filter set always reads the same way whatever order it was typed in.

### Bookmarked filters
The same half-dozen filters are typed over and over - "at home and short", "the
car, finished this month" - and a line that is typed daily is a line worth
keeping, together with the view it is read on. **Nine of them are kept, one
under each digit**, and one key does both halves: with a filter on the screen
the digit keeps it, with no filter on the screen the digit goes to what is kept
there.

That is one idea rather than two meanings on one key - *this digit and this
filter belong together* - said from whichever end you happen to be standing at,
and it is what makes a bookmark cost one press in each direction with nothing
about it to remember. A tenth key shows the nine.

- **a bookmark is a view and a line, and going to one opens that view with that
  line on it.** A filter answers a question, and the view is half of the
  question: "at home and short" is a question about next actions, "finished this
  month" is one about the archive, and the same line on the other screen is not
  the same question at all. A bookmark that carried only the line left the other
  half to wherever you happened to be standing when you pressed it, which is the
  one thing about a saved thing that must not vary. Keeping the view with it
  makes one press land on the whole question. It is still nine slots for the
  whole app and not nine per view - which digit holds "the car" is a thing to
  remember once, and remembering it per screen is remembering nine times
  fourteen of them
- **a bookmark is therefore a place, and is reached the way the app's other
  places are.** Going to a view and going to a bookmark are now the same kind of
  move - a destination, named by one key - so the app's way of saying "go to"
  reaches both, and a bookmark is reachable from a screen that has no filter
  line of its own. The digits keep their own key as well: that one is pressed
  with a filter in front of you and is how a bookmark is *made*, and it would be
  a poor trade to reach one in two presses everywhere in order to save nothing
  anywhere
- **a slot with nothing in it is not a destination, and going to it does
  nothing** - no message, no empty view. "There is nothing under 4" is not news
  to the person who just pressed 4, and a screen that answered would be
  answering a question nobody asked (see "The protocol is followed, not
  enforced")
- **a bookmark holds only what its own view filters by**, decided once when it
  is kept rather than every time it is pressed. Each view offers its own subset
  (see "The filter line"), so a line is written into the slot as that view reads
  it, and a bookmark can never hold a token that would do nothing when the digit
  is pressed. The screen it was kept from was already refusing anything else as
  it was typed, so this is the same rule arriving at the same answer from the
  storage end
- **what is kept is what is on the screen**, applied and not half-typed: the
  line as the list is actually narrowed by it. Keeping a filter never moves the
  screen, because the caret is usually still in the line when the digit is
  pressed
- **the nine are shown all nine at a time**, the empty ones included. An empty
  slot is the answer to "where does the next one go", and a list that showed
  only the full ones would renumber itself every time one was cleared - the
  digit is the whole address of a bookmark, so it is the thing that has to stand
  still. A full slot says its view as well as its line, since that is now half
  of what pressing it does, and two slots holding the same line on different
  views are told apart by nothing else
- **keeping over a full slot is not asked about**, for the reason nothing else
  here is (see "The protocol is followed, not enforced"). The nine are on the
  screen while you are choosing, and putting the old line back is one press
  while it is still in front of you
- **a slot is emptied from that list**, never by keeping an empty filter over
  it: closing the bar is how a filter is taken off (see "The filter line"), and
  if that also wiped a bookmark the two commonest keys in the feature would
  fight
- **they outlive the browser.** A bookmark that went with the tab it was made in
  would not be a bookmark; they are the app's, like the remembered filter set of
  each view

The keys are in keys.md.

### Snippets
The same handful of names goes onto item after item. `@home #short` on
everything that can be done at the kitchen table, `@calls #car` on everything
about the garage, the tag of whatever is taking up this month. Each of them is
typed out again every time, into a line that already refuses anything it has
not been told before - so the typing is not even the slow part, being asked
about `#cra` is. **Nine runs of notation are kept, one under each digit**, and
pressing a digit writes that run onto the meta line in front of you.

This is the argument "Bookmarked filters" makes, applied to the other line the
app has. The two lines are the same notation asked in opposite directions - one
asks a question about items, one writes something down on one - and both have
half a dozen answers that come round every day. A line worth typing daily is a
line worth keeping.

- **which of the two the digits mean is the screen's answer, not a mode.** A
  screen that has a filter line has bookmarks on its digits; a screen where a
  meta line is being written has snippets. No screen has both, so there is
  nothing to disambiguate and nothing to remember: the digits do the thing the
  screen you are on is for. Going to a bookmark is still reachable from an edit
  screen, because that half has never been the chord - it is `g 3`, and it works
  from everywhere (see "Bookmarked filters")
- **what the line has no room for is dropped, and nothing is said about it.** A
  project has no context, an idea and a piece of reference material have neither
  a context nor a size, and an action that already names one context cannot name
  a second. A snippet written
  onto any of those lands as whatever fits, and the rest simply does not arrive.
  The alternative is a refusal, and a refusal here would be the app telling you
  something you were not asking: pressing a snippet is a shorthand for typing,
  and nobody typing `@home` onto a project would have got a message either -
  the box would have marked it and they would have stopped. What gets dropped
  is never *information*, only a name that has no field on this item to be
  written into
- **pressing one twice writes it once.** A name the line already carries is not
  added again. A snippet is a set of names and a meta line is a set of names,
  so pressing one is the union of the two - and the second press of a digit is
  something that happens constantly, because "did that land?" is answered by
  pressing again rather than by reading
- **a snippet can hold only names the app already knows.** Contexts and tags
  are never typed fresh into an item (see "Contexts" and "Tags") - they are
  made deliberately, on the Settings screen or by answering the box's question
  - and a snippet is not a way round that. What a slot may hold is what the
  line it is going onto would have accepted; a slot holding `#cra` would put
  an underlined mistake into a form days after the typo, with nothing on the
  screen saying where it came from
- **a snippet holds no date.** `due:` and `snooze:` are the two things a meta
  line carries that are a moment rather than a name, and a moment belongs to
  exactly one commitment. `due:2026-09-20` kept under a digit is wrong the day
  after it was written; `snooze:friday` stamped on six actions hides six
  unrelated things on one day, which is the opposite of what a snooze is for
  (see "Time fields"). Everything else an action's line carries by name is fair
  game, the sizes and `#today` included: those are exactly the things typed
  over and over
- **a screen with two meta lines writes the one you are in, and the project's
  otherwise.** A project and its next action are written on one screen, twice -
  on the project's own page and on the one it is created on. With the caret in
  neither line, a snippet goes onto the project's, because a screen is read
  down and the project is what the screen is about. With the caret in the
  action's line it goes there, because where your hands are has already
  answered the question and an app that wrote somewhere else would be guessing
  over you
- **the nine are shown all nine at a time**, the empty ones included, and they
  are written in that same list. The empty slot is the answer to "where does
  the next one go", and a list that showed only the full ones would renumber
  itself every time one was cleared - the digit is the whole address, so it has
  to be the thing that stands still. This is where a snippet is written, and
  the one place: a slot is not a thing the app can infer from what you have
  been typing, and a second way in would be a second thing to keep in step
- **they outlive the browser**, like the bookmarks and for the same reason: a
  shorthand that went with the tab it was made in would not be worth making.

The keys are in keys.md.

### Filtering by name
Every view that can grow long carries the same name filter, and it behaves
identically in all of them: **Someday/Maybe**, **Reference**, **Projects**,
**Tasks**, **Next actions**, **Waiting for**, the **Calendar**, the
**Scheduler** and the **Archive**.

Matching is case insensitive. Several words may be given and **all** of them
have to be present, in any order and anywhere in the name - `call bank` finds
"Call the bank about the mortgage". Each word matches as a substring and not as
a whole word, so `mortg` still finds it. Substrings and not fuzzy matching, so
that it is always obvious why something matched. Every word of the line that is
not a name is part of it, and emptying the line is how it resets.

What counts as the name is whatever names the item on that screen: the title of
an action or a project, and for a someday/maybe item its text, since that is all
it has. For a **project**, the titles of the actions under it count as part of
its name as well - a project is remembered by a step in it at least as often as
by its outcome, and hiding a project whose action matched would be hiding the
answer.

The **Inbox** deliberately has no name filter. It is worked through one item at
a time, oldest first, until it is empty, and a filter there would only be a way
to look away from something. Processing a single item ahead of the queue is a
different thing and is allowed - it takes nothing out of sight - see "Inbox
Zero". Neither does **Today**, for a related reason - see "Today".

### Filtering by tag
Tags are the other shared filter, written `#car` in the line, as many as you
like. It is carried by every view whose items have tags on them - **Projects**,
**Tasks**, **Next actions**, **Waiting for**, the **Calendar**, the **Archive**,
**Someday/Maybe** and **Reference** - and behaves identically in all of them. It is what
answers the review question "which part of my life am I starving?", which is why
it reaches all of them and not only the working view.

- selected tags combine with **AND**: `#car #finance` is the items that are
  about both. A second tag narrows the question rather than widening it, which
  is what everything else on the line already does - the name filter requires
  all of its words, and a filter added to the line takes items away. It combined
  with OR first, and that made a tag the one thing on the line that could only
  ever make the list longer; the narrower question - the one a pile of tagged
  items is actually read with - had no way of being asked at all. The union is
  still one keystroke away, because taking a tag back out is how every filter
  here is loosened
- an item with **no** tags is excluded as soon as any tag is selected: the
  filter asks "is this about #car", and "about nothing in particular" answers
  no. The context filter behaves the same way and for the same reason - see
  "Filtering by context", where the opposite was tried first
- taking a tag out of the line is how it resets, and no tag in the line means
  all tags again, never none
- it matches the item's **own** tags. In "Projects" this deliberately differs
  from the name filter: a project is matched by the title of an action under it,
  but never by that action's tags. The name filter is a recall aid - a project
  is remembered by a step in it - while a tag says what the commitment itself
  belongs to, and a project does not belong to an area because one action in it
  happens to

The **Inbox** does not carry it, for the same reason it carries so little else:
its items are raw captures, decided about one at a time in the order they
arrived, and nothing on them has been answered yet - the tag included. **Today**
carries no filters at all - see "Today".

### Filtering by context
Only **Next actions** carries it, because it is the only view that asks "what
can I do now" - see "Contexts" for what a context is and "Next actions" for the
rest of that screen's filters.

**One context at a time**, written `@home` in the line. An action carries one
context and standing somewhere is one answer, so a second one in the line is
refused the way an unknown name is - it would be asking for the actions that
need two places at once, which is none of them.

- **an action with no context is shown only when no context is asked for.** The
  opposite was tried first, on the argument that "nothing required" is doable
  everywhere and a filter about prerequisites has nothing to exclude it by. In
  use it read as a leak: asking for `@home` and being shown four things that are
  not about being at home makes the answer to "what can I do here" longer than
  it should be, and the actions with no context are exactly the ones that are
  never *not* available, so they are never the ones you are looking for by
  asking. The unfiltered list is where they live, and it is one keystroke away
- **a bare `@grocery` in the line covers every parameter under it**: the Lidl
  errands and the Prisma ones as well as the shop-agnostic ones, while
  `@grocery(Lidl)` narrows to Lidl and the shop-agnostic ones (see
  "Parameters"). The bare name in the line is the context *type*, not an
  unspecified place being stood in. It read the other way first - bare
  `@grocery` meaning "at some shop, no idea which", so it found only the errands
  that named no shop - and that made the filter undo the one thing parameters
  are for: they exist to keep a type from splitting into a dozen top-level
  names, and a line that can ask about `@grocery(Lidl)` but never about
  groceries has split it again, in the one place it matters. The cost is that
  there is no way to ask for the shop-agnostic errands alone, which is a
  question nobody asks: those are the errands any shop satisfies, so every
  answer that would contain them contains them already
- **turning it off is taking it out of the line**, like every other filter.
  There is no second control for resetting one filter, because there is one
  control for all of them: the line

### Filtering the remembered lists
The lists of tags, contexts and verbs (see "Contexts", "Tags" and "Verbs") are
shown whole, as three sets of words with their counts, and narrowed by the same
line every long view is narrowed by. It is the only place a word is removed, and
it was also a form for adding one; it is now the line and nothing else, because
a list that can be narrowed to the one word you are thinking of already says
whether that word exists - and if it does not, the thing to do about it is the
thing just typed.

- **the line asks about names, not about items.** `car` finds every word with
  *car* in it on all three lists. `#car` asks the tag list only and `@car` the
  context list only, so the notation that writes a name is also how you say
  which list it is looked for on. Matching is the name filter's: case
  insensitive, substrings, every word present
- **a parameter is found under its context, never without it.** `mar` finds
  Marju and shows her as `@person` with Marju under it, and with no other person
  beside her: a bare `Marju` means nothing until it says which kind of name it
  is, and a context shown with every parameter it has would not have been
  narrowed at all. The count counts parameters as names of their own, because
  each is removed on its own
- **a word nothing matches exactly can be created from the line.** Exactly, and
  not "the list is empty": `car` typed while `carpool` exists matches something,
  and a rule that waited for an empty list would make `car` impossible to
  create. The line spells the thing it makes, and the sigil says which list:
  `#bike` a tag, `@garage` or `@garage(Lidl)` a context, and a bare word a verb -
  which is not a guess but the same spelling a verb has in a title, the two
  sigils being spoken for. The button says which of the three it means, since
  `#bike` is unambiguous from the word itself and `call` is not. A name that
  differs from one already there only by case is not offered, being exactly the
  drift the lists exist to stop; a verb is compared the same way, for the
  plainer reason that `Call` and `call` are one word
- **a verb is deleted whatever is using it, and a name is not.** The rule below
  is the tags' and the contexts'; the verbs' is in "Verbs", and the two differ
  because removing a name would edit the items carrying it and removing a verb
  edits nothing
- **a parameter is created under a context that already exists, and not with
  one.** `@shop(Lidl)` while there is no `@shop` is refused and says so. The
  kind of place is the deliberate name; learning it as a side effect of one
  value under it would add two names where one was typed
- **a name is deleted from the list directly, with no question asked.** Only a
  name that nothing carries can be deleted (see "Contexts"), so nothing an item
  says is lost by it, and a confirmation in front of the one thing this list is
  mostly for would be friction guarding nothing. A built-in name has no delete
  at all, since it is a field and not a label
- **the line is kept the way a view's filter set is**, and it stays through a
  create or a delete: after creating `#bike` the line still reads `#bike` and
  the one name on the screen is the one just made; after deleting it, the line
  is back to matching nothing and offering to create it. The screen shows what
  happened in the place you were already looking

The views:

### Inbox
The inbox items that have not been decided about yet, oldest first.

This is the only view with a rule attached to being non-empty: it must be
emptied, see "Inbox Zero".

### Someday/Maybe
The someday/maybe items - raw ideas worth revisiting some time, but not now.

- it is reviewed during the weekly review, on its own, longer cadence - see
  "Weekly review"
- the age shown is the age of the idea, from its creation date
- it is a plain list, filtered by the same line every long view is filtered by
  (see "The filter line"), and that line may ask about names and tags: those are
  the two things a someday/maybe item has to be narrowed by, and asking about a
  context or a size here would be asking about fields it deliberately does not
  carry
- each line shows the tags the idea carries, the way every other list shows
  them. It is the one thing on the line that is not the idea itself, and it is
  what turns a list of forty parked ideas into an answer about one area
- **a line carries no controls.** Everything that can be done to an idea -
  rewording it, changing the area, sending it back to the inbox - happens on its
  own page, one keystroke away. A list of ideas is read to think, not to act:
  the one row control this view had ("move on it") was a second, faster route
  into a decision that deserves the screen it now takes, and it sat on every row
  for the one occasion a year each is used

### Reference
The reference material - what is kept and not done.

- **newest first**, which is the one list here ordered that way. Every other
  view is oldest-first because age is a reproach: something has been sitting
  there. Nothing is waiting here, and what was filed last is what is most often
  looked for again
- the age shown is how long the material has been kept, which is the one thing
  besides the words and the tags that an item has to say
- it is a plain list, filtered by the same line every long view is filtered by
  (see "The filter line"), and that line may ask about names and tags - the two
  things a reference item carries
- **the filter line is the view.** Everywhere else the line is how a long list is
  narrowed when you want it narrowed; here it is how the pile is read at all,
  because the pile only grows and is opened with one thing already in mind. That
  is also why this view is the one that would suffer most from a hidden filter,
  and why it says what it is hiding like every other filtered list does
- each line shows the tags the material is about and the links it holds. The
  links are worth more here than anywhere else: an article to come back to *is*
  a link, and following it is the whole of what the row is for (see "Following a
  link")
- **a line shows the material as it was filed, body and all**, which is what a
  someday/maybe line does and is a stronger rule here: the filter reads the
  whole text, so a line that showed only its first words could match on
  something it was not showing and leave you looking for why the row is there.
  A long item is a long line, and that is the honest shape of the thing kept
- **a line carries one control, and it is the delete.** Everything else about an
  item - rewording it, adding to it, changing the area - is on its own page, one
  keystroke away, the way it is on a someday/maybe item. Delete is on the row
  because pruning is what is actually done to a pile while reading it, and
  because it is recoverable: the audit entry keeps the item as it was (see
  "Audit entry")
- it carries **no count in the navigation**. A count there answers "how much is
  waiting for me", and nothing here is waiting - a number that only ever went up
  would be read as a backlog and would be wrong every time

### Projects
The active projects, one to a line, with stalled ones loudly marked and snoozed
ones shown differently to mark them as not yet ready. A project leaves this view
the moment its `completedAt` is set, and is found in the "Archive" from then on.

**A line says what a project is, not what is in it.** The actions under each one
used to be listed here, which made this view a page per project: the question it
answers is "what am I running, and is any of it stuck", and that is a list you
read down. What a project holds is on the project's own page, which is a
keystroke away and where a project is worked on anyway (see "Editing items").
The line carries what the question needs - the title, whether it is stalled,
whether it is snoozed, how many actions are open, and what it is about - and
nothing else.

It carries the filter line, which matches a project by its title or by the title
of any action under it - see "Filtering by name" - and by the project's own tags -
see "Filtering by tag". It cannot ask for a context, a size or a focus: a
project has none of them, and being told so is the box's job (see "The filter
line").

### Tasks
The standalone actions: `completedAt` is empty and no project is set. Together
with "Projects" this covers every commitment in the app.

Tasks is deliberately unremarkable, and each of its properties falls out of it
being a view rather than a container:

- **it has no DOD.** It is not an outcome. It is not one commitment, it is the
  pile of small ones, and there is nothing to define done for.
- **it never shouts.** The stalled project check does not apply here. An empty
  Tasks view means there is nothing outstanding outside the projects, which is a
  good state and not a problem to fix.
- **it can not be deleted, and it does not have to be created.** It is a query,
  so it is simply always there - the same way the Inbox is.

Snoozed standalone actions appear here, shown differently to mark them as not
yet ready. Standalone waiting for actions appear here too: Tasks answers "where
does this action live", not "is it mine to act on".

It is a plain list, filtered by the same line every long view is filtered by
(see "The filter line"), and that line may ask about tags and names only: a
context or a size answers "what can I do now", and that is the question the
"Next actions" view exists for.

Every standalone action is a next action (see "Standalone actions"), so all of
them are already covered by the "Next actions" view and by step 5 of the weekly
review. Tasks needs no review step of its own.

### Next actions
The main working view, and the one the app is used from day to day: the actions
that are on you to act on. `completedAt` is empty, "assigned to" is empty, and
the action is either standalone or the one its project points at as next.
Actions inside a project and standalone ones appear side by side - what matters
here is that they are next, not where they live.

**One line per project, and every standalone action.** A project offers the one
step that is on you now (see "Project"); a task is not in a plan and so is always
its own next action. This is what keeps the view a list to work down rather than
a list to choose within: a dozen projects each putting four available steps here
would answer "what do I do next" with forty-eight answers, which is the pile the
inbox already is. The rest of each plan is one keystroke away on the project's
page, where changing which step is next is also one keystroke (keys.md).

Note the distinction in naming. A waiting for action can be what its project
points at - that is what keeps a delegated project from counting as stalled -
but it does not appear in this view, because this view is only the actions that
are yours to act on.

Snoozed actions do **not** appear here, and this is the one view they are left
out of. The question is "what do I do next", and an action that is snoozed
cannot be done yet - it is not an answer to it. They are not hidden anywhere
else: they still appear in their project's action list and in Tasks, they still
count as work in hand for the stalled project check, and the weekly review still
walks them - see "Time fields".

There is no separate "what can I do right now" screen. It was this same query
with a few filters applied, and a second view that can quietly disagree with the
first about what is next is exactly the kind of thing that stops being trusted.
Asking "what can I do right now" is narrowing this view, not going somewhere
else.

"Today" is not that second screen. It does not re-ask this view's question with
the filters set differently: it shows what has run out of time, and what you
decided this morning to aim at. That decision is recorded on the item and is
derivable from nothing, so "Today" is a view over a field, the way every other
view is. What was rejected here is a view over filter state.

#### Filters
The filters are what make one view enough. All of them are optional and combine
with **AND** - each one narrows what the ones before it left. Every filter is
reachable and resettable from the keyboard, since this is the screen the app is
used from.

- **context** - `@home`, one at a time - see "Filtering by context". An action
  with no context is shown only when the line asks for no context
- **tags** - `#car`, as many as you like, combining with **AND** - see
  "Filtering by tag"
- **name** - every word in the line that is not a name, all of them having to
  match - see "Filtering by name"
- **duration** - `#short`, `#medium`, `#long`, one or several, combined with OR:
  what fits in the time available
- **needs focus** - `#focus` keeps only the actions that need real attention. An
  hour of it is worth spending on those, and nothing is more wasteful than
  spending it on things that could have been done half asleep. The opposite
  question - *drop what I cannot do while tired* - is not in the line yet, and
  is the one filter this notation still owes

Resetting is a first class operation, because a filter that is awkward to remove
is a filter that quietly stays on:
- each filter resets on its own - clearing the context selection means all
  contexts again, never none
- one control resets every filter at once, back to the complete list

The filter set persists: it is remembered when you leave the view and is still
applied when you come back, which is what makes working in one context for a
whole afternoon cheap. That is also why the view has to be loud about being
filtered (see "Views"). The filter set is momentary state: it lives on no item,
and it is never named or saved (see "Deliberate omissions").

#### Order
The results are sorted by one of:

- **title** - alphabetical, ascending or descending
- **age** - `becameNextActionAt`, how long the action has been available to be
  done and has not been done. Not how long it has been the one its project points
  at, which would restart the clock on an old action the moment it was pointed at
  and hide the very thing being looked for - see "Time fields". Reversible as
  well

Default is age, oldest first. An action that has been available for weeks without
moving is the thing this view should push under your nose, and it is the same
signal step 5 of the weekly review goes looking for.

### Today
The narrowing used to get through a day: everything that has run out of time,
and the actions picked out this morning. It holds two groups, shown separately.

- **out of time** - every action due today or already overdue, ordered by due
  date with the overdue first. This is the "Calendar" today-and-earlier slice
  unchanged, down to the snoozed actions and the waiting for ones. Anything
  narrower would let something be out of time in one view and not in the other
- **picked** - the actions carrying `#today` (see "#today"), ordered by age the
  way "Next actions" is

"Out of time" offers no pick mark on its rows. An action is in that group
because its due date arrived, not because it was chosen, and taking the mark off
it there would change nothing you can see: it would still be out of time, still
on the list, still first. A control whose only visible effect is that nothing
happens does not teach that the group is not about picking - it teaches that the
mark is broken. The mark is still there to put on and take off in "Picked" and
in "Next actions", where it means what it says, and an action that is both due
and picked simply appears in both groups.

A pick is **not a promise.** It is a hint that narrows the field of view for a
few hours, made once in the morning by looking at "Next actions" - the whole
system - and deciding what to aim at. Nothing is recorded when a picked action
is not done, nothing is late, and nothing shouts. The commitment never lived in
the mark: the action is still in "Next actions", still under its project, still
reviewed, still stamped with how long it has been waiting. That is what makes it
safe for the mark to expire silently, which nothing else in this app does.

The view carries no filters, for the reason the "Inbox" carries none. It is
short by construction, and everything in it is either out of time or something
you chose this morning; narrowing a narrowing would only be a way to look away
from a deadline. When the picks turn out to be the wrong ones, the answer is not
a filter here, it is "Next actions", one keystroke away.

Today has no review step. Everything in it is walked already, as part of a
project, as a next action or as a waiting for item.

### Waiting for
Every open action with a non-empty "assigned to" field: commitments that are
still tracked, but where the ball is not in your court.
This covers people (delegated to somebody) as well as things (an order placed, a
form submitted, a PR awaiting CI).

Every one of them, and not only the ones their projects point at as next: this
view is the complete answer to "what have I handed off", and a delegated action
that showed up nowhere because its project is currently pointing at another step
would be the silent death this whole document is built against.

Rules:
- a waiting for action can be what its project points at, so a project whose
  only open action is a delegated one is **not** stalled
- it is excluded from the "Next actions" view, since it cannot be acted upon
- its age comes from `becameNextActionAt`, which for these items is the
  delegation date
- there is no automatic chasing. If a waiting for item has to be chased at a
  specific moment, the existing due date / `snoozeUntil` are used
- it is reviewed during the weekly review
- it is a plain list, filtered by the same line every long view is filtered by
  (see "The filter line"), and that line may ask about tags and names only -
  what is here is not yours to act on, so a context or a size has nothing to
  narrow
- the name filter is on the title and not on "assigned to": the field is free
  text, so filtering by it would be filtering by however the name happened to be
  typed that day

### Calendar
Everything with a real deadline, soonest first: the actions whose due date is
set and whose `completedAt` is empty. It answers "what is coming at me", which
is a question no other view asks - "Next actions" is ordered by how long
something has been available, not by when it runs out of time.

Every kind of action stands side by side here - standalone, inside a project,
and waiting on a sibling - because what matters is the date, not where the
action lives. Waiting for actions appear as well: chasing a delegation at a
specific moment is exactly what the due date is for (see "Waiting for"), and the
date is no less real for the ball being in somebody else's court.

Overdue items are loudly marked, the same way stalled projects are. A due date
is by definition a date with consequences outside your control, so one that has
passed is the loudest thing the app has to say.

Snoozed items appear here too, shown differently to mark them as not yet ready.
A `snoozeUntil` reaching past the due date is an error state and is marked as
one - see "Error state".

Projects are never here, and neither are inbox or someday/maybe items, because
none of them carries a due date - see "Deliberate omissions".

#### Filters
Written on the same line every long view is filtered by (see "The filter line"),
combining with **AND**:

- **name** - every word of the line that is not notation, matching the action
  title - see "Filtering by name"
- **due** - `due:today`, `due:tomorrow`, `due:thisweek`, `due:nextweek`; leaving
  it out is anytime, which is how it resets. A word rather than a date, because
  the question is what is coming at me and the answer moves with the day. As in
  the "Archive" these are calendar periods and not rolling windows - "this week"
  is the week you are in, Monday to Sunday, and "next week" the one after it,
  not the next seven days.
- **tags** - `#car`, as many as you like - see "Filtering by tag"

The Calendar carries neither context, nor duration, nor needs focus. Those three
ask whether something can be done right now, which is not the question this view
asks.

**Overdue items are shown whatever the due filter says.** They are not what the
filter is about: it asks what is coming, and something already late is not
coming, it has arrived. Letting "today" hide an item that was due yesterday
would be the app helping you look away from the one thing it exists to shout
about.

The Calendar has no review step. Everything in it is walked through already, as
part of a project, as a next action or as a waiting for item; having a deadline
does not make it a second open loop.

### Archive
The completed commitments: projects and standalone actions whose `completedAt`
is set, newest first. It is the finished mirror of "Projects" and "Tasks" - the
same two halves that between them cover every commitment in the app, seen after
the fact.

- a completed project is shown with the actions it was completed with, so what
  is kept is the whole thing and not a bare title
- a completed action that belonged to a project is **not** listed on its own. It
  is not a finished commitment, it is a finished step of one, and it is found
  with its project - here if the project is done, in the project itself while it
  is still running
- deleted items are not here. Deletion is not completion, and the audit log is
  where a trashed item is found and recovered from
- neither are the things done under the two minute rule. They never became
  items, so the audit log is their only record

#### Filters
The archive exists to answer "what did I do about X", and unfiltered it is only
a pile that grows forever. It is still filtered by the same line every long view
is filtered by, and opens bare like the rest of them (see "The filter line"):
what it is searched for is not a reason to keep a panel open on the one view
nobody works through. The filters combine with **AND**:

- **name** - every word of the line that is not notation, matching a standalone
  action by its title and a project by its title or by the title of any action
  it was completed with - see "Filtering by name"
- **completed** - when it was finished, one window per line; leaving it out is
  anytime, which is how it resets. It takes:
  - **a date**, `completed:2026-09-13` - that day. Unlike "what is coming at
    me", the past does not move with the day, so the question "what did I do on
    the 13th" has a fixed answer and is asked in the date it is about
  - **today** and **yesterday**
  - **a day name**, `completed:monday` - the most recent Monday before today,
    never today itself. Today already has its word, and a day name meaning the
    one ahead on a due date and the one behind here is the same rule facing the
    other way: the nearest day of that name that is not the one you are standing
    in
  - **week**, **month**, **year** - the one you are in. Calendar periods and not
    rolling windows, as on the "Calendar": the week is Monday to Sunday, and
    "this month" on the 3rd is three days, not thirty
  - **2weeks**, **3months**, **2years** - the period you are in and the ones
    before it, so `1week` is `week` and `2weeks` is this week and last. Counting
    whole periods back rather than days back keeps every window here the same
    kind of thing, and it is how the question is asked - "what did I get done
    this month and last" - rather than "since the 16th of August". It is also
    what replaced the fixed **last week**: that asked for the previous week
    alone, which nobody searching a finished pile needs apart from this one
- **tags** - `#car`, as many as you like - see "Filtering by tag"

The window used to be a fixed list - today, yesterday, this week, last week - on
the argument that the archive is searched by name far more often than by date.
That is still true, and is why name comes first; but a list of four answered
"what did I do today" and nothing further back, which left the archive unable to
say what happened in a month once the week it happened in had passed. A word
typed on the line costs nothing when it is not used, which a longer dropdown did
not.

The archive carries neither context, nor duration, nor needs focus: those three
ask whether something can be done right now, which is not a question the
finished have.

It is a view like any other, so nothing is moved into it - an item is in it for
exactly as long as `completedAt` is set. Clearing that field is therefore how
something completed by mistake comes back to the active views, and like every
other change it is audited.

Everything in it is frozen, and opening one of its items is reading it: what the
Archive shows about a finished commitment is what that commitment was when it
was finished, and clearing `completedAt` is the only way to change that (see "A
completed item is frozen"). The same is true of a finished step seen inside a
still-running project - the freeze is a property of the item, not of which view
it happened to be reached from.

The archive has no review step. Nothing in it is an open loop, so there is
nothing in it that can silently die.

### Scheduler
The schedules, ordered by when they next fire.

It is the only view holding something you have not committed to, and the only
one showing what is going to arrive rather than what already has. A one-shot
leaves it the moment it fires; a cron schedule stays.

- it shows the text, the rule in readable form, when it next fires and when it
  last did. A rule with nothing ahead of it says so rather than leaving the
  space blank - it is a schedule on its last day in the list, and a blank would
  read as a missing value rather than as an answer
- it carries the filter line, matching the text of the schedule - see "Filtering
  by name" and "The filter line". By text and by nothing else: a schedule has no
  context and no tag to narrow it by, so its line is words, and the box says so
  rather than ignoring a name quietly
- it carries no tag cloud. A schedule has no tags: it is not a commitment and
  belongs to no area of responsibility. What it produces does, once accepted
- **a new schedule is made with `c`, and the view draws no button saying so.**
  It used to, and it was the only list in the app that did - Projects, Tasks,
  Someday/Maybe and the rest all leave making a new one to the key and the key
  bar (see "Panels"). One view answering the same question differently is the
  kind of difference that has to be re-learned every time it is met, and there
  is nothing about a schedule that earns it
- it is reviewed during the weekly review, at step 7

### Dashboard
What the app counts about itself: what comes in and what leaves, how much is
open, and whether the inbox gets emptied. It is the one view that shows no item
(see the preamble above) - and it exists because the questions on it are the
ones no other screen can answer. Every view in this app says what is true now;
none of them says whether now is normal.

It is read and never acted on. Nothing here is a control, nothing is filtered,
and nothing on it can be completed, deleted or picked. A screen about how things
are going is a screen you leave in order to do something.

**It is three forms, and one of them is on the screen.** Traffic, Queue and
Inbox zero, each a whole answer to one question, changed between from the
keyboard. It used to be one long page of nine panels, and a long page is read by
travelling through it: the panel that was wanted was rarely the one in the
window, and getting to it meant passing the others. A form is seen all at once,
and the next one is a single press away rather than a distance. It opens on
Traffic, because what came in and what went out is the question asked most
often.

**A form fits the window, and nothing on this screen scrolls.** That is the
whole reason for the forms, so it is a rule about them rather than a property of
a large display: on a short window the rows close up instead of the page growing
longer. A form that cannot be made to fit is two forms.

**Traffic and Queue have the dates down the middle**, and a bar either side of
each date growing away from it. The two sides are two things counted over the
same days, and putting the days between them is what lets one day be read
straight across - which two panels one above the other never allowed, since the
same day sat a screen apart from itself.

**The rows are seven days, twelve months and the year, newest first.** Today is
the top row, then the six days before it; then the month we are standing in and
the eleven before it; then the year so far. Three resolutions because they
answer different questions: the days say what is happening, the months say
whether that is normal, and the year is the figure both are read against. The
row this screen is opened to read is nearly always the most recent one, and a
list that put it at the bottom made you find the end of it before you could find
now - the same argument that has the "Archive" newest first.

**Every row of a form is in one unit and drawn on one scale.** On Traffic that
unit is items a day: a day's row is what happened on it, and a month's and the
year's are the average a day - so February is not short for being short, and a
day can be laid against a month without converting. On Queue it is how many were
open. Both sides share the scale as well, so a bar on the left is as long as a
bar on the right that says the same number.

**An average is over the days the record covers and that have happened.** The
month we are standing in counts only the days so far, and the month the app was
first used in counts only from that day. Dividing by the whole month would draw
both as a collapse that never took place.

**A period before the record begins is a row with nothing written on it.** Not a
zero: a zero says nothing came in, and nothing is known about a month the app
was not in use for. The row is still drawn, with its date and an empty track, so
the twelve months are always twelve and the screen does not change shape as the
record grows into it.

**A bar is made of segments, and each is named.** A side's bar is cut by where
its items came from or how they left, in a fixed order with a fixed colour each,
and the legend above the side says which is which. The figure beside the bar is
the whole of it and is always written out; a segment's own figure is given when
it is pointed at. So the total can never only be read by eye, and the split is
read by eye first and confirmed on demand - a number on every segment of twenty
rows would be a table with colours behind it. See
research/dashboard-forms-study.html for the page this was approved from, and
research/dashboard-study.html for the older question of whether to draw bars at
all.

**Every figure says the window it is counted over**, beside the figure and not
in a note somewhere. A number whose definition is not on the screen is one that
gets misread once and distrusted from then on, which is the same argument that
makes a filtered view confess what it hides (see "The filter line"). "The last 7
days" is the last seven days and not the calendar week, and it is written down
as such.

#### The forms
- **Traffic** - what came in on the left, what left on the right.
  **Incoming** is every capture, cut by the channel it arrived by. That is read
  out of the audit log, because by the time a capture is anything it has stopped
  being a capture (see "Where it came from"), and this is the count that section
  was written for: which way in is worth keeping, and which was a good idea
  nobody used. **Outgoing** is everything that left the app for good, cut by
  how: an action or a project finished, a capture answered by the two minute
  rule and so done on the spot, a capture trashed, and an action, project, idea
  or reference item deleted. What is filed is not what leaves - a capture that
  became a task, a someday idea or a piece of reference material is still in the
  app, and is counted on Queue
- **Outgoing counts steps and not commitments**, which is where it differs from
  the "Archive": that view lists finished commitments and deliberately leaves a
  project's own actions off it, because a step is not a commitment. A *speed* is
  a different question - a project finished in five actions was five things
  done, and counting it as one would say a busy week and a quiet one were the
  same week. A completion that is later undone stays counted: the work was done
  on that day, and the log is not rewritten to say otherwise
- **The two sides of Traffic are not one pipe, and they are side by side
  anyway.** One capture can become a project of five actions and another is
  answered by the two minute rule and becomes nothing at all, so the sides are
  counts of different populations and the difference between two bars is not the
  size of anything. The screen used to keep them in separate panels for exactly
  that reason. What it cost was the one reading that is wanted every day - was
  that a day things arrived, a day things got done, or both - and that reading
  needs the same day on one line. So they share the dates and the scale, and
  what guards against the subtraction is that the screen never does it: no net
  figure is written anywhere on the form
- **At most four channels have a colour of their own.** With more than four, the
  three that brought the most over the window keep their names and the rest are
  one segment called "other": the channels worth telling apart are the large
  ones, and a sixth hue on a bar this thin is no longer told from the fifth. The
  colours go to the named channels in alphabetical order and not by size, so two
  channels trading places in the ranking do not trade colours. A channel that
  misspells its own name shows up as its own segment or swells "other", which is
  where that was always going to be found
- **Queue** - how much was open. On the right is the **queue** itself, what is
  waiting to be done: every standalone task, and one next action for each
  project that has one, because a project has one next action however long its
  plan is (see "Project"). On the left is what is **kept** behind it and is not
  work to be picked up today: the projects themselves, the someday pile and the
  reference material. It is read for its direction - rows that shorten as you
  read down into the past say you are taking on more than you finish, which is a
  thing you feel long before you can point at it
- **A day on Queue is counted as it stood at its end**, and today as it stands
  now; a month and the year are the average of their days. A level has no total
  over a period the way a count of events has, and the end of the day is the one
  moment of it that is not arbitrary
- **Queue is counted off the items that still exist rather than replayed from
  the log**, so it is "what I still have, seen day by day". Something deleted
  since is missing from the days it was open on, and an action moved into a
  project since is counted where it is now. The rows are read for their
  direction, and neither of those moves it
- **Inbox zero** - the year so far, a month a row and a day a column, each day
  carrying one of two marks: a tick if the inbox held nothing at some point that
  day, and a sad face if it held something from midnight to midnight. The two
  are told apart by their outline as well as their colour - a filled square and
  an open circle - because two faces that differed only in the mouth could not
  be told apart at the size of a cell. A day nothing was captured on and nothing
  was in the inbox is a tick: the inbox was empty, which is the whole of what is
  being asked. Pointing at a day says when it emptied, or the least it held
- **The months of Inbox zero read January first**, unlike every other dated list
  here. It is a calendar and not a list: the columns run forwards through the
  month, and rows that ran backwards through the year under them would make the
  one grid read in two directions. Today is ringed, so now is found without
  counting to it
- **Whether the inbox was empty is replayed, not stored.** Every capture puts
  one in and every answer takes one out, so the running count over the log is
  the inbox as it was at each moment. Nothing records emptiness directly and
  nothing should: it is not a thing that happens, it is a thing that is true in
  between two things that happen

#### What it does not have
- **no filters.** A dashboard is the complete picture or it is nothing: the
  whole point of every figure is that it is over everything, and a filtered one
  would be a statistic about a subset with no way to tell from the screen which
  subset. This is the same reason a filtered list has to shout about it, taken
  to its end
- **no targets and no streaks, and one verdict.** Nothing here has a goal line
  under it and nothing says "6 weeks in a row". A target turns a measurement
  into a thing to protect, and what gets protected is the number rather than the
  practice - and the app does not compel the practice in the first place (see
  "The protocol is followed, not enforced"). The marks on Inbox zero are the
  exception and are meant as one: a tick and a sad face are a judgement on a
  day, which is more than this screen says about anything else. It is made about
  the one habit the whole process is named after, it is made per day and never
  added up into a run, and a bad day is drawn no larger than a good one
- **no review step.** Nothing on it is an open loop, so there is nothing on it
  that can silently die - the same reason the "Archive" has none
- **no badge in the navigation.** It has nothing to count that is waiting for
  you, which is what a badge means everywhere else it appears
- **the panels it used to have.** What the inbox became, the ages, the practice,
  how much of Next is workable, the oldest thing in each view and the backlog
  were all on the long page and are on none of the three forms. That is the
  screen starting again small rather than a judgement on any of them: each would
  be a form of its own, and none is built until it is asked for

### The read API
The views are readable from outside the app, so that an AI can analyse what is
going on without anything being copied out by hand. It is the counterpart of the
capture API (see "External capture"), which stays the only way new items come
in.

- what it returns is a **view**. The caller states its own filters as request
  parameters - the same filters the view itself offers, with the same semantics,
  and nothing beyond them - and no parameters means the complete, unfiltered
  view
- the caller's filters are its own: the screen's filter state is the screen's,
  and a read neither sees it nor touches it. An AI reading "Next actions" is
  asking its own question, not looking over your shoulder, and its answer must
  not depend on what you left toggled on last night
- the caller may spell its filters out one parameter at a time, or write the
  same line the screen is filtered with (see "The filter line") - `?q=@home #car` -
  which is the shorter way to say the same thing and the way a person would say
  it. Either way **nothing can be asked for that a view does not already
  offer**. Every possible response is a state the corresponding screen could be
  put in by setting its filters, so the API can never show a list the app itself
  could not - which is the property that matters. A caller composing arbitrary
  queries would be looking at a screen that cannot exist in the app, and that is
  the same reason saved filters are out of scope (see "Deliberate omissions")
- **a filter a view does not offer is left out and named, not applied.** Each
  view narrows by its own subset (see "The filter line"), and the read API
  offers exactly that subset because every answer it gives has to be a state the
  screen could be put in: a context asked of "Tasks" is a list the app itself
  cannot show. This is the same answer the screen gives a token outside its
  subset, said to a caller that has no screen to see it marked on
- **a line the app could only partly read is answered with the part it could,
  and says what it left out.** That is what the screen does too - it narrows by
  the rest of the line and marks the name it could not read (see "The filter
  line") - but a caller has no mark to look at. Without being told, `#cra` for
  `#car` would be a read of the whole view that looks exactly like a read of the
  filtered one, which is a list that cannot be trusted. What to do about it is
  the caller's: a person reading on a phone is told and shown nothing, a program
  may decide otherwise
- it is read only. Nothing is created, edited or completed through it. Whatever
  an outside tool wants to put into the app arrives in the inbox as a capture,
  and is decided about by hand in Inbox Zero
- **the one exception is a session `q` opened, and it is not this API.** That
  session may also change the items in its scope, through calls of its own
  (see "A session can change what it was opened about"). The read stays read
  only and capture stays the only way a new item comes in; what changed is
  that pressing `q` is the user deciding, about one item, that this session may
  work on it - and the scope and undo are what keep that decision safe to make
  in one keypress. A session reading a view is told which of the items in it
  are in its reach, since an answer that showed them all alike would leave it
  to guess
- reads are not audited. The audit log records what happened to an item, and a
  read makes no change worth recording. The one thing it can trigger is the
  daily clearing of `#today`, since an API read counts as first use of a new
  day, and that is never audited either - see "#today"
- **the caller says what the answer should be written in, and never what is in
  it.** A read is answered as data or as plain text, and the choice changes the
  spelling of the answer and nothing else: the same views, the same filters, the
  same items, the same refusals. A format able to widen or narrow an answer
  would be a second read API wearing the first one's name, and the property
  above - that every answer is a state a screen could be put in - would have to
  be argued twice. An unknown format is refused rather than answered in the
  default one, because a caller that asked for text and was handed data parses
  it wrong and is never told why
- **the plain text form is for a reader with no second page.** Data is read by a
  program that can follow an id; text is read by a person, or by a model being
  handed the situation, and neither can press a key. So the text says what the
  answer holds rather than what the screen shows - a project's definition of
  done and its actions, an action's description - all of which the screens leave
  out precisely because they are one keystroke away (see "Projects"). Left out
  of text, they are not deferred, they are gone
- **text writes every date out in full, and says today's.** The screens say "3
  weeks ago" because a person glancing down a list subtracts nothing and only
  wants to know what is rotting. A text answer is read once and quoted back an
  hour or a day later, by which time a relative date has quietly stopped being
  true - so the answer carries the day it was given and states every other date
  against the calendar rather than against itself
- **an item is named in text the way the completion request names one** -
  `::41`, the notation a reminder already carries back into the inbox (see
  "Completion requests"). Whatever read the answer can then point at an item
  rather than describe it, and be understood when it says so back through the
  capture API - which is the whole round trip, since a read changes nothing and
  the inbox is still the only way a new item comes in
- **every view can be asked for at once.** Handing something the whole situation -
  what is undecided, what is committed to, what is waiting on somebody, what is
  coming - means asking for each view in turn and stapling the answers together
  at the other end, and the staple was the only part missing. So there is one
  read that answers them all, in the order the views appear in the app.

  It is a stapler and not a query, and that distinction is the whole of its
  design:

  - **it is exactly the concatenation of ordinary reads**, each labelled with
    the view and the filter that produced it. Nothing in it is a list the app
    could not show, which is what keeps the rule above intact - blending the
    views, or ranking them, or removing what appears in two of them would be
    showing a screen that does not exist, and the argument that every answer is
    a state a screen could be put in would have to be made a second time
  - **the views overlap, and that is left alone.** The same action is on Next,
    on the Calendar and under its project, on screen and therefore here. The
    overlap is not noise to be cleaned up: it is what the views *are*, and an
    item said three times under the same `::41` is legible precisely because the
    id says it is one item
  - **it takes no filters, except for the Archive.** A bundle is the whole
    situation by definition; a caller that wants a narrowed view asks for that
    view, where it can say which view the narrowing is meant for. The Archive is
    the exception because it is the only view with no bottom - everything ever
    finished is in it - so it is the one view a bundle cannot take whole, and it
    is narrowed by the same `completed:` windows the Archive screen already
    offers rather than by a second vocabulary. It can also be left out
    altogether, which is the one thing those windows cannot say
  - **a window the app does not have is refused**, and the whole read fails
    rather than falling back to the default one. Everywhere else a request the
    app could only partly read is answered with the part it could and says what
    it left out - but that rule exists so a *list* can still be trusted, and a
    bundle whose archive silently covered three months instead of the week that
    was asked for is not a list with a token missing, it is the wrong answer
    wearing the right shape

## Processes

### Inbox Zero
A dedicated mode that processes captured items one at a time, oldest first. It
processes the inbox and nothing else: an idea that has become worth deciding
about is sent back to the inbox first (see "Reshaping items"), so there is one
screen where things are decided and one kind of item it decides about. A second
entry point, from a list of things deliberately not being decided about, was
tried and removed - it offered a branch or two that only made sense there, and
it meant the app had two answers to "where do decisions happen".
While the process runs everything else is hidden from view - only the current
item is shown.

**The deciding is yours, even with a Claude session open on the capture.** A
session `q` opened from the processing question may reword the capture - a
clearer first line, what it found out written underneath - but it does not
answer the question for it: not a task, not a project, not trashed (see "A
session can change what it was opened about"). What a capture *is* is the
decision this screen exists to make, and a capture answered by the session
researching it would be an inbox emptied by something other than you.

The item is shown with **when it arrived and which way in it came by** - the two
things about a capture that are not in its words (see "Where it came from").
This is the one screen that says either, and it is where they are worth
something: a line written in three words is read here and nowhere else, and
*from the phone's reminders, at 17:42* is often the whole of what makes it
readable again.

For each item the only question asked is: what is it? The answer is one of:

The five branches that create something - Task, Action, Project, Someday/Maybe
and Reference material -
**read the captured item's first line as notation on the way into their form**:
whatever that item's meta line can hold moves into it, and the words that are
left become the title. An action's line holds all of it; a project's, a someday
item's and a reference item's hold the tags, and a context or a size written on
such a capture stays in the title, where it is seen and dealt with by hand (see
"Writing a project", "Someday/maybe item", "Reference item"). A name that is not on a remembered list is
prose and stays put, which is the same rule the meta line itself obeys and what
keeps `marju@gmail.com` out of the context box (see "Contexts").

**Only that line is read as notation, and the rest of the text never is.** A
body arrives from wherever the capture came from and was not written to be read:
a link to a mail carries a `#`, the address it came from carries an `@`, and a
note copied off a reminder can carry either. Reading only the first line means a
body cannot reach the meta line at all, rather than being kept out of it by the
remembered lists happening not to hold what it says (see "Contexts") - which is
the difference between a rule and a piece of luck.

**The rest of the text goes where that branch keeps material**, and each of
them has somewhere real to put it:
- **Task and Action**: the description, which is already where a link, a
  reference or anything else worth having to hand while doing it belongs (see
  "Action"). One entry and not two, because the two branches write the same
  item on the same form
- **Project**: the description of the first action, which is the box open on the
  form under "Next action", and never the definition of done. A project has no
  description of its own on purpose, and material a project needs belongs to
  whichever of its actions needs it (see "Deliberate omissions") - which is
  where a promoted action's description lands too, so the two ways a project is
  written start from the same seed (see "Reshaping items"). The DOD stays empty
  and stays required: it is the one sentence the form exists to force out of
  you, and pre-filling it would let a captured body satisfy the check that makes
  a project a project, leaving a definition of done that defines nothing and is
  read at every review from then on
- **Someday/Maybe**: the text, all of it, into the one box the form has. An
  unclarified idea is a single free-form field and its tags, so there is nothing
  to split the capture into and nothing gained by splitting it
- **Reference material**: the same, into the same shape of box, for the same
  reason - and here the body is usually the part worth keeping. A mail capture's
  link and a reminder's note are exactly the material being filed, so a branch
  that read only the first line would keep the label and drop the thing

Nothing is decided by this. It fills in a form that is still answered by hand,
and a line the notation cannot account for - two contexts, an unreadable date -
is left alone entirely rather than half moved: what was dropped would be
invisible, and this is the one moment the item is being looked at deliberately.

**Task can also be answered without its form**, and that is the one place the
reading above is taken as final. Most captures that turn out to be tasks were
written as the task already - the wording is the title, the context is on the
line - and for those the form is a screen opened in order to be accepted
unchanged. So Task has a second press that files the capture as exactly the
task the form would have opened on: the first line read as notation, the words
left over as the title, the body as the description, standalone, and
`becameNextActionAt` stamped as it is for any task.
- **it is the same answer and not an eighth one.** What is created is what the
  form creates when nothing on it is touched, by the same reading, so the two
  presses cannot come to file the same capture differently. They differ only in
  whether the form was looked at
- **it is offered for Task and for nothing else.** An action still needs its
  project chosen and a project its definition of done, and neither can be read
  off a capture; someday/maybe and reference material are filed with an area
  that is usually not on the line yet. Task is the one branch whose form asks
  for nothing the capture does not already hold
- **what the form would have refused is not filed.** A line that is all
  notation leaves no title, and a meta line the form would send back is sent
  back here too: the form opens instead, filled in and saying why, because that
  is the only screen where the reason can be answered. Skipping the form skips
  looking at it, never the rules it enforces
- **a title an open task already has is asked about here too**, on the form,
  exactly as the form's own Create asks it (see "A task already open under the
  same title"). It is not a refusal but it is the same reasoning: the question
  is the one thing the form would have stopped to say, and a press that skips
  the form must not also skip that
- **the verb is still asked for and still not required**, so a capture that does
  not open with one is filed and marked exactly as the form would have marked
  it (see "Verbs")
- **it is a decision like any other on this screen**, recorded the same way and
  taken back the same way (see "Undo"). What it gives up is the one deliberate
  look at the fields, and that is the trade being chosen: the press exists for
  the capture that was already read on the question and found right

**Delete and the two-minute rule ignore it**, and there is nothing to fix
there: those two create no object, so the line has nowhere to be read into. The
item leaves exactly as it was captured, notation and body and all, and that is
what the audit entry keeps. Reference material used to be the third of them, and
stopped being when it started keeping what it was given.

- **Delete**: the item is deleted. Recorded in the audit log.
- **Reference material**: the item is not actionable, but is worth keeping - a
  manual, an account number, an article to come back to. It becomes a
  **reference item** and is written the way material is written: the text, all
  of it, and the area of responsibility it is about (see "Reference item"). It
  is kept in the app and read in its own view (see "Reference"). The branch used
  to be a single press that sent the material out of the app and kept nothing of
  it, which made the answer "worth keeping" the one answer here that lost what
  it was given - and made the branch, in practice, a politer Delete.
- **Task**: it is done in a single step, and that step stands on its own. The
  item is converted into a **standalone** action and is written in the form an
  action is written in - the title starts with a verb and is self-descriptive;
  context and other optional fields may be filled in. The verb is asked for and
  not required: a title that does not open with one is marked and saved anyway
  (see "Verbs"). `becameNextActionAt` is stamped immediately - deciding it is
  worth doing is exactly what makes it a next action - and it appears in Tasks.
- **Action**: it is done in a single step, and that step belongs to a plan
  already under way. **Which plan is asked first**, on a screen of its own, and
  the same form then opens with the project answered. The action is created
  under that project, following the same default as adding an action from the
  project itself: it joins the end of the plan, and becomes the project's next
  action only if that project had none - filing a step into a stalled project is
  exactly what resolves the stall. Making it the next action of a project that
  already has one is a separate press, on the project's page, because it is a
  separate decision (see "Project"). Whether it waits on one of that project's
  other actions is settled afterwards, on its own page (see "Editing items").
  - **the picker offers the active projects, and nothing else.** A stalled or
    snoozed project is a valid target: filing a next action into a stalled
    project is exactly what resolves the stall, and a project's snooze is about
    not being bugged, not about being closed to new next actions. A completed
    project is not - it is finished, and reopening one is not a decision to be
    made in passing while emptying the inbox.
  - a project is **chosen, never typed**. Text that matches nothing is a typo
    far more often than it is an intention, and a typo that silently becomes a
    second project is the one mistake here that is expensive to undo - the
    action is filed somewhere real, so nothing looks wrong until the outcome is
    being tracked in two places.
  - **a project that does not exist yet can be named here**, as an explicit
    choice on the same screen rather than as what an unmatched name means. It
    is created with this action as its first and therefore its next action, so
    a definition of done is required exactly as it is in the Project branch.
    Without this, a step whose outcome you have not started tracking has no
    correct answer here: it would go in standalone and the outcome it belongs
    to would go unrecorded, which is the thing projects exist to prevent.
    Neither the project nor the action exists until the action is saved - both
    are written at once, so an abandoned form leaves nothing behind.

  **Task and Action are two answers to "what is it?" and not one answer with a
  field on it.** They were one branch, called Task, with a project box inside
  the form and `<standalone>` as its default. What was wrong with that is what
  the branch list is *for*: this screen asks one question and the answers are
  the shapes a captured thing can turn out to have, and "a step of a plan
  already under way" is a different shape from "a small thing I will just do".
  The old arrangement asked the second question after the first had been
  answered, in a control most presses walked straight past - so the commonest
  way to file something into a project was to notice a box that looked
  already filled in. Two branches put both answers where the answers are, and
  the one that asks a second question asks it before anything is written rather
  than after.

  It also makes the nouns line up. A standalone action is a **task** everywhere
  it is afterwards read - the view it lands in, the navigation entry, the word
  this file uses for it (see "Tasks", "Standalone actions") - and one inside a
  project is an **action**. The item type is the same either way; what differs
  is where it lives, and that is exactly what the two branches differ by. The
  match list beside the question already said the two words (see "Matches while
  processing"), and now the answers do too.

  **Neither form asks where the action lives.** It has been answered - by which
  button was pressed, and then by the picker - so the Action form's Project box
  shows the answer and cannot be changed, which is what an action's own page has
  always done. Moving an action between projects afterwards is what Detach and
  Attach are for (see "Reshaping items"). The Task form shows nothing there at
  all: its answer is "no project", and a box reading a word for none is a field
  restating the branch that was pressed (see "Editing items").

  Two further things are settled on both forms, and neither is a branch of its
  own:
  - **who does it.** By default it is yours. Saying that someone else does it
    sets "assigned to", which is what puts the action in the "Waiting for" view;
    `becameNextActionAt` is stamped either way, and for a delegated action it is
    the delegation date. This is a property of the action, not a different
    answer to "what is it?" - the object created is the same one, holding the
    same title, the same context, the same home. An answer that differs from
    another by one field is that field.
  - **when it can be started.** A snooze names a date, and inside a project it
    may name the action this one comes after - which is a claim about the order
    of a plan, and so is only ever a question the Action branch's form could
    ask (see "Standalone actions").
- **Two minute rule**: if it can be completed in under two minutes, it is done
  right now and marked as completed in the audit log, without being turned into
  a "proper" action first.
- **Project**: more than one action is needed. Requires:
  - a title that is a reference to the outcome, not a description of what to do
    (validated)
  - a DOD
  - at least one action. The first is written in boxes open on the form, under
    "Next action", because it is the one a project cannot be without; the rest
    are added one at a time under "More actions", each written in the same form
    an action is written in anywhere else (see "Writing a project"), and the
    list can be reordered and pruned before the project is made - what is being
    decided here is the shape of the plan, and a plan is not written in the
    order it occurs to you. The first of them is the project's next action,
    being the first of the plan, and none can be written waiting on another:
    there are no actions to name until the project exists, so the ordering
    inside the plan is written a moment later (see "Writing a project").
    Delegation is carried by each action's own meta line, because a delegated
    action belongs to a project exactly as validly as one you will do yourself
- **Someday/Maybe**: worth looking at some time, but not now. The item becomes a
  someday/maybe item, still unclarified, and the answer is written on a form of
  its own: the **text**, which may be reworded to formulate the idea more
  clearly, and the **tags** that say which areas of responsibility it belongs
  to. It is the same form the item is edited on afterwards, so nothing asked
  here is asked in a shape it has nowhere else (see "Editing items").
  - **filing it was one click before, and the tags are what changed that.** The
    old rule was that answering "what is it?" is the decision being asked for
    and that wording an idea better is a separate act, done later on the item
    itself - which was right about the wording and wrong about the area, because
    an idea filed without one is an idea the monthly walk can neither group nor
    narrow, and the tag is not extra thinking: it is the thinking that just
    produced this answer. It is therefore asked for once, at the moment it is
    cheapest, and never asked for again
  - **neither field is required.** An idea with no area yet is filed with no
    tags, exactly as it was before, and the form costs one `Enter` in that case.
    What the step buys is the chance to say it while you are still holding the
    thought - not an obligation to have one

**A completion request is not asked what it is.** A captured line reporting an
item finished somewhere else (see "Completion requests") is not a thing to do,
to file or to throw away: it is a claim about an item that already exists, and
none of the seven answers above fits it. The item is looked up by the identity the
request carries, and what is asked instead is whether the claim is true.

- **the item is there and open**: the screen shows what the request says - what
  the item was called, and when it was finished elsewhere - and the answer is to
  complete it or to delete the request. Completing is the ordinary completion
  with everything that hangs off it (see "Completing a next action"), stamped
  with the time the request carries (see "Completion")
- **deleting the request throws it away and touches nothing else.** The item
  stays open exactly as it was, because that is what the answer said. Nothing is
  recorded about having been asked: "not done" is a state and not a decision, so
  the program that reported it may well find the item still open and say so
  again - which is correct, and is how a tick given by accident undoes itself
- **the item is gone, or was completed here already**: the screen says which,
  and the only answer is to delete the request. There is nothing left to
  confirm, and the request has already done the one useful thing it could by
  saying that the two sides disagreed. An item promoted into a project is gone
  in this sense - the identity the request holds was the action's, and the
  project is not that item (see "Reshaping items")
- **an item created after the work was finished is not that item**, whatever
  identity the request carries, and the request is answered as one about
  something gone. An identity is only unique among the items that exist: one
  given back when an item is deleted or promoted can be handed out again to the
  next item created, and a request that outlived its item would otherwise be
  answered against whatever took its place. What rules that out is the request's
  own time - the item it is about existed before the work on it was finished
  (see implementation.md, "A completion request asks one question")
- **it is one item in the inbox and takes part in the run like any other**,
  oldest first, and it can be picked out and processed alone. The inbox is
  emptied whole, and a kind of item that could only be dealt with somewhere else
  would be a second place where the inbox gets emptied

The process ends when the inbox is empty. The inbox should be emptied regularly,
and always as part of the weekly review.

Oldest first is the default way through, and the reason is that it removes a
decision: the mode exists to make deciding cheap, and choosing what to decide
about next is a decision like any other. It is not a lock. A single item may be
picked out of the inbox and processed on its own, ahead of the queue.

That escape hatch is deliberate, and it is not the name filter the "Inbox" view
rejects (see "Filtering by name"). A filter hides items, and what it hides is
what you did not want to look at; picking one item hides nothing - the rest of
the inbox is still in front of you, still oldest first, and still has to be
emptied. What it exists for is the case where holding the queue would do harm:
something has arrived that has to be decided now, and working down to it means
making every decision before it in a hurry. A rushed decision about the wrong
thing is worse than one item taken out of order, and the whole point of the mode
is that each decision gets made properly, once.

Both are reachable directly and neither is hidden behind the other, but the app
says which is which - the interface offers the run first and processing one
picked item second, so the default reads as the default (see implementation.md,
"Processing from the Inbox").

The screen can also be left at any point, on any item, without answering the
question. Nothing is written when it is and the item stays exactly as it was,
because leaving is not an answer - it is declining to give one yet. This is the
same reasoning as processing out of order, and it is worth stating in its own
right: the mode exists to get each decision made **properly**, and an answer
forced out of someone who does not have one yet is a wrong answer, not a decided
item. An item sat with and left alone is in a better state than one filed
hastily into the wrong branch, because the hasty one is now out of the inbox and
out of sight, and nothing will bring it back for a second look.

Neither escape hatch weakens the rule that the inbox must be emptied. That rule
is kept by the person and not by the software - see "The protocol is followed,
not enforced" - and what the app owes it is a state that cannot be misread and a
cheap way to act, which is the loud inbox, the count on the nav, and the review
step that asks.

#### Matches while processing
An item put on the processing screen is compared with everything the app already
holds, and what it looks like is shown beside it: the actions and projects whose
titles say much the same thing, still open or long finished.

**This is not the duplicate collapse capture does, and the two are not in each
other's way.** That one compares the whole text exactly, against the open inbox
only, and drops what it finds - it has to be certain, because nothing is shown
and nobody is asked (see "Duplicate captures"). This one looks at everything
ever committed to, decides nothing, and speaks. A rule that acts by itself must
be exact; a rule that only speaks can afford to be generous, because the person
is already reading the screen when it does.

**The moment is the point.** A chore captured three weeks after the last one was
processed arrives as something genuinely new: the inbox it would have collapsed
into is long empty. The one moment the repeat can be noticed is the one moment
the item is being looked at deliberately, which is exactly the moment the
question "what is it?" is asked. Anywhere else it would be a search you would
have to think to run, and the whole value here is that nobody thought to run it.

- **the first line is compared, stripped of its notation.** `Book the tyre
  change @garage #car #short` is compared as *Book the tyre change*, against
  titles - the same first-line-only rule the branch forms read notation by, for
  the same reason: a body arrives from wherever the capture came from and was
  never written to identify anything (see "Inbox item")
- **what is compared against is every action and every project**, open and
  completed, and an action is matched whether it stands alone or sits under a
  project. The "Archive" leaves a finished step inside a finished project
  unlisted, because a step is not a commitment; here it is listed and says whose
  step it was, because the question is "have I written this before" and a step
  is something that was written
- **a row says what the thing is, in the word it would be found under** - `task`
  for a standalone action, `action` for one inside a project, `project` for a
  project. The list is read to answer "have I written this before", and an
  answer given in a word that appears nowhere else is one you have to translate
  before you can use it: a row saying `action` about something that lives in
  "Tasks" sends you to look for it where it is not. The three words are also
  exactly the three branches below that make one (see "Inbox Zero"), so the
  badge on a row is the answer a copy of it opens - the branch and the row are
  the two halves of one screen, and they say the same word
- **the open ones and the finished ones are two different answers, so they are
  shown apart.** An open match is a warning: the loop is already on a list and
  this capture is probably the same loop arriving twice, which is answered by
  one of the seven branches - usually Delete. A finished match is an offer: the
  thing came back, and what it was last time is worth having (see "Copying a
  finished one")
- **an open match is shown and cannot be copied.** Copying something already
  open would write exactly the duplicate this list exists to point out
- **nine of each, and the list says when there are more.** Nine because that is
  how many digits there are to press them with; a list that quietly showed some
  of what it found would read as all of it, which is the one thing a view may
  never do (see "Views")
- **nothing is marked in the inbox and nothing is counted on the way in.** The
  inbox is emptied whole and every item is opened, so knowing before you look
  buys nothing - the same argument that leaves a capture with a body unmarked
  and a completion request unmarked (see "Inbox item")
- **it changes none of the seven answers.** The list is something to have read
  before giving one, and giving one is unchanged. Nothing is decided by it, in
  the same sense that reading a captured line as notation decides nothing. The
  one place an open match does stop a press is a separate and narrower rule,
  exact rather than generous, and it is not this list's (see "A task already
  open under the same title")

#### What counts as a match
There is no single honest answer to what "much the same thing" means, so it is a
setting with two, and the question can be turned off entirely (see
implementation.md, "Settings file"):

- **a share of the words.** Both titles are cut into words, case and punctuation
  ignored, and they match when enough of the shorter title's words appear in the
  longer one. The shorter title is what is measured, so `Call dentist` finds
  `Call the dentist about the crown` - the commonest real repeat there is, one
  line written short once and long another time. The threshold is a number in
  the file; the default asks for every word of a title of three words or fewer,
  and lets a longer one differ by an article
- **a share of the characters.** The two titles are compared as the character
  pairs they are made of. This is the rule that sees a typo - `Renew passpport`
  against `Renew passport` - and a rewording that shares no whole word. It is
  also the rule that misses the short capture against the long title, which the
  other one is best at
- the two are wrong in different directions and only use can settle which is
  worse, which is exactly what this app's settings file is for. It is not a rule
  in this file because it is not a claim about what the app *means* - it is a
  claim about which mistake is cheaper to live with, and that is a fact about a
  person
- **neither is fuzzy in the sense "Duplicate captures" rejects.** That rule
  refuses fuzziness because it drops things unseen; here both titles are on the
  screen together, so why something matched is visible rather than argued about

#### Copying a finished one
Each finished match is numbered, and its number copies it: the branch's ordinary
form opens, of the same kind as the item copied, filled in from it.

What this answers is the case the inbox is worst at. Something came back - the
rent, the tyres, the annual declaration - and the answer is not "decide what
this is" but "this again". Everything that made it answerable last time is
already written down, and without this the only way to get it back is to
remember it, which is the thing the app exists not to require.

- **it copies what describes the work, not the occasion it was done on.** The
  context, the size, whether it needs quiet, and the areas it belongs to are all
  still true. The due date and the snooze were dates in a month that has passed,
  `#today` was one morning's pick, and who it was delegated to is answered by
  the form being filled in now - it is one of the things that form settles, and
  a copy is not a reason to stop settling it (see "Inbox Zero")
- **it does not copy where the action lived.** The branch the digit opens is
  the word the row is badged with, so a finished task comes back as a task and
  a finished action comes back through the picker, which asks which plan this
  one belongs to now. It is never filed into the project it came out of without
  being asked: that project is finished too, and a completed project is not a
  valid home for anything (see "Inbox Zero")
- **a copied project brings its actions and its definition of done.** The plan
  is the thing being copied, and a project without its steps is a title. The DOD
  is the one field no other route to this form may pre-fill, and the exception
  holds for exactly one reason: this sentence is not prose that happened to be
  in a capture, it is the definition of done you wrote for this outcome and then
  met. It is still a box on a form and still edited by hand
- **the completed steps come with it.** What a finished plan turned out to be is
  most of what makes it worth copying, and a project is created here with the
  first of its actions as the next one, exactly as the Project branch always
  creates one
- **what the capture itself carried is not lost.** Its body goes under the
  copied description rather than instead of it: both were written about this
  job, and dropping either would drop it invisibly, which is the failure the
  notation reading is careful about too
- **nothing exists until the form is submitted**, and the submit is an ordinary
  answer to "what is it?" - the item leaves the inbox and the audit entry is the
  one that branch always writes. A copy is not an eighth answer; it is one of
  the seven, arriving with the words already in it
- **the finished item is not touched.** It stays completed, in the "Archive",
  exactly as it was - what came back is a new commitment, and the old one is
  still a thing that was finished (see "A completed item is frozen")

#### A task already open under the same title
Create on the Task form asks before it writes a task whose title an open task
already has. The first press comes back as the form, untouched, with the open
ones listed above it and the button reading "Create anyway"; the second press
writes it.

The list above is shown and read past, and a daily chore proved that is not
enough. A schedule's capture collapses only into the open inbox (see "Duplicate
captures"), so once one occurrence has been filed as a task the next arrives as
new, and on an evening when the first is still undone it is easy to file that
one as well - the same Create pressed on the same screen as every other night.
The result is two identical tasks on one list, found days later and deleted by
hand, and it had happened four times before anything was done about it. The
mistake is made at the press, so the press is where it is caught.

- **it asks, it does not refuse.** Two open tasks of one name can be meant - the
  same call to make twice, a chore split across two days - and an app that knew
  better than you would be wrong about exactly those. A second press is cheap
  enough to cost nothing when the duplicate is meant, and a deliberate enough
  act to be noticed when it is not
- **the title is compared exactly, up to case and spacing.** This rule stands
  between you and a key, and a rule that stops a press must be one whose answer
  is obvious at a glance - the reasoning "Duplicate captures" is exact by. The
  generous comparison is the match list's, which only speaks (see "What counts
  as a match"), and it is not this rule's. Case and runs of spaces are folded
  because nobody means two different chores by them
- **it is independent of the match setting.** Turning the match list off says
  you do not want near-misses shown; it does not say you want to file the same
  task twice without noticing, and that mistake is the same whichever list is
  on
- **only open tasks count.** A finished one is history, and filing it again is
  what "Copying a finished one" is for. An action of the same name inside a
  project is a step of that project, and the match list already shows it; the
  rule is about the one list where the duplicate was being made
- **the answer belongs to the title it was given for.** Edit the title after
  being asked and Create asks again about the new one, because "yes, a second
  one" was said about a name that is no longer on the form
- **it is the Task branch's and no other's.** The schedule keeps firing as it
  always did - it is deliberately dumb, see "Schedule" - and the inbox keeps
  collapsing only into itself. What changed is the one moment a capture becomes
  a commitment, which is the moment the duplicate is made

### Doing one action
Every list in this app is a list of things not yet done, and reading one is
deciding. Doing is the opposite of deciding, and the screen that is right for
choosing is wrong for working: with an action selected in any view that shows
actions, one key puts that action alone on the screen, large, and takes
everything else off it - the other items, the counts, the filters, the badges on
its own row.

- **it is a view, and it opens in zen mode.** It was first built as a mode: a
  box put on top of the view you were in, holding nothing that was not already
  in the row, with a pair of settings of its own for how much of the app's
  furniture went with it. Zen mode is that idea generalised (see "Panels"), and
  once every view can be stripped there is nothing left for a mode to be. So
  doing is a place you go: it has a name, it can be come back to, and what makes
  it bare is the setting that names it - the same setting any other screen can
  be named in
- **what it shows is the title and nothing else.** Not the project, not the
  context, not the due date: those are what you needed in order to pick this
  action, and this screen is for after the picking. An action whose title does
  not say what to do is an action that was written badly (see "Writing an
  action"), and hiding that is not a kindness
- **two keys are its own**: **done**, which completes the action exactly as
  completing it from the list does - the project check included, see "Completing
  a next action" - and **back**, which leaves it. Completing also leaves, since
  the thing being done is finished. A third key of its own would be a decision,
  and the point of the screen is that there are none left to make on it
- **the app's own keys keep working.** Capture, the view jumps, the help panel,
  the panels themselves: a screen is not entitled to take the app away, and a
  mode that swallowed every other key was doing exactly that. There is nothing
  here to protect - nothing is being typed and nothing is half-written - so the
  keys that work everywhere work here too
- **leaving goes back to the view it was opened from, with the same row still
  selected.** You did go somewhere, so the app has to put you back; the row you
  were on is where you were, and a screen for doing one thing should not cost
  you your place in the list of the others
- **it is offered on an action and only while the action is open.** Not on an
  inbox item, which has not been decided about yet; not on a someday/maybe item,
  which is not committed to; not on something already completed, which has
  nothing left to do
- **a timer is offered, off by default, and it is never written down.** Switched
  on, it counts the minutes since this action went on the screen - `07`, and
  `1:04` once an hour has gone. It is for one thing only: a feel for how long
  work actually takes, built up by noticing rather than by measuring. Nothing
  reads it, nothing stores it, no item carries it and no view reports it, so
  leaving the screen loses it and coming back starts it at `00` again. That is
  deliberate. A number that was kept would become a record of how long you took,
  and an action would arrive with an expectation attached - an estimate to beat,
  then a target, then a reason to feel late about work that was never promised
  for a time. This app does not do that to next actions (see "#today"), and a
  stopwatch is the shortest route back to it
- **the setting is where the timer starts, not where it stays.** The same key
  that shows and hides the ages on a list shows and hides it here, because it is
  the same question asked twice - *am I being told the time right now* - and one
  answer to it should not need two keys. There are no ages on this screen, so
  the key has exactly one meaning wherever it is pressed. What the key decides
  is not written down either: it holds for as long as the app is open and the
  settings file is the first word again after that. How the number is written is
  a setting too, since minutes, `H:MM` and plain elapsed minutes are different
  answers to what you are trying to notice

### Completing a next action
Completing a next action is the moment with the most context about what comes
next, so the project is checked right there:

- there are still open actions, and the project has a next action again -
  nothing is asked, the completion is accepted silently. The ▶ moves to the
  next workable action in the plan's order, which is what makes working a project down a run of one key
  rather than a decision per step (see "Project")
- there are still open actions, but every one of them is snoozed - nothing is
  asked either. The project is waiting on a date or on a sibling, which is not
  something to decide now, and it is not stalled. No row of its plan wears the
  ▶ until the first of them wakes up
- there are no open actions left - ask whether to complete the project, showing
  the DOD for reference, or to create a next action
- in that last case, doing nothing is always allowed. If there is no time or
  energy to decide right now, nothing is forced and the project immediately
  becomes stalled

**The ask is the project's own page, opened.** Both questions above are the same
question - *this project has no next action; now what* - and every answer to it
already lives on that page: the DOD in its box, an empty plan with the mark on
its heading and Add under it, and the project's own Done, which is on the screen exactly
because there is nothing left open (see "Editing items"). Both answers the last
case offers are one gesture there: adding an action creates the next
action, and Done completes the project - the same key that completed the
action that emptied the field. A panel on top of that page asked the question a
second time in prose and offered a second copy of the controls underneath it,
which is two of everything and one more thing to keep true. So the check does
not put up a question; it takes you to where the answer is given. Nothing about
the page changes because you arrived this way - a screen that read differently
depending on the last key pressed would be a second screen to maintain, and the
next visit would be missing whatever the first one said.

Completing a standalone action asks nothing. There is no project to check and
nothing to leave stalled - it is simply done.

### Weekly review
The ritual that keeps the views trustworthy. Without it they silently go out of
date, and a view that is not trusted to be complete is a view that stops being
used. Everything else in this document is bookkeeping in service of this
process.

The review is guided, and runs in a fixed order. The steps are numbered from
one, and a step is numbered once: the number is the step's place in the order
and is also how the step is reached from the review screen (keys.md, "The
review's digits"). Gather is first because it is what makes the inbox worth
emptying, not because it is a step zero standing outside the count - a list that
numbered its first line 0 and its lines 1 had two numberings on every line, and
neither of them answered "which one do I press".

1. **Gather** - collect everything from the other places captures land in
   (calendar - past days as well as the weeks ahead - messengers, mail, ...)
   into the inbox, so that the inbox really does hold all open loops. Looking
   ahead in the calendar is what triggers preparation actions, and is also the
   moment to check that due dates in the app and the external calendar still
   agree, since that sync is manual. It is the one step with no screen of its
   own: the work is in the calendar and the mail, and the app has nothing to
   show for it but the inbox filling up.
2. **Get clear** - run Inbox Zero until the inbox is empty. Non-negotiable.
3. **Waiting for** - walk the "Waiting for" view. Anything stale is chased, or
   gets a due date / `snoozeUntil`.
4. **Projects** - for each active project: is the DOD still what you want, and
   does it have a next action? This is where stalled projects, and projects left
   without a DOD, are fixed. Snoozed projects are walked too - the snooze date
   is one of the things being asked about.
5. **Next actions** - still valid, still a real physical next action? An action
   that has been available for weeks without moving usually means the action is
   phrased wrong, not that you are lazy. Standalone actions are covered here,
   since every one of them is a next action.

   **This step walks every open action of yours, not only the ones the views
   show.** It is the pool the "Next actions" view is the workable part of: the
   snoozed ones, because a snooze date is a claim about the future and this is
   the only place a wrong one is caught, and the ones sitting further down a plan
   behind the step their project points at, because those are in no view that is
   worked from and this is therefore the only place their wording is ever read
   again. One-per-project is safe because of this step; without it, the rest of
   every plan would be somewhere things rot quietly (see "Project").
6. **Someday/Maybe** - is this still worth keeping, and is it still about what
   it says? An idea that has become live, and one that is dead, leave the same
   way: back to the inbox, to be answered there. This step runs on its own,
   longer cadence - see below.
7. **Scheduler** - walk the schedules: is this still wanted, and is the rule
   still right? A schedule set eight months ago goes on firing whether or not
   the reason for it still exists, and this is the only place that can be
   noticed before it lands in the inbox again.

The review is resumable. It can be interrupted at any point and continued later,
and does not have to be finished in one sitting.

Progress is tracked by the per-item `lastReviewedAt`, stamped as each item is
walked through and prefilled with the creation date when the item is created.
There is no global "last weekly review" record: an item whose `lastReviewedAt`
is older than its review period is simply outstanding, and that is also how the
app shows that a review is due. A freshly created item is by construction not
outstanding - it was consciously looked at when it was made.

**A step shows everything it is about, walked or not, and each item carries a
mark saying which it is.** The step used to list only what was outstanding, so
walking an item made it vanish: the list you were standing in rearranged itself
under you at every item, and an item marked by mistake was gone with no way back
to it. Keeping the walked ones in place means the walk reads as a walk - what is
left is what has no mark - and it is what lets the mark come off again.

**The mark can be taken off, and taking it off puts back the date the item
had.** It is a claim about what you actually looked at, and a claim you cannot
withdraw is one you stop trusting: a press that landed on the wrong line would
otherwise hide that item until its period ran out again, which is exactly the
silent staleness the review exists to prevent. Unmarking is not "review it again
later" - it is "I did not walk this", so the item goes back to being as
outstanding as it was.

**An action whose title does not open with a verb says so on its row here, and
nowhere else in the app** (see "Verbs"). This is the one list that remarks on a
title, and the reason is the step it belongs to: "still a real physical next
action?" is already being asked of every line, and a title that was never
phrased as a thing to do is the commonest form of the answer being no - step 5
says as much in its own words. It belongs on actions only, so it appears in
"Waiting for" and "Next actions" and not in the steps that walk projects, ideas
or schedules. Everywhere else the same title stands unremarked on: the other
views are worked *from*, and a flag repeated down a column you are picking your
next move out of is a flag you stop seeing.

The review period is a week for everything except someday/maybe items, which get
a month by default (a setting - one number, in days). A parked idea does not
change from week to week, and being asked every single review about a list that
mostly answers "still parked" is the kind of chore that gets the whole review
skipped - which would cost the views their trustworthiness, the one thing the
review exists to protect. Snoozing does not stretch the period for the items
that have one: a snoozed project or action is still walked when its period runs
out, because its snooze date is one of the claims being reviewed.

### Editing items
Every item stays editable for as long as it is open, and every edit is recorded
in the audit log (see "Audit entry"). Nothing in the app is written once - and
nothing is written twice after it is finished, either: completing an item
freezes it, and the way back to editing is to bring it back (see "A completed
item is frozen").

Editing happens in two places at the desk, and in a third that the desk opens:
a Claude session `q` started on an item may edit what is in its scope (see "A
session can change what it was opened about"). It edits through the same rules
the screens do - the freeze, the validations, the audit entry - because a
second set of rules for the same field would be two answers to what the field
may hold.

**Inline, in the views.** The cheap changes are made where the item is already
shown: renaming an action, toggling a tag, setting a `snoozeUntil` or a due
date. These are the changes noticed while scanning a list, and making them cost
a screen transition is the friction that ends with them not being made at all.

**In the item itself.** Opening a project or an action shows every field it has,
editable, and for a project its whole plan under those fields: add an action,
change one, move one, complete one, delete one (see "Reshaping items" for
detaching). This is where a project is actually worked on. The DOD is prose and
it is the field step 3 of the weekly review asks about, so it needs the room a
list does not have.

**A project's page is its fields and then its plan, as one list.** Every open
action is a row under "Actions", in the plan's order, and the one that is next
wears ▶ where it stands. The next action used to be lifted out of the list into
boxes of its own above it, so that the commonest reason to open a project - what
moves this forward - was answered without opening anything else. It answered
that and cost the plan: the action that mattered most was the one not in its
place, the list under it read as "everything else", and every step forward was
a row swapping places with the boxes. A mark in the list answers the same
question at a glance and leaves the plan the shape you gave it (see "The order
of a plan is yours").

- **any open row can be made the next action, in one press.** `n` on the row,
  and the ▶ moves there; there is only ever one. The list is where the plan is
  read, so it is where the choosing happens. This is also why the mark is here
  and nowhere else: being next is a fact about one project's work, and a press
  in a view that does not show the project would change something you cannot
  see from where you are standing.
- **the mark is not offered on a snoozed row or a completed one**, which is the
  rule rather than a detail of the screen: next is a claim that the action can
  be started now, a snoozed one cannot be yet, and a completed one never will
  be again (see "Time fields").
- **every press on the plan is written at once, and each is a step for undo.**
  Adding, changing, moving, completing, deleting and pointing are all saved the
  moment they are made rather than held for the page's Save. The actions
  already exist, so there is nothing for a Save to wait for, and a plan edited
  in one long unsaved stretch made a single undo step out of an afternoon's
  thinking. The Save left on the page writes the project's own fields - its
  title, its definition of done, its meta line - and nothing else (see "Undo").
- **an action is added and changed in a dialog over the page.** `a` opens it
  blank, and the action it writes goes at the end of the plan; Enter or `o` on a
  row opens it filled in, and it saves that action (keys.md). It is the same
  form an action is written in anywhere else, and the page is not left to use
  it. The row's title still opens the action's own page, which holds what the
  plan does not: detaching it, and bringing a completed one back.
- **the project's tags can be put on the action in one press**, from that
  dialog. A mark beside the dot on its meta line, and it writes the line rather
  than saving anything: what the project is tagged with is very often what its
  actions are tagged with, and retyping `#car` onto every action of the car
  project is the kind of copying a person should not be doing by hand. The
  dialog is written for one project, so it knows whose tags those are. What
  moves is the tags and only the tags - a project's line may also carry a
  snooze, and a snooze on an action means "not workable yet", so bringing one
  down would park the very action being written (see "Time fields"). The same
  mark is on the screens that create a project, over the first action's boxes
  and in the dialog, for the same reason.
  - **it merges, and the same press takes them back off.** The tags are added to
    whatever the line already says and one already there is not written twice,
    so a context or a size the project has no opinion about is never
    overwritten. Pressed again with all of them already there, it removes them -
    one claim said from whichever side you are standing on, which is what the
    pick mark and the review mark already do.
  - **what it copies is what the project's box says now, not what was saved.**
    The tag just typed onto the project is exactly the one wanted on the
    action, and making the project be saved first would be an order of
    operations kept for its own sake.
  - **with nothing on the project's line the mark is dead.** It keeps its place,
    pale, rather than disappearing: the line beside it must not change width as
    tags come and go, and a control that cannot be pressed is never advertised
    as a key.
- **Done on this page means finish what is in front of you.** On a row it
  completes that action. The project's own Done is on the screen only once
  nothing is left open, because a project with open work cannot be completed at
  all - so there is never a choice of two Dones for the same press, and
  completing the last action is what puts the project's Done there. See
  "Completing a next action".
  - **and on the project that is waiting, there is no project Done.** Every
    open action snoozed means the project may not be finished yet, so its Done
    is not offered. A Done that was refused on being pressed would be worse than
    one that is not there (see "Stalled projects").
- **on a project with nothing open the plan is empty, and Add under it is how it
  gets a next action.** A stalled project opens with its Actions heading marked
  and nothing under it but Add; adding an action resolves the stall. Nothing
  forces you to (see "Stalled projects").

**Completed actions are a record, newest first.** They are a list of their own
under the plan, "Completed actions", drawn only once there is one. They are out
of the plan because they are no longer a step in it - a finished action between
two open ones would be read as part of what is left - and they stay on the page
because what has been done is half of judging what to do next. Newest first,
because the last thing finished is the one most likely to be looked for: to
check it, or to open it and bring it back.

**A completed item opens on the same screen with nothing to write in.** The same
fields, the same names, the same order, read rather than written - and one
control, which brings it back. It is the same screen because it is the same item
and there is nothing new to learn about where anything is; it does not offer the
form because there is nothing left to decide (see "A completed item is frozen").

**A someday/maybe item has a page of the same kind**, holding the two fields it
has: the idea and its tags. It is where an idea is reworded, moved to the area
it turns out to belong to, or sent back to the inbox - and it is the same form
the Someday/Maybe branch of Inbox Zero files it on, because an item is written
in one form wherever it is written (see the rule below). It is also the only
screen that acts on an idea: the list it sits in carries no controls at all.

**Adding a further action to a project writes it into the plan, without leaving
the page.** A control under the action list opens the action form - the same
form, with the project already answered. On a project's own page what it
writes is saved when the dialog is confirmed, at the end of the plan; on the two
screens that create a project it is a row in that list, kept there until Create
writes it with everything else, because there is no project yet to save it
into. The control is the same in both, because it is the same act: a plan is
written into wherever the plan is.

It used to be a screen of its own, reached by leaving. That was defensible
while a project's page held nothing you could lose by going - and it stopped
being so the moment the page said out loud that it was holding unsaved work,
because then the control under the list was the one thing on the screen whose
job was to throw it away. It also meant the screens that write a plan wrote
into it differently, which is a difference about whether the project exists yet
and never about what a plan is (see "Writing a project").

On the screens that create a project, this is a control for the actions after
the first: the first is open in boxes there, since a project cannot be made
without one. A project's own page has no such boxes, and Add is how every
action gets into its plan.

A project is reachable this way from everywhere it appears - "Projects", the
"Calendar", the "Archive" - and from any of its actions, wherever that action is
seen.

**One form per kind of item.** An action is written in the same form wherever it
is written - decided out of the inbox, added to a project, or opened from a list -
and so is a project. The same fields in the same order, the same buttons in the
same places. What differs between the screens is only what has already been
answered: deciding an inbox item is where an action's project is *chosen*, and
an action opened from a list shows its project without offering to change it,
because moving an action between projects is Detach and Attach and not an edit
(see "Reshaping items"). A form that looked different in each place would be
four forms to keep true, and the fourth would be the one missing a field.

- **and the project is shown only where it names one.** The field is read and
  never written, so a row whose whole content is the screen it is on is a line
  spent saying nothing. Two of them were exactly that. A task has no project,
  and the row used to read `<standalone>` - a word for "none" sat where a name
  goes, on the one screen whose own trail already says *task*, which is the
  noun that means standalone (see "Tasks"). An action added to a project while
  that project's form is open used to read `<this project>` - a field answering
  a question the screen behind it is the answer to. Both rows are gone, and the
  one case the row exists for is untouched: an action opened from a list, where
  which project it belongs to is the thing about it the screen does not
  otherwise say.

**Leaving without saving is always offered.** Nothing is written until it is
saved, the way out is the same key that leaves any screen, and it costs nothing -
an item sat with and left alone is exactly the state it was in. Saving is
offered only when there is something to save, so a screen that has not been
changed cannot be "saved" into an audit entry that records nothing.

**A screen with unsaved work on it says so, and asks before it is left.** The
saying-so is a mark on the screen itself: from the moment what is in the boxes
differs from what was saved until the moment it does not, the screen is wearing
it. The asking is a question with the two answers there are - keep it or lose
it - and it is put whenever the screen would be left while that mark is up,
however it is being left.

This is the one place the app interrupts, and it is worth being clear that it
does not contradict "The protocol is followed, not enforced". That rule is
about the practice: the app never insists that you process, or review, or
answer a question it has put. Nothing here insists on anything - leaving is one
press away and still leaves, and the work is still discarded if that is what is
wanted. What the question protects is not a rule of GTD but a paragraph you
typed, and losing that to a key pressed on the way somewhere else is not
discipline, it is an accident.

- **dirty is a comparison, not a memory of typing.** A word typed and deleted
  again leaves the screen exactly as it was saved, so the mark goes out and the
  question is not asked. Anything else would have the app claiming there is
  something to keep when there is nothing, which is the fastest way to teach a
  person to press through the question without reading it.
- **a screen that creates is unsaved from the moment it opens.** There is
  nothing behind it to be the same as: everything on it would be lost. So the
  mark is up from the start there, and leaving asks - with the create button as
  the keeping answer, offered only once the screen holds enough to create
  anything.
- **the answer that keeps it goes on to where you were going.** The question
  interrupts a press that was already aimed somewhere, and saving must not
  quietly change the destination - clicking "Today" with unsaved work on a
  project and choosing to keep it lands on "Today", with the project saved.
- **the mark is on the title bar**, which is the one strip that is about the
  screen rather than about anything on it. With the title bar off - which is
  how the screens in the middle of one item open (see "Panels") - it rides the
  edge of the pane instead: a panel being off takes the chrome away and must
  never take a state with it.

**Resolving an item leaves its page.** Completing it or deleting it (see
"Completion") is the change that ends the reason the screen is open: an item is
opened in order to work on it, and once it is resolved there is no work left to
do there. Staying would answer the press with the frozen record of what was just
finished, or - for a deletion - with a page about an item that no longer exists.
So the page goes back where it was opened from: the same place saving goes and
the same place leaving without saving goes, the three differing only in what
they did on the way out. Completing an action inside a project goes wherever
that completion leads, the ask about the project included (see "Completing a
next action").

**Bringing a completed item back does not leave.** It is the opposite act - it
lifts the freeze (see "A completed item is frozen") - and it leaves you standing
on an item that is open and editable again, which is where whatever it was
brought back for happens. Every other change made on the page stays there too:
tagging, snoozing, picking for today. Only the two that resolve an item close
the screen behind them.

Rules:

- **an action added to a project is workable**, and saying otherwise means naming
  what it waits on. It joins the plan available rather than held back, and the
  default is deliberate because the costs are asymmetric: an action wrongly held
  back is one the app will not offer you even when its project's turn comes,
  while a wrongly available one is a candidate for a keystroke that is already a
  choice. So holding one back is the deliberate act, and it is the one that has
  to be performed. What makes it safe is that it cannot be performed vaguely: it
  names a date or a sibling, either of which the app can watch and wake it on
  (see "Time fields")
- **and it is not made the next action of a project that already has one.**
  Which step is on you now is a decision, and a step written down while planning
  is not a claim to have made it - an action added to the end of a plan taking
  the front of it would quietly change what the app says you should be doing
  because you thought of something. A project with *no* next action is the
  exception, and the only one: there the new action takes the field, because an
  empty field asking to be filled is precisely what was just answered (see
  "Project")
- **removing an obsolete action is deleting it**, which is how any action that
  is not completed gets resolved (see "Completion"). It is audited and
  recoverable. Deleting the last open action of a project is allowed, and leaves
  the project stalled and shouting about it
- **editing does not stamp `lastReviewedAt`.** A review is the deliberate act of
  walking an item and asking whether it is still what you want, and fixing a
  typo is not that - neither is editing the DOD. If an edit counted as a review,
  the outstanding list, which is how the app knows a review is due, could be
  silenced by cosmetic changes. It is the one thing that has to stay trustworthy
- **the validations are the ones from the Project branch of Inbox Zero** (see
  "Inbox Zero"), with one asymmetry: the title is still required and still has
  to be a reference to the outcome, but an existing project may be left without
  a DOD and without any action. Neither is prevented, both are marked loudly
  instead - no DOD is an error state, and nothing open at all is stalled.
  Requiring them at creation is not the same demand: Inbox Zero is the act of
  deciding what a thing is, and that is the moment those answers are cheapest
  and most honest

### Reshaping items
Nothing is ever retyped. When an item turns out to be the wrong shape it is
converted, carrying over everything it already has.

**Detach** - an action leaves its project and becomes standalone, so it appears
in Tasks from then on. Used when the action turns out not to belong to the scope
of the project after all, and when closing a project that still has open
actions. It keeps its title, context, duration, tags, description and dates -
with one exception: a snooze naming a sibling is an ordering inside the plan it
is leaving, so it is cleared, in both directions. What the detached action
waited on is no longer its sibling, and neither is it to whatever was waiting on
it. A date snooze is untouched, being a claim about the calendar rather than
about the project. Nothing leaves a project into limbo.

**Attach** - the mirror of Detach: a standalone action joins an existing active
project, picked the same way the Action branch of Inbox Zero picks one
(see "Inbox Zero"). It keeps its title, context, duration, tags, description and
dates unchanged, including `becameNextActionAt` - the clock counts how long the
work has been waiting, and joining a plan does not change that. What does change
is that it is now in a plan and a plan has a front: an action that was its own
next action becomes the project's next one only if that project had none, and
otherwise joins the end of the plan behind the step already chosen (see
"Project"). Used when an action was filed standalone and later turns out to
belong to a project - either because it was captured before the project existed,
or because it should have been filed under it from the start.

**Promote** - a standalone action becomes a project, because it turns out to
need more than one step. Promotion runs the same Project branch as Inbox Zero,
and is therefore subject to the same validations, with the fields prefilled from
the action:
- the project title is prefilled from the action title, and has to be edited
  into a reference to the outcome rather than a description of what to do
- tags carry over to the project, on its meta line; everything else the action
  carried is left behind with it, since a context or a size describes doing
  something and a project is not something you do (see "Writing a project"). The
  description carries over to the first action, since a project has no
  description of its own (see "Deliberate omissions")
- a DOD is required
- at least one action is required, the first of which becomes the next action

An action that belongs to a project and should become a project of its own is
first detached, then promoted.

**Back to the inbox** - a someday/maybe item becomes an inbox item again. It is
the only way out of the someday/maybe list, and it covers both reasons for
leaving: the idea has become live - the money is there, the boat is finally for
sale - or it has died and should be trashed. Either way the answer is a
decision, decisions are made in Inbox Zero, and the inbox is the one list that
has to be emptied, so an idea put there gets answered rather than settling back
among the parked ones.

**The tags go with it, written into the text**: "Restore the bicycle #hobby". An
inbox item has no tags of its own (see "Someday/maybe item"), and dropping them
would make the trip back cost something - you would arrive at the processing
screen having lost a decision already made about this idea, and be asked to make
it again. Written into the line they are still there to read, and still there to
retype into the meta line of whatever the item becomes.

A text that is already sitting in the inbox collapses into the item that is
there, by the rule every other way in obeys (see "Duplicate captures") - the
idea is in the inbox either way, which is what was asked for.

**A reference item has no trip back, and the silence is deliberate.** Nothing
about it is the wrong shape: it was filed as material and it is still material,
and the case that looks like reshaping - "this turns out to need doing" - is a
new commitment rather than this item converted. What changed is what you know,
not what the item is, so it is captured as the action it now is and the material
stays where material lives (see "Reference item").

### Undo
The last thing done can be taken back, and the one before it, and so on. A
deleted item is there again, a completed one is open again, a saved one says
what it said before the save. This is for the slip - the key pressed on the
wrong row, the Save that should not have been - and it exists because the audit
log, which is where a slip was recovered from until now, recovers a text and not
an item: recapturing a deleted action gives back its words and loses its
project, its tags, its dates and its place in a plan.

- **a step is one thing done at the keyboard, whole.** One press is one step
  however much it wrote: the Create on a screen that makes a project writes the
  project and every action of its plan, and they go back together; a drag on a
  project's plan writes the place of every row it passed, and they go back
  together too. Half of
  a press taken back would be a state nobody ever put the app in
- **what counts as a thing done is what the audit log recorded.** A step is a
  press that wrote an entry there, so the two agree about what happened and the
  question below has words to ask with. It follows that picking an item for
  today is not a step, since that is never audited (see "#today"): it is a mark
  with its own key to take it off, and a walk back through this morning's picks
  to reach yesterday's mistake would be the undo getting in its own way. Neither
  is anything about how the screen is set - a filter, a panel, a bookmark - none
  of which is something done to an item
- **only what was done here.** A capture that arrived from outside - a mail, a
  message, a reminder, a schedule firing at the start of the day - is not a
  step, and is never taken back by this. Nobody at this keyboard did it, and the
  thing it would remove is exactly the thing that cannot be got back: the mail
  has already lost its label. Undo reaches past such an arrival to the last
  thing that was done, and leaves the arrival where it is
- **a Claude session's change counts as done here.** The session was opened by
  a `q` at this keyboard, about one item, and is changing it on your say-so
  (see "A session can change what it was opened about"), so each of its calls
  is a step like a press, and the question says it was Claude's. A change
  nobody can take back is exactly what would make that one-keypress permission
  unsafe to give
- **it asks first, and the question is what would be undone.** A press that
  silently changed something is what this is here to repair, so it must not be
  one itself. The question reads out the step as the audit log wrote it - what
  happened, to what kind of item, and its name - and when. For an edit the name
  is the one from before the edit, which is the one coming back. There are two
  answers: do it, or leave everything as it is. Unlike the question about
  unsaved work this one can simply be declined, because nothing was already on
  its way anywhere (see "A screen with unsaved work on it says so, and asks
  before it is left.")
- **newest first, one at a time, and each one asked about.** Going back three
  steps is three questions. That is deliberate rather than a missing
  convenience: each answer is given about a step that was just read out, and
  the further back a step is, the less likely it is to be the one remembered
- **a whole session can be taken back at once, from its own page.** An hour
  of a session's changes is an hour of steps, and walking them back one
  question at a time, past whatever was done at the desk in between, is the
  undo getting in its own way. The session's page lists every change it made,
  which is the question, and one press takes back all of them that undo still
  holds. It is refused while something done since - at the desk or by another
  session - changed an item the session also changed, and says which: taking
  an older change back would put the item's fields back over the newer one,
  and that is losing work rather than undoing a slip
- **there is no redo.** A step taken back is gone from the list of steps, and
  the way to have it again is to do it again. Redo is the half of this that is
  wanted when undo is pressed by accident, and undo cannot be pressed by
  accident: it asks
- **it is not offered from a screen holding unsaved work.** What is taken back
  is what was written down, and the screen comes back redrawn - which would lose
  the one thing on it that is not written down yet. Save it or leave it first
- **the audit log gains an entry and loses none.** What the log says afterwards
  is what happened: the thing was done, and then it was taken back, in that
  order, with the second entry naming the first. The log is not rewritten to
  pretend the slip never occurred, for the reason a completion later brought
  back stays counted on the "Dashboard" - and it means a day's counts include
  the slips made in it, which is a fair description of the day
- **it is kept for a hundred steps, across restarts, and no longer.** Enough
  that the bound is never met in one sitting; a bound at all, because a way back
  to last month's state is a backup's job and not this one's

**Undone is a different thing, and still there.** Bringing a completed item back
from the "Archive" is a decision about the item - it turned out not to be
finished - made on purpose, days later, about any item at all. Undo is about the
last press, whatever it was. The two meet only when the last press was a Done,
and then either will do.

## Out of scope

### Deliberate omissions
Things consciously left out, recorded here so that they do not come back later
as fresh ideas.

- **Priority.** No priority field, no P1 / P2 / P3. It is subjective and
  unstable - what matters on Monday does not on Thursday - and re-ranking things
  feels productive while producing nothing. Real urgency is already carried by
  the due date, and importance comes out of the weekly review and the areas of
  responsibility carried by tags.
- **A "Tasks" project.** Standalone actions get a home as the Tasks **view**,
  never as a special project record. Such a project would need no DOD, no
  stalled check, no completion and no deletion - every defining property of a
  project removed, leaving only the name. Worse, a project exempt from the
  stalled check is a project nothing watches, which would make it a second inbox
  for things that were decided to be worth doing and then never shouted about
  again.
- **Horizons 3 to 5.** No goals, no vision, no purpose level. Areas of
  responsibility (horizon 2) are carried by tags, and that is where it stops.
  The levels above are journal territory, not something this app models.
- **Saved filters.** The Next actions filters are momentary state - never named,
  never saved as presets. A saved filter is a view under another name, and views
  can not be created: the moment there are five saved filters there are five
  screens that each show a part of the truth, and no way to tell which one is
  the complete list.
- **A due date on a project.** Deadlines belong to actions. A project can not be
  acted on, so a deadline on one is an alarm with no lever: when it fires you go
  and look at its actions anyway. It also fires at the wrong moment - learning
  on 30 March that the return is due on 31 March is worth nothing, because the
  value of that deadline was in the six weeks before it. And it is the field
  most exposed to the invented deadline the due date exists to keep out: a
  project is an outcome, and outcomes invite targets, while "call the plumber by
  June" is obviously silly. An outcome deadline is carried by a real action
  instead - "File the tax return", due 31 March, snoozed until it can be
  started. Being made to write that action is the point: it names what done
  looks like operationally, the same discipline the DOD imposes.
- **A parked state.** No flag, tag or field meaning "written down in advance,
  not yet available" on its own. It existed and was removed. What was wrong with
  it was not the idea but its silence: it said an action was unavailable without
  saying why, so nothing could wake it, nothing could check whether the reason
  still held, and un-parking was a second deliberate act you had to remember to
  perform - which meant in practice that parked actions were written and then
  forgotten, the exact failure the stalled check exists to catch. Saying it as a
  snooze costs the same keystrokes and names the reason: a date, or the action
  this one comes after. Both are things the app can watch, and it wakes the
  action on them (see "Time fields"). The one case the old state covered and the
  snooze does not is "not now, and I cannot say why" - which on inspection is
  not a real case: if nothing is stopping it, it is available, and picking what
  to actually do today is what `#today` is for.

- **Several blockers on one action.** A snooze names at most one action. Real
  prerequisites are often plural - hanging the picture wants the picture, the
  frame and the drill - and the honest reason for refusing the plural is that a
  list of conditions is a plan being written in the wrong place: what "three
  things first" describes is three actions and an order, which the project's
  action list already holds. Naming the last of them is enough, since that one
  is itself waiting on the one before it, and the chain says what a set never
  would - which comes first.

- **Structured scheduled submissions.** A schedule produces raw text and never a
  ready made action or project with its fields filled in. Anything able to
  inject a formed project would have to enforce the title, DOD and
  at-least-one-action rules at that boundary too, or it becomes a hole that lets
  malformed projects past the discipline Inbox Zero exists to impose. It would
  also usually be wrong: a recurring outcome differs every time it comes round -
  this year the tyres may be worn and need replacing first - so re-instantiating
  last time's action list would be re-instantiating the wrong plan.
- **Interval based recurrence.** No "every 3 days after I last did it" in a
  schedule. Cron describes the calendar and knows nothing about your last
  completion, and adding a second kind of rule to schedules would double the
  concept to cover a case that is already covered: complete the action, and put
  a `snoozeUntil` on the next one. Watering the plants late simply shifts the
  next watering, which is exactly what a snooze does.
- **Files and attachments.** Reference material is kept in the app (see
  "Reference item") and it is *text*, like everything else here. Nothing is
  uploaded, nothing is stored beside the database, and a PDF is referred to by
  where it lives rather than copied in. A store of files is a second store, with
  its own backups, its own sizes and its own way of going missing, and the one
  thing it would buy over a line of text and a link is being able to read the
  file without the thing that made it.
- **A description on a project.** A project has a definition of done, which is
  the one thing about a project worth writing down, and a free-text field beside
  it was somewhere for the same sentence to be written a second time in weaker
  words. Material a project needs belongs to whichever of its actions needs it -
  and material that belongs to none of them is not material this project needs,
  it is reference material, which is kept in its own view.
