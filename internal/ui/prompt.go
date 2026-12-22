package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"skillshare/internal/theme"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/cellbuf"
	"golang.org/x/term"
)

// ErrCancelled is returned when the user leaves a prompt with esc or ctrl+c.
var ErrCancelled = errors.New("cancelled")

// promptVisibleRows is how many options a list shows before it scrolls.
const promptVisibleRows = 9

// answerLabelWidth aligns the values of collapsed answers.
const answerLabelWidth = 8

// Option is one choice in Select or MultiSelect.
type Option struct {
	Label string
	Value string
	// Name is how a long list's "selected" line names the option.
	Name string
}

// Select asks for one option and returns its value. The prompt runs inline
// and erases itself when answered; call Answered to leave a summary line.
// A list longer than the visible rows can be narrowed with /.
func Select(title string, options []Option, selected string) (string, error) {
	value := selected
	field := huh.NewSelect[string]().
		Title(promptTitle(title)).
		Options(huhOptions(options, nil)...).
		Value(&value)
	long := len(options) > promptVisibleRows
	if long {
		field = field.Height(promptVisibleRows + 1)
	}
	err := runPrompt(field, long)
	return value, err
}

// MultiSelect asks for any number of options and returns the chosen values
// in option order. Values in selected start checked. Like Select, a list
// longer than the visible rows can be narrowed with /.
func MultiSelect(title string, options []Option, selected []string) ([]string, error) {
	return MultiSelectNote(title, "", options, selected)
}

// MultiSelectNote is MultiSelect with a dim note under the question,
// wrapped to the terminal width and kept while the list is filtered.
func MultiSelectNote(title, note string, options []Option, selected []string) ([]string, error) {
	checked := map[string]bool{}
	for _, v := range selected {
		checked[v] = true
	}
	var values []string
	field := huh.NewMultiSelect[string]().
		Title(promptTitle(title)).
		Options(huhOptions(options, checked)...).
		Value(&values)
	noteRows := 0
	if note != "" {
		field = field.Description(note)
		noteRows = noteHeight(note)
	}
	long := len(options) > promptVisibleRows
	field = field.Filterable(long)
	if long {
		field = field.Height(promptVisibleRows + 1 + noteRows)
	}
	var names map[string]string
	if long {
		names = map[string]string{}
		for _, o := range options {
			if o.Name != "" {
				names[o.Value] = o.Name
			}
		}
	}
	err := runFormNamed(field, long, names, os.Stdin, os.Stdout)
	return values, err
}

// noteHeight is how many rows a note takes once wrapped to the terminal, so
// the list keeps its visible rows under it.
func noteHeight(note string) int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return 1
	}
	// The same wrap huh draws the description with.
	return strings.Count(cellbuf.Wrap(note, width, ",.-; "), "\n") + 1
}

// Confirm asks a yes/no question; def is the answer Enter gives. Without a
// terminal it reads one line instead, so piped answers such as
// `echo y | skillshare uninstall x` keep working.
func Confirm(title string, def bool) (bool, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return lineConfirm(title, def, os.Stdin, os.Stdout), nil
	}
	value := def
	field := huh.NewConfirm().
		Title(promptTitle(title)).
		Affirmative("Yes").
		Negative("No").
		Inline(true).
		Value(&value)
	err := runPrompt(field, false)
	return value, err
}

// ConfirmAction is Confirm for a question that guards one action: esc
// answers no instead of returning ErrCancelled.
func ConfirmAction(title string, def bool) (bool, error) {
	ok, err := Confirm(title, def)
	if errors.Is(err, ErrCancelled) {
		return false, nil
	}
	return ok, err
}

// Cancelled reports a declined confirmation, e.g. Cancelled("removed").
func Cancelled(nothingWas string) {
	fmt.Println(theme.Dim().Render("Cancelled. Nothing was " + nothingWas + "."))
}

