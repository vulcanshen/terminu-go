# Changelog

Each release names the version of terminu design (tdp) it implements.

## v1.3.14 — tdp v1.3.11

A patch, with tdp's:

- Something happening in the background keeps a panel's filter (tdp panel.14, panel-202, from gittu, the user): a load
  finishing, a job ending, a change from a remote, the list read again, a details panel following an item that changed,
  and the app moving a cursor because of one of these. The typing row, its text and the focus stay, and the filter
  applies to the new list; a cursor goes to an item only when the filter shows it. An action of the app's own still
  clears the filter first (panel-180). The lib already does this: `List.SetRows` keeps the filter, and `List.Select`
  reports false and leaves the cursor when the filter hides the row. Their docs and the READMEs now say so, and an
  `OnMove` that clears the details' filter when the cursor comes to another row compares the row's ID first, for a
  `Rev` change brings the same row. No app changes its code unless it clears a filter on such a read

## v1.3.13 — tdp v1.3.10

A patch, with tdp's. Everything since v1.3.12, the beta v1.3.13-beta.1 included:

- The details follow the item too (tdp panel.13, panel-201, from gittu, the user): when the list is read again and the
  item under the cursor has changed while the cursor stayed on it, the details show it as it is now. The lib cannot
  tell from a row whether its item changed (its text may read the same, or an age may change on every read), so the
  app says it: `Row.Rev` is a mark it puts on each row that changes whenever the item does (a revision: a branch's tip
  commit, a pod's resourceVersion). With the cursor still on the row and its `Rev` another than when `OnMove` last
  ran, `OnMove` runs again before the frame is drawn, the focus staying; the same `Rev` runs nothing. `Field.Rev` does
  the same for a value panel's `Values.OnMove`. Both are optional: an app that leaves them unset behaves exactly as on
  v1.3.12
- tdp K3 leaves to the app what the cursors do when a new item shows in a panel that follows another panel's cursor
  but belongs to an item there other than the one under that cursor (a commit on the current branch while the
  branches' cursor is on another; K3-15, from gittu, the user). The lib is unchanged
- The showcase: `Edit outside` on [2] FILES adds a line to the text file under the cursor from outside and reads the
  list again; [3] CHANGES shows it at once

## v1.3.13-beta.1 — tdp panel-13-reread (unreleased)

A beta, for gittu to try:

- The details follow the item too (tdp panel.13, panel-201, from gittu, the user; not in a tdp release yet): when the
  list is read again and the item under the cursor has changed while the cursor stayed on it, the details show it as
  it is now. The lib cannot tell from a row whether its item changed (its text may read the same, or an age may change
  on every read), so the app says it: `Row.Rev` is a mark it puts on each row that changes whenever the item does (a
  revision: a branch's tip commit, a pod's resourceVersion). With the cursor still on the row and its `Rev` another
  than when `OnMove` last ran, `OnMove` runs again before the frame is drawn, the focus staying; the same `Rev` runs
  nothing. `Field.Rev` does the same for a value panel's `Values.OnMove`. Both are optional: an app that leaves them
  unset behaves exactly as on v1.3.12
- The showcase: `Edit outside` on [2] FILES adds a line to the text file under the cursor from outside and reads the
  list again; [3] CHANGES shows it at once

## v1.3.12 — tdp v1.3.9

A patch, a fix:

- On Windows, closing the console window could leave `Run` waiting until Windows ended the app, about one time in
  two, so what `main` does after `Run` (saving) did not run. Closing is SIGTERM there, which bubbletea ends the program
  on itself; the lib's own quit getting there first left bubbletea's waiting for ever. The lib now hangs up the
  programs in the Terminals and leaves the quitting to bubbletea, and `Run` returns nil as on unix. No app changes
  its code: upgrading is enough
- The repository's social preview (`docs/social-preview.png`), in the family style

## v1.3.11 — tdp v1.3.9

A patch, with tdp's:

- tdp E7 puts an app's icon in the first section of its README (E7-4): `docs/icon.svg` under the title and above the
  badges, centred, 128 wide, its alt text `<app> icon`. The lib is unchanged. terminu-go's own README keeps a
  structure of its own (the split table, tdp E8): a library, not an app, it has no `docs/icon.svg` (E6) and puts no
  icon in; the showcase is not released and has no README. An app on the lib puts its icon in as E7 says

## v1.3.10 — tdp v1.3.8

A patch, with tdp's:

- tdp K1 lets the one panel with a number on its screen take the digits (K1-10), as `Panel.Digits` has done since
  v1.3.9: the lib is unchanged, and the READMEs and dev-remarks point to K1-10. The showcase's `[1] DIALOGS` takes
  them: `1`–`7` go to the first scenario of each kind, `1–7:kind` in its hint
- tdp E3 keeps an entry of the user's data whose thing outside the app is not there as written (E3-43): no toast, no
  WARN, never left out when the file is written; E3-41's warning once and leaving out is not for data. The lib does
  E3-41 for no app, so nothing in it changes; an app that drops such entries from its data changes that
- A viewer's hint writes `v:viewing` for a `Selection` with no `Name`, as its mode, its `?` and its toasts already did
  (tdp note.4)

## v1.3.9 — tdp v1.3.7

A patch, with tdp's. Everything since v1.3.8, the beta v1.3.9-beta.1 included:

- A mode is named by the -ing word of what is done in it (tdp panel.3, K11, K11-29): the selection mode is `Viewing`,
  once selecting `Viewing:selecting`, and a viewer's hint writes `v:viewing`; the list's Diff mode is `Diffing`; a
  reorder's held item is in `Dragging`. Layers join with `:` instead of `>`, and the mode's Space menu heading follows
  (`DIFFING MODE`, `VIEWING:SELECTING MODE`), as does the label's opening, a frame a character. A mode of the app's own
  is named the same way (`Playing`): an app that names one `Drag` or `Visual`, or sets `Selection.Name` to `Visual`,
  changes that
- A terminal has no History mode (tdp terminal.5, terminal-15 to terminal-17, terminal-25): on an interactive one
  `PgUp` scrolls back a page at a time and `PgDn` forward again, with no mode, the frame keeping its colour and the
  bottom border showing the position, `N-M of T`; `PgDn` to the bottom is the live screen. Any other key takes it back
  to the live screen first and then goes on as there, the exit key and the app's own keys too; `Alt-v` alone starts
  `Viewing` on the screen as it is, the cursor at the start of the first line in sight. `j|k`, `u|d` and `gg|G` go
  through the history only in `Viewing`. `Terminal.Mode` is `Viewing` or nothing
- The one panel of a screen may take the digits, as in v1.3.9-beta.1 (from boxu, the user; tdp is unchanged):
  `Panel.Digits`, its range in the hint (`1–3:page`) and in `?`; `Run` refuses it on a screen with another panel that
  has a number
- The showcase: its own Drag mode is `Dragging`, and `[1] SHELL`'s `?` tells `PgUp|PgDn` and `Alt-v` as they are now

## v1.3.9-beta.1 — tdp v1.3.6

- The one panel of a screen may take the digits (from boxu, the user; tdp is unchanged): where a panel is the only one
  on its screen with a number (signs have none, a place hidden by its leading panel has one), `2`–`9` have no panel to
  jump to and `1` is that panel, so `Panel.Digits` may take them, for the pages of what it shows, say. `Do` runs for
  `1` to `Count`, the hint writes the range after `Enter` and `h|l` (`1–3:page`, `1–9` above nine, nothing for one),
  `?` lists it among the moves, the Space menu has no row. In a mode and typing in a filter they do what they did.
  `Run` refuses `Digits` on a screen with another panel that has a number, `AddScreen` on a sign; one added while
  running gives the digits back to jumping while it is there. The body's `Scroll()` writes the page, `2 of 3`

## v1.3.8 — tdp v1.3.6

A patch, with tdp's. Everything since v1.3.7, the beta v1.3.8-beta.1 included:

- The user moves the lines between panels (tdp screen.9, screen-37 to screen-52; M6, toast.2, note.7, E3 and L1 make
  room for it; from gittu and ccodu, the user): on a panel `>` and `<` make the focused panel 2 columns wider or
  narrower, `+` and `-` 1 row taller or shorter, and `=` puts the screen's lines back as its `Layout` has them. The lib
  finds the lines in the app's `Layout`, which stays the default: every panel on a line moves with it, a sign too; a
  line runs as far as panels meet along it. A panel with a line on both sides moves the right one for its width and
  the one below for its height, the other one against the area's right or bottom edge. A line stops once a panel it
  moves is at its least, `Panel.MinWidth` and `MinHeight` (10 × 3 when unset), a press near it moving what is left.
  With no line to move, an Info toast says why on the panel's edge that would move, inside its frame, naming the panel
  that stops it by its `[N]` or a sign by its label; narrow or zoomed, the one panel is full width and height
- Where the user left the lines is kept by screen, by the terminal's width for upright lines and its height for level
  ones: `App.Lines` is read from the app's state before `Run`, and `App.OnLines` gets it to write once a line moves or
  `=` changes something, never before. A place hidden by its leading panel (L5) takes its line with it and gets it
  back; kept lines that no longer fit go back to the default and are taken out, with nothing said (E3's one
  exception). Resizing is not in the App Log; the toast when nothing moves is
- The Space menu has `[>] Wider`, `[<] Narrower` (`2 columns, kept for this width`), `[+] Taller` and `[-] Shorter`
  (`1 row, kept for this height`) among each panel's operations, the global operation popup `[=] Default layout`
  (`this screen's lines back`): disabled when the key would only answer with a toast, and not there on a screen with
  one panel. In a menu a disabled row's hotkey does nothing; on a panel the keys always answer
- `Run` refuses `>` `<` `+` `-` `=` as a panel's, a screen's or a global hotkey: an app using them on a panel changes
  that first. A mode's keys and a popup of the app's own may still use them
- The showcase: [1] PODS keeps 30 columns and the KINDS signs their 4 rows; it stores nothing, so the lines are kept
  for the run only

## v1.3.8-beta.1 — tdp v1.3.5

- The user moves the lines between panels (tdp main c3dae91 and f37bdd3, screen.9, screen-37 to screen-52; from gittu
  and ccodu, the user): on a panel `>` and `<` make the focused panel 2 columns wider or narrower, `+` and `-` 1 row
  taller or shorter, and `=` puts the screen's lines back as its `Layout` has them. The lib finds the lines in the
  app's `Layout`, which stays the default: every panel on a line moves with it, a sign too. A line stops once a panel
  it moves is at its least, `Panel.MinWidth` and `MinHeight` (10 × 3 when unset). With no line to move, an Info toast
  on the panel's edge says why. Where the user left the lines is kept by screen and terminal size: `App.Lines` read
  from the app's state, `App.OnLines` to write it; kept lines that no longer fit are dropped with nothing said. The
  Space menu has `[>] Wider`, `[<] Narrower`, `[+] Taller` and `[-] Shorter`, the global operation popup `[=] Default
  layout`. `Run` refuses `>` `<` `+` `-` `=` as a panel's, a screen's or a global hotkey: an app using them on a panel
  changes that first

## v1.3.7 — tdp v1.3.5

A patch, with no change in tdp:

- `SelfUpdate` (`<app> update`, tdp E1) no longer asks GitHub's API for the latest release. Without signing in, the API
  answers an IP 60 times an hour, every program on the same network counted together, and then says 403, so behind a
  company or school NAT or on a CI machine the update failed (from ccdrawu). The latest is now the tag that
  `github.com/<owner>/<app>/releases/latest` leads to, still never a pre-release; with no release yet, the update says
  it cannot find one. The download already came from github.com. No new API: apps only move to v1.3.7

## v1.3.6 — tdp v1.3.5

A patch, with no change in tdp:

- A terminal opens on Windows 10 1809 and later, in a ConPTY: `App.OpenTerminal`, the terminal popup and a panel's
  PTY (`Terminal.Enter`, `Mode.PTY`, `Terminal.Send`) work there as on unix (tdp terminal.1–terminal.4, K10, K11; from
  gittu, the user). The program is found as os/exec finds it, and `Stop` closes its console as closing a console
  window does. A Windows without ConPTY cannot open one and says so on the screen, as other systems do. With no
  `Command` a terminal runs `%ComSpec%` on Windows, `$SHELL` elsewhere. No new API and no new dependency
- On Windows, closing the console window ends `Run` as closing a unix terminal does: the programs in Terminals are told
  to close first and `Run` returns nil, so what main does after it still runs, within the few seconds Windows waits
- On Windows the showcase's PTYs run programs Windows has: cmd and Windows PowerShell; `vi` says there is no editor in
  a terminal there

## v1.3.5 — tdp v1.3.5

A patch, with tdp's:

- Picking up an item of a filtered list sets the filter aside while it is held: the whole list shows, the item at its
  own place, and it moves past the rows the filter hid; dropping it or putting it back brings the filter back as it
  was, its typing row too, the cursor on that item (tdp panel.8, panel.14; panel-199; from kbu, the user). `List.Hold`
  sets the filter aside and `List.Drop` brings it back, so a Drag mode built on `Hold`, `MoveHeld` and `Drop` gets it
  with no change. No new API
- With no answer to OSC 11 there is no fade: an item's other rows take the fade's start flat across the whole inside,
  to the right border; dimmed, the start dims as before (tdp color.2, panel.5; panel-200; from gittu, the user). The
  OSC 11 query goes first, right after the width probes and ahead of the OSC 4s and the DA1, so a multiplexer holding
  the answers behind an unanswered OSC 4 (tmux) no longer makes it miss the wait. The lib's terminal emulator answers a
  program's OSC 11 only when the background is known, so a family app inside fades nothing either

## v1.3.4 — tdp v1.3.4

A patch, with tdp's:

- How a fixed-width slot is padded is the app's own, zeros in front (`01`) or blanks after (`1 `), inside a capsule too;
  blanks padding the end of a capsule's text are part of the text, and a selected part fills them (tdp L2, panel.4;
  L2-2, panel-38; from kbu, the user). Nothing in the lib changes: a panel's title and tabs, a screen chip and a popup's
  tab already keep their trailing blanks as written, count them in the width and fill them when chosen. A test says so

## v1.3.3 — tdp v1.3.3

A patch, with tdp's:

- A mode of the app's own may hold its panel's PTY (tdp K11, K10, terminal.1, terminal.3; K11-28, K10-3, K10-4; from
  ccodu, the user): `Mode.PTY`, on a panel whose Body is a `*Terminal`, holds the PTY while the mode is the innermost
  layer. It shows itself as any mode; every key but `Esc` goes to the program, `Space`, `?`, `q` and `Ctrl-C` too, the
  Terminal's own `Keys` working; `Esc` leaves the mode asking nothing, `OnExit` running, the footer writing `Esc` with
  the mode's `Exit`; two Escs read as one `Alt-Esc` leave it and send one Esc. The Terminal's `ExitKey`, `ExitAsks`,
  `Ends`, `OnLeave`, History and selection stay for a PTY gone into by `Enter`. A `Mode` with `PTY` on another Body
  panics. The showcase's [1] SHELL has Typing mode on `M`
- `Terminal.Send` writes to the program from outside its PTY, such as the Esc that `Esc` on the panel sends (tdp K4,
  K11); nothing while the program does not run
- `Panel.EscDesc` is what the panel's `OnEsc` does, as the key reference writes `Esc`; unset it writes "one level up" as
  before (tdp K4, M5; from ccodu, the user). The panel filter and a level of the items that differ keep their own rows.
  The showcase's [1] SHELL sends the shell an Esc with `Terminal.Send` on `Esc`, and its `?` says so
- `Action.AskFor` may also ask only when this run would carry something plainly wrong into what it makes, such as
  marking a file resolved while it still holds conflict markers (tdp F6; F6-6; from gittu, the user). Only the comment
  changes: `AskFor` already asks or not by the state as the app sees it

## v1.3.2 — tdp v1.3.2

A patch, with tdp's:

- A location row may say work running on its place (tdp panel.10, popup.4, panel-197; from gittu, the user):
  `List.LocationWork` and `Panel.LocationWork`, each going with its own `Location`, follow the where in Green, a space
  between, the loading icon turning in Green where the glyph sits; when it is `""` again the row's own glyph is back,
  or none. With no `Location` the work is the row by itself; cut from the front, the work stays; it dims with the
  focus. What the place is in the middle of stays `Location`'s, in Lavender, `LocationGlyph` telling it. A panel's own
  `LocationWork` with no `Location` makes the row the panel's. The lib keeps the icon turning while a panel on the
  screen has work, as for `Loading`. The showcase's [2] FILES has Merge half done and Push
- A panel's key stays the panel's while its row is not shown (tdp M4, M6; M4-5, M4-6; from gittu, the user): an item
  or panel action Hidden, or with the list empty no target, keeps its key; the body gets it first (a list's `/` its
  filter), then nothing happens, never the global action on the same key. `RunAction` the same. On a panel with tabs
  an action of some tabs stays in `Actions`, Hidden on the others, and its key does nothing there. The key reference
  no longer lists a global key under one of the panel's, its row shown or not
- `Action.Ask` asks every time; `Action.AskFor` may ask only when this run would lose something or reach further than
  it usually does, the same state always asking the same way (tdp F6; F6-1, F6-6). Only the comments change: the lib
  keeps nothing of the time before
- Nothing else in the lib changes for tdp's K3 (Enter by each item as it stands, K3-2 removed; K3-15 only for an
  action whose point is adding), K13 (K13-2, K13-6), M3 (an action may have no hotkey) and panel.14 (an action on an
  item of the filtered list keeps the filter, panel-198): the lib already lets the app do so. Tests and coverage follow

