# todoistik

A single-user GTD app. [design.md](design.md) says what it does and why;
[implementation.md](implementation.md) says what it is built out of;
[todo.md](todo.md) collects what is wanted after the MVP and has not been
designed yet.

## Run

```sh
./cmd/build.sh              # the binaries, into bin/
./cmd/start-todoistik.sh    # sources .env/secrets.sh and runs bin/todoistik
```

Everything the server takes is in `.env/secrets.sh` (see "Secrets" below), so
the script passes nothing on the command line of its own — but it passes yours
through, so `./cmd/start-todoistik.sh -addr :8391` still works for one run. The
binary underneath takes no secret it cannot read from the environment:

```sh
TODOISTIK_TOKEN=$(openssl rand -hex 24) ./bin/todoistik -addr 0.0.0.0:8390 -db ~/todoistik.db -tz Europe/Tallinn
```

Flags (each also readable from the environment):

| flag     | env               | default          |                                            |
|----------|-------------------|------------------|--------------------------------------------|
| `-addr`  | `TODOISTIK_ADDR`  | `127.0.0.1:8390` | listen address                             |
| `-db`    | `TODOISTIK_DB`    | `todoistik.db`   | SQLite database file                       |
| `-token` | `TODOISTIK_TOKEN` | *(required)*     | bearer token; the server refuses to start without one |
| `-tz`    | `TODOISTIK_TZ`    | `Local`          | the one timezone that defines "today"      |
| `-config`| `TODOISTIK_CONFIG`| `todoistik.conf` | settings file; missing is fine, wrong is fatal |

Open the address in a browser and enter the token once. Press `?` for the key
map.

## Secrets

The app's token, the mail password and the bot token are read from the
environment; the environment comes from `.env/secrets.sh`, which is `0600`
inside a `0700` directory and is not in git. Everything else that is yours
rather than the app's lives in that directory too — `remindersync.conf`, which
names your lists and the filters you watch, and the token file below — for the
same reason: one ignored, unreadable directory holds what should not be
committed and should not be read, and nothing personal is left in the
repository root to be committed by an absent-minded `git add -A`. Source the
secrets before starting anything:

```sh
. .env/secrets.sh
./bin/todoistik
```

Or let a start script do it, which is what they are for.

Make the file once, and fill in what you use:

```sh
mkdir -p .env && chmod 700 .env
cat > .env/secrets.sh <<'EOF'
if [ -r .env/todoistik-token ]; then export TODOISTIK_TOKEN="$(cat .env/todoistik-token)"; fi
#export TODOISTIK_URL=http://127.0.0.1:8390   # only if the server is not on the default
export MAILSYNC_USER=            # the Gmail account the label is on
#export MAILSYNC_PASSWORD=       # a Google app password, not the account password
#export MAILSYNC_LABEL=todoistik # the Gmail label emptied
#export TELEGRAM_TOKEN=          # from @BotFather
export TELEGRAM_CHAT=            # the one chat id answered; empty prints who writes
#export REMINDERSYNC_CONF=.env/remindersync.conf   # the loop's runs, one per line
#export TODOISTIK_TOKEN_FILE=.env/todoistik-token   # the bearer token as a path, for start-telegrambot.sh
#export TODOISTIK_ADDR=0.0.0.0:8390
#export TODOISTIK_DB=~/todoistik.db
#export TODOISTIK_TZ=Europe/Tallinn
EOF
chmod 600 .env/secrets.sh
```

No binary reads this file by itself — the shell does, which is why it is
sourced and not passed as a path. A secret is never a flag value: a flag is in
the process list for anyone with `ps`, which is why `mailsync` and
`telegrambot` take a `-password-file`/`-token-file` rather than the secret
itself. See implementation.md, "Where a secret lives".

The app's own bearer token has the same escape where it is handed over on a
command line rather than inherited: put it in a file of its own and name the
file. `start-telegrambot.sh` looks for `.env/todoistik-token` (or wherever
`TODOISTIK_TOKEN_FILE` says) and passes it as `-app-token-file`, so what `ps`
shows is where the token is and not what it is.

That file is also where the token *lives*: the line above reads it rather than
repeating it, so there is one copy. Make it with

```sh
openssl rand -hex 24 > .env/todoistik-token && chmod 600 .env/todoistik-token
```

and both the server and the bot are then talking about the same secret. They
were two lines once — a value here and a file beside it — and two copies of one
value drift: the server answered under one, the bot sent the other, and every
read the bot made came back `missing or wrong bearer token`. A missing file
leaves `TODOISTIK_TOKEN` unset and the app refuses to start and says so, which
is the right way round for this to fail.

### Starting it all

Everything that runs continuously has a script in `cmd/` apiece, which sources
the secrets and starts the one program with what it needs:

```sh
./cmd/start-todoistik.sh       # the app
./cmd/start-mailsync.sh        # the Gmail label, every 5 minutes
./cmd/start-telegrambot.sh     # the one chat
./cmd/start-remindersync.sh    # .env/remindersync.conf, every direction in it
```

There is a fifth, `./cmd/start-todoistik-dev.sh`, which is the first one's twin
for working on the app rather than running it — see "Development" below.

