package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	terminu "github.com/vulcanshen/terminu-go"
)

// inputsScreen is [I]NPUTS: every kind of input. [1] INPUTS has one row per
// input and per way of drawing one, Enter opening its popup; [2] FILES is a
// list whose [/] Find opens a general finder with a preview, and whose
// Folders tab walks the project a folder at a time.
type inputsScreen struct {
	s        *showcase
	screen   *terminu.Screen
	values   *terminu.Values
	inputs   *terminu.Panel
	files    *terminu.Panel
	fileList *terminu.List
	changes  *terminu.Panel // [3]: the file under [2]'s cursor against its last commit
	changed  *terminu.Pager
	tab      int    // the Files panel's: its files, main.go's lines, or its folders
	dir      string // the folder the Folders tab is in
	disabled bool
	index    *terminu.Finder // the slow index, while it fills
	grepping string          // what Find in files searches for now
	indexed  int
	where    string // the files' location row's where
	merging  bool   // the project in the middle of a merge, in that row
}

// The showcase's own glyphs for its inputs (the app's choice: what each
// input edits).
const (
	glyphPerson   = "\U000F0004" // nf-md-account
	glyphFolder   = "\U000F024B" // nf-md-folder
	glyphKey      = "\U000F0306" // nf-md-key
	glyphLan      = "\U000F0317" // nf-md-lan
	glyphComment  = "\U000F0182" // nf-md-comment_text
	glyphPalette  = "\U000F03D8" // nf-md-palette
	glyphCalendar = "\U000F00ED" // nf-md-calendar
	glyphTune     = "\U000F062E" // nf-md-tune
	glyphSearch   = "\U0000F002" // nf-fa-search
	glyphTag      = "\U000F04F9" // nf-md-tag
	glyphMerge    = "\U000F062D" // nf-md-source_merge: the project in the middle of a merge
)