// lineConfirm asks a yes/no question as plain text: y/yes or n/no, and
// anything else, including end of input, takes def.
func lineConfirm(title string, def bool, in io.Reader, out io.Writer) bool {
	hint := "[y/N]"
	if def {
		hint = "[Y/n]"
	}
	fmt.Fprintf(out, "%s %s ", promptTitle(title), theme.Dim().Render(hint))
	answer := strings.ToLower(strings.TrimSpace(readLine(in)))
	fmt.Fprintln(out)
	switch answer {
	case "y", "yes":
		return true
	case "n", "no":
		return false
	}
	return def
}

// readLine reads up to the next newline one byte at a time, so it never
// takes input meant for a later question.
func readLine(in io.Reader) string {
	var line []byte
	b := make([]byte, 1)
	for {
		n, err := in.Read(b)
		if n == 1 {
			if b[0] == '\n' {
				break
			}
			line = append(line, b[0])
		}
		if err != nil {
			break
		}
	}
	return string(line)
}

// Input asks for one line of text. placeholder is shown while it is empty.
func Input(title, placeholder, value string) (string, error) {
	return InputValid(title, placeholder, value, func(string) error { return nil })
}

// InputValid is Input that only accepts an answer check passes; otherwise
// the error shows under the question and it stays open.
func InputValid(title, placeholder, value string, check func(string) error) (string, error) {
	err := runPrompt(inputField(title, placeholder, &value, check), false)
	return value, err
}

func inputField(title, placeholder string, value *string, check func(string) error) *huh.Input {
	return huh.NewInput().
		Title(promptTitle(title)).
		Prompt("› ").
		Placeholder(placeholder).
		Validate(check).
		Value(value)
}

// Text asks for text that may span lines, such as pasted JSON: enter
// submits and alt+enter starts a new line. The box grows with value, from 3
// to 10 lines.
func Text(title, value string) (string, error) {
	err := runPrompt(textField(title, &value), false)
	return value, err
}

func textField(title string, value *string) *huh.Text {
	lines := min(max(strings.Count(*value, "\n")+1, 3), 10)
	return huh.NewText().
		Title(promptTitle(title)).
		Lines(lines).
		CharLimit(1 << 20).
		ExternalEditor(false).
		Value(value)
}

// Answered prints the one-line record an answered prompt collapses into.
func Answered(label, value string) {
	fmt.Printf("%s %-*s %s\n", theme.Success().Render("✓"), answerLabelWidth, label, value)
}

func runPrompt(field huh.Field, filterable bool) error {
	return runForm(field, filterable, os.Stdin, os.Stdout)
}

// runForm runs the form itself instead of huh's Run, which cancels through
// tea.Interrupt: Bubble Tea treats that as a kill and skips the final empty
// frame, leaving the question on screen after esc.
func runForm(field huh.Field, filterable bool, in io.Reader, out io.Writer) error {
	return runFormNamed(field, filterable, nil, in, out)
}

// runFormNamed is runForm for a long multi-select: a line under the list
// names what is checked, using names, since rows scroll or filter away.
func runFormNamed(field huh.Field, filterable bool, names map[string]string, in io.Reader, out io.Writer) error {
	keys := huh.NewDefaultKeyMap()
	keys.Quit = key.NewBinding(key.WithKeys("ctrl+c"))
	keys.Select.Filter.SetEnabled(filterable)
	form := huh.NewForm(huh.NewGroup(field)).
		WithTheme(promptTheme()).
		WithKeyMap(keys).
		WithShowHelp(false)
	form.SubmitCmd = tea.Quit
	form.CancelCmd = tea.Quit
	m := &promptModel{form: form, field: field, hint: promptHint(field, filterable), names: names}
	if _, err := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(out)).Run(); err != nil {
		if errors.Is(err, tea.ErrInterrupted) {
			return ErrCancelled
		}
		return err
	}
	if m.cancelled || form.State == huh.StateAborted {
		return ErrCancelled
	}
	return nil
}