Each passes anything you give it through to the program, so
`./cmd/start-mailsync.sh -dry-run` and `./cmd/start-remindersync.sh -period 10`
say what they look like, and anything you pass wins over what the script sets —
`./cmd/start-mailsync.sh -user other@gmail.com` empties the label on a second
account. They run from anywhere and refuse with one line when the secrets file,
the binary, the config file or a setting with no default is not there:
`start-mailsync.sh` needs `MAILSYNC_USER`, because whose mailbox this is cannot
be guessed the way the label can. `start-telegrambot.sh` asks only for a
token, from `.env/todoistik-token` or from the environment; `TELEGRAM_CHAT` may
be empty, and on the first run it should be — the bot answers nobody and prints
the id of whoever writes to it, which is the number to put in the file.

`start-remindersync.sh` runs the `loop` direction, the one that keeps going;
`move` and `sync` are single passes and stay typed out.

`start-todoistik.sh` is the one that passes nothing of its own, because every
setting the server has is an env var it already reads — naming them again as
flags would buy nothing and would put the bearer token on the process list. It
checks nothing either: the server requires a token and says so itself, which is
the only place that can say it to every way of starting the app rather than to
this one.

## Backups

The app takes a snapshot of the database every hour, into a `<database>.backups`
directory beside it — `~/todoistik.db.backups/todoistik-2026-09-09T15.db`, one
file per hour, named for the hour in the configured timezone. It keeps
`backup.days` × 24 of them (2 days, 48 files, by default) and deletes the
oldest as new ones arrive. `backup.days = 0` turns them off.

A snapshot is a complete database written with `VACUUM INTO`, not a copy of
the file: in WAL mode the newest writes live in the `-wal` file beside the
database, so copying the database alone copies an older moment. Opening a
snapshot, or putting it back in place of the database, needs nothing else.

## Settings

Everything else is a screen or an item. The settings file holds only the
choices that are neither, one `key = value` per line, `#` for comments, read
once at startup — see implementation.md, "Settings file".

```sh
cat > todoistik.conf <<'EOF'
zen.views = doing, processing  # screens that open with every panel off (default: these two)
zen.show_timer = false         # start the doing screen with the timer showing (default false; e flips it)
zen.timer_format = auto        # minutes, then H:MM past the hour. Or a pattern: H:MM, HH:MM, M
backup.days = 2                # days of hourly database snapshots to keep (default 2; 0 keeps none)
review.someday_days = 30       # days before a someday/maybe item is back on the weekly review (default 30)
links.reach = any              # l follows any link the item holds; "shown" only what is on screen
keys.any_layout = true         # a shortcut is a place on the keyboard, so the keys work in Russian too
keys.layout_marker = true      # the key bar says "русский" while the keyboard is in a Cyrillic layout
anim.done = strike             # what `d` looks like on the way out (none fade strike collapse sweep rise flash stamp)
anim.delete = collapse         # ...and `⌫` (the same, without strike)
anim.back = sweep              # ...and `b` (none fade sweep rise stamp)
anim.ms = 160                  # how long any of them runs, 0 to 600; 0 is no motion at all
theme = auto                   # the palette the app opens with: auto (the system's), light or dark
EOF
```

No file means the defaults. A file with an unknown key, a line without an `=`,
a value that is not `true`/`false`, or a screen name the app does not have
refuses to start and says which line. `zen.views =` with nothing after it is a
legal answer and means no screen opens that way.

Which panels are on the rest of the time — the title bar, the navigation rail
and the key bar — is not in this file: it is screen state, set with `v`
and remembered in the database like the filter sets.

`theme` is the one key here that is also pressed: it says which palette the app
*opens* with, and the Settings screen's theme row (`h`) has the last word from
then on, remembered in the database like the panels. `auto` follows whatever
the system is set to, which is how the app behaved before the palette was a
choice.

## APIs

One way in, one way out — both under the same bearer token:

```sh
# capture (the only way a new item comes in): raw text or {"text": "..."}; several lines are one
# item, of which the first is the one the inbox shows
curl -X POST -H "Authorization: Bearer $TOK" -d "Buy new winter tyres" http://host:8390/api/capture
# → {"status":"accepted", ...} or {"status":"duplicate"}

# name the channel you are, so the item says where it came from: ?source=name,
# or "source" beside "text" in the JSON. A caller that names none is "api"
curl -X POST -H "Authorization: Bearer $TOK" -d "Buy new winter tyres" \
  "http://host:8390/api/capture?source=shortcuts"

# read (the only way out): any view, with the caller's own filters
curl -H "Authorization: Bearer $TOK" "http://host:8390/api/view/next?tag=car&context=online"

# the same read as plain text, for pasting into a chat or handing to a model
curl -H "Authorization: Bearer $TOK" "http://host:8390/api/view/next?format=text"

# every view at once — the whole situation in one answer
curl -H "Authorization: Bearer $TOK" "http://host:8390/api/context?format=text"
```

Views: `inbox someday reference projects tasks next today waiting calendar
archive scheduler review`.
Filter parameters (each view accepts the ones its screen offers): `name`,
`tag` (repeatable), `context` (repeatable), `duration` (repeatable), `focus`
(`exclude`/`only`), `due` (`today`/`tomorrow`/`thisweek`/`nextweek`),
`completed` (`2026-09-13`, `today`/`yesterday`, a day name,
`week`/`month`/`year`, `2weeks`/`3months`/`2years`), `sort` (`age`/`title`),
`desc`.

`format` says how the answer is written down, and never what is in it: `json`
(the default) or `text`. An unknown one is refused rather than answered in the
default, so a caller that asked for text can never be handed JSON and parse it
wrong. The text form is one item per line — its id, its title and the notation
it is typed in — with its description or, for a project, its definition of done
and its actions indented under it, because nothing reading text can press a key
to reach a second page. Every date is written out in full and the header says
today's, so an answer read back an hour later still means what it said:

```
next — 2 items
today: 2026-09-22
filter: #car

::1  Ring the garage about a slot  [Winter tyres ::1]  @calls #short #car  next:2026-09-22

::3  Buy 205/55 R16 winter tyres  @grocery #short #car due:2026-09-20  next:2026-09-22  overdue
    Rehvimeister quoted 240 eur for the set
    https://rehvimeister.ee/talverehvid
```

The header also says what the app could not read — `not read: #cra is no tag` —
for the reason the JSON answer has a `problems` field: without it, a read of
the whole view and a read of the filtered one are the same text. The `::1` in
front of each item is the marker `remindersync` already uses, so anything
reading the answer can name an item and be understood when it says so back
through the capture API. Opening the URL in a browser works too — the app's
cookie stands in for the bearer token — which is the short way to select all
and paste.

`q` is the same set written as one line, the way it is typed on the screen —
`?q=@home %23car %23short milk` is `@home` and `#car` and `#short` and a title
containing "milk". Given `q`, the parameters above are not also read (`sort`
and `desc` are, since the line cannot say them). A name in the line the app
does not know is left out of the filter and named in the answer, beside the
items: `"problems": [{"token": "#cra", "kind": "tag"}]`. So is a filter the view
does not offer — `@home` on `tasks`, which filters by tag and name only — with
the kind `not-in-view`. Each view answers by the same subset its screen does.

### Every view at once

`/api/context` answers all twelve views in one read, in the order the
navigation rail has them, each labelled with the view and the filter that
produced it. It is a stapler and not a query: every section is exactly what
asking for that view alone would give, so one can be cut out of a paste and
still be a complete answer. That is also what keeps it honest — nothing in it
is a list the app itself could not show. The views overlap, and are left
overlapping: the same action really is on Next, on the Calendar and under its
project, and `::41` appearing three times is one item said three times.

```sh
curl -H "Authorization: Bearer $TOK" "http://host:8390/api/context?format=text"
curl -H "Authorization: Bearer $TOK" "http://host:8390/api/context?archive=week&format=text"
curl -H "Authorization: Bearer $TOK" "http://host:8390/api/context?archive=none"
```

It takes no filters, because a bundle is the whole situation by definition and
a caller wanting a narrowed view asks for that view. The one exception is
`archive`, since the Archive is the only view with no bottom: it takes the same
windows `completed:` does — a date, a day name, `today`/`yesterday`,
`week`/`month`/`year`, `2weeks`/`3months`/`2years` — plus `none`, which leaves
the section out. The default is `3months`. A window the app does not have fails
the whole read rather than quietly becoming the default, because an archive
covering something other than what was asked for is the wrong answer in the
right shape.

`format` works here as it does on a single view, JSON by default. The JSON
bundle is `{"today": ..., "views": [...]}`, one ordinary read per entry.

## Reminders, both ways

`remindersync` carries items between a macOS Reminders list and todoistik. It
is a separate binary, and the direction is named on the command line, because
the two do opposite things to the same list:

```sh
./cmd/build.sh
./bin/remindersync move -list "Inbox" -token "$TOK"                     # a list into the inbox
./bin/remindersync sync -list "geocaching" -q "#gc #sync" -token "$TOK" # a view onto a list
./bin/remindersync loop -token "$TOK" .env/remindersync.conf            # both, every few minutes
```

`move` and `sync` take the same four flags, and `sync` two more:

| flag       | env               | default                 |                                                    |
|------------|-------------------|-------------------------|----------------------------------------------------|
| `-list`    |                   | *(required)*            | the Reminders list to work on                      |
| `-url`     | `TODOISTIK_URL`   | `http://127.0.0.1:8390` | the running app                                    |
| `-token`   | `TODOISTIK_TOKEN` | *(empty)*               | bearer token; empty for a server started without one |
| `-dry-run` |                   | *(off)*                 | print what would happen; change nothing on either side |
| `-view`    |                   | `next`                  | *(sync)* which view to mirror                      |
| `-q`       |                   | *(empty)*               | *(sync)* the view's filter line, as typed on the screen; not with `-view today` |

### move — a Reminders list into the inbox

One capture per reminder, and the reminder deleted once the app has said it has
the text. It goes in through the capture API like anything else.

Each reminder becomes one capture carrying everything it held — title and due
date on the first line, the note under it — because the reminder is deleted
straight after. Completed reminders are
left alone, nothing is written as a `#tag` or an `@context`, and a reminder the
app calls a duplicate is deleted too, since the identical line is already in
the inbox.

### sync — a view onto a Reminders list

The other direction, for reading away from the desk: whatever a view holds
appears on a Reminders list, which is on the phone and the watch without
anything having to be typed twice. `-q` is the filter line the view is filtered
with on screen, so the list can be one filter's worth of it —
`-q "#gc #sync"` is the list of what is tagged both.

`-view today` puts the day on the phone: what has run out of time, then what
was picked this morning, each action once even when it is both. Today has no
filters, so it takes no `-q`. The picks expire overnight, and the first run of
a new day takes their reminders off with them.

**The list is the view, plus whatever you typed on it.** Each reminder carries
a marker, `(::15)`, which is the action's id and how it is recognised — so
renaming an action in todoistik retitles its reminder instead of stranding it.
Then:

- an item the list does not hold is added, with its description as the note and
  its due date as the reminder's own
