package terminu

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// readAgainMsg is the app's own message that it has read its data again, as
// a fetch's result would come.
type readAgainMsg struct{}

// TestPanel201DetailsFollowItem: the list read again with the cursor still on
// an item whose Rev changed runs OnMove again, as if the cursor had moved:
// the details and their label show the item as it is now, in the same
// frame, and the focus stays. A row that reads the same counts as changed by
// its Rev alone; a cell that changes on every read (an age) with the same
// Rev runs nothing, nor does another row's Rev changing (tdp panel.13,
// panel-201).
func TestPanel201DetailsFollowItem(t *testing.T) {
	ta := &testApp{App: anySize(New("test"))}
	tips := map[string]string{"main": "a1b2c3d", "dev": "e4f5a6b"}
	age := "45s"
	branches := &List{Columns: []Column{{Title: "Branch"}, {Title: "Age"}}}
	read := func() {
		branches.SetRows([]Row{
			{ID: "main", Rev: tips["main"], Cells: []string{"main", age}},
			{ID: "dev", Rev: tips["dev"], Cells: []string{"dev", age}},
		})
	}
	read()
	details := &Panel{Body: &Pager{}}
	var moves []string
	branches.OnMove = func(r Row) tea.Cmd {
		moves = append(moves, r.ID+"@"+r.Rev)
		details.Label = r.Rev // the label names the commit shown
		details.Body.(*Pager).SetLines([]string{"tip " + r.Rev})
		return nil
	}
	ta.OnMsg = func(msg tea.Msg) tea.Cmd {
		if _, ok := msg.(readAgainMsg); ok {
			read()
		}
		return nil
	}
	ta.AddScreen(&Screen{Name: "Branches", Key: "W", Panels: []*Panel{{Label: "Branches", Body: branches}, details}})
	ta.resize(80, 24)

	// A commit on main moves its tip; its row reads as before.
	tips["main"] = "9f8e7d6"
	ta.Update(readAgainMsg{})
	if text := ta.screenText(); !strings.Contains(text, "[2] 9F8E7D6") || !strings.Contains(text, "tip 9f8e7d6") {
		t.Errorf("read again, the details are not main as it is now:\n%s", text)
	}
	if got := ta.Screen().Focused().Label; got != "Branches" {
		t.Errorf("the focus moved to %q", got)
	}
	if cur, _ := branches.Current(); cur.ID != "main" {
		t.Errorf("the cursor moved to %q", cur.ID)
	}
	// Read again with nothing changed but the age, then with dev's tip
	// moved: the item under the cursor is the same.
	age = "50s"
	ta.Update(readAgainMsg{})
	tips["dev"] = "0a0b0c0"
	ta.Update(readAgainMsg{})
	ta.resize(90, 24)
	if want := []string{"main@a1b2c3d", "main@9f8e7d6"}; !slices.Equal(moves, want) {
		t.Errorf("OnMove ran for %q, want %q", moves, want)
	}
	// Moving runs it as ever, for the row as it is now.
	ta.press("j")
	if want := "dev@0a0b0c0"; moves[len(moves)-1] != want {
		t.Errorf("after j OnMove ran for %q, want %q", moves[len(moves)-1], want)
	}
}

// TestPanel201NoRev: rows with no Rev read again change nothing: OnMove runs
// only when the cursor comes to another row, as before Rev (tdp panel.13).
func TestPanel201NoRev(t *testing.T) {
	ta := &testApp{App: anySize(New("test"))}
	text := "one"
	l := &List{Columns: []Column{{Title: "Name"}}}
	read := func() { l.SetRows([]Row{{ID: "a", Cells: []string{text}}, {ID: "b", Cells: []string{"two"}}}) }
	read()
	moves := 0
	l.OnMove = func(Row) tea.Cmd { moves++; return nil }
	ta.OnMsg = func(msg tea.Msg) tea.Cmd {
		if _, ok := msg.(readAgainMsg); ok {
			read()
		}
		return nil
	}
	ta.AddScreen(&Screen{Name: "List", Key: "W", Panels: []*Panel{{Label: "List", Body: l}, {Label: "Details", Body: &Pager{}}}})
	ta.resize(80, 24)
	text = "one, changed"
	ta.Update(readAgainMsg{})
	if moves != 1 {
		t.Errorf("OnMove ran %d times, want 1: the first time only", moves)
	}
}

// TestPanel201ValuesFollowItem: a value panel's field whose Rev changes with
// the cursor on it runs Values.OnMove again for the same place; the same Rev,
// or another field's changing, runs nothing (tdp panel.13, panel-201).
func TestPanel201ValuesFollowItem(t *testing.T) {
	ta := newTestApp(t)
	profile, layout := "work@1", "1"
	ta.values.Fields[0].Rev = func() string { return profile }
	ta.values.Fields[1].Rev = func() string { return layout }
	ta.resize(80, 24) // the cursor on Name as it is: nothing to follow yet
	var got []string
	ta.values.OnMove = func(f *Field, option int) tea.Cmd {
		got = append(got, fmt.Sprintf("%s/%d", f.Label, option))
		return nil
	}
	ta.press("3", "j") // Layout's first option
	profile = "work@2" // not under the cursor
	ta.resize(80, 24)
	layout = "2"
	ta.resize(80, 24)
	ta.resize(80, 24)
	if want := []string{"Layout/0", "Layout/0"}; !slices.Equal(got, want) {
		t.Errorf("OnMove: %q, want %q", got, want)
	}
	ta.press("j") // Layout's second option: the same Rev, another place
	ta.resize(80, 24)
	if want := []string{"Layout/0", "Layout/0", "Layout/1"}; !slices.Equal(got, want) {
		t.Errorf("OnMove: %q, want %q", got, want)
	}
}