func newInputsScreen(s *showcase) *inputsScreen {
	is := &inputsScreen{s: s}
	a := s.app
	var (
		name, nickname = "assets", ""
		path           = filepath.Join(projectDir, "assets/images/backgrounds/very-long-directory-name")
		password       = true
		pin            = ""
		port, ratio    = "22", "0.5"
		comment        = "Thanks for the quick reply. The new build fixes the crash on start.\n\nOne more thing: the export button"
		profiles       = []string{"clock", "matrix", "pipes", "rain", "stars", "tunnel", "fire"}
		profile        = 0
		namespaces     = []string{"default", "kube-system", "monitoring", "ingress-nginx", "cert-manager", "argocd", "logging", "vault"}
		nsChecked      = []bool{true, true, false, false, false, false, false, false}
		segments       = []string{"Model", "Usage", "Cost", "Context", "Git", "Branch", "Clock"}
		brightness     = 70.0
		opacity        = 0.85
		today          = time.Now()
		due            = time.Date(today.Year(), today.Month(), today.Day()+3, 0, 0, 0, 0, time.Local)
		meeting        = time.Date(today.Year(), today.Month(), today.Day(), 10, 7, 0, 0, time.Local)
		background     = terminu.Hex("#2A2A3C")
		sshDir         = fakeSSH()
		home, _        = os.UserHomeDir()
		downloads      = filepath.Join(home, "Downloads")
		host           = "web-01"
		identity       = filepath.Join(sshDir, "id_ed25519")
		archive        = ""
		highlight      terminu.Color // none yet: the theme's own
		refresh        = ""
		wrongPIN       = 0
		pausedUntil    time.Time
	)
	disabled := func() bool { return is.disabled }
	is.values = &terminu.Values{Header: [2]string{"Input", "Value"}}
	is.values.Fields = []*terminu.Field{
		{Label: "Name", Value: func() string { return name }, Edit: func() tea.Cmd {
			return a.Text(terminu.TextInput{Title: "Rename", Subject: name, Name: "Name", Glyph: glyphPencil, Prompt: "New name for " + name, Verb: "rename", Old: name,
				Check: func(v string) error {
					if v == "" {
						return fmt.Errorf("Name can't be empty")
					}
					return nil
				},
				Done: func(v string) tea.Cmd { name = v; return nil }})
		}},
		{Label: "Nickname", Value: func() string { return nickname }, Empty: "none", Edit: func() tea.Cmd {
			return a.Text(terminu.TextInput{Title: "Nickname", Glyph: glyphPerson, Prompt: "A nickname, if you like", Verb: "save",
				Done: func(v string) tea.Cmd { nickname = v; return nil }})
		}},
		// A directory: the file-picker's "choosing a directory", opened at it.
		{Label: "Path", Path: true, Value: func() string { return path }, Edit: func() tea.Cmd {
			return a.PickFile(terminu.FilePicker{Title: "Path", Glyph: glyphFolder, Root: path, Value: path, Dirs: true,
				Done: func(p string) tea.Cmd { path = p; return nil }})
		}},
		{Label: "Password", Value: func() string { return dots(password) }, Empty: "not set", Disabled: disabled, Edit: func() tea.Cmd {
			return a.Password(terminu.PasswordInput{Title: "Password", Glyph: glyphKey, Prompt: "The password for web-01", Verb: "save", Set: password,
				Done: func(v string, clear bool) tea.Cmd { password = !clear; return nil }})
		}},
		// The unlock look has no prompt: its title says what to type.
		{Label: "PIN", Value: func() string { return dots(pin != "") }, Empty: "not set", Edit: func() tea.Cmd {
			return a.Password(terminu.PasswordInput{Title: "New PIN", Glyph: glyphLock, Verb: "save", Set: pin != "", Unlock: true, MaxLen: 12,
				Done: func(v string, clear bool) tea.Cmd { pin = v; return nil }})
		}},
		// Three wrong PINs pause it for 30 seconds, counted down on the error
		// row; the PIN is 1234.
		{Label: "Unlock", Value: func() string { return "the PIN is 1234" }, Edit: func() tea.Cmd {
			return a.Password(terminu.PasswordInput{Title: "Unlock", Glyph: glyphLock, Verb: "unlock", Unlock: true, MaxLen: 4,
				Check: func(v string) error {
					if v == "1234" {
						wrongPIN = 0
						return nil
					}
					if wrongPIN++; wrongPIN%3 == 0 {
						pausedUntil = time.Now().Add(30 * time.Second)
					}
					return fmt.Errorf("Wrong PIN")
				},
				PausedUntil: func() time.Time { return pausedUntil },
				Done:        func(string, bool) tea.Cmd { return a.Toast(terminu.Success, "Unlocked") }})
		}},
		// A control character in a value is written by name, in Red: a tab too.
		{Label: "Separator", Value: func() string { return "\t" }},
		// A new thing with a name the app proposes: Enter takes it.
		{Label: "Archive", Value: func() string { return archive }, Empty: "not packed", Edit: func() tea.Cmd {
			return a.Text(terminu.TextInput{Title: "Pack", Name: "Name", Glyph: glyphPencil, Prompt: "The archive to pack the files into", Verb: "pack",
				Suggest: "assets.zip",
				Check: func(v string) error {
					if v == "" {
						return terminu.ErrEmpty
					}
					return nil
				},
				Done: func(v string) tea.Cmd { archive = v; return nil }})
		}},
		// A number with a unit that may be empty: empty means the default.
		{Label: "Refresh", Value: func() string {
			if refresh == "" {
				return ""
			}
			return refresh + " seconds"
		}, Empty: "30 seconds (default)", Edit: func() tea.Cmd {
			return a.Number(terminu.NumberInput{Title: "Refresh", Glyph: glyphTune, Name: "Refresh", Prompt: "Seconds between runs while nothing happens, 1-60",
				Verb: "save", Old: refresh, Min: 1, Max: 60, Optional: true, Unit: "seconds", Done: func(v string) tea.Cmd { refresh = v; return nil }})
		}},
		{Label: "Port", Value: func() string { return port }, Edit: func() tea.Cmd {
			return a.Number(terminu.NumberInput{Title: "Port", Glyph: glyphLan, Name: "Port", Prompt: "The SSH port, 1-65535", Verb: "save",
				Old: port, Min: 1, Max: 65535, Done: func(v string) tea.Cmd { port = v; return nil }})
		}},
		{Label: "Ratio", Value: func() string { return ratio }, Edit: func() tea.Cmd {
			return a.Number(terminu.NumberInput{Title: "Ratio", Glyph: glyphTune, Name: "Ratio", Prompt: "A ratio from -10 to 10", Verb: "save",
				Old: ratio, Min: -10, Max: 10, Negative: true, Decimal: true, Done: func(v string) tea.Cmd { ratio = v; return nil }})
		}},
		{Label: "Comment", Value: func() string { return firstLine(comment) }, Empty: "none", Edit: func() tea.Cmd {
			return a.Textarea(terminu.Textarea{Title: "Comment", Glyph: glyphComment, Old: comment,
				Done: func(v string) tea.Cmd { comment = v; return nil }})
		}},
		{Label: "Profile", Value: func() string { return profiles[profile] }, Edit: func() tea.Cmd {
			return a.Select(terminu.Select{Title: "Profile", Glyph: glyphTag, Options: profiles, Selected: profile,
				Keys: []string{"1", "2", "3", "4", "5", "6", "7"}, Done: func(i int) tea.Cmd { profile = i; return nil }})
		}},
		{Label: "Namespaces", Value: func() string { return joinChecked(namespaces, nsChecked) }, Empty: "none", Edit: func() tea.Cmd {
			// kube-system and vault are out of reach: options not available,
			// kube-system ticked from before (tdp checkbox).
			return a.Checks(terminu.Checks{Title: "Namespaces", Glyph: glyphTag, Options: namespaces, Checked: nsChecked,
				Unavailable: func(i int) bool { return i == 1 || i == 7 },
				Done:        func(c []bool) tea.Cmd { nsChecked = c; return nil }})
		}},
		{Label: "Segments", Value: func() string { return strings.Join(segments, ", ") }, Edit: func() tea.Cmd {
			return a.Reorder(terminu.Reorder{Title: "Segments", Options: segments, Done: func(o []int) tea.Cmd {
				next := make([]string, len(o))
				for i, k := range o {
					next[i] = segments[k]
				}
				segments = next
				return nil
			}})
		}},
		{Label: "Layout", Options: []string{"row", "column", "grid"}},
		{Label: "Order", Options: []string{"asc", "desc"}},
		{Label: "Notify", Options: []string{"notify on errors"}, Multi: true, Checked: []bool{true}},
		// No display here: X11 is not available (tdp checkbox).
		{Label: "Agent", Options: []string{"forward", "X11", "compression"}, Multi: true, Checked: []bool{true, false, true},
			OptionUnavailable: func(i int) bool { return i == 1 }},
		{Label: "Brightness", Value: func() string { return fmt.Sprint(brightness) }, Styled: func() []terminu.Span {
			return terminu.SliderSpans(brightness, 0, 100, 12, terminu.Text)
		}, Edit: func() tea.Cmd {
			return a.Open(terminu.Slider{Title: "Brightness", Glyph: glyphTune, Bottom: 0, Top: 100, Value: brightness,
				Done: func(v float64) tea.Cmd { brightness = v; return nil }})
		}},
		{Label: "Opacity", Value: func() string { return fmt.Sprint(opacity) }, Styled: func() []terminu.Span {
			return terminu.SliderSpans(opacity, 0, 1, 12, terminu.Text)
		}, Edit: func() tea.Cmd {
			return a.Open(terminu.Slider{Title: "Opacity", Glyph: glyphTune, Bottom: 0, Top: 1, Step: 0.05, Value: opacity,
				Done: func(v float64) tea.Cmd { opacity = v; return nil }})
		}},
		{Label: "Due date", Value: func() string { return due.Format("2006-01-02") }, Edit: func() tea.Cmd {
			return a.PickDate(terminu.DatePicker{Title: "Due date", Glyph: glyphCalendar, Value: due,
				Min: today.AddDate(0, 0, -7), Max: today.AddDate(0, 0, 40), Done: func(t time.Time) tea.Cmd { due = t; return nil }})
		}},
		{Label: "Meeting", Value: func() string { return meeting.Format("2006-01-02 15:04") }, Edit: func() tea.Cmd {
			return a.PickDate(terminu.DatePicker{Title: "Meeting", Glyph: glyphCalendar, Value: meeting, Time: true,
				Done: func(t time.Time) tea.Cmd { meeting = t; return nil }})
		}},
		{Label: "Background", Value: func() string { return terminu.HexText(background) }, Styled: func() []terminu.Span { return terminu.ColorSpans(background) }, Edit: func() tea.Cmd {
			return a.PickColor(terminu.ColorPicker{Title: "Background", Glyph: glyphPalette, Value: background,
				Done: func(c terminu.Color) tea.Cmd { background = c; return nil }})
		}},
		// No colour yet: old says none, new starts from #000000.
		{Label: "Highlight", Value: func() string {
			if !highlight.Set {
				return ""
			}
			return terminu.HexText(highlight)
		}, Styled: func() []terminu.Span {
			if !highlight.Set {
				return nil
			}
			return terminu.ColorSpans(highlight)
		}, Empty: "the theme's own", Edit: func() tea.Cmd {
			return a.PickColor(terminu.ColorPicker{Title: "Highlight", Glyph: glyphPalette, Value: highlight,
				Done: func(c terminu.Color) tea.Cmd { highlight = c; return nil }})
		}},
		{Label: "Identity file", Path: true, Value: func() string { return identity }, Edit: func() tea.Cmd {
			return a.PickFile(terminu.FilePicker{Title: "Identity file", Glyph: glyphKey, Root: sshDir, Value: identity,
				Done: func(p string) tea.Cmd { identity = p; return nil }})
		}},
		{Label: "Remote", Value: func() string { return "" }, Empty: "ssh decides", Disabled: disabled},
		// Under the home directory, which shows as ~.
		{Label: "Download to", Path: true, Value: func() string { return downloads }, Edit: func() tea.Cmd {
			return a.PickFile(terminu.FilePicker{Title: "Download to", Glyph: glyphFolder, Root: downloads, Value: downloads, Dirs: true,
				Done: func(p string) tea.Cmd { downloads = p; return nil }})
		}},
		{Label: "Host", Value: func() string { return host }, Edit: func() tea.Cmd {
			return a.Find(&terminu.Finder{Title: "Host", Glyph: glyphLan, Verb: "choose", Items: hostItems(), Preview: hostPreview,
				Done: func(it terminu.FinderItem) tea.Cmd { host = it.Text; return nil }})
		}},
	}
	is.inputs = &terminu.Panel{Label: "Inputs", Body: is.values}
	// Showing something in [2] leaves what [2] went into first: from inside
	// the last commit (K) too, the cursor lands on main.go in the files.
	is.inputs.Actions = append([]terminu.Action{
		{Key: "M", Label: "Show main.go", Desc: "in [2] FILES, out of the commit it went into", Scope: terminu.PanelScope, Do: is.showMain},
	}, is.stateActions(is.inputs)...)

	is.fileList = &terminu.List{
		Columns:   fileColumns,
		EmptyFact: "No files here",
		EmptyHint: "Press [Space] to see what you can do here",
	}
	is.fileList.SetRows(fileRows())
	is.fileList.SortBy(terminu.SortKey{Col: 0})
	is.locate(projectDir) // where the files are (tdp panel.10)
	// This panel's hint lists only what can be pressed now (tdp M6: the
	// app's choice): View, disabled, leaves it.
	is.files = &terminu.Panel{Label: "Files", Tabs: []string{"Lines", "Folders"}, Body: is.fileList, HintPressableOnly: true, OnTab: is.switchTab}
	is.dir = projectDir
	is.files.Actions = append([]terminu.Action{
		// Folders hold folders: Enter goes in one level, Esc comes back up
		// (OnEsc), never a tree that folds open (tdp panel.10).
		{Key: "Enter", Label: "Open", Desc: "go into the folder", Scope: terminu.ItemScope, Hint: "open", Do: is.goIn,
			Hidden: func() bool { return is.tab != 2 }, Disabled: func() bool { return !is.onFolder() }},
		// On the Folders tab, / is the list's filter.
		{Key: "/", Label: "Find", Desc: "search the files, with a preview", Scope: terminu.PanelScope, Hint: "find", Do: is.find,
			Hidden: func() bool { return is.tab == 2 }},
		{Key: "S", Label: "Slow index", Desc: "a search whose results keep arriving", Scope: terminu.PanelScope, Do: is.slowIndex},
		{Key: "F", Label: "Find in files", Desc: "search the files' text, the app searching", Scope: terminu.PanelScope, Do: is.grep},
		{Key: "L", Label: "Copy URL", Desc: "the file's address", Scope: terminu.ItemScope,
			Do: func() tea.Cmd { return a.Toast(terminu.Info, "Copied the URL") }},
		// This panel gives V to an action of its own: the splash does not open
		// here (tdp S1).
		{Key: "V", Label: "View", Desc: "the file's text", Scope: terminu.ItemScope, Hint: "view", Do: is.view,
			Disabled: func() bool { return is.disabled || is.onFolder() }},
		// Two versions of one item open the same comparison (tdp note.8): a
		// file being edited against its last commit, the last commit against
		// the one before it, which holds many.
		{Key: "H", Label: "Changes", Desc: "the file against its last commit", Scope: terminu.ItemScope, Do: is.compareLastCommit,
			Hidden: func() bool { return is.tab != 0 }, Disabled: func() bool { r, ok := is.fileList.Current(); return !ok || !textFile(r.ID) }},
		{Key: "K", Label: "Last commit", Desc: "what " + lastCommit + " changed, file by file", Scope: terminu.PanelScope,
			Hidden: func() bool { return is.tab != 0 },
			Do: func() tea.Cmd {
				return a.OpenDiff(is.files, terminu.DiffItem{Anchor: parentCommit, Other: lastCommit, Items: lastCommitItems})
			}},
	}, is.stateActions(is.files)...)
	// On the Folders tab two folders compare as two rows that hold many: the
	// items that differ, a level at a time (tdp panel.9); two text files as
	// text.
	diff := terminu.DiffMode{Key: "D", Noun: "file or folder",
		Can:   func(r terminu.Row) bool { return is.tab == 2 && (folderRow(r) || textFile(r.ID)) },
		Many:  folderRow,
		Name:  func(r terminu.Row) string { return relPath(r.ID) },
		Text:  func(r terminu.Row) (string, error) { b, err := os.ReadFile(r.ID); return string(b), err },
		Items: func(x, y terminu.Row) ([]terminu.DiffItem, error) { return dirDiff(x.ID, y.ID) },
	}
	diffAt := len(is.files.Actions)
	is.files.Actions = append(is.files.Actions, a.DiffModeAction(is.files, is.fileList, diff),
		// [2] has a details panel, so the app may show the Diffing mode there
		// instead (tdp panel.9 "With a details panel"): the mode spans [2]
		// and [3], [3] following the cursor with the anchor's diff.
		terminu.Action{Label: "Diff in [3]", Desc: "show the Diffing mode in [3] CHANGES, or open it as before", Scope: terminu.PanelScope,
			Hidden: func() bool { return is.tab != 2 },
			Do: func() tea.Cmd {
				diff.InDetails = !diff.InDetails
				is.files.Actions[diffAt] = a.DiffModeAction(is.files, is.fileList, diff)
				if diff.InDetails {
					return a.Toast(terminu.Info, "The Diffing mode shows in [3] CHANGES")
				}
				return a.Toast(terminu.Info, "The Diffing mode opens the diff, as before")
			}})

	// [3] CHANGES follows [2]'s cursor: the file under it against its last
	// commit, drawn as UNIFIED is (tdp note.8 "In a panel"), not as git
	// prints a patch; Enter opens the comparison.
	is.changed = &terminu.Pager{}
	// A folder holds many: [3] lists the items that differ in it with their
	// marks, a new one's all +, and Enter goes into that list (note.8).
	openChanges := func() tea.Cmd {
		if it, ok := is.lastCommitItem(); ok {
			return a.OpenDiff(is.changes, it)
		}
		return nil
	}
	many := func() bool { it, ok := is.lastCommitItem(); return ok && it.Items != nil }
	is.changes = &terminu.Panel{Label: "Changes", Body: is.changed, Actions: []terminu.Action{
		{Key: "Enter", Label: "Diff", Desc: "the file against its last commit, UNIFIED and SPLIT", Hint: "diff",
			Scope: terminu.PanelScope, Hidden: many, Disabled: func() bool { return is.changed.Empty() }, Do: openChanges},
		{Key: "Enter", Label: "Open", Desc: "the items that differ in the folder since its last commit", Hint: "open",
			Scope: terminu.PanelScope, Hidden: func() bool { return !many() }, Disabled: func() bool { return is.changed.Empty() }, Do: openChanges},
	}}
	is.files.Details = is.changes
	is.fileList.OnMove = func(terminu.Row) tea.Cmd { is.showChanges(); return nil }

	is.screen = &terminu.Screen{Name: "Inputs", Key: "I", Desc: "every kind of input",
		Panels: []*terminu.Panel{is.inputs, is.files, is.changes}, NarrowBelow: 60, Layout: inputsLayout}
	return is
}