- a reminder carrying a marker no item in the view holds is **deleted**: an
  action that left the filter takes its reminder with it
- a reminder carrying **no** marker was typed into Reminders by hand, and is
  left exactly where it is, ticked or not. The list is on the phone where the
  app is not, so something remembered in the shop goes straight onto it,
  skipping the inbox and the processing step that both want a desk. Removing it
  is yours: tick it off, or move it onto the import list for normal processing
- a `-q` naming a tag or context the app does not know stops the run and says
  which — `the filter line was not read whole: #cra is no tag` — before the
  list is touched. The app would otherwise answer the line it could read, and
  `#cra` for `#car` would put the whole view on the phone under a filter's name
- a reminder already there is not rewritten into a copy of the item. Only what
  todoistik knows is written: a due date or note the item does not carry leaves
  the reminder's own alone, and a reminder due at 14:30 on the right day keeps
  its time, because an action's due date is a day and nothing finer

So the list reads in two halves — the rows with a marker are the view's answer,
the rows without are yours — and the marker is what tells them apart.

Running it again changes nothing — the second run prints `0 created, 0 updated,
0 deleted`. The list has to exist; a name that is not there is an error naming
the lists that are, rather than a new list nobody asked for.

**Ticking a reminder off does not complete the action** — it asks you to. A
ticked reminder files one capture and is then deleted:

```
Completion request from reminders ::15 ::2026-09-08T14:30 залогировать кеш 8 сентября
```

Processing that line asks one question instead of the usual six: complete
action 15, stamped with the time you ticked it, or ignore the request. Until
you answer, the action stays off every synced list, including any other list
it was on, because the request is still in the inbox. Ignoring leaves the
action open, so the run after that puts a fresh open reminder back on the
phone. If the action has since been deleted, promoted into a project or
completed at the desk, the screen says which and the request is thrown away.

That keeps one way into the app and one place where work is confirmed: the
phone says "this looks done", and you answer at the desk. See design.md,
"Completion requests" and "Inbox Zero".

### loop — every direction, every few minutes

```sh
./bin/remindersync loop -token "$TOK" -period 5 .env/remindersync.conf
```

| flag       | env               | default                 |                                                    |
|------------|-------------------|-------------------------|----------------------------------------------------|
| `-period`  |                   | `5`                     | minutes between passes, counted from the end of one to the start of the next |
| `-url`     | `TODOISTIK_URL`   | `http://127.0.0.1:8390` | the default for every line that does not name its own |
| `-token`   | `TODOISTIK_TOKEN` | *(empty)*               | the same                                            |
| `-dry-run` |                   | *(off)*                 | print what every run would do; change nothing        |

The config file holds **one run per line**, and a line is the words you would
type at the prompt — the program's own name at the front is optional:

```sh
cat > .env/remindersync.conf <<'EOF'
# the phone's inbox, into todoistik
move -list Inbox

# geocaching, out to the watch
./bin/remindersync sync -list geocaching -q "#gc #sync"

# a second list, from a different filter
sync -list "к покупке" -q "@grocery"

# the day, on the phone
sync -list Today -view today
EOF
```

Blank lines and `#` comments are ignored, and quotes hold a value together, so
`-q "#gc #sync"` is written here exactly as it is typed at the prompt. `-url`
and `-token` given to `loop` stand in for every line; a line naming its own
wins. A file with an unknown direction, a line with nothing to work on, or a
quote that is never closed refuses to start and says which line — the same rule
the app's settings file keeps.

The runs go one at a time, in the order the file names them, and the wait
starts when the pass ends: Reminders answers one caller at a time, and two
passes at once would queue behind each other with no idea the other was there.
A run that fails is printed and the pass carries on; the next pass tries it
again. `ctrl-c` stops after the run it is in.

**It says what it will do once, and then only what it did.** After the opening
block, a pass where nothing moved prints nothing at all — so anything in the
log is something that happened:

```
2 run(s) every 5 minute(s), from /Users/andres/projects/todoistik/.env/remindersync.conf:
  move -list Inbox
  sync -list geocaching -q #gc #sync

=== 2026-09-10 20:39:40  move -list Inbox
captured: проверка
1 captured, 0 duplicate, 0 left on the list
```

Failures go to stderr, one self-contained line each, so the two streams can be
redirected separately:

```
2026-09-10 20:42:31 sync -list geocaching -q #gc #sync: cannot reach http://127.0.0.1:8390
```

Nothing echoes a token, in either stream.

Both one-shot directions print a line per item and exit non-zero if they had to
leave anything behind; `loop` runs until it is stopped. See implementation.md,
"Reminders, both ways".

The first run asks macOS for permission to control Reminders; without it every
run fails with `-1743`, granted back under System Settings → Privacy & Security
→ Automation.

## Mail into the inbox

`mailsync` empties a Gmail label into the inbox, one capture per message. Put
the label on a mail wherever you read it; the run captures it and takes the
label off:

```sh
./cmd/build.sh
MAILSYNC_PASSWORD=$(cat ~/.mailsync-app-password) \
  ./bin/mailsync -label todoistik -user you@gmail.com -token "$TOK"
```