## v1.3.1 — tdp v1.3.1

A patch, with tdp's. Everything since v1.3.0, the betas v1.3.1-beta.1 and beta.2 included:

- Panels that follow a leading panel (tdp L5, L5-4; from gittu): `Screen.Following` lists the places that follow,
  `Screen.Leads` what each leading panel shows there (`Lead{Panel, Shows}`, `nil` hiding a place). When the focus
  moves to a leading panel, the lib puts its panels in those places, the same every time; moving into them changes
  nothing. Numbers go by place: a place keeps its `[N]` whatever it shows, a hidden one too, its digit doing nothing
  while it is hidden. `Screen.Hidden(i)` lets the app's `Layout` give a hidden place's room to its neighbour; with no
  `Layout` the shown places share the width. The showcase has a [R]EVIEW screen
- `AddScreen` takes an `Enter` that sends the focus to a panel's details when the details are on the screen whenever
  that panel has the focus (tdp K3, L5; from gittu): in a place that does not follow, or in the `Shows` of every
  leading panel that can be the last to have had the focus, a leading panel's own, a following panel's those showing
  it. Before, only the panels of `Screen.Panels` counted, so a leading panel's details in its own `Shows` were
  refused. The actions of the panels only the following places show are checked too
- An item of several rows fades out (tdp panel.5, panel.9, panel-181 and panel-196 reworded; from gittu, the user;
  the bar and underline of v1.3.1-beta.1 are gone): the cursor stays on the first row with its arrow; the item's
  other rows keep their text's colours on a background fading out across the inside, from the first row's block
  colour dimmed twice (Subtext1 `#2f313c`, the row's own colour, Yellow `#3c3733` for an anchor or a held row) into
  the terminal's own background, `lerp(start, background, 1 − (1 − x)³)`, a cell within 2 of it unpainted, the
  arrow's cells too. Without the focus (T2) and under a popup (F8) only the start dims, so the fade still ends in
  the terminal's background
- The terminal's background is asked for at startup with the palette (tdp color.2, color.4): `Probe` sends OSC 11
  before DA1, Base with no answer. The lib's terminal answers a program's OSC 11 with it, no longer with Base
- Opening an item's note goes in the App Log, `Opened the note of <item>`, written by the lib (tdp panel.18, note.7;
  from webu): a list's row by its first cell, else the note's first line. The head coming and going does not
- The READMEs no longer say that `App.Notify` joins a late notice into the start's toast: each notice is a toast of
  its own, stacked

## v1.3.1-beta.2 — tdp v1.3.0

- Panels that follow a leading panel (tdp main, L5, L5-4; from gittu, the user): `Screen.Following` lists the places
  that follow, `Screen.Leads` what each leading panel shows there (`Lead{Panel, Shows}`, `nil` hiding a place). When
  the focus moves to a leading panel, the lib puts its panels in those places, the same every time; moving into them
  changes nothing. Numbers go by place: a place keeps its `[N]` whatever it shows, a hidden one too, its digit doing
  nothing while it is hidden. `Screen.Hidden(i)` lets the app's `Layout` give a hidden place's room to its
  neighbour; with no `Layout` the shown places share the width. The showcase has a [R]EVIEW screen

## v1.3.1-beta.1 — tdp v1.3.0

- An item of several rows is closed like a bracket (tdp main, panel.5, panel.9, panel-181 reworded, panel-196; from
  gittu, the user): the cursor's item keeps its other rows' own background and colours, no Surface1; a bar (`▌`,
  U+258C) in the cursor's colour hangs down the inside's first cell beside them, and the item's last row is
  underlined across the inside in it (SGR 58; a terminal that cannot colour an underline uses each cell's text
  colour). An anchor of several rows gets the same marks in Yellow, kept with the cursor on it. A blurred panel dims
  an underline's colour with the text
- Opening an item's note goes in the App Log, `Opened the note of <item>`, written by the lib (tdp main, panel.18,
  note.7; from webu): a list's row by its first cell, else the note's first line. The head coming and going does not
- The READMEs no longer say that `App.Notify` joins a late notice into the start's toast: each notice is a toast of
  its own, stacked (pushed to main after v1.3.0)

## v1.3.0 — tdp v1.3.0

A minor, with tdp's. Everything since v1.2.21, the betas v1.2.22-beta.1 to beta.3 included:

- `<app> update` in the lib (tdp E1, E1-9, E1-10): `terminu.SelfUpdate{App, Version, Owner, Tap, Source, Then,
  After}.Run(stdout, stderr)` brings the app to its latest release the way it was installed (Homebrew, the install
  script or a download, Scoop printing the command), says so when it is the latest or newer, and stops with why and
  what to do for a build from source or a folder it cannot write in, never asking for more rights
- A sign, a panel that only tells (tdp panel.17): `Panel.Sign`, `SignLit` or `SignDim`; no `[N]`, passed by `Tab` and
  the digits, no hint, no scrolling, the panels that take the focus numbered among themselves
- Toasts stack (tdp toast.2, toast.3): the new one at the bottom pushing the others up, each its own time, at most
  three, the same words one toast with a count (`INFO ×3`), `Esc` the oldest first. `App.Notify` makes a toast of each
  notice: no merging, no late join
- An item's note (tdp panel.18, K13): `Panel.Note`, `Mode.Note`, `NoteSpot`; its head under the item, `i` opening it
  as a viewer anchored there, above the item when there is no room below. It replaces the inspect toast:
  `Panel.Inspect` and `Mode.Inspect` stay deprecated in v1.3.0, still working, and go in the next minor
- The App Log draws each entry as a toast's row (tdp note.7, note-108): control characters, a colour code's ESC too,
  by name in Red, never applied
- The key's letter the app picks to mark (tdp M5-1): a label that writes its brackets itself (`Stage [a]ll`) is drawn
  so, and the key reference writes it without them (`Stage all`)
- K13: `i` opens a note, `x` and `X` only for removing for good (coverage rows); the showcase's Import moves to `I`
- The showcase: `showcase update`, signs on [K]INDS, notes on the pods not running, `Toast: a colour code in a name`

## v1.2.22-beta.3 — tdp v1.2.20

- Toasts stack (tdp main, toast.2, toast.3, toast-13, toast-14, toast-29; the user): a new one comes at the bottom,
  where the toast always was, and pushes the ones showing up; each keeps its own time and leaves when it is up, the
  others closing the gap; at most three show, a fourth pushing the oldest out (its words are in the App Log). The same
  words as a toast showing, of the same kind, make no new one: that one's time starts over and its title counts them
  (`INFO ×3`); the App Log still gets an entry each time. `Esc` closes one a press, the oldest first, before any other
  popup; `Esc:close` is on the oldest only. One way for every toast: `App.Notify` no longer merges a start's notices
  into one toast, nor joins a late one (E3-37 reworded, E3-43 gone): each notice is a toast of its own
- An item's note replaces the inspect toast (tdp main, panel.18, panel-192 to panel-195, K13-4; the user):
  `Panel.Note` (`Mode.Note` in a mode) gives the note of the item under the cursor. While the cursor rests on such an
  item its head shows right under it, a small box with U+F02FD and `i`, over the row below, taking no key; `i` opens
  it, a viewer titled `NOTE` anchored under the item, unfolding from the head, at most half the panel high, long lines
  wrapped, with the viewer's scrolling, selection mode and `/` search; `Esc` closes it back to its head. On the panel's
  last row the head and the note go above the item. The lib puts `[i] Note` among the panel's actions (off on an item
  with none) and `i` among a mode's keys; a panel with notes takes no action of the app's on `i` (`AddScreen` panics).
  `List` tells where its cursor's item is; a body of the app's own implements `NoteSpot`. `Panel.Inspect` and
  `Mode.Inspect` are deprecated and still work for one minor version (webu moves at its next release)
- The showcase: [1] PODS has notes on the pods that are not running; Import in the Namespace menu moves to `I`;
  `Coming later` is gone
- Coverage rows for panel-192 to panel-195, toast-29 and K13-4; toast-13, toast-14, E3-37, E3-41 and E3-42 reworded;
  the inspect toast's rows and E3-43's gone
- In the narrow layout the focused panel's number is its own among the panels that take the focus, as signs need

## v1.2.22-beta.2 — tdp v1.2.20