var (
	fileColumns = []terminu.Column{{Title: "Name", Path: true, Shrink: true}, {Title: "Size", Number: true, Drop: 2}, {Title: "Modified", Drop: 1}}
	// A line's text is a column of lines (Column.Line): the Tab that indents
	// it is spaces, not a name.
	lineColumns = []terminu.Column{{Title: "Line", Number: true}, {Title: "Text", Line: true, Shrink: true}}
)

// switchTab shows the project's files, main.go a line a row, or the folder
// the Folders tab was left in.
func (is *inputsScreen) switchTab(tab int) tea.Cmd {
	is.tab = tab
	is.fileList.ClearFilter() // only the Folders tab has one
	is.fileList.Columns, is.fileList.Filterable = fileColumns, tab == 2
	is.locate(projectDir)
	if tab == 1 {
		is.fileList.Columns = lineColumns
		is.locate(filepath.Join(projectDir, "main.go"))
	}
	is.fileList.SortBy(terminu.SortKey{Col: 0})
	if tab == 2 {
		is.showFolder()
		return nil
	}
	is.files.OnEsc, is.files.Fail = nil, nil
	is.fileList.SetRows(is.rows())
	return nil
}

// locate puts where in the files' location row, and after it the merge the
// project is in the middle of, its glyph telling it (tdp panel.10).
func (is *inputsScreen) locate(where string) {
	is.where = where
	is.fileList.Location, is.fileList.LocationGlyph = where, ""
	if is.merging {
		is.fileList.Location, is.fileList.LocationGlyph = where+"  Merging: feature/login", glyphMerge
	}
}