| flag             | env                 | default                 |                                                     |
|------------------|---------------------|-------------------------|-----------------------------------------------------|
| `-label`         |                     | *(required)*            | the Gmail label to empty                            |
| `-user`          | `MAILSYNC_USER`     | *(required)*            | the account, `you@gmail.com`                        |
| `-password-file` |                     | *(empty)*               | a file holding the app password; otherwise `MAILSYNC_PASSWORD` |
| `-server`        | `MAILSYNC_SERVER`   | `imap.gmail.com:993`    | the IMAP server                                     |
| `-account`       |                     | `0`                     | which signed-in Google account the links open in (`/mail/u/N/`) |
| `-url`           | `TODOISTIK_URL`     | `http://127.0.0.1:8390` | the running app                                     |
| `-token`         | `TODOISTIK_TOKEN`   | *(empty)*               | bearer token; empty for a server started without one |
| `-period`        |                     | `5`                     | minutes between passes, counted from the end of one to the start of the next; `0` runs one pass and exits |
| `-dry-run`       |                     | *(off)*                 | print what would be captured; change nothing on either side |

**The password is an app password, never your Google password**, and it is
never a flag — a flag is on the process list for anything on the machine to
read. Make one under Google Account → Security → 2-Step Verification → App
passwords, and give it to the run in `MAILSYNC_PASSWORD` or in a file named by
`-password-file`.

Each message becomes one capture: the **subject is the first line**, and who it
is from and a link straight back to the mail are the body under it — unshown in
the inbox list, and read on the processing screen, where they go into the
action's description. Nothing is written as a `#tag` or an `@context`.

**The label is the queue.** A mail the app has captured has its label removed,
by moving it to All Mail: the mail itself is not deleted, not marked read and
not moved out of the account. A message the app calls a duplicate loses its
label too, since the identical capture is already in the inbox. A run that
fails part way leaves the label on, and the next run captures it again, is told
it is a duplicate, and takes the label off then.

**It keeps going.** The run above empties the label every five minutes until
it is stopped, so a labelled mail reaches the inbox without anything being
started by hand — the same shape as `remindersync loop`, without a config file,
because there is one label and one account to empty. The wait starts when a
pass ends, so two passes can never overlap. A pass that moved nothing prints
nothing; a pass that moved something is stamped with the time, once, however
many mails it carried. A failure is the pass's own and never the loop's: an
app that cannot be reached now is usually one that can in five minutes, and
the mail keeps its label until a pass gets through.

`-period 0` is one pass and out, for a `launchd` or `cron` entry that does the
repeating itself. A single pass prints a line per message and exits non-zero if
it had to leave anything behind; `-dry-run` is always a single pass. See
implementation.md, "Mail into the inbox".

## Telegram

`telegrambot` is the app in one Telegram chat: a message goes into the inbox,
and a command reads a view. It runs beside the app and polls Telegram, so
nothing has to be reachable from the internet.

```sh
./cmd/build.sh
TELEGRAM_TOKEN=$(cat ~/.telegrambot-token) ./bin/telegrambot -chat 123456789 -token "$TOK"
```

| flag          | env               | default                 |                                                     |
|---------------|-------------------|-------------------------|-----------------------------------------------------|
| `-chat`       | `TELEGRAM_CHAT`   | *(empty)*               | the one chat id answered; empty answers nobody       |
| `-token-file` |                   | *(empty)*               | a file holding the bot token; otherwise `TELEGRAM_TOKEN` |
| `-app-token-file` |               | *(empty)*               | a file holding the app's bearer token; otherwise `-token` or `TODOISTIK_TOKEN` |
| `-url`        | `TODOISTIK_URL`   | `http://127.0.0.1:8390` | the running app                                     |
| `-token`      | `TODOISTIK_TOKEN` | *(empty)*               | the app's bearer token; empty for a server started without one |

**Setting it up.** Make a bot with @BotFather and keep the token it gives you
in a file. Start `telegrambot` without `-chat`, write anything to the bot, and
the log prints `ignored a message from chat 123456789`; that number is your
`-chat`. Restart with it. The bot token is never a flag, for the reason the
mail password is not one.

**In the chat:**

```
Book the tyre change @garage #car      → Added to the inbox
/today                                 → Today · 3, then Out of time and Picked
/next @home #car                       → Next actions · @home #car · 2
/archive completed:week
```

- a message that is not a command is captured whole, every line of it, and the
  reply says `Added to the inbox`, `Already in the inbox`, or `Not saved:` and
  why
- `/inbox /today /next /tasks /projects /waiting /calendar /someday /scheduler
  /archive` read a view; they are in the menu `/` opens. What follows is the
  filter line as typed on the screen. The inbox and Today take none
- a line naming a tag or context the app does not know is not answered with a
  list: `Not read: #cra is no tag`
- a reply is one line per item, the title and the date the view is about; a long
  view comes in several messages, never cut short
- an unknown command is refused, not captured

Nothing is processed, completed or reviewed from the chat — see design.md,
"Design principles". Everything sent passes through Telegram's servers. See
implementation.md, "Telegram".

## MCP

`todoistikmcp` is todoistik as an MCP server: a model reads the views and files
captures, over the same two endpoints everything else outside the app uses. It
speaks over stdin and stdout, so the client starts it as a child process and
nothing has to be reachable from the network.

```sh
./cmd/build.sh
```

In Claude Code, `~/.claude.json` or a project's `.mcp.json`:

```json
{
  "mcpServers": {
    "todoistik": {
      "command": "/path/to/bin/todoistikmcp",
      "env": { "TODOISTIK_URL": "http://127.0.0.1:8390", "TODOISTIK_TOKEN": "..." }
    }
  }
}
```