- A sign, a panel that only tells (tdp main, panel.17, K1, K2, panel-188 to panel-191; from tetru, the user):
  `Panel.Sign`, `terminu.SignLit` or `terminu.SignDim`, the app's pick for each. It is laid out with the other panels
  and drawn as one without the focus, its label alone; the panels that can take the focus are numbered among
  themselves (`[N]`, the digits, `Tab|1–N`, `?`'s `1–N`), and Tab, Shift-Tab and the digits pass it by. A lit sign is
  never dimmed, a dim one always is; under a popup both dim. No hint, scroll position, actions or tabs (`AddScreen`
  panics on `Actions` or `Tabs`, on a screen of signs alone, and on a sign as a list's details). It does not scroll:
  a `Pager`'s lines that do not fit are cut at the bottom, the last row shown ending in `…`. The showcase's [K]INDS
  has a lit LEGEND and a dim SUMMARY
- `<app> update`'s two answers are tdp's now (tdp main, E1, E1-10; the user): a version newer than the latest release
  says so, exit 0; Scoop prints the command, exit 0. Nothing changes from beta.1
- Coverage rows for panel-188 to panel-191; E1-10's row follows tdp

## v1.2.22-beta.1 — tdp v1.2.20

- `<app> update` in the lib (tdp main, E1, E1-9, E1-10; the user): `terminu.SelfUpdate{App, Version, Owner, Tap,
  Source, Then, After}.Run(stdout, stderr)` gives the exit status. It brings the app to its latest release, never a
  pre-release, the way it was installed: Homebrew runs `brew upgrade <Tap>/<App>`; the install script's or a
  download is replaced by the release for this OS and arch from `github.com/<Owner>/<App>`, checked against its
  `checksums.txt` (on Windows the old file moved to `.old`); Scoop prints the `scoop update <app>` to run. Already
  the latest it says so, exit 0; built from source (`Version` "dev" or empty) or with no right to write where the
  file is, it says why and what to do, exit 1, never asking for more rights. `After(exe, updated)` is what the app
  does once at the latest. It needs the release files named as the family's goreleaser template names them, as
  every member's are. A version newer than the latest release (a beta) says so, exit 0
- The showcase has `showcase update`: never released, it is a build from source, and says so
- Coverage rows for E1-9 and E1-10

## v1.2.21 — tdp v1.2.20

Everything since v1.2.20, the betas v1.2.21-beta.1 to beta.3 included:

- A list's Diff mode may show its diff in the list's details panel (tdp panel.9 "With a details panel", K11,
  panel-185 to panel-187; from gittu): `DiffMode.InDetails`, the app's pick, and `DiffMode.Noun`. The mode spans the
  list and its `Panel.Details`, both frames in the mode's colour with `Diff`; the details follow the cursor with the
  anchor's diff (UNIFIED, or the items that differ with their marks and the location row), an empty state on the
  anchor, on a row the same as it and on a row it cannot diff, the details' Red error state on a side it cannot
  read, never a toast or an error popup. The diff key or `Enter` on the list sends the focus to the details; `Esc`
  goes back the way the user came; `Tab` and the two digits move between them. `AddScreen` panics when the list's
  `Details` is not another panel of the screen
- An E3 toast coming after the start joins the start's while it still shows (tdp E3 "Coming later", E3-43; from
  kbu): `App.Notify` does it by itself, a row more, the kind the strongest again, its time starting over; once that
  toast is gone it is a toast of its own. The App Log keeps an entry a row
- A panel in a mode hints the mode's keys on its bottom border, not its own actions (tdp K11, panel.1; from gittu)
- D is the Diff mode's key in every app, x and X delete (tdp K13; from kbu): the lib has no default key for the Diff
  mode, so only `DiffMode.Key`'s doc and the READMEs' example change; the showcase follows
- The showcase: `[2] FILES` switches its Diff to `[3] CHANGES` with `Diff in [3]`; Dialogs has `Coming later`
- The coverage has rows for K13-1 to K13-3, E3-41 to E3-43 (E3-41 and E3-42 the app's), panel-185 to panel-187 and
  the mode's hint

## v1.2.21-beta.3 — tdp v1.2.19

- A panel in a mode hints the mode's keys on its bottom border, not its own actions, which do not work there (tdp K11,
  panel.1; from gittu): `D|Enter:diff` in the Diff mode, `Enter:drop` in an app's Drag, a key that cannot be pressed
  now drawn off (left out with `HintPressableOnly`), the movement keys and the core keys the footer has (Space, ?,
  Esc) left out as ever. A Diff mode shown in the details hints each panel's own layer. Out of the mode the panel's
  actions are back. The modes in popups (a viewer's selection, a reorder's Drag) already hinted theirs. No API change

## v1.2.21-beta.2 — tdp v1.2.19

- An E3 toast coming after the start joins the start's (tdp main, E3 "Coming later", E3-43; from kbu, the user): a
  namespace or a kind the app can ask a cluster about only once its screen is open goes to `App.Notify` as ever, and
  while the toast `Notify` showed is still on screen it joins it, a row more, the kind the strongest again and its
  time starting over; once that toast is gone (its time up, `Esc`), it is a toast of its own. The App Log keeps an
  entry a row. An ordinary toast is not joined. The showcase's Dialogs has `Coming later`
- What a Diff mode shown in the details says on a row it cannot diff, and on a side it cannot read, is now tdp's
  (tdp main, panel.9, panel-187; the user chose the way beta.1 did it): `Can't diff <row> with <anchor>`, and the
  details' Red error state `<side>: <error>`, no error popup. Nothing changes from beta.1; `DiffMode.InDetails`'s doc
  says so
- Coverage rows for E3-43 and panel-187

## v1.2.21-beta.1 — tdp v1.2.19

- A list's Diff mode may show its diff in the list's details panel (tdp main, panel.9 "With a details panel", K11,
  panel-185, panel-186; from gittu, the user): set `DiffMode.InDetails` (the app's pick; off is as before). The mode
  spans the list and its `Panel.Details`, both frames in the mode's colour with `Diff`, the heavy line on the one
  with the focus, which stays on the list. The details follow the cursor with no key: the anchor against the row
  under the cursor, UNIFIED for text, or the items that differ with their marks and the location row `<anchor> ↔
  <the other>`; on the anchor `Move to another <Noun> to diff with <anchor>` (`DiffMode.Noun`, `item` when empty),
  on a row the same as it `No differences between a and b`, no toast. The diff key or `Enter` on the list sends the
  focus to the details, where it opens an item's diff or goes in; `Esc` goes back the way the user came: the diff,
  a level, the details (`Esc:back`), the list with the anchor kept, out of the mode. `Tab` and the two panels'
  digits move between them; the other panels wait. On a row it cannot diff the details say `Can't diff <row> with
  <anchor>`, and a side that cannot be read is the details' error state, in Red, not an error popup (not in tdp yet;
  for now). `AddScreen` panics when the list's `Details` is not another panel of the screen
- D is the Diff mode's key in every app, x and X delete (tdp main, K13, K13-1 to K13-3; from kbu, the user): the lib
  has no default key for the Diff mode, so only `DiffMode.Key`'s doc and the READMEs' example change. The showcase's
  `[1] PODS` has its Diff on `D`, its Drag on `r` (`D[r]ag`) and `[X] Delete marked`; `[2] FILES`' Diff is on `D`,
  and `Diff in [3]` switches it to show in `[3] CHANGES`
- The coverage has rows for panel-185, panel-186, K13-1 to K13-3, E3-41 and E3-42 (the last two the app's), and the
  rows that still said `C` for the Diff say `D`

## v1.2.20 — tdp v1.2.19

Everything since v1.2.19, the betas v1.2.20-beta.1 and beta.2 included:

- The Compare mode is the Diff mode (tdp panel.9, note.8; the user): the mode's name `Diff`, the action `[C] Diff`
  (`C|Enter:diff`), the menu title `DIFF MODE`, the toasts and the error popup's title say Diff. The API is `DiffMode`
  and `App.DiffModeAction`; `Compare` and `CompareAction` stay as deprecated aliases, so code on them still builds, and
  go in a later minor version
- Room left over (tdp panel.5, panel-184; from gittu, the user choosing after seeing all four): when every column
  shows its widest value and none is taken away, `List.Spread` says where the rest goes, the app's pick for each list:
  `SpreadEnd` (the default, as before), `SpreadFill` (to the column marked `Column.Fill`), `SpreadEven`, `SpreadGaps`
- The coverage's M5-32 row says what was decided about `Open showcase to move it aside`

## v1.2.20-beta.2 — tdp v1.2.18

- The Compare mode is the Diff mode (tdp main, panel.9, note.8; the user): the mode's name on the frame `Diff`, the
  action `[C] Diff` (`C|Enter:diff`), the menu title `DIFF MODE`, `Press [Esc] to leave Diff first`, `Diff ended: <row>
  is gone`, the error popup's title `Diff`, the list gone into's `Enter:diff`. The API follows: `DiffMode` and
  `App.DiffModeAction`; `Compare` and `CompareAction` stay as deprecated aliases, so code on them still builds, and go
  in a later minor version. `DiffMode.Split` stays deprecated
- Room left over is committed (tdp main, panel.5, panel-184; the user chose after seeing the four on gittu): no longer
  a trial. `SpreadPack` is now `SpreadEnd`, after tdp's "at the end"; `SpreadFill`, `SpreadEven`, `SpreadGaps` and
  `Column.Fill` stay. The showcase's `[1] PODS` goes round the four with `Room left over`, `NAME` the column that fills

## v1.2.20-beta.1 — tdp v1.2.18

- A trial, not committed API: where a list's room left over goes when every column already shows its widest value,
  to choose from on a real list (gittu's). `List.Spread`: `SpreadPack` (the default, as before: at the row's end),
  `SpreadFill` (all of it to the column marked `Column.Fill`), `SpreadEven` (the narrowest columns widened first,
  until the columns are as even as the room lets them be; a wider one kept, numbers right-aligned), `SpreadGaps` (every
  gap between columns widened alike, by 4 cells at most, the rest to the `Fill` column or the row's end). Short of
  room, every one is Pack. tdp has no word on it yet: what stays, and its names, may change before the stable release
- The coverage's M5-32 row says what was decided about `Open showcase to move it aside` instead of pointing elsewhere

## v1.2.19 — tdp v1.2.18

Everything since v1.2.18, the betas v1.2.19-beta.1 to beta.5 included:

- A panel that shows a difference draws it as UNIFIED does, never as a tool prints it: `Pager.SetDiff(anchor, other)`;
  what holds many (a new folder, a commit) lists the items that differ with their marks: `Pager.SetDiffItems(items)`;
  `Enter` on either is the panel's own `App.OpenDiff` (tdp note.8, note-103, note-106; from gittu)
- The comparison is titled `DIFF` with its two tabs; its first row names the two sides, Lavender, right under the top
  border in the top padding's place, folded before `↔` and after a `/` and never cut; it is as wide as the terminal
  but 2 (tdp note.8, note-107, F7-17, popup-15; from gittu)
- Going into a list of the items that differ, the compare mode and `App.OpenDiff` clear the panel's filter first; an
  app's own action that changes what a panel lists or puts its cursor on an item calls `List.ClearFilter()` first (tdp
  panel.14, panel-180; from gittu)
- A list item can take rows under its first: `Row.Below []BelowRow`; the cursor on its first row, the rest lit
  Surface1; moving, `N of M` and scrolling count items; the filter matches any of its rows (tdp panel.5, panel-181 to
  panel-183; from gittu)
- With no screen, what E3 says goes to stderr in the TUI's words: `Notice.Lines()`, `NoLongerUsedLines(paths...)`,
  `CannotReadText(path, err)`; `ProbeResult.Lines()` is what `<app> iconwidth` prints (tdp E3-40, E1-3; tdp #24). The
  README's quick start and `examples/minimal` write `Run`'s error after `<app>: ` and exit 1; the README has sections
  on the command line and on what a read the app repeats on its own records (tdp E1, note-104, note-105)
- A textarea that opened empty checks its text on Enter even with nothing typed, so one that may not be empty is an
  error and stays open; new `Textarea.Unchanged`, as `TextInput`'s (tdp K3; tgo #7, from gittu)
- The README's section on a file the app can't read has a key the app doesn't read and outside the TUI (tdp E3)

## v1.2.19-beta.5 — tdp v1.2.17

- A location row in a popup takes the top padding's place, right under the top border as in a panel; the padding below
  stays (tdp's next release, popup.1, popup-15; from gittu). The comparison's first row, its two sides, is the one
  there is: no blank row above it, folded rows and all, the popup a row shorter

## v1.2.19-beta.4 — tdp v1.2.17

- With no screen, what E3 says goes to stderr a line each after `<app>: `, in the TUI's words (tdp's next release,
  E3-40; tdp #24). Three of those sentences were the lib's own and out of reach; now each comes from a function that
  needs no App, the TUI using it too: `Notice.Lines()` (its row, then each WARN Notify logs for it, a misfit's
  included), `NoLongerUsedLines(paths...)` (`NoLongerUsed`'s entries) and `CannotReadText(path, err)` (what
  `MoveAside`'s `Esc` leaves `Run` with, the home folder written `~`)
- `ProbeResult.Lines()` is what `<app> iconwidth` prints: `icon 2 (probe)`, `powerline 1 (TERMINU__POWERLINE_WIDTH)`,
  each width with where it came from (tdp's next release, E1-3; tdp #24)
- The README's quick start and `examples/minimal` write `Run`'s error to stderr after `<app>: ` and exit 1, not
  `log.Fatal` (tdp E1); the README has a section on the command line. The showcase's command line follows E1:
  `Unknown command "x"`, `showcase iconwidth`, and `showcase settings`, which says on stderr what the TUI says at a
  start, the settings alone on stdout (`settings broken`: a file it can't read, exit 1)
- A list item can take rows under its first (tdp's next release, panel.5, an item of several rows; from gittu): new
  `Row.Below []BelowRow`, each a row of cells under the columns, its last cell with text running on to the row's end.
  The first row keeps the columns, the header and the tick; the cursor is drawn on it, the rows below lit with it,
  Surface1 across, their text in its own colours, no arrow. Moving, `N of M` and scrolling count items, a page moving
  by the items its rows hold, the item under the cursor always in sight whole; the filter matches an item by any of
  its rows. The showcase's `[1] PODS` has its events' messages under them on the `EVENTS` tab

## v1.2.19-beta.3 — tdp v1.2.17

- The comparison is titled only `DIFF`, its `UNIFIED` and `SPLIT` tabs after it, so the tabs always show (tdp's next
  release, note.8). Its first row names the two sides, `<anchor> ↔ <the other>` as the app names them, in Lavender as
  a location row is, fixed at the top as the lines scroll; too long, it folds before `↔` and then after a `/`, never
  cut with `…`. The list gone into keeps `<anchor> ↔ <the other>` for its location row (from gittu)
- The comparison is as wide as the terminal but 2, with no 120-column cap, SPLIT's two sides sharing it; its height
  is as F7 has it, and other viewers keep the cap (tdp's next release, F7; from gittu)
- A textarea takes Enter as a one-line input does (tdp K3): one that may not be empty and opened empty is an error
  with nothing typed, the popup kept open, never a silent close; new `Textarea.Unchanged` runs when Enter takes the
  text it opened with, as `TextInput`'s does, so an action opened with a text ready goes on with it (tgo #7, from
  gittu)

## v1.2.19-beta.2 — tdp v1.2.17

- tdp's next release (panel.14) has an action of the app's own that changes what a panel lists, or puts its cursor on
  an item, clear the panel's filter first, whether or not it hides the item; the focus leaving still keeps it. The
  lib's own two do it: the compare mode going into the list of the items that differ, and `App.OpenDiff` going into
  one; back up, the panel lists every row, the cursor where it was. An app's own action calls `List.ClearFilter()`
  first (from gittu)
- A panel showing the change of what holds many (a folder that is new, a commit) lists the items that differ with
  their marks, never their bare names, and `Enter` goes into that list (tdp's next release, note.8): new
  `Pager.SetDiffItems(items)` draws each item's mark in its colour and its name as the list going in draws them;
  `Enter` is the panel's own action, `App.OpenDiff` with the same items (from gittu). The showcase's `[3] CHANGES`
  lists `releases/v2/`, new since the last commit, all `+`
- The showcase's watched file follows tdp's next note.7 for what a read the app repeats on its own records: a change
  is one INFO entry saying what, nothing new nothing, a failure toasts and records the first time only, a different
  one again, and a read that works again is one INFO entry with no toast; the README says so

## v1.2.19-beta.1 — tdp v1.2.17

- tdp's next release (note.8, "In a panel") has a panel that shows a difference draw it as UNIFIED does: only the
  parts that differ with 3 lines around, the separators, both line numbers, `-` Red, `+` Green, never a tool's own
  output (`git diff`'s headers and `@@` lines), and `Enter` on it opening the comparison. `Pager.SetDiff(anchor,
  other)` draws it, laid out again as the panel's width changes; the same text on both sides is the Pager's empty
  state; `Enter` is the panel's own action, `App.OpenDiff` (from gitreu). The showcase's Inputs has `[3] CHANGES`,
  the file under `[2]`'s cursor against its last commit
- The README's section on a file the app can't read has a key the app doesn't read (kept, its INFO entry `Not read`
  or `No longer used`) and outside the TUI (no file touched, the problem shown there), from tdp v1.2.17's E3

## v1.2.18 — tdp v1.2.17

Everything since v1.2.17, the beta v1.2.18-beta.1 included:

- Comparing two rows that hold many (two directories, two namespaces, two commits) goes in to a list of the items
  that differ (tdp panel.9): each item's mark first (`+` Green, `-` Red, `~` Peach), the same ones left out, the
  location row and each item's comparison named with its two sides as the app names them, `Enter` opening a
  comparison or going in again, `Esc` back up a level at a time. `Compare.Many`, `Compare.Items`, `DiffItem` and
  `DiffMark` do it (from gitreu)
- An action of the app's own that shows two versions of one item opens the same comparison, and one whose change
  holds many goes in to the same list (tdp note.8): `App.OpenDiff(panel, item)`. An action that shows something
  else in that panel calls `Panel.LeaveDiff()` first, leaving every such list, as `Esc` pressed until the panel's
  rows are back; nothing when there is none (from gitreu)
- Every comparison opens on UNIFIED, and the tab chosen is not kept (tdp note.8). `Compare.Split` does nothing now:
  it is deprecated, kept so that code setting it still builds, and goes in a later minor version
- A key the app never read (a typo) is kept as one it no longer reads, its INFO entry saying `Not read`; outside the
  TUI (a screen not part of it, output printed for another program to show) nothing is written and the problem is
  shown there (tdp E3, from ccdrawu): the settings file and those screens are the app's own, so the lib has nothing
  to do

## v1.2.18-beta.1 — tdp v1.2.16

- tdp's next release (panel.9) has comparing two rows that hold many (two directories, two namespaces, two
  commits) go in to a list of the items that differ instead: each item's mark first, `+` Green for one only the other
  has, `-` Red for one only the anchor has, `~` Peach for one both have, changed, the same ones left out; the location
  row the two sides as the app names them; `Enter` opening an item's comparison, titled with its two sides, or going
  in again, `Esc` back up a level at a time to the mode with the anchor kept. `Compare.Many` says which rows hold
  many and `Compare.Items` gives the items, each a `DiffItem` (`Mark`, `Name`, `Anchor`, `Other`, `Text` or `Items`)
  with its `DiffMark` (`DiffAdded`, `DiffRemoved`, `DiffChanged`). A row that holds many and one that does not are
  not compared (from gitreu)
- tdp's next release (note.8) has an action of the app's own that shows two versions of one item open the same
  comparison, the older the anchor, and one whose change holds many (a commit against the one before it) go in to
  the same list. `App.OpenDiff(panel, item)` does it, out of a mode, the list in the panel in place of its rows until
  `Esc` brings them back; UNIFIED or SPLIT is kept while the app runs. The compare mode goes through it too
- The showcase's Inputs `[2] FILES`: `H` compares a file with its last commit, `K` goes into the last commit, and `C`
  on the `FOLDERS` tab compares `releases/v1/` with `releases/v2/`

## v1.2.17 — tdp v1.2.16

Everything since v1.2.16, the beta v1.2.17-beta.1 included (the lib's code is that of beta.1; the showcase's toast
now starts with a capital, as E3's example does):

- A value naming an entry of the user's own data that is not there (a setting naming a profile deleted by hand) is
  not a value that does not fit (tdp E3): no `.bak`, the file left as it is, the default for this run, a Warning toast
  with its WARN, and the value shown as written, its label Red. The lib has it already: `App.Toast` logs every toast
  in the same words, `Field.Err` turns the label Red, and the field's select opens with `Selected: -1` while the
  entry is gone. The showcase's SETTINGS has a Profile row and `Profile gone` in its Space menu (from locku)
- What one start has to say comes in one toast (tdp E3): a row each in the order it happened, its kind the
  strongest, while the App Log has an entry each at its own kind. `Notice`, `MisfitNotice` and `App.Notify` do it;
  `DidNotFit` is now `Notify(MisfitNotice(...))`, the same for its callers. The showcase's Dialogs has "Several at
  one start"
- A screen not part of the TUI that cannot read a file touches no file and shows which and why (tdp E3): that
  screen is the app's own, so the lib has nothing to do

## v1.2.17-beta.1 — tdp v1.2.15

- tdp's next release (E3) has a value naming an entry of the user's own data that is not there (a setting naming a
  profile deleted by hand): not a value that does not fit, so no `.bak` and the file left as it is, the default for
  this run, a Warning toast with its WARN, and the value shown as written, its label Red. The lib has it already:
  `App.Toast` logs every toast in the same words, `Field.Err` turns the label Red, and the field's select opens with
  `Selected: -1` while the entry is gone. The showcase's SETTINGS has a Profile row and `Profile gone` in its Space
  menu (from locku)
- tdp's next release (E3) joins what one start has to say in one toast, a row each in the order it happened, its kind
  the strongest, while the App Log has an entry each at its own kind. `Notice`, `MisfitNotice` and `App.Notify` do
  it; `DidNotFit` is now `Notify(MisfitNotice(...))`, the same for its callers. The showcase's Dialogs has "Several
  at one start"

## v1.2.16 — tdp v1.2.15

- A file of the app's own with values it can't use or entries that don't fit is not one it can't read (tdp E3):
  `KeepAside(path)` copies it to the next free `.bak` (never over another, with its mode), and the app writes it again
  with its defaults. `App.DidNotFit(path, copy, misfits...)` gives one Warning toast, "3 values in config.yaml did not
  fit: defaults used, yours kept in config.yaml.bak", and a WARN in the App Log for each `Misfit`;
  `DidNotFitText` is that sentence for stderr with no screen. When the copy cannot be made, `KeepAside`'s error is the
  Error toast's words, "config.yaml.bak could not be made: <why>; config.yaml left as it was": the file is not written
  again, and `DidNotFit(path, "", misfits...)` writes the WARNs alone (from locku)
- `App.Report(v)` opens a success report too long for a toast in a read-only viewer that `Enter` closes as well as
  `Esc` (not in the selection mode), and logs it as a Success (tdp toast.2, note.1, note.3; from locku)
- A one-value-per-row panel draws at most five options in place, as a form does: more panics as it draws (tdp
  radio.1). Options that are the user's own data always go in a select or a checkbox popup, however many there are;
  `FormField.Options` and `Field.Options` say so, and it is the app's to keep (tdp radio.1, checkbox.1; from locku)

## v1.2.15 — tdp v1.2.14

- With a selection mode's Space menu or key reference open, a re-read that takes the selection away says so in a note
  over them, drawn as an error popup in Peach with the Warning toast's glyph; content that cannot be read, in a Red
  error popup; Enter and Esc close it and them together, back to the view (tdp note.9, note-99, note-100). A viewer's
  `ReadAgain` does it itself (`READ AGAIN: <Subject>`). `CannotReadAgain(v, message...)` now takes the app's words and
  returns a Cmd: an Error toast, or with that menu open `CANNOT READ: <Subject>`, the words and "The selection is
  gone"; a call with no words still compiles and says nothing. `App.SelectionGone(p, kind, title, message...)` is the
  same for an app's own selection mode on a reader of its own in a panel, called before it leaves the mode: leaving a
  mode with such a note over its popups keeps them, to close with the note (from catu)

## v1.2.14 — tdp v1.2.13

- Content read again while it is shown (tdp note.9): `App.ReadAgain(v, lines)` puts a source read again in an open
  viewer, as if it had just been opened on it. It goes to the new end when its end was in sight (not in the selection
  mode) or when the lines are fewer; the line numbers' column only widens; the lib's search is found again, the first
  hit at or after the current one current (the first of all when none is), the view not moved, and with none left the
  Info toast of a search that finds nothing; the selection mode keeps its positions only: where the selection started
  gone, back to Visual, the cursor's place gone, out of the mode, each with a Warning toast naming the viewer's subject.
  `App.CannotReadAgain(v)` leaves the selection mode with no toast of the lib's, for the app's Error toast.
  `Pager.ReadAgain(lines)` follows the end with `Follow`; `SetLines` stays new content (from catu)
- The open App Log no longer follows its end in the selection mode (tdp note.9): the view and the cursor stay. When it
  is full and its oldest entries go, what is in sight, the cursor and where the selection started stay on their entries
- A `Pager` that takes lines while it is open sets `Follow` (tdp note.9); content read again from a source that
  changed is not streaming, so `Panel.Stream` stays off for it (tdp T2). Comments only
- tdptest: a time the app took when its timer fired is earlier than `Driver.Now()` after it, the clock moving on with
  the animations an input plays and to the end of an `Advance`; `Driver.Now` and the README say so, and to check such
  a time between `Now` before and after (from catu)

## v1.2.13 — tdp v1.2.12

- A panel may show one lasting status of the app's own on its frame (tdp panel.1, color.2): `Panel.FrameStatus` with a
  `Glyph`, a short `Text`, the `Corner` the app chooses and a `Kind`. It goes on the inner side of what its corner
  has, a space either side and a segment between: after the capsule chain and the loading icon, left of the mode name,
  after the hint, or left of a search's status and the scroll position. It is in the frame's colour, Peach or Red with
  `StatusWarning` or `StatusError`, those dimmed on a panel without the focus, a streaming one too. On a border too
  narrow it is the first thing to go, whole, and it comes back when there is room. Panels without one draw as before;
  popups have none (from catu)
- A `Space` action that is half of a pair under one verb goes first in the footer as that pair (`j|Space:move`, tdp
  K11, screen.2): the lib writes a `ModeKey`'s `Key` as the app gives it, so nothing changes; a test shows it (from
  tetru)

## v1.2.12 — tdp v1.2.11

- In a mode of the app's own, the user may put one of its actions on `Space` (tdp K11, K5, screen.2, menu.4): a
  `ModeKey` with a `Do` taking `Space` is that action. `Space` then does it, nothing while it is disabled, and the mode
  has no Space menu; the footer writes it first, where `Space:menu` was, `NoFooter` or not; `?` lists it among the
  mode's keys and no longer lists `Space` among the core keys. A `ModeKey` taking `Space` with no `Do` is still the core
  key, `Space` opening the menu; in layers the innermost one decides. Never putting one there by default, refusing a
  second, the Warning saying what `Space` does now, taking `NoFooter` off the keys only the menu listed, and keeping
  `Space` for the menu in a mode of tdp's are the app's (from tetru)

## v1.2.11 — tdp v1.2.10

- In a mode of the app's own, where a popup it opens goes back to when it is cancelled or closed (the mode, or the Space
  menu it was opened from) is the app's, and so is whether that menu stays under it; the popup itself is drawn and
  answered as its component (tdp K11, F4, T1, confirm.3, menu.4). The lib does not change: a row of the mode's Space
  menu closes the menu before `ModeKey.Do` runs, so a popup opened from there goes back to the mode, not to the menu,
  as the comment on `ModeKey.Do` and the README now say. A test covers it (from tetru)

## v1.2.10 — tdp v1.2.9

- A panel of one value per row may put its rows in groups (tdp panel.12): `Field.Group` names the group a field is in,
  as `Row.Group` does for a list. A group's fields stay together, the groups in the order they first appear; each group
  has a title in Overlay0, its fields two cells further in, and the values start in one column down the panel. A panel
  with groups draws no header, even with `Header` set; `N of M` counts fields only, and the "what each row is" section
  of `?` follows the panel's order, with no group titles. With groups every field is in one: a field that fits no group
  goes in a group of its own (`Other`), and the same goes for `Row.Group` (tdp panel.11). Without `Group` nothing
  changes (from tetru)

## v1.2.9 — tdp v1.2.8

- Once the user sets the letter of an arrow key or `PgUp|PgDn` to something else in a mode of the app's own, the
  arrow key keeps the mode's default, and the mode's `?` writes it after the key the user chose, on the row of what
  it does (tdp K11, K12): moving left set to `a` is `a|←`. The lib tells this from the default by `Keys` alone: an
  arrow key with its letter in the same `ModeKey`'s `Keys` is that letter and is not written. The footer and the
  Space menu write the chosen key alone (from tetru)
- `ModeKey.Ref` gives the rows the mode's `?` writes for a key, in its place, instead of `Key` and `Desc`, drawn
  disabled with it; the footer and the Space menu stay as they are. One item uses `|` one way only (tdp M5), so a
  pair, one way each half, whose one half the user moved is two rows there: `Enter|PgDn rotate left` and
  `k rotate right` in `?`, `Enter|k:rotate` in the footer. Without `Ref` nothing changes (from tetru)

## v1.2.8 — tdp v1.2.7

- tdp v1.2.7 lets the user set `Enter` and the movement keys too, in a mode of the app's own whose keys the user sets
  (tdp K11, K12). The lib takes them already: a mode gives every key but the core ones to its `ModeKey`s. A movement
  moved to another key goes in that `ModeKey`'s `Keys`, still `NoFooter`; the arrow keys and `PgUp|PgDn` stay where
  the mode put them by default, and do not follow a letter whose action the user moves or sets. `Enter` counts as a
  core key there whatever it does: listed in `?`, it need not be in the Space menu or the footer. Refusing the keys
  that stay fixed is the app's, as before (from tetru)
- `g` alone is a key of a mode where none of its keys is a pair starting with `g` (tdp K11, K12); with one, `g` waits
  for the key after it, as before. A mode's own pairs other than `gg` now reach it too
- In a mode's Space menu, a row on a key the menu moves with (`h`, `k`) runs by `Enter`, and the menu's `?` no longer
  lists that key for the row next to the same key for moving (tdp K12, K6); the row keeps its marker, the key in the
  mode

## v1.2.7 — tdp v1.2.6

Still tdp v1.2.6: this release only adds to the API.

- `App.RunAction(key)` runs one of the app's actions from a key of a popup of the app's own, as its menu runs it
  (tdp popup.8): what `key` runs on the focused panel out of a mode, an item or panel operation, its `Enter` action
  or a global one, asking first when it asks; `q` is the quit flow. A disabled or hidden action, or a key with none,
  does nothing; done with nothing new open, every popup closes. Over a panel in a mode of the app's own, the mode is
  left as the action runs, after `Enter` on its confirm, as `Panel.LeaveMode` leaves it: `OnExit` does not run, so
  what it would do, and asking before losing what the user made, are the app's to do before calling (from tetru)

## v1.2.6 — tdp v1.2.6

- A mode that pauses `Tab` and the digits says to leave it first only for a key that would do something out of it
  (tdp K11): `Tab` and `2` on a screen of one panel, a digit with no panel and the focused panel's own digit do
  nothing, silently, as out of the mode
- However a mode is left, its Space menu and its `?` close with it, and what is open over them (tdp K11):
  `Panel.LeaveMode` closes them too, for a mode of the app's own that ends by one of its keys or on its own (a game
  over). A popup the app opens then is the only one (from tetru)
- tdp v1.2.6 makes an app's own mode an opening of P5, as an app's own popup is. What the lib cannot hold is the
  app's to keep: what the mode is for, entering it only by the user's action, its keys and Space menu reaching no
  further than leaving the mode, every key but the core and movement keys in its Space menu or footer (from tetru)

## v1.2.5 — tdp v1.2.5

- Leaving a mode of the app's own may open one popup (tdp K11, K4), and the lib has it already: `Mode.OnExit` runs
  once the mode is left. A popup opened there, such as a confirm asking whether to go on after a pause, shows with
  the mode left, and `Esc` on it closes it, still outside the mode. Leaving from the Space menu's row does the same
  (from tetru)
- The footer of a mode of the app's own may write core keys among its keys (tdp K11, screen.2), such as `q:quit`: a
  `ModeKey` with no `Do`, `{Key: "q", Desc: "quit"}`. `q` starts the quit flow, as in any mode. A row of a mode's
  Space menu now does what pressing its key does, so the row of such a key no longer does nothing, and `?` lists it
  once, among the core keys, not twice (from tetru)

## v1.2.4 — tdp v1.2.4

Everything since v1.2.3, the betas v1.2.4-beta.1 and beta.2 included (the code is that of beta.2):

- An app chooses what the Space menu of a mode of its own lists (tdp K11, menu.4): `ModeKey.NoMenu` keeps a key out
  of the menu and `Mode.NoLeaveRow` keeps out the row that leaves the mode. Every key stays in `?` and the footer.
  `Space` still opens the menu, and a menu left with nothing lists the leaving row all the same (from tetru)
- A panel row whose content has a colour of its own (a ranking's places) may give that colour to the cursor resting
  on it (tdp color.2, panel.5): `Row.CursorColor` colours the block and the arrow on its right, the text still Base
  bold. Only the row's own colour, never another. It dims with the panel as any cursor does, and while the panel is
  in a mode the cursor is Subtext1 (from tetru)

## v1.2.4-beta.2 — tdp v1.2.3

- tdp's next release lets a panel row whose content has a colour of its own (a ranking's places) give that colour to
  the cursor resting on it (color.2), and the lib has it already: `Row.CursorColor` colours the block and the arrow on
  its right, the text still Base bold. It dims with the panel as any cursor does, and while the panel is in a mode the
  cursor is Subtext1 (from tetru)

## v1.2.4-beta.1 — tdp v1.2.3

- tdp's next release lets an app choose what the Space menu of a mode of its own lists (K11), and the lib has it
  already: `ModeKey.NoMenu` keeps a key out of the menu and `Mode.NoLeaveRow` keeps out the row that leaves the mode.
  Every key stays in `?` and the footer. `Space` still opens the menu, and a menu left with nothing lists the leaving
  row all the same (from tetru)

## v1.2.3 — tdp v1.2.3

- Closing the terminal (SIGHUP) ends `Run` as leaving does. The programs in the lib's Terminals are hung up first, as
  a closed terminal window does; then `Run` returns nil, so what `main` does after it (saving) runs. Until now the
  program ended at once and that code never ran. Apps need no change: input read after `Run` ends at once, what is
  printed is not seen, and a program of the app's that was on the terminal is hung up with it (from tetru)
- `App.Covered` reports whether something is over the screen: a popup, one that is closing until it is gone, or the
  splash. A toast does not cover it. A screen that moves on by itself (a game's clock) asks it on each tick, to hold
  still while the user cannot see the screen (from tetru)
- In a mode, a movement key with nothing to move may do the mode's own action, its arrow key the same (tdp K12): a
  `ModeKey` takes it like any other key (`Keys: []string{"k", "↑"}`), and the footer, `?` and the mode's Space menu
  show it. A key the user sets for a mode (tdp K11) is the app's to put in its `ModeKey`; what is shown follows it,
  and refusing a key already in use in the mode, with a Warning, is the app's too (from tetru)
- `MoveAside` no longer looks for a free `.bak` name for ever when the file's folder is a file or cannot be entered:
  it asks about `.bak`, and `Enter` fails saying why (from tetru)
- tdptest: an app that quits from its own `App.Confirm` no longer fails with "an animation does not end". Once the app
  quits nothing more goes to it, as in the program (from tetru)

## v1.2.2 — tdp v1.2.2

- Items that hold items are walked a level at a time, never folded open as a tree (tdp panel.10), with what the lib
  already has: the app's `Enter` action clears the filter (`List.ClearFilter`) and sets the level's rows and its
  `List.Location`; `Panel.OnEsc` goes back up and puts the cursor on the one it came out of (`List.Select`), and is
  nil at the top, where `Esc` does nothing. The showcase's Files panel has a Folders tab that walks its project this
  way (from webu)
- A document drawn from markup (a web page in a reader, a Markdown file drawn as a document) is drawn as a browser
  would (tdp components.5). No component of the lib draws one: its viewer and previews show a Markdown file's text.
  The README says how an app laying one out draws it with `Escape` (from webu)

## v1.2.1 — tdp v1.2.1

- A location row may start with a glyph for the kind of place (tdp panel.10): `List.LocationGlyph` and
  `Panel.LocationGlyph`, each going with its own `Location`. One space follows it; it is in the row's colour and dims
  with it, and when the row is too long only the text is cut, the glyph staying and the `…` right after it. With none
  set, the row is as before. The showcase's log has a file's glyph (from webu)
- A `/` search shows its status on the bottom border while it has hits, left of the scroll position (tdp note.3,
  panel.1): `/`, the text, then which hit is current and how many there are, `/goroutine 2 of 5 ━ 6-10 of 42 ━┛`, in
  the scroll position's colour. When the border is short the hint's pairs go first, then the text is cut at its end
  with `…`, the numbers and the scroll position kept. A viewer's and the key reference's searches draw it themselves;
  `Viewer.Query` is the text the hits are of, which an app running its own search on a viewer sets with `Hits`. A
  panel's search is the app's: it gives the panel `Panel.SearchStatus` (a `SearchStatus`: `Text`, `Current` from 0,
  `Count`) and clears it with the hits (from webu)
- A `/` search is not recorded in the App Log (tdp note.7), one with no hit only by its Info toast: the lib already
  did so, and a test now holds it

## v1.2.0 — tdp v1.2.0

Everything since v1.1.11, the betas v1.2.0-beta.1 to beta.5 included:

- `tdptest.Check` no longer reads the app's repository: tdp v1.2.0 moves the family's templates and the repository
  checks to terminu-harness. `tdptest/_project` is gone. The README has the table of what the lib does and what an app
  using it does, which tdp E8 no longer carries
- A file's format goes by its name, and where formats share a name, by its directory: a `config` in `.ssh` is
  coloured as SSH's config, one in `.git` as git's, and a `hosts` as the hosts file only in `/etc`, one elsewhere (an
  Ansible inventory) being plain text (tdp file-picker.3, note.2). The preview, a viewer and `Syntax`, given a path,
  tell it the same way
- More of chroma's gaps filled, as tdp file-picker.3's table lists them: `go.mod` and `go.work`, which chroma read as
  AMPL; SSH's config, `/etc/hosts` (its lexer named `hosts file`), `.gitignore` and `.dockerignore`, and
  `requirements.txt`, which it had no lexer for; a `Jenkinsfile`, now read as Groovy; and the names in a declaration: a
  function's and a class's in JavaScript and TypeScript, a type's and the package's in Go, a function's in the shells,
  an attribute's key in Terraform
- Every viewer has `/` search (tdp note.3): `Viewer.Search` unset, it is there, titled Search; a viewer whose own `Keys`
  take `/`, `n` or `N` has none of the lib's, the app searching there itself. The App Log, the diff and a form's result
  have it
- The key reference searches as a viewer does (tdp note.5): `/`, the hits underlined, the current one the cursor block,
  `n|N`, an Info toast when there is none; its hint is `/:search ?|Esc:close`
- A search run from the Space menu clears the menu once it runs (tdp T1): the lib's own searches are on popups, which
  have no Space menu; a panel's search, the app's, ends its `Done` with `App.CloseAll()`
- `PgUp|PgDn` are `u|d` in the Compare mode too (tdp K12), as everywhere else `u|d` move. Like the arrow keys they are
  not listed beside `u|d`: a terminal's History mode no longer lists them in its key reference or its Space menu (tdp
  terminal.5). The README says that a mode of your own lists the arrow keys and `PgUp|PgDn` in `ModeKey.Keys` itself:
  the lib adds none
- A viewer's selection mode offers `Cop[y]` in its Space menu, the key in the label (tdp menu.4)
- A tab whose content cannot be made (tdp panel.15) is drawn as an error: the app's `OnTab` empties the body and sets
  `Fail`. A body that learns only as it draws that it has nothing to show, laid out to the panel's width as a diagram,
  answers `Failure() *Failure`: the panel asks it after each `Draw` and draws a failure as `Fail` in that same frame,
  the body taken as empty, the panel's own `LoadingText` and `Fail` first (#2, from catu)
- `Panel.Location`: a reader, a panel with no list and whatever its body, may have a location row above its text (tdp
  panel.10), drawn as `List.Location`. In a panel a list's `List.Location` is drawn by the panel the same way; with
  both set, `Panel.Location` is the row. The row does not scroll, stays over the empty state, Loading and `Fail`, and
  dims with the focus, a streaming panel's too. The showcase's log has one
- An app reading a pipe (`git log | app`) probes the terminal as any other does (tdp E5): with stdin a pipe and stdout
  a terminal, the replies are read from the controlling terminal, `/dev/tty`, as Bubble Tea reads the keys from it,
  and the pipe is left unread. The probe was skipped there before: an icon and a powerline symbol were one cell unless
  a variable said otherwise, and the 16 colours were not asked for (tdp color.4) (from catu)
- tdp's new E3 points are the app's: a file only for this run goes in the system temp dir and is deleted at quit, and
  with no screen, a file of its own that cannot be read makes it quit, the path and the reason on stderr. The lib makes
  no files, and with no screen it is not running

## v1.2.0-beta.5 — tdp v1.2.0-beta.5

- An app reading a pipe (`git log | app`) probes the terminal as any other does (tdp E5): with stdin a pipe and stdout
  a terminal, the replies are read from the controlling terminal, `/dev/tty`, as Bubble Tea reads the keys from it,
  and the pipe is left unread. The probe was skipped there before: an icon and a powerline symbol were one cell unless
  a variable said otherwise, and the 16 colours were not asked for (tdp color.4) (from catu)
- tdp's new E3 points are the app's: a file only for this run goes in the system temp dir and is deleted at quit, and
  with no screen, a file of its own that cannot be read makes it quit, the path and the reason on stderr. The lib makes
  no files, and with no screen it is not running

## v1.2.0-beta.4 — tdp v1.2.0-beta.4

- An app's own body can say as it draws that it has nothing to show (tdp panel.15): a body with a `Failure() *Failure`
  method is asked after each `Draw`, and a failure it reports is drawn as `Panel.Fail` in that same frame, the body
  taken as empty. It is for content laid out to the panel's width, as a diagram, whose failure is known only once the
  width is and may change with it (#2, from catu). The panel's own `LoadingText` and `Fail` come first
- tdp now says that the location row stays while loading and on an error too (panel.10), as the lib has drawn it since
  v1.2.0-beta.3

## v1.2.0-beta.3 — tdp v1.2.0-beta.3

- `PgUp|PgDn` are `u|d` in the Compare mode too (tdp K12): they moved everywhere else `u|d` move already
- A terminal's History mode no longer lists `PgUp|PgDn` beside `u|d`, in its key reference or its Space menu (tdp
  terminal.5); they still scroll there, and the way in is the live screen's `PgUp:history`
- A viewer's selection mode offers `Cop[y]` in its Space menu, the key in the label (tdp menu.4)
- The README says that a mode of your own lists the arrow keys and `PgUp|PgDn` in `ModeKey.Keys` itself: the lib adds
  none
- A tab whose content cannot be made (tdp panel.15) is drawn as an error: the app's `OnTab` empties the body and sets
  `Fail`
- `Panel.Location`: a reader, a panel with no list and whatever its body, may have a location row above its text (tdp
  panel.10), drawn as `List.Location`. It does not scroll, stays over the empty state, Loading and `Fail`, and dims
  with the focus, a streaming panel's too. The showcase's log has one
- In a panel, a list's `List.Location` is drawn by the panel the same way (tdp panel.10): an empty list keeps it over
  Loading and `Fail` too, and it dims on a streaming panel without the focus. With `Panel.Location` set as well, that
  one is the row

## v1.2.0-beta.2 — tdp v1.2.0-beta.2

- Every viewer has `/` search (tdp note.3): `Viewer.Search` unset, it is there, titled Search; a viewer whose own `Keys`
  take `/`, `n` or `N` has none of the lib's, the app searching there itself. The App Log, the diff and a form's result
  have it now
- The key reference searches as a viewer does (tdp note.5): `/`, the hits underlined, the current one the cursor block,
  `n|N`, an Info toast when there is none; its hint is `/:search ?|Esc:close`
- A search run from the Space menu clears the menu once it runs (tdp T1): the lib's own searches are on popups, which
  have no Space menu; a panel's search, the app's, ends its `Done` with `App.CloseAll()`
- A `hosts` is coloured as the hosts file only in `/etc` (tdp file-picker.3): one elsewhere, an Ansible inventory, is
  plain text. Its lexer is named `hosts file`

## v1.2.0-beta.1 — tdp v1.2.0-beta.1

- A file's format goes by its name, and where formats share a name, by its directory: a `config` in `.ssh` is
  coloured as SSH's config, one in `.git` as git's (tdp file-picker.3, note.2). The preview, a viewer and `Syntax`,
  given a path, tell it the same way
- More of chroma's gaps filled, as tdp file-picker.3's table now lists them: `go.mod` and `go.work`, which chroma
  read as AMPL; SSH's config, `/etc/hosts`, `.gitignore` and `.dockerignore`, and `requirements.txt`, which it had
  no lexer for; a `Jenkinsfile`, now read as Groovy; and the names in a declaration: a function's and a class's in
  JavaScript and TypeScript, a type's and the package's in Go, a function's in the shells, an attribute's key in
  Terraform
- `tdptest.Check` no longer reads the app's repository: tdp v1.2.0 moves the family's templates and the repository
  checks to terminu-harness. `tdptest/_project` is gone
- The README has the table of what the lib does and what an app using it does, which tdp E8 no longer carries

## v1.1.11 — tdp v1.1.10

- Markdown bold and italic at the start of a line, `**Why**: …` or `*Note* …` and with `__` or `_`, are bold and
  italic as in the middle of one (tdp file-picker.3's table gains the row). chroma finds them only after a space,
  a line break among them, so it missed them at the top of a file, after a heading, a list item or a quote, and at
  the start of a list item's text

## v1.1.10 — tdp v1.1.9

- Syntax colours keep catppuccin-mocha's bold, italic and underline, in a file preview, a viewer and `Syntax` alike
  (tdp file-picker.3, note.2): Markdown's `**bold**` is bold and `*italic*` italic, a `#` heading bold, a comment
  italic, an operator such as `=` or `&&` bold. Its background is never drawn, as before: no Base behind the text,
  no Surface0 behind a diff's added and removed lines. The lexers the lib has for chroma's gaps take the same
  styles (a Makefile directive is italic, as a comment)
- A viewer's selection shows none of it: Base on Yellow, as before (tdp note.2)
- `Style.Italic` draws text in italics

## v1.1.9 — tdp v1.1.8

- The lines between a Makefile's `define` and `endef`, a variable's value over several lines, are coloured as a
  one-line variable's value, read as a shell's (tdp file-picker.3's table gains the row): chroma read them as make
  lines, a line with a colon becoming a target and any other line an error in Red. `define` and `endef` stay
  directives
- `Syntax` keeps a `\r` inside a line where it is, as it says it does: chroma read a lone `\r` (a progress bar's
  `10%\r100%`) as a line break, so every line after it came back a line off and the last one was lost (#1, from
  viewu). The lib's own preview and viewers draw such a line's last state before colouring it and were not affected

## v1.1.8 — tdp v1.1.7

- Syntax colours fill the gaps chroma leaves, as tdp file-picker.3's new table lists them, in a file preview and in a
  viewer alike (note.2; from viewu): TOML (a table's name Mauve, a key Blue, a number or a date in any form), YAML (a
  value without quotes Green, a key in a flow mapping, a number with a sign or a leading dot), `.gitconfig` (an
  indented key), Makefile (a directive, a variable in a recipe), Dockerfile (a `LABEL`'s key, `AS` after an image
  with a variable, a version with a dot) and Markdown (an underlined heading, a `+` item, a reference link). The
  lexers are chroma v2.27.0's with the gaps filled, in `lexers/`; importing the library puts them in chroma's global
  registry in place of chroma's own, so code that calls chroma itself gets them too
- `Syntax(lang, lines)` colours lines as a preview and a viewer do, for an app that draws a file in a body of its
  own; `lang` is what `Viewer.Lang` takes
- The last line of a text file is coloured as chroma colours it in the file, with a line break after it: a Markdown
  heading or list item on the last line had no colour
- The showcase's pretend project has a TOML file, `config/build.toml`

## v1.1.7 — tdp v1.1.6

- tdp no longer cites the record numbers of the family's notes; where a rule came from it names the app, as this
  repository's files already do. No rule changes; nothing changes for an app

## v1.1.6 — tdp v1.1.5

- A viewer always wraps and never cuts a line with `…` (tdp note.2), so nothing in it is out of sight sideways and
  the selection cursor no longer scrolls across. `Viewer.NoWrap` is deprecated and does nothing; it stays so code
  that sets it still builds
- A terminal's selection mode holds the screen as a viewer does: a line wider than the panel, as one is when the
  panel gets narrower while selecting, folds onto the next row. The history mode is unchanged: it draws the
  terminal's own cells, cut at the width as a terminal cuts them, never with `…`
- The comparison's SPLIT wraps each side within its half (tdp note.8). The two lines across from each other take as
  many rows as the longer, the shorter side filled with blank rows, so they start on the same row; the rows a line
  folds onto leave its number's column blank
- The showcase's Info viewer wraps; the search no longer has a case past a cut line

## v1.1.5 — tdp v1.1.4

- The viewer's search is the lib's (tdp note.3). `Viewer.Search` gives its words: the input popup's title, glyph and
  prompt. `/` asks for the text, every place it is is underlined and the first is scrolled into sight; `n|N` go to the
  next and the previous hit, wrapping at the ends and scrolling only when it is out of sight; with none an Info toast
  says `No line has <text>`. The hint has `/:search`, and `n|N` are in `?` while there are hits. The hits go when the
  viewer closes, also those an app sets itself. `Hits`, `Current` and `FindText` stay for an app that searches on its
  own. A viewer that does not wrap scrolls only up and down to a hit past the cut, until tdp says more
- The showcase's YAML viewer uses it; its hint is now `y:copy /:search v:visual Esc:close`
- Going into or out of a mode is not in the App Log (tdp note.7). The lib's own modes never logged it; now a test says so
- Settings keys and caches no longer used (tdp E3), two-dimensional content (tdp K12) and the search of a panel without
  a cursor (tdp panel.14) are the app's; nothing in the lib changes for them
- The docs, the comments, the tests and this CHANGELOG no longer cite the numbers of notes kept outside this
  repository; they say in words what was meant, or which family app it came from

## v1.1.4 — tdp v1.1.3

- tdp now says what the lib already did with the inspect toast (tdp toast.4, note.7): it is not shown while a popup is
  open over the panel and is back once the popup closes, and the App Log does not keep it. The notes waiting for tdp
  are gone; nothing changes for an app

## v1.1.3 — tdp v1.1.2

- The inspect toast (tdp toast.4, from webu): `Panel.Inspect` and `Mode.Inspect` say what the item under the cursor
  has to show, nil for an item with nothing. After every message the lib asks the focused panel, in a mode its
  innermost layer that has one first, and shows a toast titled `INSPECT` with no hint and no timer: it comes when the
  cursor lands on such an item, is the next item's at once, and goes when the cursor leaves. Every key goes through it,
  `Esc` too; an ordinary toast takes its place, and once that one is gone it is back
- A body is told before each draw how many of its bottom rows the inspect toast covers, with `Uncover(rows int)`, and
  scrolls the item under its cursor above them: `List` and `Values` do it, a body of the app's own implements it
- For now the inspect toast is not there while a popup is open, and the App Log does not keep it; both are put to tdp
- The showcase's `[1] PODS` says why a pod is not running in an inspect toast

## v1.1.2 — tdp v1.1.1

- Inside a panel's mode `V` no longer summons the splash (tdp S4, K11, from webu): only the mode's own keys and the
  core keys work there, and a mode that has `V` among its keys gets it. Out of the mode `V` on the panel summons the
  splash again. The lib's other modes were already so: a viewer's selection mode and a reorder's Drag are in a popup,
  and a PTY's History and selection modes hand every other key to the program

## v1.1.1 — tdp v1.1.0

- `Panel.EnterLayer`: a panel's own mode can have layers, as the viewer's selection mode has (tdp K11, panel.1, from
  webu). The layer's name follows the mode's after `>` (`Visual>select`) and grows from its tail; its keys and `Exit`
  are what the hint, the Space menu (`VISUAL>SELECT MODE`) and `?` show; `Esc` leaves the layer alone, running its
  `OnExit`, back to the layer before it, and the next `Esc` leaves the mode. `LeaveMode` leaves every layer at once,
  as copying and leaving does; `EnterMode` starts the mode with no layer. An app no longer puts its mode back from
  `OnExit` to keep the outer layer

## v1.1.0 — tdp v1.1.0

Everything since v1.0.2, the betas v1.1.0-beta.1 to beta.3 included:

- Claude Code's files stay out of an app's git (tdp project.3, project-37): `tdptest.Check` fails when git tracks a
  `CLAUDE.md`, or anything under `.claude/` but harness's `.claude/rules/terminu.md`. Outside a git work tree it is
  not checked. The `gitignore` template keeps them out
- An app can release betas, `vX.Y.Z-beta.N`: the `goreleaser.yaml` template makes a tag with a pre-release part a GitHub
  pre-release, kept off the Homebrew tap and the scoop bucket, and the `release.yml` template writes the release notes
  outside the checkout, so the binaries are not stamped `+dirty`. A CHANGELOG heading may name pre-release versions
  (`## v0.2.0-beta.1 — tdp v1.1.0-beta.2`); tdptest took `vX.Y.Z` alone
- From v2 on an app's module ends in its major version (project.3, project-13): tdptest takes
  `github.com/vulcanshen/<app>/vN` when the latest release its CHANGELOG names, a beta too, is vN.x.y with N ≥ 2, and
  fails a module without it, with another N, or with `/v0` or `/v1`. The `goreleaser.yaml` template takes the module
  path from go.mod in its ldflags, and the `version.go` template says so in its comment
- The lib's repository no longer tracks its `CLAUDE.md`, and its documents, tests and comments no longer hold paths of
  one machine or point to notes kept off GitHub. `TestTemplatesAreTdps` finds tdp at `TERMINU_GO__TDP_REPO`, else at
  `../terminu` beside the repository

## v1.1.0-beta.3 — tdp v1.1.0-beta.3

- From v2 on an app's module ends in its major version (project.3, project-13): tdptest takes
  `github.com/vulcanshen/<app>/vN` when the latest release its CHANGELOG names, a beta too, is vN.x.y with N ≥ 2, and
  fails a module without it, with another N, or with `/v0` or `/v1`
- tdptest's templates have the new `goreleaser.yaml`, whose ldflags take the module path from go.mod

## v1.1.0-beta.2 — tdp v1.1.0-beta.2

- tdp v1.1.0-beta.2 lets an app release betas: tdptest's templates have the new `goreleaser.yaml` (a tag with a
  pre-release part makes a GitHub pre-release, kept off the tap and the bucket) and `release.yml` (the release notes
  written outside the checkout, so the binaries are not stamped `+dirty`). A beta's CHANGELOG heading,
  `## v0.2.0-beta.1 — tdp v1.1.0-beta.2`, passes since v1.1.0-beta.1
- The documents and the showcase comments say in their own words what the C and G numbers they name were about,
  and no longer send the reader to notes kept off GitHub

## v1.1.0-beta.1 — tdp v1.1.0-beta.1

- tdp v1.1.0-beta.1 keeps Claude Code's files out of an app's git (project.3, project-37). tdptest's templates have
  the new `gitignore`, and `Check` fails when git tracks a `CLAUDE.md`, or anything under `.claude/` but harness's
  `.claude/rules/terminu.md`. Outside a git work tree it is not checked
- A CHANGELOG heading may name pre-release versions (`## v0.7.0-beta.1 — tdp v1.1.0-beta.1`); tdptest took `vX.Y.Z`
  alone
- The lib's repository no longer tracks its `CLAUDE.md`, and its documents and tests no longer hold paths of one
  machine or point to notes kept off GitHub. `TestTemplatesAreTdps` finds tdp at `TERMINU_GO__TDP_REPO`, else at
  `../terminu` beside the repository

## v1.0.2 — tdp v1.0.2

- tdp project binds the family members alone (project.1): `tdptest.Check` no longer checks the repository of an app
  whose `go.mod` module is not under `github.com/vulcanshen` (an app made after tdp): not its templates, files,
  Makefile, CHANGELOG or module path. A family member is checked as before

## v1.0.1 — tdp v1.0.1

- tdp v1.0.1 changes only what a family member's README says in its terminu family section (E7): links to tdp,
  terminu-go and terminu-harness, and no list of the other members. The lib does not change, and its README lists no
  family members

## v1.0.0 — tdp v1.0.0

- The stable release, with tdp v1.0.0 (the user, 2026-10-27): neither the lib nor tdp's rules change since v0.6.5 and
  tdp v0.11.5. From here a change that breaks the API needs a new major version. The module path stays
  `github.com/vulcanshen/terminu-go`

## v0.6.5 — tdp v0.11.5

- tdp v0.11.5 numbers the two flag items of the checklist panel-154 and panel-155: v0.11.4 had given them numbers
  already taken. The coverage and the tests name the new ones; the lib does not change

## v0.6.4 — tdp v0.11.4

- `App.Elevate` runs a command with raised privileges (tdp terminal.7, from hostu): the app gives only the command.
  It runs at once when sudo needs no password (`sudo -n`). Otherwise the lib asks for it in a password popup,
  `PASSWORD`, the unlock look, and hands it to sudo on its standard input and nowhere else: no file, no App Log, nothing
  on the screen, nothing sent anywhere, and nothing gives it to the app. A wrong password keeps the popup open, the dots
  cleared and `Wrong password` on its error row; the command failing closes it and `Done` gets an `*ElevateError` for
  the app's error popup; `Esc` cancels, and the command does not run. Telling the two apart reads nothing sudo prints
  in the user's language, and holds when sudo keeps no password (`timestamp_timeout=0`). `Tool: Doas` asks in a
  terminal popup, as before. While the password is checked the popup shows the loading icon and takes only `Esc`
- A list that cannot be marked may draw one flag a row in its mark column (tdp panel.7, from locku):
  `List.Flags` keeps the column, `Row.Flag` is the row's glyph and colour, and every row without one is blank there, so
  the text does not move when the flag does. In a list in groups the flag goes where a tick does (tdp panel.11); a row
  held in a Drag mode shows the swap glyph and its flag again once put down (tdp panel.8). A list that can be marked
  keeps the column for the tick: `AddScreen` panics on a list with both `Marks` and `Flags`
- The showcase flags the kind `[K]INDS` opens on, `[f] Default` moving the flag

## v0.6.3 — tdp v0.11.3

- Going into the details with `Enter` on a list, or with its row in the menu, moves the focus (tdp K3) and does not
  go in the App Log (tdp note.7, from demou): the details already follow the cursor. The lib logged nothing for it
  already; only the comments, docs and tests change

## v0.6.2 — tdp v0.11.2

- Two more things do not go in the App Log (tdp note.7): a panel's compare mode (from kbu), and an operation cancelled
  with `Esc` at the confirm before it, at its form or at the input popup that takes its value, as it was not done
  (from sshu). The lib logged neither already; only the comments, docs and tests change. The toasts in the compare mode
  still go in, as every toast does. An app that logs its own compare or a cancel takes that out

## v0.6.1 — tdp v0.11.1

- The panel filter does not go in the App Log (tdp note.7): filtering only changes what is in view, like
  moving the cursor. The lib's list filter (`/`) logged nothing already; only the comments and docs change. An app
  that logs its own filter takes that out

## v0.6.0 — tdp v0.11.0

- The standard size is 60 × 32 (tdp L1): `MinWidth` and `MinHeight` are 60 × 32 when unset and never more; a higher
  one counts as 60 × 32. A screen's `NarrowBelow` counts as 60 at most, so at 60 columns every panel is side by side
  (tdp screen.5). An app with a full layout wider than 60 columns lays it out again
- Under the least size a third row says how to quit, `Press [Ctrl-C] twice to quit`, in Overlay0 under the size it
  needs. Short of rows the size goes first, then this row; a row wider than the screen does not fit either (at 28 to
  33 columns only the name and how to quit are left); the name always stays (tdp screen.7)
- The App Log: a switch of screens the user runs, by the screen's key or from the global operation popup, goes in by
  itself as `Switched to <screen>` (tdp note.7's words). The app logs every operation of its own the user runs, one
  that only looks too (opening a viewer); moving the cursor or the focus, the Space menu, `?` and `!` are not logged.
  The list's own filter (`/`) is not logged yet: what to write for it is not in tdp
- tdptest: `Check` fails a `MinWidth`, `MinHeight` above 60 × 32 and a `NarrowBelow` above 60, naming the setting; it
  launches on 60 × 32 in place of 80 × 40, where every frame is checked as before; under the least size it checks the
  three rows, their order and which go first, also at 30 columns and two rows. `Sizes` has 59 × 32, 60 × 31 and
  60 × 32 in place of 79 × 40 and 80 × 39
- The lib's text, password and number popups show their whole hint at 60 columns (tdp M3, popup.1)

- tdptest: `Check` reads the app's repository too, in a subtest `repo`, with no change to the app's tests: the
  `go.mod` at or above the test's directory is the repository. The templates of tdp project.2 must be as tdp v0.10.3
  has them, but for what each one's last column lets an app change (`<app>`, the blocks marked app's own, the value of
  the key below each `app:` comment, `WINDOWS` with the Windows lines and the test matrix, the app's own lines after
  `.gitignore`'s, its own account in place of vulcanshen); the lib carries a copy of them in `tdptest/_project`. It
  also checks the files of project.3 (`cmd/<app>/main.go`, go.mod's module, `go.sum`, `LICENSE`, `docs/icon.svg`, and
  `install.ps1`, `uninstall.ps1` with a Windows build), the Makefile of project.5 and the CHANGELOG of project.6. A
  failure names the file, shows the difference and says which template to copy again and where the lib's copy is. The
  lib's own module is not checked (tdp E8) (harness: hostu's `family.mk` lacked `dev` and nothing caught it)
- How far a mark reaches, as tdp v0.10.3 writes it (project.2): a `# app:` comment in `.goreleaser.yaml`
  stays whole, its other lines too, and covers the value of the key right below it, a list or a whole block included,
  the key's name kept; `dependencies` is added where its comment is, and `test:` stays as it is. The Windows lines
  lose only their leading `# `; the trailing `# Windows` stays. The `<APP>` in `uninstall.sh`'s comment stays as it is
- After upgrading, `make check` fails where an app's files have drifted from the templates: copy them again from tdp
  v0.10.3's `project/`, changing only what the templates let an app change
- tdp v0.10.3 changed only the text of project.2: the lib draws nothing differently

## v0.5.2 — tdp v0.10.2

- `PopupActions.ErrorSubject`: the name the error popup of a failing button puts after ": " in its title
  (`SAVE FAILED: kamonu`), the buttons keeping their own text. Until now only `ButtonSubject` put a name there, and it
  put the name on the button too (`Save kamonu`). Unset, nothing changes (kamonu)
- Loading and errors are the same in every kind of panel (tdp panel.15): a PTY panel not started yet is empty now, so
  its `LoadingText` or `Fail` shows in the middle; before, only one started and silent was (`Terminal.Empty`). A Start
  that failed still shows its error. A panel with no `Body` is empty too. An app's own body gets them by having
  `Empty() bool`, as the lib's bodies do
- Toast rows start with a capital letter, a name keeping its case (tdp toast.2): the words are the app's, and the lib
  draws and logs them as they are; it cannot tell a name from a word, so it neither changes nor checks them
- Comments and `docs/coverage.md` cite panel.15 for loading and errors, toast.2 for the App Log's capitals

## v0.5.1 — tdp v0.10.1

- The error row of a popup of the app's own with `Actions` is the app's to decide (tdp popup.8): the
  lib's, from `Check`, takes no focus as in an input popup; an app that wants another leaves `Check` out and draws its
  own as the last rows of its content. Nothing changes in the lib's behaviour

## v0.5.0 — tdp v0.10.0

- A popup of the app's own is the eighth kind of popup (tdp F1, popup.8). With values to submit it works as a form:
  `Popup.Actions` (`PopupActions`: `Button`, `Buttons` of `FormButton`, `Submit`, `SubmitLong`, `OnCancel`, `Name`,
  `Content`) puts the action area under the content, the main submit at the bottom right. `Tab` and `Shift-Tab` go
  between the content and the buttons; on the buttons the keys are the lib's; long buttons put the loading icon after
  the title. A body may have `Changed() bool`, after which `Esc` asks before discarding (tdp F3), `Check() string`,
  which keeps an error row and stops a submit with the problem in it (tdp popup.7), and `Focus(on bool)`, told before
  each `Draw` whether the focus is on the content. `Tab`, `Shift-Tab`, `Esc` and `q` no longer reach such a body, and
  `q` does nothing there (tdp K9); its hint is its own keys, the lib adding `Tab:actions Esc:cancel`, and its key
  reference gets the lib's rows. `Space` still reaches every body: on a cell with several values it goes to the next
  one (tdp K5). A popup without `Actions` works as before
- The showcase's Draw popup takes Save from the lib; clearing the drawing with `x` and saving shows the error row
- Comments cite tdp as `tdp K4` and by section ID (`tdp popup.8`), or a whole component by its file (`tdp form`);
  `docs/coverage.md` gives the section IDs as its sources
- `docs/dev-remarks.md` stays as this repo's own notes: tdp no longer covers developer documents (tdp P5)

## v0.4.22 — tdp v0.9.16

- `Terminal.OnLeave` runs when the exit key is accepted, asked first or not, once the focus is out (and, with
  `Ends`, the program told to stop): where the focus goes after leaving is the app's (Rules K10), such as back to
  the list row of the session left (from sshu). The app's own keys that call `Hide` do not run it; unset, nothing
  changes
- The showcase: leaving [1] SHELL puts the focus on its row in [2] SESSIONS

## v0.4.21 — tdp v0.9.16

- A pointed panel (layout/panel, the frame; from sshu): `List.Points` says which panel on the screen a row stands
  for. While the list has the focus, the panel its cursor's row stands for has its frame in Lavender, its capsules
  with it, still thin and square: it is not focused, and its content is dimmed as any panel's without the focus
  (a stream's and a PTY's not). Another row points at its own panel, or at none when its panel is not on the screen;
  with the focus on another panel nothing is pointed at; under a popup it is dimmed with the rest. Optional: lists
  without `Points` draw as before
- The showcase's [t]ERMINAL: the first row of [2] SESSIONS stands for [1] SHELL and points at it; `Enter` there goes
  to the panel

## v0.4.20 — tdp v0.9.15

- tdptest's line break check finds a `\n` drawn by its name wherever it is: in a list's cell or a value, on the
  cursor row, in an unfocused panel and under a popup, where the row is dimmed. It looked for the names' exact colour
  codes, which dimming writes again, so it found them in toasts and error popups only (sshu, on v0.4.19). The names
  carry their mark, the attribute `24`, on a block too

## v0.4.19 — tdp v0.9.15

- tdptest: a Driver fails a test whose frames showed a line break by its name in Red (`\n`, `\r`) by default, in an
  app's own tests too, reported when the test ends. `Driver.AllowLineBreaks` lets it be, for data with such names on
  purpose, set any time before the end; `Check` sets it when the `App` is `Tricky`. It takes the place of v0.4.18's
  `Driver.LineBreaks`, which was off by default (from sshu)

## v0.4.18 — tdp v0.9.15

- An error popup's message and a toast's text come a row at a time (components, control characters; from sshu):
  `Error(title, message...)`, `ErrorAbout(title, subject, message...)`, `Toast(kind, text...)`, each string a row
  of its own, folded when too long, no blank row between; calls of one string compile as they did. The app's own
  text carries no line break, so a `\n` on the screen is from outside and stays its name in Red. The App Log has
  the rows on one line
- tdptest: `Driver.LineBreaks` fails a frame showing a line break by its name in Red (`\n`, `\r`); `Check` sets it
  as `ColourCodes`, but when the `App` says its data is `Tricky`; an app's own tests may set it
- The showcase's long error popup gives its rows one by one

## v0.4.17 — tdp v0.9.14

- Where `h|l` switch tabs the lib writes `h|l:tab` in the hint, the app giving nothing (components/layout/panel,
  layout/popup, dialog/note, hint; from filu): on a panel of two tabs or more after `Enter`, in a viewer of two tabs
  or more (the compare's `UNIFIED`/`SPLIT`, a viewer of pages) first. Not with one tab, nor while `h|l` do something
  else: a panel's mode, a viewer's selection, the compare's `SPLIT` off on a narrow terminal. Ahead of the
  panel's own keys, it is dropped after them when the hint does not fit

## v0.4.16 — tdp v0.9.13

- A mode of several layers joins them with `>` (components/layout/panel, the frame): once selecting, a viewer's
  selection mode is `Visual>select`, in a popup and on a PTY too. `Esc` goes a layer back: selecting, the range
  goes and the cursor stays, back to `Visual`; in `Visual`, out of the mode; neither copies (Rules K11). Selecting,
  the hint is `y:copy Esc:unselect` and the Space menu's `VISUAL>SELECT MODE` leaves with `[Esc] Unselect`
- A layer more grows from the name's tail a character every 32ms, the right end still, a layer less goes back the
  same way, a switch halfway turns where it is, and leaving the whole mode from a layer (`y`) closes the whole name
  from its middle; the title keeps the longest name's room all the while

## v0.4.15 — tdp v0.9.12

- On a form and a value panel an option under `Select all` has its focus block start at its own glyph, the two
  cells of indent outside it (components/dialog/form, focus; form-16), so the steps still show with the focus on it;
  `Select all`'s block starts at the value's column as before, and a checkbox popup's cursor stays a whole row

## v0.4.14 — tdp v0.9.12

- A checkbox group's options are two cells further in than its `Select all`, on a form, a value panel and in a
  checkbox popup, where they stay so while filtering hides it (components/input/checkbox, select all; from kbu)
- With every option of a form's group disabled, its `Select all` is disabled too: drawn in Surface2, not a focus item

## v0.4.13 — tdp v0.9.11

- Every checkbox group (two options or more) has a first row of its own, `Select all` (components/input/checkbox,
  select all; from kbu): on a form and a value panel on the label's row, a focus item, the options under it; first in
  a checkbox popup's list, scrolling with it, hidden while something is typed. It is not an option: not in the value,
  not counted among the five drawn on a form; the app gives nothing. Ticking it ticks every option, the unavailable
  ones too, unticking unticks them all, with the keys and at the time an option's tick takes effect (at once on a
  form and a panel, on `Enter` in a popup); it is ticked only while every option is. A popup's cursor starts on the
  first option, a form's focus on the first option or, landing on the group, its first ticked one, never on it. A
  value panel's `OnMove` gets `-2` on it

## v0.4.12 — tdp v0.9.10

- A mode's name opens a character a frame: the junctions first, then one more character every 32ms, so every frame
  changes and the time goes with the name (`Drag` about 160ms, `Compare` about 256ms), no longer spread over 288ms
  (from kbu)

## v0.4.11 — tdp v0.9.9

- A mode's name opens from its middle on the frame and closes back to the line (components/layout/panel, the
  frame; from kbu): the junctions side by side first, then apart, the name showing from its middle, about 288ms by
  the clock whatever its length; switched halfway it turns where it is. Only the name moves: the mode and the
  frame's colour change at once, keys work all the while, and the title keeps the name's room. On panels, in popups
  and on PTYs. tdptest plays it to its end with `Auto` on and steps it with `Auto` off
- `App.QuitFlow`'s doc says what cannot be undone goes in the command it returns: with a popup open the lib runs the
  flow first, then may hold that command for `Enter`

## v0.4.10 — tdp v0.9.8

- With a popup open (a toast is not one) the first `q` or `Ctrl-C` never leaves at once (Rules K9, from kbu): an app
  with no `App.Quit` asks `Quit <app>?`, and a `QuitFlow` that would leave there and then asks it first, leaving on
  `Enter`; a flow that asks something of its own asks only that. `Esc` goes back to the popup; on a panel the app's
  flow is as it was; the second `Ctrl-C` still leaves at once
- A reorder's Drag mode menu leaves with `[Esc] Cancel`, the verb of its hint's `Esc:cancel`, not `[Esc] Put back`

## v0.4.9 — tdp v0.9.7

- `Space` in a mode opens the mode's Space menu (Rules K11; components/dialog/menu, in a mode; from kbu), on a panel,
  in a popup (a viewer's selection, a reorder's Drag) and on a PTY (History, selection: `Space` no longer goes to the
  program there). It is titled as where the mode is; `ITEM OPERATION` lists what can be done to the item under the
  cursor, run as its key (Compare's `[C]ompare with <anchor>`, `[v] Select`, then `[y] Copy`, `[Enter] Drop`), off
  when it cannot be done now; `<NAME> MODE` the mode's own keys, the movement keys only shown in Blue, the cursor
  passing them, leaving (`[Esc] Leave`) to run. `Esc` in the menu only closes it
- `ModeKey.Item`, `Label` and `MenuDesc` place an app's mode key in that menu; a `NoFooter` key is shown as a
  movement key
- In a mode the footer starts with `Space:menu`: `Space:menu ?:help <the mode's keys> Esc:<leave>`

## v0.4.8 — tdp v0.9.6

- The compare popup lays itself out again when the terminal changes size, as other popups do: under 96 columns it is
  UNIFIED at once, back over 96 the remembered SPLIT; the stretch on top stays in sight

## v0.4.7 — tdp v0.9.6

- The compare mode and the compare popup (components/layout/panel, compare mode; components/dialog/note, compare):
  `App.CompareAction(panel, list, Compare{Key, Can, Name, Text, Split})` is the Compare item action. Its key on a row
  enters the mode with that row as the anchor (`List.Anchor`); `j|k`, `u|d`, `gg|G` move; the key or `Enter`
  compares with the anchor in a `DIFF — <anchor> ↔ <other>` viewer, UNIFIED or SPLIT (`h|l`, remembered in `Split`,
  SPLIT off under 96 columns), only the stretches that changed with 3 lines either side; the same text is an Info
  toast; `Esc` leaves; an anchor no longer in the list ends it with a Warning toast (kbu)
- `ModeKey.Disabled`: a mode key that cannot be pressed now, in the disabled colour in the footer and the key
  reference, doing nothing (Rules M6)
- `gg` reaches a mode as one key

## v0.4.6 — tdp v0.9.5

- `List.Anchor`: the row a mode keeps picked while the cursor moves on (a Compare mode's first pick) is drawn whole
  in Yellow with Base text, not bold, no arrow, as a selected range; the cursor on it wins (from kbu)

## v0.4.5 — tdp v0.9.5

- Capsule chains (panel titles and tabs, screen chips, a popup's tabs) say every colour they use, so they look the
  same on any terminal ground (from kbu, tdp v0.9.4 and v0.9.5): an unselected part is on Mantle `#181825`, every join
  is a slant the way of the left end, in the chain's colour on Mantle — U+E0BC out of a selected part, U+E0BA into
  one, the thin U+E0BB between two unselected ones; the ends take the ground of the part beside them, nothing behind
  them. U+E0B1 is no longer used
- Dimming fades toward `#0c0c13`, one step darker than Crust, not Base: `dim(c) = c × 0.45 + t × 0.55`, never
  lighter. Colours darker than Base dim too: under a popup an unselected capsule part's Mantle becomes Crust
  `#11111b`, and Base text on a dimmed cursor block becomes `#14141f`
- `Mantle` joins the colours

## v0.4.4 — tdp v0.9.3

- The lib sends its own timers — a popup's or a toast's opening and closing frames, a toast's time — whatever the app
  returns: an app that keeps only one of two commands (two toasts in one update, a popup and a toast) or drops them
  all no longer stops every animation for good, and the toast still goes. App methods return the same commands; one
  returned and also sent by the lib runs once. tdptest's `Do` sends them too (filu, 2026-10-21)
- `MoveAside`'s question is `Move it to <name>.bak and start fresh?` (Rules E3)
- `App.NoLongerUsed(paths...)` (Rules E3, files no longer used): at every start, an INFO in the App Log for each file
  of the app's own a newer version no longer uses that is still there, `No longer used: <path>; delete it if you
  don't need it`; nothing deleted, no toast

## v0.4.3 — tdp v0.9.2

- The App Log's entry for a file moved aside starts with a capital, as a toast does: `Moved … to …` (note-78)
- `MoveAside`: `Enter` has the app go on as on its first start (Rules E3): the lib made no file before and still
  makes none; the doc says what `fresh` does now. The showcase's settings file comes back only with a save.

## v0.4.2 — tdp v0.9.1

- `App.MoveAsideRecord` (Rules E3, when a file cannot be read): for data kept one record per file, `Enter` only
  renames the record that cannot be read to `.bak` and runs the app's reread, nothing new made in its place; the
  question is `Move it to <name>.bak and go on without it?` (from kamonu)
- `Column.Line` marks a list column of lines of text (a line of source code, of a log): a Tab in it is drawn as
  `input_tab_width` spaces, other control characters still by name in Red (components, control characters;
  from webu)

## v0.4.1 — tdp v0.9.0

- tdptest: `App.Tricky` says the data `Seed` puts in has tricky values (`Tricky`): `Check` then leaves a colour code
  drawn as text alone, the data's, not a colour of the app's own left out of its spans (from locku)

## v0.4.0 — tdp v0.9.0

tdp v0.9.0 settles how control characters are drawn, gives every app an App Log and a way out of a file it
cannot read, and keeps History and the selection for interactive terminals. Upgrading: see "Changes to make" below.

- Control characters are drawn in three groups (components, control characters):
  - In names and short texts — a list's cells and location, values and options on forms and panels, menu labels,
    descriptions and section titles, popup titles and subjects, toasts, confirms, error popups, an input's prompt and
    error rows, empty states, the statusbar, tab names, finder items — every control character, Tab, `\n` and the
    ESC of a colour code too, is its name in Red (`\t`, `\n`, `\x1b`), on a cursor Red under Base. `Escape` does
    it for an app's own drawing (a Canvas, a popup of its own)
  - Colours of the app's own in those places come as `Span`s: `Row.Styled`, `Field.Styled`, `FormField.Styled`, and
    `App.Status` returns `[]Span`; `ColorSpans` replaces `ColorText`, `SliderSpans` replaces `SliderTrack`
  - Reading content — a viewer, a panel's log (`Pager`), a finder's preview, a file preview — is drawn as a terminal
    draws it: `\n` starts another line, one in a line the app gave too; a `\r` inside a line leaves its last state
    (`10%\r100%` is `100%`); colour codes colour, a file's own too; any other control character or escape sequence
    is its name in Red. `Reading` draws reading content that way for a body of the app's own (from kbu)
- A proposal (`TextInput.Suggest`) taken with nothing touched is checked for control characters too (input-52)
- Every app has an App Log (components/dialog/note, Rules K1, F5): `!` on a panel opens it, a viewer, newest last;
  each entry is its time, its level (`INFO` `OK` `WARN` `ERR`) and what happened. Every toast and error popup goes
  in by itself; `App.Log` logs the rest, from any goroutine. The footer shows `!:log`, or `!:N errors` in Red,
  `!:N warnings` in Peach, until it is opened. `!` is a core key: no hotkey and no `CoreKey` may take it
- Interactive terminals (components/dialog/terminal): `Terminal.Interactive` replaces `History` and `SelectKey`. An
  interactive terminal has History on `PgUp` and the selection on `Alt-v`, the family's key; any other PTY gives
  every key to its program, `PgUp` too. While the program fills the whole screen `PgUp` is its own and the hint
  leaves `PgUp:history` out. `Terminal.AllKeys` hands every key to the program but the exit key and the app's own
  `Keys`
- `App.MoveAside` (Rules E3, when a file cannot be read): a `MOVE ASIDE` confirm with the path and why,
  `Enter:move Esc:quit`; `Enter` renames the file to `.bak` (or `.bak.1`, `.bak.2`…, never over another) and runs
  the app's fresh start; `Esc` leaves the app and `Run` returns the path and the reason, for main to write to stderr
- `FormResult.Info` makes a form action's toast an Info one instead of Success: which a thing done is, is the app's
  (components/dialog/toast)
- `Style.Render` goes on in its style after a styled piece inside it ends
- The app's `input_tab_width` is used without `Run` too, as in an app's own tests
- tdptest: `Check` opens the App Log too, and with `Driver.ColourCodes`, which it sets, a colour code drawn as text
  (one left in a cell or a value) fails the test; its tricky values go everywhere as they are now

### Changes to make

- Colours you put in `Row.Cells`, `Field.Value`, `FormField.Value` or anything else listed above now show as
  `\x1b[…` in Red: give them as spans instead (`Row.Styled`, `Field.Styled`, `FormField.Styled`), the text staying
  in `Cells` and `Value`. Text from outside you draw yourself goes through `Escape`
- `App.Status` returns `[]Span`; `ColorText(c)` becomes `ColorSpans(c)` in a `Styled`, `HexText(c)` in `Value`;
  `SliderTrack(…)` becomes `SliderSpans(…)` in a `Styled`, the number in `Value`. `tdptest.Check` finds a colour
  code left in a cell or a value
- A body of your own that shows a log or a program's output draws its lines with `Reading`
- `Terminal.History` and `SelectKey` are gone: mark a terminal the user types in `Interactive: true`
- A `CoreKey` or a hotkey on `!` is refused: move it
- A file of your own you cannot read: `app.MoveAside(path, err, startFresh)` at the start
- Make your own timers with `app.Tick`, and add `tdptest.Check` to your tests (README, "Testing an app")

## v0.3.0 — tdp v0.8.3

- New package `tdptest`: drives an app in a Go test as a user does — keys by their tdp names, text typed, sent at
  once or pasted, the terminal resized, messages of the app's own — and checks every frame for tdp L4 (each row
  exactly as wide as the terminal; no control character reaching the terminal)
  - The app runs on the test's clock: after each input the animations play to their end; `Advance` moves the time
    (a toast going, a timer), `Step` plays one frame, `Driver.Auto` off stops the time between inputs
  - The app's commands run as in the program; `WaitFor` waits for a slow one. `tea.Batch` and `tea.Sequence` are
    run as Bubble Tea runs them, a quit is noted; a command that panics fails the test
  - `EachIconWidth` runs a test with icons and powerline symbols one cell wide, icons two, both two (tdp E5)
  - `Check` launches the app as for the first time on many terminal sizes and icon widths, each launch in a new
    sandbox (`Env` gets its `HOME`), and walks the `Space` menu, the global operation popup and `?` on every screen
    and panel, each closed one layer an `Esc` (tdp K4), then a terminal under the least size and back (tdp L1); with
    `go test -short`, the least size and 80×24 only
  - A failure says the size, the keys pressed, what `Note` added and the screen; a control character reaching the
    terminal is shown in its row
  - `Tricky`, `Sizes` and `Mashes` (with `Driver.Mash`): values, terminal sizes and fast keys that have broken screens
- `App.Tick` is `tea.Tick` on the app's clock: under a test that drives the app, the test moves its time. An app's own
  timers are made with it to be tested (README, "Timers: `App.Tick`")
- Characters that come in one key are characters, however many: typed fast, `end` is three letters, not the End
  key, and `ctrl+c` does not quit (Rules M5)
- An escape sequence in a viewer's line that is not a style is shown, not obeyed: its ESC drawn by name in Red, the
  rest as it is; a style stays a style (components/dialog/note)
- A textarea whose old text has its line breaks as `\r` or `\r\n` is not changed by opening it: `Esc` closes it
  without asking and `Enter` writes nothing back (components/input/textarea)
- README: the quick start's column is `Shrink` (`Flex` went in v0.2.1)

## v0.2.2 — tdp v0.8.3

- A one-line input's prompt folds when it is too long, several sentences and its own line breaks (a web page's
  `prompt()`), the popup growing with it; at its tallest the last row it keeps ends in `…`
  (components/input/README, tdp v0.8.3)
- A column the panel's edge falls in is cut its own way, with `…` (from the end, or in the middle), the columns
  after it not drawn; it was chopped at the frame (layout/panel)

## v0.2.1 — tdp v0.8.2

- tdp v0.8.2 rewrites how a list's columns give way, reads file previews in the background and folds the "what each
  row is" section of a key reference; the library follows it below, with what the family found upgrading to v0.2.0

- `TextInput.Unchanged`, `PasswordInput.Unchanged` and `NumberInput.Unchanged` run when `Enter` takes the value the
  input opened with: nothing is written back and `Done` is not called, but a flow can end (`CloseTop`) and a page
  waiting for an answer gets the value it offered (Rules K3, F6)
- `Form.OnCancel` runs when a form closes without being submitted, as an `Ask`'s and an input's do (Rules F6)
- `Terminal.Empty` reports a program that has printed nothing yet, so the panel's `LoadingText` shows meanwhile
- A hotkey of several letters goes in place at the start of its label in either case too: `[go]to` on `Goto`
- A form's key reference says what `Enter` does on the kinds of items the form has, not all of them (Rules M6)
- A form button's `FormResult.Toast` is a Success toast: the action is done
- A list's column widths follow tdp v0.8.2: `Column.Shrink` marks a column of long values, which with the other
  shrinkable ones shares the width the short columns leave, cut its own way, down to `Column.MinWidth` (12 when
  unset); short columns keep the width of their widest value. Only when the shrinkable ones are at their least are
  columns taken away, in `Drop` order. Nothing narrows in proportion any more: a list with no `Shrink` column is
  cut at its right edge (layout/panel)
- A finder's and a file-picker's file previews and facts are read in the background, off the update loop: typing
  and moving never wait for a slow or remote file system. Meanwhile the preview's title has the loading icon, the
  box says `(loading…)` in grey and the facts' values are blank; what was read is kept for the popup's life
  (components/input/file-picker)
- A key reference folds a long description in its "what each row is" section in the right column, the name column
  blank under it; the sections of keys stay one line a key (components/dialog/note)
- `App.CloseAll`'s comment says every popup plays its closing at once, as it does

## v0.2.0 — tdp v0.8.1

- tdp v0.8.1 writes down two things as the library does them (a list's location row stays when it is empty; an
  unwrapped viewer scrolls across under the selection cursor); its Windows cache folder and item-by-item moves are
  the app's
- tdp v0.8.0 settles the family's refactor; the library follows it in the third batch below. A tab is settled as
  the library had it but for values: text on the screen draws a tab as `input_tab_width` spaces, a value on a
  form or a panel as a red `\t`; a preview from a line as the library had it (the line on the third row)

- tdp v0.7.3 writes down that text which is only shown (a confirm, a toast, an error popup, the splash) does not
  draw the space it breaks at, as the library already did; the checklist now counts genes, which the library
  does not apply
- tdp v0.7.4 changes only the checklist (an item can be judged "cannot tell"), so nothing changes
- A popup on a terminal shorter than its frame (5 rows and under, 1×1) is cut off instead of panicking; on a short
  screen a popup is never taller than its height, the blank rows inside its frame giving way first, so a form on a
  10-row screen no longer covers the footer (Rules F7)
- An input too short for its prompt keeps its typing row and its error row in sight
- An input closes without calling `Done` when its value is the one it opened with: typed and deleted back to
  empty, or its suggestion thrown away and typed again (Rules K3)
- `ErrEmpty` in an error row names the value: `Name can't be empty`
- A truncated styled line draws its `…` in the style of the text it stands for, not the terminal's default colour;
  `TruncateLeft` too, and plain text gets no reset
- A tab in the text of a panel or a popup (a pager, a list, a menu, a select…) is drawn as `InputTabWidth`
  spaces, as in the viewer, and `Width` counts it so; it was sent to the terminal and pushed the row past the frame
- A terminal resized while its program ends no longer races the reader closing its PTY (`go test -race`)
- A file preview's tree draws its second level two cells in, under the first level's name
- A viewer's key reference keeps the name of what it shows as it is: `FIRST PAGE — Pride and Prejudice KEYS`
- A form's key reference lists `Space` only when the form has checkbox options and `e` only when a field is wrong,
  either in the disabled colour where the focus cannot use it (Rules M6)
- A form's focused field no longer gets a `…` after a value that fits when the arrow is two cells wide
- With `App.ShiftTab` a panel's key reference writes `Tab|Shift-Tab`; its app-wide section leaves out hidden
  global actions
- `Commit` on every input (text, password, number, textarea, select, checkbox popup, colour picker, date picker,
  file-picker, reorder) writes a changed value back when `Enter` takes it: an error keeps the input open with its
  value and opens an error popup over it, instead of the input closing first and the value being lost
- `OnCancel` on a confirm (`Ask`) and every input runs when it closes with no answer, by `Esc` or by the popup
  under it closing, so a web page's prompt or ssh's askpass hears it was cancelled
- `Action.AskFor` makes an action's question when it runs, naming the item under the cursor, or asks nothing; run
  from a menu, `Esc` on its confirm goes back to the menu
- `App.ErrorAbout` and `App.MenuAbout` keep the name of the one thing they are about as it is in the title:
  `RENAME FAILED: notes.md`, `OPEN WITH: notes.md`
- `Textarea.Check` holds back a changed text that fails it, as a one-line input does
- `TextInput.Search` takes a pasted control character in a value that is only searched for
- A one-value-per-row panel puts what its `Enter` does in the Space menu and the key reference, and has an empty
  state of its own (`Values.EmptyFact`, `EmptyHint`)
- `App.LoadSelect` and `App.LoadChecks` open a select or checkbox popup before its options are there, loading in
  its title, as a `Finder` does
- An app popup's body may have `Scroll()`: its scroll position on the bottom frame line
- `Stay` makes a one-line input a step of a flow (current PIN, new PIN, confirm PIN): it stays under the next step
  and `Esc` goes back to it; `App.CloseTop(n)` ends the flow, `App.CloseAll` the whole stack
- `TerminalKey.Keys` lets one of the app's keys in a PTY take several keys, written once (`Alt-←|→|↑|↓`);
  `Terminal.OnFirstOutput` and `Spoke` tell the app its program has started printing
- `PreviewFS` lets a file preview read a file system the app gives, such as a remote host's over SFTP
  (`Finder.FS`); `FinderItem.Line` starts a text file's preview near a search's hit; `FilePreview` is a panel's
  body that previews a file, for a details panel
- `App.Canvas` and `CanvasKey` let an app draw a whole screen itself, a lock screen, with the lib's popups and
  toasts over it
- `App.OnResize` tells the app the terminal changed size
- A `Success` toast says an action is done: `SUCCESS` in Green, 2200ms (components/dialog/toast)
- A toast has as many lines as it needs, no longer three at most; `App.ToastLines` caps them, the last one kept
  ending in `…`
- A hotkey letter goes in place of the first such letter in its label in either case, written as the key is
  pressed: `[n]ew`, `D[e]lete`, `Ex[P]ort` for Shift-P, `[q]uit`; only a letter not in the label goes in front,
  `[x] Reset` (Rules M5)
- An icon's and a powerline symbol's width are also read from `LC_TERMINU_ICON_WIDTH` and
  `LC_TERMINU_POWERLINE_WIDTH`, which an app with ssh brings to the remote end (`RemoteIconWidth`,
  `RemotePowerlineWidth`): after `<APP>__` and `TERMINU__`, before asking the terminal (Rules E5)
- A list's columns that do not fit are taken away whole, their headers too, in the order `Column.Drop` gives,
  the name (`Drop` 0) never; only then are the columns left narrowed, in proportion. `Column.Flex` does nothing
  now (layout/panel)
- `Column.Middle` cuts a value in the middle, `demo-app…66-gm72n`; `TruncateMiddle` does it to any line
- A list of one column with no `Title` draws no header
- `Row.SortGroup` keeps a list's rows apart when it is sorted, the lower group first and sorted within each:
  directories before files (layout/panel)
- A sorted list puts the rows its keys cannot tell apart in the order of their IDs, so the same rows always come
  out in the same order (layout/panel)
- `List.SetMarked` marks rows by ID, rows the panel filter hides too
- `List.Select` reports whether the row is shown: after adding an item the app selects it, and the next frame
  scrolls it into sight (Rules K3)
- `Panel.Name` is the name of what a panel shows, kept as it is after its label: `[2] PODS: nginx-7d4f`, or the
  whole label, `[1] prod-web-01`; its Space menu and key reference write it so too
- On a panel's first tab the blank between `[N]` and the label is as wide as a join, so the text does not move
  when the tab changes where a powerline symbol takes two cells (layout/panel)
- A popup's hint that does not fit keeps its last `Esc` pair, the pairs before it going first:
  `Enter:install Esc:cancel`, then `Esc:cancel` (components/layout/popup)
- A capsule whose own text is too long is cut from the end with `…`, its slanted ends drawn and a segment of
  line kept before the corner: `┏[2] DEPLOYM…━┓` (layout/panel)
- An empty state too long for its panel folds at its spaces, every line centred one cell from the frame, instead
  of being cut (layout/screen)
- An input closes on the value it opened with only when that value passes its check: one that opened empty and
  may not be empty holds `Enter` back with its error, nothing typed or typed and deleted (Rules K3); a password
  that opened empty closes on `Enter` with nothing typed instead of writing an empty one back
- `TextInput.Suggest` and `NumberInput.Suggest` offer a value the app proposes in grey when there is no old one;
  `Enter` with nothing touched takes it, checked and written back (components/input/README)
- `NumberInput.Optional` lets a number be empty, not checked against its range; one that may not be empty says
  `Port can't be empty`; `NumberInput.Unit` puts the unit under the value, in grey (components/input/number)
- A password's unlock look has no prompt row: two blank rows, the typing row in the middle, a blank row, the error
  row, 7 rows with the frame (components/input/password)
- `PasswordInput.PausedUntil` pauses it, after too many wrong PINs: the error row counts down each second and
  every key but `Esc` is swallowed (components/layout/popup)
- A colour picker for no colour yet (`Value` not `Set`) shows `none` in grey and no swatch for old, starts new from
  `#000000`, and always writes back on Choose, `#000000` too, which used to count as no change
  (components/input/color-picker)
- A value on a form or a panel writes its control characters as their red names, `\n`, `\x1b`, and a tab as
  `\t`, as a typing row does, the app's own colours kept (components/input/README, Rules E3)
- A form's typing note takes only `Enter` and `Esc`: `q`, `?` and whatever else is typed after it go nowhere,
  `Ctrl-C` still works (Rules K9); it folds when too narrow, as an error popup now also does on every resize
- Every row of a form keeps as much room on its right as the focus block's arrow, two cells where a powerline
  symbol takes two (components/dialog/form)
- `FormButton.Open` opens a popup over the form, a terminal popup say, and `Back` reads what was done there into
  the form as it closes (components/dialog/form)
- Run from a menu, an action that opens a popup now keeps the menu under it, to come back to, as Rules T1 keeps the
  source by default; `Action.Clear` clears the menu as it opens (the item gone, a shell, another screen, a
  drill-down). One that opens nothing still closes the menu. A confirm before it is only a door: `Esc` goes
  back to the menu, and an error popup an action opens closes back to it
- Several popups closing together (`CloseAll`, `CloseTop`, a source cleared) each play their own closing at the
  same time, in their own layer's colour, instead of only the top one (Rules F2)
- `Action.Live` gives a menu row's label and description each time it is drawn: a work list follows its work;
  `Action.EnterHint` is the word after `Enter` on that row (`Enter:cancel`) (components/dialog/menu)
- `LoadingFrame` is the loading icon as it is now, for a row of the app's own; `App.Spinning` keeps it turning
- The hint of a streaming panel or a panel's PTY without the focus dims as every other panel's does; only its
  content stays bright (Rules T2)
- While a terminal popup is open the footer is not drawn: the ends of the last row are blank, no footer words
  show beside the popup (components/dialog/terminal)
- A file preview's metadata writes `1 item` for a directory of one, and a dash on every row for a file gone
  since it was listed (components/input/file-picker)
- A key reference lists movement and scrolling keys only where they move something: none for an empty list,
  none to scroll content that all fits (a pager, a confirm, an error popup) (Rules M6)
- A form, a menu, a value panel without tabs and a reorder are one-dimensional lists: their key references write
  `h|k` previous and `j|l` next, and a reorder moves with `h|l` too, held or not (Rules K12)
- A value panel's scroll position counts fields, a radio's options one, as a form's does (layout/panel)
- `Field.Desc` says what a value panel's row means: its key reference starts with a "what each row is" section,
  the names in the text colour (layout/panel)
- `App.Focus` moves the focus to a panel, switching to its screen, and `App.ShowScreen` switches screens, for an
  action the user expects to move them (Rules K3). The focus stays on its panel when the app adds or takes away
  panels, and a screen whose panels got fewer no longer panics
- `App.QuitFlow` makes the quit flow an action of the app's own, a menu of ways to leave; a second `Ctrl-C`
  during it still leaves at once (Rules K9)
- An app has a least size, 80 × 40 unless `App.MinWidth` and `MinHeight` say less (never more): on a smaller
  terminal only its name and `needs a terminal of at least W×H` are drawn in the middle, no key acts nor reaches
  a PTY but `Ctrl-C` twice, which leaves, and all comes back as the terminal grows (Rules L1). Apps that work in
  a smaller terminal set their own
- `App.PlaySplash` plays a splash of the app's own accord, any splash it has; the reveal now keeps to the time
  since it opened, so ticks that come late no longer put the text off
- Every viewer has a selection mode: with no `Viewer.Select` it is `v`, Visual; with no `Copy`, `y` puts the text
  on the terminal's clipboard (`Clipboard`, OSC 52) and a Success toast says `Copied` (components/dialog/note)
- `Viewer.NoWrap` keeps a long line on its row, cut with `…`; `Viewer.NoNumbers` leaves out the line numbers, for
  a table the app lays out. In the selection mode every line scrolls across to keep the cursor in sight, as vim's
  nowrap does, `…` where each is cut on either side; a terminal's selection mode does the same
- `Viewer.Hits` and `Current` draw a search the app runs: every hit underlined in its own colours, the current
  one as the cursor block; `FindText` finds them (components/dialog/note)
- A viewer's key reference lists its scroll keys only when its lines do not all fit
- An error popup opened before the terminal's size is known (in `App.Start`) folds at the real width once it is,
  not a character a row
- A file preview shows an escape sequence written in the file instead of obeying it: ESC by its red name, the rest
  as text, nothing lost; its metadata writes `MODE` as `ls -l` does (`drwxrwxrwt`, `-rwsr-xr-x`)
  (components/input/file-picker)
- A terminal's exit key is the app's (`Terminal.ExitKey`, Alt-Esc when unset; another asks first with
  `ExitAsks`), shown as it is now; its reserved keys may change while it runs (Rules K10)
- PgUp puts a terminal in the History mode: `j|k`, `u|d`, `gg|G`, `PgUp|PgDn` scroll back, `Esc` goes back to the
  live screen, any other key leaves the mode and goes to the program; the mode is on its frame (Rules K11)
- `Terminal.SelectKey` puts a terminal in the selection mode, a viewer's: the screen holds still, the cursor goes
  up into the history, `v` selects, `y` copies (`Terminal.Copy`, or the clipboard with a Success toast)
  (components/dialog/terminal)
- What a finder matches is the app's: `FinderItem.Match` instead of the text shown; `Finder.Search` runs the
  app's own search at every change of the typed words, its results shown as they come, typing never waiting
  (components/input/finder)
- The README says how a screen the library does not own uses its parts: drawn with `App.Canvas`, popups over it
- `List.Location` is a list's location row, where the user is, in Lavender above its header, cut from the front
  (layout/panel)

## v0.1.13 — tdp v0.7.2

- tdp v0.7.0 adds the project spec: how a family app's repo is laid out, versioned and released (Rules E6). The
  library and the showcase follow the Rules E8 table instead, so nothing changes
- tdp v0.7.1 adds a checklist, tdp broken into items for judging how much of it an app meets; the library does not
  apply it
- Text wraps one way wherever it wraps (tdp v0.7.1, the components' "Wrapping"): at spaces, a word moving whole to the
  next row, and between any two wide characters, so Chinese fills a row first; a word is cut by cells only when it is
  longer than a row, and a wide character never in half. The textarea and the viewer cut a word wherever the row
  ended; a confirm, a toast, an error popup and the splash moved a run of Chinese whole to the next line
- In the textarea, moving up or down onto a row that folded short stops on its last character, not on the first of
  the next row
- A finder with no results, a search still listing before its first result included, leaves `Enter` out of the hint,
  as `Enter` does nothing there (`Tab:list Esc:cancel`, `Tab|/:filter Esc:cancel`), and puts it back once there are
  results. On a checkbox popup's list `Enter` still applies the checks, now with no results too, and only
  `Space` is left out. The width stays what it was when the popup opened
- The colour picker's hjkl move only among R, G and B, wrapping there; `Choose` is reached only with `Tab`, as a
  form's two areas
- A grouped list with marks draws them in the two cells its items are further in: the text stays three cells in, as
  with no marks
- Every group of the showcase's `Open with` menu has a title, the first too (Rules M8); `MenuSection` says so
- A select or checkbox popup that scrolls is wide enough for its whole hint and its scroll position at the widest,
  as a menu already was: with 18 options at 80×24 its frame was 42 cells and dropped `Esc:cancel` (from demou)
- Typing in a panel filter that matches nothing, the footer leaves `Enter` out: `Tab:list Esc:clear` (tdp v0.7.2)
- tdp v0.7.2 also writes down what the library already did: in the textarea and the viewer a space that does not
  fit starts the next row; a panel's hint with no item in its list leaves out `Enter` and the keys on an item;
  a popup at its tallest leaves the chip row or the statusbar and the footer in view, covering the divider

## v0.1.12 — tdp v0.6.15

- A checkbox option can be marked not available: `Checks.Unavailable` in a checkbox popup, `FormField.OptionUnavailable`
  and `Field.OptionUnavailable` for a group drawn in place. It is drawn in Surface2, the tick too, and otherwise works
  like any other option: the cursor stops on it and it flips. What it means is up to the app
- The showcase marks `kube-system` and `vault` in the `Namespaces` popup and `X11` in both `Agent` groups not available

## v0.1.11 — tdp v0.6.12

- The header row of a one-value-per-row panel (`Values.Header`) is Overlay0, so it no longer runs into the Blue labels
  under it. A list's header stays Blue

## v0.1.10 — tdp v0.6.11

- `TextInput`, `PasswordInput` and `Textarea` take a `Name`, as `NumberInput` does: the value's name in its errors when
  the title says what the popup does (`Name can't have control characters` on a `SAVE AS`, not `Save as can't have
  control characters`). Left unset, the title names it, as before
- The showcase's `RENAME` input names its value `Name`

## v0.1.9 — tdp v0.6.10

- `App.Popup`, `Popup` and `PopupBody`: a popup of the app's own on the library's popup stack. The app draws what is
  inside the frame and handles its keys; the library draws the frame, the title and the hint in the layer colour, plays
  the animation, fades what is under it, and does the `Esc`, `?` and `q` the app leaves. The library's confirms, inputs,
  error popups and key references open over it. `App.ClosePopup` closes it with everything over it
- A `PopupBody` with `QuitNote() string` adds a Peach line to the quit confirm while it has something unsaved; the quit
  flow then asks even when `App.Quit` is nil
- A form whose submit opens another popup closes only itself: the new popup stays. A popup's layer colour counts only
  the open layers under it (tdp v0.6.10): a popup that opens while the one under it closes (a menu clearing itself for
  the terminal it opens, a form's submit) has its own layer's colour from its first frame, where it took the next
  layer's until the closing one was gone
- The quit confirm closed together with the popup under it ends the quit flow: the next `Ctrl-C` asks again
- `examples/minimal`: the smallest app, shown in the README's Quick start

## v0.1.8 — tdp v0.6.9

- `FormButton.Subject` and `Form.ButtonSubject`: the name a button acts on, after its verb on the button. The hint turns
  only the verb to lower case and keeps the name as it is (`Overwrite KBU.svg` → `Enter:overwrite KBU.svg`). A failure's
  error popup puts the name after `: ` in its title, kept as it is

## v0.1.7 — tdp v0.6.8

- `Form.Buttons` and `FormButton`: a form's action area can hold more buttons, in rows on the right, the main submit
  at the bottom right. A button is another submit (`Submit`, e.g. Save As) or an action that keeps the form open
  (`Run`, e.g. Test): it checks only the fields it `Needs`, runs off the update loop with the loading icon after the
  title, and its `FormResult` shows as a toast, a note, or an error popup that Enter after it tries again
- While a button's work runs, Enter on it does nothing and the hint leaves its `Enter` out. `Form.SubmitLong` and
  `FormButton.SubmitLong` are submits that take long (Connect), run the same way. Closing the form ends the `ctx` that
  `Run` and `SubmitLong` get, and drops what they return: no toast, note or error popup, no `Apply`
- A form moves in two areas: `j|k` and `gg|G` stay in the field area (the error row its last item) or the action area,
  each wrapping on its own, and `Tab|Shift-Tab` go between them. `G` no longer goes to the button; the first `Tab`
  lands on the main submit. On the error row the hint says `Tab:actions`
- On a cursor block a swatch (a run of `█` in a colour, as `ColorText` writes) keeps its colour; the rest turns Base.
  This is so on a form, a value panel and a list

## v0.1.6 — tdp v0.6.6

- `App.Reorder`: a popup for putting items in an order by hand, the panel's Drag mode in a popup. `D` picks up an
  item, `j|k` move it (wrapping at the ends), `Enter` drops it, `Esc` puts it back; `Enter` then applies the order,
  and `Esc` asks first once the order changed. `Done` gets the options' indexes in their new order
- `List.Draggable`, `Hold`, `MoveHeld`, `Drop`: the row held in a panel's Drag mode is drawn as the cursor in Yellow
  with the swap glyph in the mark column, and moves wrapping at the ends. The Drag mode and its keys stay the app's
- In a popup's mode (a reorder's Drag, a viewer's selection mode) the app's own core keys do nothing, as in a panel's

## v0.1.5 — tdp v0.6.5

- `Checks.Cursor`: the option a checkbox popup opens with the cursor on, scrolled into sight; the first by default

## v0.1.4 — tdp v0.6.5

- The colour picker: `Tab|Shift-Tab` go between R, G, B and `Choose`, back to the channel left, as on a form; the hint
  says `Tab:actions` on a channel and `Tab:fields` on `Choose`, and the popup is 40 cells wide instead of 37 (Rules K2)
- tdp v0.6.4 adds Windows to where an app keeps its settings, data and cache (Rules E3). The library keeps none of
  these, so nothing changes; a `~/` path in the file-picker is the user's home directory, `%USERPROFILE%` on Windows

## v0.1.3 — tdp v0.6.3

- `Panel.Details` and `Action.ToDetails`: Enter on a list may send the focus to its details panel, on the items the app
  says. This is the one place Enter changes panels, and the library refuses it on any other key or panel

## v0.1.2 — tdp v0.6.2

- Groups in a list: `Row.Group`. Each group's title is Blue and upper case, and the cursor skips it. The group's rows are
  two cells further in and stay together when sorted. A group with no row shown has no title
- `List.OnMove` and `Values.OnMove`: run when the cursor comes to another item, before the frame is drawn, so a
  details panel follows another panel's cursor in the same frame

## v0.1.1 — tdp v0.6.1

- A popup that acts on one thing can name it: `Subject` on forms, text, password and number inputs, textareas,
  confirms, date and colour pickers, sliders, finders, selects and checkbox popups. The title reads `EDIT: filu`, the
  name as it is, as a terminal's already did

## v0.1.0 — tdp v0.6.0

- The repository: module `github.com/vulcanshen/terminu-go`, GPL-3.0, READMEs in English and Traditional Chinese
- Built on Bubble Tea v1 and Lip Gloss v1, the same as the terminu apps: Bubble Tea v2's renderer and Lip Gloss v2's
  layout cannot be given the icon width, so a two-cell icon misplaces the frames
- `docs/coverage.md`: every requirement of tdp v0.6.0, where the showcase is to show it, and the test that is to guard it
- The library's first parts: icon width (probe, variables, one width function), colours and dimming, screens with the
  chip row and footer, panels (lists, one value per row, pagers) with frames, capsules, hints, filter and modes, the
  Space menu, the global operation popup, key references, confirm, toast, the popup animation, and text, password and
  number inputs
- Every kind of input: select, checkbox popup, finder with a preview, file-picker, form, textarea, date and datetime
  pickers, color picker and slider
- Powerline symbols are measured apart from icons, with their own variables `<APP>__POWERLINE_WIDTH` and
  `TERMINU__POWERLINE_WIDTH`
- Viewers (notes) with tabs, keys of their own and a selection mode; menus whose rows open their full text and
  multi-step menus; a loading popup grows with its content
- Terminals: a program in a PTY, in a panel or in a terminal popup, with the exit key, the app's own keys and
  history; its screen is laid out with the same widths as everything else (Unix only)
- File previews: a directory's or an archive's tree, an image, a PDF's first pages, text in colour, anything else in
  hex (eight bytes a row), with the file's type, size, time and mode beside it; `App.HideSecretsInPreview` for the user's
  `hide_secrets_in_preview`
- `App.InputTabWidth` for the user's `input_tab_width`: how many spaces Tab puts in a textarea, and how wide a tab
  is drawn in viewers and file previews
- Keys doing one thing are joined with `|` in hints, the footer and key references, the bar in the words' colour
- Every typing row that filters starts with an angle; finder lists say `Tab|/:filter`
- A viewer has no cursor until its selection key: the first press brings the cursor out, the second starts the
  selection
- `Action.Detail` for a menu row that opens its full text: the menu stays and says `Enter:detail`
- `App.Splash`: the mechanism of tdp chapter S; `Run` refuses an app without one. `NewSplash` draws the family splash
  from an app's `docs/icon.svg`: the mark cell for cell, the text under it and the reveal
- `App.CoreKeys`: core keys of the app's own, the same on every panel and popup; `Run` refuses a hotkey on one, and a
  global or screen key on a core key or a movement letter
- `Panel.OtherKeys`: a section of a panel's key reference about another surface (a PTY, a grid)
- A panel's hint lists what cannot run now in the disabled colour; `Panel.HintPressableOnly` leaves it out
- `FormField.OptionDisabled`: an option of a form field that cannot be chosen now; a form refuses a field with more
  than five options
- A test for every requirement in `docs/coverage.md` that a unit test can check
- The showcase's Panels, Inputs, Dialogs and Terminal screens
- `FilePicker.Dirs`: the file-picker that chooses a directory, with a `. (this directory)` row
- A form's `Tab|Shift-Tab` go between the field area and the action row; Space ticks a checkbox drawn on a form
- Every one-line input starts with an angle; pasted control characters are kept and drawn in red
- Viewers number their lines, fold long ones and scroll a row at a time; `Viewer.Lang` colours their content as the
  file preview does