type pushDone struct{}

// push stands for work running on the project: Green in the files'
// location row, the loading icon in its glyph's place, for three seconds
// (tdp panel.10).
func (is *inputsScreen) push() tea.Cmd {
	if is.fileList.LocationWork != "" {
		return is.s.app.Toast(terminu.Info, "A push is already running")
	}
	is.fileList.LocationWork = "Pushing…"
	return is.s.app.Tick(3*time.Second, func(time.Time) tea.Msg { return pushDone{} })
}

// pushDone ends the push: the row's own glyph is back, or none.
func (is *inputsScreen) pushDone() tea.Cmd {
	is.fileList.LocationWork = ""
	return is.s.app.Toast(terminu.Success, "Pushed to origin")
}

// showFolder shows the Folders tab's folder, the cursor at the top: the
// location row is the path down to it, and Esc goes up a level, doing
// nothing at the top (tdp panel.10).
func (is *inputsScreen) showFolder() {
	rows, err := folderRows(is.dir)
	is.locate(is.dir)
	is.files.Fail = nil
	if err != nil {
		is.files.Fail = &terminu.Failure{Fact: "Cannot read " + filepath.Base(is.dir), Hint: "Press [Esc] to go back up"}
	}
	is.fileList.SetRows(nil)
	is.fileList.SetRows(rows)
	is.files.OnEsc = nil
	if is.dir != projectDir {
		is.files.OnEsc = is.up
	}
}