| flag          | env               | default                 |                                                     |
|---------------|-------------------|-------------------------|-----------------------------------------------------|
| `-url`        | `TODOISTIK_URL`   | `http://127.0.0.1:8390` | the running app                                     |
| `-token`      | `TODOISTIK_TOKEN` | *(empty)*               | the app's bearer token; empty for a server started without one |
| `-token-file` |                   | *(empty)*               | a file holding the token, to keep it off the process list |

**Six tools:**

- `todoistik_context` — every view at once, the whole situation. `archive` says
  how far back the archive section reaches
- `todoistik_read_view` — one view, optionally filtered. `view` is one of the
  twelve, as an enum, so a name the app does not have is refused by the client
  before the app is asked; `q` is the filter line as it is typed on screen
- `todoistik_capture` — text into the inbox
- `todoistik_session` — what this session may change, with each item's version
- `todoistik_edit` — a batch of changes to the items in scope, all or none
- `todoistik_end_session` — the session ended, with a one-line summary

**Outside a session it reads and captures, and nothing else.** A model with
something to say — this looks like a duplicate of a project you finished last
year, these five archived items look like a schedule waiting to be written —
files a capture, and it is decided about by hand in Inbox Zero like anything
else. That is the same round trip a reminder ticked off on a phone makes: the
outside says "this looks like something", and you answer at the desk.