// promptModel decides what esc means. huh's form quits on its Quit key
// before the field sees it, so binding esc there would cancel the question
// while the user only meant to leave the filter.
type promptModel struct {
	form      *huh.Form
	field     huh.Field
	cancelled bool
	hint      string
	// names turns on the selected line; nil leaves it out.
	names map[string]string
	width int
}

// filtering asks the field itself: enter with no match keeps huh's Select
// in the filter, which key presses alone cannot tell.
func (m *promptModel) filtering() bool {
	f, ok := m.field.(interface{ GetFiltering() bool })
	return ok && f.GetFiltering()
}

func (m *promptModel) Init() tea.Cmd { return m.form.Init() }

func (m *promptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = size.Width
	}
	if k, ok := msg.(tea.KeyMsg); ok && k.String() == "esc" && !m.filtering() {
		m.cancelled = true
		return m, tea.Quit
	}
	if k, ok := msg.(tea.KeyMsg); ok && k.Type == tea.KeySpace && m.filtering() {
		if field, ok := m.field.(*huh.MultiSelect[string]); ok {
			return m, m.toggleWhileFiltering(field)
		}
	}
	form, cmd := m.form.Update(msg)
	m.form = form.(*huh.Form)
	return m, cmd
}

// toggleWhileFiltering checks the highlighted row and stays in the filter.
// huh would type the space into the filter instead, and toggles only once
// the filter is closed, so close it, toggle, and open it again.
func (m *promptModel) toggleWhileFiltering(field *huh.MultiSelect[string]) tea.Cmd {
	if _, ok := field.Hovered(); !ok {
		return nil
	}
	var cmds []tea.Cmd
	for _, k := range []tea.KeyMsg{
		{Type: tea.KeyEsc},
		{Type: tea.KeySpace, Runes: []rune{' '}},
		{Type: tea.KeyRunes, Runes: []rune{'/'}},
	} {
		form, cmd := m.form.Update(k)
		m.form = form.(*huh.Form)
		cmds = append(cmds, cmd)
	}
	return tea.Batch(cmds...)
}

// View draws nothing once answered or cancelled, so the question is erased.
func (m *promptModel) View() string {
	if m.cancelled || m.form.State != huh.StateNormal {
		return ""
	}
	view := m.form.View()
	if m.names != nil {
		values, _ := m.field.GetValue().([]string)
		view += "\n" + selectedLine(values, m.names, m.width)
	}
	if m.hint == "" {
		return view
	}
	return view + "\n\n" + m.hint
}

// selectedLine counts the checked options and names as many as fit in width,
// counting the rest. Options without a name leave only the count.
func selectedLine(values []string, names map[string]string, width int) string {
	if len(values) == 0 {
		return "  " + theme.Dim().Render("none selected")
	}
	head := "  " + theme.Primary().Render(fmt.Sprintf("%d selected", len(values))) + theme.Dim().Render(" · ")
	list := make([]string, len(values))
	for i, v := range values {
		name, ok := names[v]
		if !ok {
			return "  " + theme.Primary().Render(fmt.Sprintf("%d selected", len(values)))
		}
		list[i] = name
	}
	for shown := len(list); shown > 0; shown-- {
		line := head + strings.Join(list[:shown], ", ")
		if shown < len(list) {
			line += theme.Dim().Render(fmt.Sprintf(", +%d more", len(list)-shown))
		}
		if width <= 0 || ansi.StringWidth(line) <= width {
			return line
		}
	}
	return head + theme.Dim().Render(fmt.Sprintf("+%d more", len(list)))
}