// goIn goes into the folder under the cursor. A filter holds the level it
// was typed on only, so it stays behind (tdp panel.10).
func (is *inputsScreen) goIn() tea.Cmd {
	row, ok := is.fileList.Current()
	if !ok || !is.onFolder() {
		return nil
	}
	is.fileList.ClearFilter()
	is.dir = row.ID
	is.showFolder()
	return nil
}

// up goes back to the folder above, the cursor on the one it came out of.
func (is *inputsScreen) up() tea.Cmd {
	from := is.dir
	is.dir = filepath.Dir(from)
	is.showFolder()
	is.fileList.Select(from)
	return nil
}

// onFolder reports whether the cursor is on a folder of the Folders tab.
func (is *inputsScreen) onFolder() bool {
	row, ok := is.fileList.Current()
	return ok && is.tab == 2 && folderRow(row)
}

// folderRow reports a folder's row of the Folders tab, named with a / after.
func folderRow(r terminu.Row) bool { return len(r.Cells) > 0 && strings.HasSuffix(r.Cells[0], "/") }

// lastCommitItem is the text file or the folder under [2]'s cursor
// against its last commit, the older the anchor (tdp note.8); none on what
// is neither.
func (is *inputsScreen) lastCommitItem() (terminu.DiffItem, bool) {
	row, ok := is.fileList.Current()
	if !ok {
		return terminu.DiffItem{}, false
	}
	rel := relPath(row.ID)
	it := terminu.DiffItem{Anchor: rel + " @ " + lastCommit, Other: rel}
	switch {
	case folderRow(row):
		it.Items = func() ([]terminu.DiffItem, error) { return sinceCommit(row.ID) }
	case textFile(row.ID):
		it.Text = func() (string, string, error) {
			b, err := os.ReadFile(row.ID)
			return committed(rel, string(b)), string(b), err
		}
	default:
		return terminu.DiffItem{}, false
	}
	return it, true
}