**Inside a session that `q` opened, it can also change what that session is
about** — the item, or a project and its actions — and nothing else. The
server sends the folder it was started in, which Claude Code makes the
session's own folder, and the app decides from that folder what the session
may change. Pressing `q` is the approval; the scope, the history and undo are
what make that safe (design.md, "A session can change what it was opened
about"). The session ends when you tell Claude you are done, or from the
Claude mark on the item.

## Watch

`watch/` is a Zepp OS app for an Amazfit watch (written for the T-Rex 3): when
the battery falls to a threshold it files one capture, `Charge the watch`, and
files nothing more until the watch has been charged. The watch has no network
of its own, so the request is made by the Zepp app on the phone, straight to
the capture API — which means the app has to listen beyond `127.0.0.1`, and the
phone has to be on the same network when the level is reported:

```sh
export TODOISTIK_ADDR=0.0.0.0:8390    # in .env/secrets.sh
```

The token then crosses that network in plain HTTP. Installing is Zepp's own
route for an app that is not in their store: Developer Mode switched on in the
Zepp app, and their CLI.

```sh
npm install -g @zeppos/zeus-cli
cd watch && npm install
zeus login          # a Zepp account
zeus preview        # pick the watch; scan the QR code from the Zepp app
```

In the Zepp app, the app's settings page:

| setting     | default            |                                                   |
|-------------|--------------------|---------------------------------------------------|
| `URL`       | *(empty)*          | the running app, `http://192.168.1.20:8390`       |
| `Token`     | *(empty)*          | the app's bearer token                            |
| `Threshold` | `20`               | the percent at which the capture is filed         |
| `Text`      | `Charge the watch` | what the capture says                             |

Open the app once on the watch: it asks to run in the background, and shows the
level with what the phone answered — `ok`, `sent`, `already sent`, `not set
up`, `not reached` or `refused`. From then on it reports by itself, on every
percent and on the hour, and the settings page shows the last answer and when.
See implementation.md, "The watch's battery".

## Source layout

```
main.go                   entrypoint: flags, opens the DB, starts the server

cmd/remindersync/         both directions between a macOS Reminders list and the app, through its APIs
  main.go                 which direction, and the flags both of them take
  move.go                 a Reminders list into the inbox, through the capture API
  sync.go                 a view onto a Reminders list, through the read API
  loop.go                 every direction in a config file, on a period
  reminders.go            the osascript layer: one script per operation, one visit each
  main_test.go
  sync_test.go
  loop_test.go

cmd/mailsync/             a Gmail label into the inbox, through the capture API
  main.go                 the flags, and the run: capture everything, then take the labels off
  imap.go                 the IMAP layer: the label's messages, and the move that unlabels one
  capture.go              the capture a message makes — subject, sender, and the link back
  capture_test.go
  run_test.go             a whole run, against go-imap's in-memory server and a stub capture API

cmd/telegrambot/          one Telegram chat: a message is a capture, a command reads a view
  main.go                 the flags, the token, and the poll loop that answers the one chat
  telegram.go             the Bot API: getUpdates, sendMessage, the command menu; the token kept out of errors
  bot.go                  what a message means, and a view written as lines split into messages
  bot_test.go             against stubs of Telegram and of the app
  app_test.go             the views as the real server answers them

cmd/todoistikmcp/         the app as an MCP server, spoken over stdin and stdout
  main.go                 the flags, the token, and the server on the stdio transport
  tools.go                the three tools and their schemas: the situation, one view, and the way in
  tools_test.go           the real protocol against the real server, over an in-memory transport

watch/                    the watch's battery into the inbox: a Zepp OS app, not Go, built with Zepp's zeus
  app.json                what the app is made of and what it may do
  app.js                  the channel to the phone, opened for the page and the service alike
  page/index.js           the one screen: the level, the phone's answer, and starting the service
  app-service/index.js    the background half: the level, said on every percent and on the hour
  app-side/index.js       the phone's half: takes a level, files the capture, keeps the last answer
  app-side/report.js      the rule — when a level is a capture, and when it has already been one
  setting/index.js        the settings page in the Zepp app
  test/report.test.js     the rule, under node

internal/apiclient/
  client.go               the app as seen from outside: capture on the way in, a view on the way out, as items or as text

internal/request/
  request.go              the completion-request line: the grammar the utility writes and the app reads
  request_test.go

internal/conf/
  conf.go                 the settings file: key = value, read once at startup
  conf_test.go

internal/cron/
  cron.go                 the day-granular cron dialect (design.md, "Schedule")
  cron_test.go

internal/app/             the domain — everything design.md describes, independent of HTTP
  types.go                the item structs (Action, Project, Schedule, ...) and their small derived methods (IsNext, ComputeStalled, ...)
  db.go                   SQLite open/schema/migrate, audit-log plumbing, the app_state key-value store
  undo.go                 undo: the triggers that record each write's inverse, a gesture as one step, and taking one back
  capture.go              the inbox: Capture (with duplicate collapse), Inbox, edit/remove
  actions.go              action CRUD, tags, detach, snooze (date or sibling)
  projects.go             project CRUD, completion rules, Promote
  someday.go              someday/maybe items, and every Inbox Zero branch (ProcessTrash, ProcessAction, ...)
  reference.go            reference material: what is kept and not done, and the branch that keeps it
  schedules.go            schedule CRUD, firing, DayStart (the lazy day boundary: #today clearing + firing)
  review.go               weekly review counts and MarkReviewed
  views.go                the read-side queries: NextActions, Tasks, WaitingFor, Calendar, Archive, Projects, plus the shared filter/sort helpers
  query.go                the filter line: `@home #car milk` read into a filter set and written back out
  nav.go                  per-view item counts, for the nav badges
  meta.go                 the remembered tag/context lists
  verbs.go                the remembered verb list an action title is asked to open with, and its seed
  requests.go             completion requests: what one names, and confirming it
  app_test.go             behavior tests for the load-bearing rules — not CRUD plumbing

internal/web/              HTTP and HTML — thin: talks to internal/app, never touches SQL directly
  server.go                routes, bearer-token/cookie auth, template funcs, the DayStart-on-every-request hook
  api.go                   the capture and read APIs, and which format a read is answered in
  apitext.go               a read spelled as plain text: ?format=text
  apitext_test.go
  apicontext.go            every view in one answer: /api/context
  apicontext_test.go
  ui.go                    every UI page handler — one per view/action, one HTTP verb+path each
  panels.go                which panels a screen wears, zen mode, and zen.views
  panels_test.go
  undo.go                  what `u` would take back, and taking it back
  undo_test.go
  bookmarks.go             the nine filter lines under the digits: kept, read and cleared
  bookmarks_test.go
  static/                  style.css, app.js (the keyboard layer), vendored htmx.min.js
  templates/                one .html per page (process_completion.html is the request's own screen); _layout.html holds the shared nav, the title bar, the panel chooser, the ? help overlay, and reusable partials (actionrow, actionformfields, filterloud)
```

## Working on this codebase

For an agent (or a person) picking this up cold:

- **keys.md is the keyboard.** Every key, what it presses, and the rules that
  decide what a key may be. It is a third file rather than a section of either
  because a key is both halves at once — which letter means Done is a design
  decision, whether that letter can fire while a box is being typed in is a fact
  about the browser — and while the map was split across the other two, the same
  letter could be spent twice without either being wrong. It also carries its
  own register of what is decided but not yet built.
- **design.md is the spec, implementation.md is the build.** design.md says what
  the app does and why, with no mention of Go, SQLite or HTTP. implementation.md
  says what it's built out of. Code should never contradict either — a mismatch
  is a bug (fix the code), unless the docs themselves are wrong or silent on the
  point, in which case fix the docs first and say so.
- **Never silently reinterpret a design decision.** A change that would
  contradict something design.md or implementation.md already says is a design
  conversation, not a code change — flag it and get a decision before touching
  code. This repo's commit history is the record of exactly that conversation;
  read it for the pattern (and the *why*, which the docs' own prose carries —
  the docs are written to justify every rule, not just state it).
- **Keep the docs in sync with the code, in the same unit of work.** Any change
  to behavior updates design.md; any change to a technical or UI decision
  updates implementation.md. Not as an afterthought, and not batched into some
  later cleanup pass.
- **internal/app has no knowledge of HTTP.** It's called from internal/web today
  and could be called from a CLI or a test just as easily. Domain rules belong
  there, not in internal/web/ui.go.
- **internal/web is thin.** A handler parses the request, calls one or two
  internal/app methods, renders a template or redirects. If a handler needs to
  know a domain rule (is this action stalled? is this project a valid completion
  target?), that logic belongs in internal/app, not in the handler or the
  template.
- **Every SQL query lives in internal/app.** internal/web never imports
  database/sql.
- **The audit log always gets a snapshot.** Any create/edit/delete going through
  a.tx(...) should call a.audit(...) with enough of the item to recover it — see
  design.md, "Audit entry" and "Editing items".
- **Small, verifiable steps.** Build, vet and test before calling a change done
  (commands below). The tests in internal/app/app_test.go exist to pin down
  rules that are easy to get subtly wrong — duplicate collapse, schedule firing
  and back-firing, stalled derivation, delegation restamping, completion
  validations. Extend them when you touch that logic; don't just eyeball it.
- **The long docs are written to be searched, not read end to end.** design.md
  and implementation.md are past 200 KB each and still growing; nobody, agent or
  person, should be paging through either to find the paragraph a change belongs
  in. Two things keep that cheap, and both are conventions rather than tooling,
  so both can be broken by hand: the prose is **wrapped at 80 columns**, so that
  a grep returns the sentence that matched instead of the whole paragraph around
  it (unwrapped, one search of design.md cost four times the text it does now);
  and each file opens with a **contents list of every heading in it**, so the
  way in is to pick the heading and `grep -n '^## That heading'` for its line.
  Regenerate the list with `./doctoc.sh` whenever you add, rename or remove a
  heading — it carries no line numbers on purpose, because a line number is
  wrong as soon as anything above it is edited and a wrong one is worse than
  none. Each entry also carries a one-line gloss after an em dash, so that a
  section can be ruled out without being opened; the glosses are written by
  hand and `./doctoc.sh` carries each one across to the rewritten entry. A
  heading that is renamed comes back bare rather than keeping the old gloss,
  which is the right way round: a renamed section is one whose summary has to
  be reread, and a bare entry asks for that where a stale one would hide it.
  The entries are one line each and deliberately not wrapped — the script
  parses them a line at a time.
- **A name that points into a document is an address, and it is checked.**
  design.md, implementation.md and keys.md point at each other's sections by
  name, and some three hundred comments in the code cite the paragraph that
  decided them — `design.md, "Standalone actions"`, `see "Token boxes"`. The
  name is the whole of the address, deliberately, for the same reason the
  contents list carries no line numbers. But it is also the one convention here
  that breaks in silence: renaming a heading leaves the build green, the suite
  passing and the app working, with every citation of the old name now pointing
  at nothing, and no way to notice short of reading them all. `internal/docs`
  holds no production code and exists to resolve every one of them, failing with
  the file and line of each that no longer lands — so a rename is a short chore
  (run the suite, fix what it lists) instead of a slow leak. Three things follow
  from how it reads them, and all three are worth knowing before writing a
  citation: a heading and the **bold lead** of a rule are both addresses, since
  a rule like design.md's "Capture costs nothing" earns a name without earning a
  section of its own; a bold lead has to be named in *full*, because most of
  them are whole sentences written for emphasis and matching on the first few
  words would let a stale name land on an unrelated one; and prose quoted from a
  document has to appear in it verbatim, so rewording a sentence that another
  file quotes is caught the same way a rename is.

- **Small commits, one topic each — and the docs are part of the topic.** A
  commit changes one thing and says so, in design.md, implementation.md and
  keys.md as much as in the code. Do not split the docs into a commit of their
  own: a commit that moves behaviour while its document still describes the old
  behaviour is wrong about itself, and separating them guarantees at least one
  revision where the two disagree. Work lands here as squash-merged pull
  requests, so the split would be undone on the way in regardless. Separate the
  discussion from the implementation by putting them in different *branches*,
  which is what branches are for, not in different commits of the same one.

## Development

```sh
go build ./...   # compile everything
go vet ./...     # static checks
go test ./...    # the domain suite (internal/app, internal/cron), and the
                 # document-reference check (internal/docs)
gofmt -l .       # should print nothing; gofmt -w . to fix
./doctoc.sh      # rewrite the contents list in design.md and implementation.md
./cmd/build.sh   # the five binaries, into bin/
(cd watch && npm test)   # the watch app's rule; needs node and nothing else
```

### The development server

```sh
./cmd/start-todoistik-dev.sh     # 127.0.0.1:8390, rebuilding on every save
```

`templates/` and `static/` are `//go:embed`-ed, so a template or a CSS edit
only reaches the browser through a recompile — which is why this runs under
[wgo](https://github.com/bokwoon95/wgo) (`go install
github.com/bokwoon95/wgo@latest`) watching `.html`, `.css` and `.js` as well as
the Go files, and why editing a template and reloading the page without it
shows you the old one.

It is `start-todoistik.sh`'s twin, and the difference is the whole of it: that
one runs the built binary, this one compiles the tree on every change. Both
source `.env/secrets.sh` like every other start script; what this one adds is a
fallback under each setting the file leaves empty, and the one that matters is
the token. With none of your own it serves under a fixed throwaway one, `go`,
so a restart does not log you out mid-session and there is nothing to set up
before the first run. Fill `TODOISTIK_TOKEN` in and it uses that instead, and
`TODOISTIK_ADDR=0.0.0.0:8390 ./cmd/start-todoistik-dev.sh` changes one setting
for one run.

`./keytest.sh` is its companion on 8391, against a copy of the database, so a
new key can be pressed without reaching real work — the two run at once, which
is the only way to compare a key by feel.

`bin/` is where every binary lands and holds nothing else, so it is ignored
whole. The script itself lives in `cmd/`, beside the programs it builds and in
source control: a build script kept in `bin/` is a source file in a directory
of build products, tracked only by an exception in `.gitignore` that one
`rm -rf bin` throws away. A file under `cmd/` that is not a directory is not a
command, so neither `go` nor the script's own loop mistakes it for one.

The script finds what to build rather than listing it (the module root, then
every directory under `cmd/`), so a new command is built by the next run
without the script being edited. A binary in the repository root was the older
arrangement, and it put five large untracked files in the middle of everything
a search and an `ls` had to wade through, each needing its own line in
`.gitignore` to stay out of `git status`.

`.claude/settings.json` is checked in, and pre-approves the read-only half of
that work — the four commands above, the git commands that only report, and
plain file reading and searching — so an agent does not stop to ask before every
`go test`. It deliberately does not pre-approve writing, committing or pushing:
those are the points where being asked is worth the interruption. Everything
else under `.claude/` is ignored, since it is that machine's session state, and
a worktree kept there is a second copy of the whole repository that would
otherwise show up twice in every search.