// promptHint is the key line under a question, in the same words the
// full-screen TUIs use. A yes/no question has none: its Yes and No buttons
// already say what to press.
func promptHint(field huh.Field, filterable bool) string {
	var pairs [][2]string
	switch field.(type) {
	case *huh.Select[string]:
		pairs = [][2]string{{"↑↓", "move"}, {"enter", "choose"}}
	case *huh.MultiSelect[string]:
		pairs = [][2]string{{"↑↓", "move"}, {"space", "toggle"}, {"ctrl+a", "all"}, {"enter", "confirm"}}
	case *huh.Confirm:
		return ""
	case *huh.Text:
		pairs = [][2]string{{"enter", "confirm"}, {"alt+enter", "new line"}}
	default:
		pairs = [][2]string{{"enter", "confirm"}}
	}
	if filterable {
		pairs = append(pairs, [2]string{"/", "filter"})
	}
	pairs = append(pairs, [2]string{"esc", "cancel"})
	parts := make([]string, len(pairs))
	for i, p := range pairs {
		parts[i] = theme.Primary().Render(p[0]) + " " + theme.Dim().Render(p[1])
	}
	return "  " + strings.Join(parts, theme.Dim().Render(" · "))
}

// focusedButton fills the chosen Yes/No button with the accent color.
func focusedButton(button, accent lipgloss.Style) lipgloss.Style {
	t := theme.Get()
	if t.NoColor {
		return button.Reverse(true)
	}
	text := lipgloss.Color("0")
	if t.Mode == theme.ModeLight {
		text = lipgloss.Color("15")
	}
	return button.Background(accent.GetForeground()).Foreground(text).Bold(true)
}

// promptTitle marks a question with an accent "?", matching the "›" cursor.
func promptTitle(title string) string {
	return theme.Accent().Render("?") + " " + theme.Primary().Render(title)
}

func huhOptions(options []Option, checked map[string]bool) []huh.Option[string] {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width = 0
	}
	out := make([]huh.Option[string], len(options))
	for i, o := range options {
		out[i] = huh.NewOption(fitOptionLabel(o.Label, width), o.Value).Selected(checked[o.Value])
	}
	return out
}

// fitOptionLabel keeps an option on one row: a long description would wrap
// over several lines and push the rest of the list off the screen. It is
// cut to the terminal width less the cursor and checkbox; width 0 means
// unknown and only joins lines.
func fitOptionLabel(label string, width int) string {
	label = strings.Join(strings.Fields(label), " ")
	if width <= 0 {
		return label
	}
	return ansi.Truncate(label, max(width-optionPrefixWidth, 10), "…")
}

// optionPrefixWidth is "› " and "○ " before each option.
const optionPrefixWidth = 4

// promptTheme maps the skillshare palette onto huh's styles: no side bar,
// "›" cursor, ◉/○ checkboxes, accent-colored focus.
func promptTheme() *huh.Theme {
	t := huh.ThemeBase()
	primary, accent := theme.Primary(), theme.Accent()
	success, dim := theme.Success(), theme.Dim()

	f := &t.Focused
	f.Base = lipgloss.NewStyle()
	f.Card = f.Base
	f.Title = lipgloss.NewStyle()
	f.Description = dim
	f.ErrorIndicator = theme.Danger().SetString(" *")
	f.ErrorMessage = theme.Danger()
	f.SelectSelector = accent.SetString("› ")
	f.Option = primary
	f.SelectedOption = success
	f.MultiSelectSelector = accent.SetString("› ")
	f.SelectedPrefix = success.SetString("◉ ")
	f.UnselectedPrefix = dim.SetString("○ ")
	f.UnselectedOption = primary
	f.NextIndicator = dim.MarginLeft(1).SetString("›")
	f.PrevIndicator = dim.MarginRight(1).SetString("‹")
	button := lipgloss.NewStyle().Padding(0, 2).MarginLeft(1)
	f.FocusedButton = focusedButton(button, accent)
	f.BlurredButton = button.Inherit(dim)
	f.TextInput.Cursor = accent
	f.TextInput.Placeholder = dim
	f.TextInput.Prompt = accent
	f.TextInput.Text = primary

	t.Blurred = t.Focused
	t.Help.ShortKey = dim
	t.Help.ShortDesc = dim
	t.Help.ShortSeparator = dim
	return t
}