// compareLastCommit opens the file under the cursor against its last commit.
func (is *inputsScreen) compareLastCommit() tea.Cmd {
	if it, ok := is.lastCommitItem(); ok {
		return is.s.app.OpenDiff(is.files, it)
	}
	return nil
}

// showChanges shows in [3] the file or the folder under [2]'s cursor
// against its last commit, its location row naming it: a file's
// difference, a folder's items that differ with their marks (tdp note.8).
// It leaves the list [3] went into first, that list the last row's.
func (is *inputsScreen) showChanges() {
	is.changes.LeaveDiff()
	is.changes.Location, is.changes.Fail = "", nil
	it, ok := is.lastCommitItem()
	if !ok {
		is.changed.EmptyFact = "Not a text file"
		is.changed.SetLines(nil)
		return
	}
	is.changes.Location = it.Other
	is.changed.EmptyFact = "No changes since " + lastCommit
	var err error
	if it.Items != nil {
		var items []terminu.DiffItem
		if items, err = it.Items(); err == nil {
			is.changed.SetDiffItems(items)
		}
	} else {
		var was, now string
		if was, now, err = it.Text(); err == nil {
			is.changed.SetDiff(was, now)
		}
	}
	if err != nil {
		is.changes.Fail = &terminu.Failure{Fact: "Cannot read " + it.Other}
		is.changed.SetLines(nil)
	}
}

// outsideLine is what Edit outside adds to a file.
const outsideLine = "A line written from outside the showcase\n"

// editOutside adds a line to the text file under [2]'s cursor, as another
// program would, and reads the list again: the row keeps its ID, its Rev
// changes, and [3] shows the file as it is now, the cursor and the focus
// staying (tdp panel.13).
func (is *inputsScreen) editOutside() tea.Cmd {
	row, ok := is.fileList.Current()
	if !ok || !textFile(row.ID) {
		return nil
	}
	f, err := os.OpenFile(row.ID, os.O_APPEND|os.O_WRONLY, 0)
	if err == nil {
		_, err = f.WriteString(outsideLine)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		return is.s.app.Error("Edit outside", err.Error())
	}
	outside[relPath(row.ID)] += outsideLine
	is.fileList.SetRows(is.rows())
	return nil
}

// showMain shows main.go in [2] FILES: out of every list of the items that
// differ [2] went into (Panel.LeaveDiff), on its FILES tab, the cursor on
// main.go, the focus there.
func (is *inputsScreen) showMain() tea.Cmd {
	is.files.LeaveDiff()
	if is.tab != 0 {
		is.files.Tab = 0
		is.switchTab(0)
	}
	is.fileList.Select(filepath.Join(projectDir, "main.go"))
	return is.s.app.Focus(is.files)
}

// rows are the rows of the Files panel's tab.
func (is *inputsScreen) rows() []terminu.Row {
	if is.tab == 0 {
		return fileRows()
	}
	if is.tab == 2 {
		rows, _ := folderRows(is.dir)
		return rows
	}
	p := filepath.Join(projectDir, "main.go")
	b, _ := os.ReadFile(p)
	var rows []terminu.Row
	for i, l := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		rows = append(rows, terminu.Row{ID: fmt.Sprintf("%s#%d", p, i+1), Cells: []string{fmt.Sprint(i + 1), l}})
	}
	return rows
}

// inputsLayout puts [1] on the left half, and [2] over [3] on the right:
// [3], the changes of the file under [2]'s cursor, a third of the height.
func inputsLayout(w, h int) []terminu.Rect {
	left, top := w/2, h-max(h/3, 6)
	return []terminu.Rect{{X: 0, Y: 0, W: left, H: h}, {X: left, Y: 0, W: w - left, H: top}, {X: left, Y: top, W: w - left, H: h - top}}
}

func dots(set bool) string {
	if set {
		return "••••••••"
	}
	return ""
}

func firstLine(s string) string {
	line, rest, more := strings.Cut(s, "\n")
	if more && rest != "" {
		return line + "…"
	}
	return line
}

func joinChecked(opts []string, checked []bool) string {
	var on []string
	for i, o := range opts {
		if i < len(checked) && checked[i] {
			on = append(on, o)
		}
	}
	return strings.Join(on, ", ")
}

// stateActions are the showcase's own switches for this screen's panels.
func (is *inputsScreen) stateActions(p *terminu.Panel) []terminu.Action {
	a := is.s.app
	return []terminu.Action{
		{Label: "Empty", Desc: "clear this panel, or fill it again", Scope: terminu.PanelScope,
			Hidden: func() bool { return p != is.files },
			Do: func() tea.Cmd {
				if is.fileList.Empty() {
					is.fileList.SetRows(is.rows())
				} else {
					is.fileList.SetRows(nil)
				}
				return nil
			}},
		{Label: "Loading", Desc: "start loading, or stop", Scope: terminu.PanelScope,
			Do: func() tea.Cmd { p.Loading = !p.Loading; return nil }},
		// What the project is in the middle of, and work running on it, in
		// the location row (tdp panel.10).
		{Label: "Merge half done", Desc: "leave a merge in the middle, or finish it", Scope: terminu.PanelScope,
			Hidden: func() bool { return p != is.files },
			Do:     func() tea.Cmd { is.merging = !is.merging; is.locate(is.where); return nil }},
		{Label: "Push", Desc: "work running on the project for a few seconds", Scope: terminu.PanelScope,
			Hidden: func() bool { return p != is.files }, Do: is.push},
		// The file under the cursor changed by another program: [3] follows
		// it as it is now (tdp panel.13).
		{Label: "Edit outside", Desc: "add a line to the file from outside, and read the list again", Scope: terminu.ItemScope,
			Hidden:   func() bool { return p != is.files || is.tab == 1 },
			Disabled: func() bool { r, ok := is.fileList.Current(); return !ok || !textFile(r.ID) },
			Do:       is.editOutside},
		{Label: "Disable", Desc: "some rows cannot be used now", Scope: terminu.PanelScope,
			Hidden: func() bool { return p != is.inputs },
			Do:     func() tea.Cmd { is.disabled = !is.disabled; return nil }},
		{Label: "Toast info", Desc: "a short message", Scope: terminu.PanelScope,
			Do: func() tea.Cmd { return a.Toast(terminu.Info, "Saved") }},
	}
}

func humanSize(n int) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d MB", n>>20)
}

// view opens the file under the cursor in a viewer.
func (is *inputsScreen) view() tea.Cmd {
	row, ok := is.fileList.Current()
	if !ok {
		return nil
	}
	path, _, _ := strings.Cut(row.ID, "#") // a line's row: its file
	b, err := os.ReadFile(path)
	if err != nil {
		return is.s.app.Error("View", err.Error())
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	lang := path // coloured as the file's name says, as in the preview
	if bytes.IndexByte(b, 0) >= 0 {
		lines, lang = []string{"(binary)"}, ""
	}
	rel, _ := filepath.Rel(projectDir, path)
	return is.s.app.Viewer(&terminu.Viewer{Title: "File", Subject: rel, Glyph: glyphYaml, Lines: lines, Lang: lang})
}

func (is *inputsScreen) find() tea.Cmd {
	return is.s.app.Find(&terminu.Finder{Title: "Search", Glyph: glyphSearch, Verb: "open", Items: fileItems(), Files: true,
		Done: func(it terminu.FinderItem) tea.Cmd { return is.s.app.Toast(terminu.Info, "Opened "+it.Text) }})
}

// grepDone is what a search of the files' text found for typed.
type grepDone struct {
	f     *terminu.Finder
	typed string
	items []terminu.FinderItem
}

// grep searches the files' text: the app runs the search itself, off the
// update loop, so typing never waits; each hit a row, its preview from the
// line found (Finder.Search; tdp finder).
func (is *inputsScreen) grep() tea.Cmd {
	f := &terminu.Finder{Title: "Find in files", Glyph: glyphSearch, Verb: "open", Files: true,
		Done: func(it terminu.FinderItem) tea.Cmd { return is.s.app.Toast(terminu.Info, "Opened "+it.Text) }}
	f.Search = func(typed string) tea.Cmd {
		f.Loading, is.grepping = true, typed
		return func() tea.Msg { return grepDone{f, typed, grepFiles(typed)} }
	}
	return is.s.app.Find(f)
}

// grepDone puts what a search found in its finder, if it is still what is
// typed.
func (is *inputsScreen) grepDone(d grepDone) tea.Cmd {
	if d.typed == is.grepping {
		d.f.Items, d.f.Loading = d.items, false
	}
	return nil
}

// grepFiles is every line of the pretend project's files that has q, in
// either case.
func grepFiles(q string) []terminu.FinderItem {
	if q == "" {
		return nil
	}
	var out []terminu.FinderItem
	for _, p := range projectFiles() {
		b, err := os.ReadFile(p)
		if err != nil || bytes.IndexByte(b, 0) >= 0 {
			continue
		}
		rel, _ := filepath.Rel(projectDir, p)
		for i, l := range strings.Split(string(b), "\n") {
			if strings.Contains(strings.ToLower(l), strings.ToLower(q)) {
				out = append(out, terminu.FinderItem{ID: p, Text: fmt.Sprintf("%s:%d  %s", rel, i+1, strings.TrimSpace(l)), Line: i + 1})
			}
		}
	}
	return out
}

type indexTick struct{}

// slowIndex is a finder whose results arrive one by one, the loading icon
// turning until the last.
func (is *inputsScreen) slowIndex() tea.Cmd {
	is.index = &terminu.Finder{Title: "Search", Glyph: glyphSearch, Verb: "open", Loading: true, Files: true,
		Done: func(it terminu.FinderItem) tea.Cmd { return is.s.app.Toast(terminu.Info, "Opened "+it.Text) }}
	is.indexed = 0
	return tea.Batch(is.s.app.Find(is.index), is.s.app.Tick(time.Second, func(time.Time) tea.Msg { return indexTick{} }))
}

func (is *inputsScreen) indexStep() tea.Cmd {
	if is.index == nil {
		return nil
	}
	items := fileItems()
	is.index.Items = append(is.index.Items, items[is.indexed])
	is.indexed++
	if is.indexed == len(items) {
		is.index.Loading = false
		is.index = nil
		return nil
	}
	return is.s.app.Tick(300*time.Millisecond, func(time.Time) tea.Msg { return indexTick{} })
}

// hosts are pretend ssh hosts for a finder whose preview the app gives.
var hosts = []struct{ name, addr, user, note string }{
	{"web-01", "10.0.0.5", "deploy", "the public web server"},
	{"web-02", "10.0.0.6", "deploy", "the second web server"},
	{"db-primary", "10.0.4.21", "postgres", "the production database"},
	{"db-replica", "10.0.4.22", "postgres", "a read-only copy of the database"},
	{"bastion-02", "203.0.113.7", "jump", "the way in from outside"},
	{"build", "10.0.8.3", "ci", "where the images are built"},
}

func hostItems() []terminu.FinderItem {
	var items []terminu.FinderItem
	for _, h := range hosts {
		items = append(items, terminu.FinderItem{ID: h.name, Text: h.name})
	}
	return items
}

// hostPreview is the app's own preview: no file, so no facts under it.
func hostPreview(it terminu.FinderItem) (string, []string) {
	for _, h := range hosts {
		if h.name == it.ID {
			return h.name, []string{"HostName  " + h.addr, "User      " + h.user, "Port      22", "", h.note}
		}
	}
	return it.Text, nil
}

// fakeSSH makes a pretend ~/.ssh for the file-picker, so the showcase never
// shows the real one.
func fakeSSH() string {
	dir := filepath.Join(dataDir(), ".ssh")
	put := func(name, text string) {
		p := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o700)
		_ = os.WriteFile(p, []byte(text), 0o600)
	}
	put("config", "Host web-01\n  HostName 10.0.0.5\n  User deploy\n  IdentityFile ~/.ssh/id_ed25519\n")
	put("id_ed25519", "-----BEGIN OPENSSH PRIVATE KEY-----\n(a fake key for the showcase)\n-----END OPENSSH PRIVATE KEY-----\n")
	put("id_ed25519.pub", "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFAKEFAKEFAKE showcase@example\n")
	put("known_hosts", "10.0.0.5 ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFAKE\n")
	put("work/id_work", "-----BEGIN OPENSSH PRIVATE KEY-----\n(another fake key)\n-----END OPENSSH PRIVATE KEY-----\n")
	put("work/keys/a.pem", "-----BEGIN CERTIFICATE-----\n(fake)\n-----END CERTIFICATE-----\n")
	put("old/b.pem", "-----BEGIN CERTIFICATE-----\n(fake)\n-----END CERTIFICATE-----\n")
	return dir
}
