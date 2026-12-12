# bubbletea v1.3.10, without the startup background query

This is `github.com/charmbracelet/bubbletea` v1.3.10, unchanged except that
`tea_init.go` is removed. That file's `init()` asks the terminal for its
background colour before `main()` runs, and termenv waits up to five seconds
for an answer. A terminal that never answers (for example one a script opens
without a display) delayed every command by five seconds, whatever
`SKILLSHARE_THEME` or `NO_COLOR` said (runkids/skillshare#1321).

skillshare asks the terminal itself in `internal/theme`, with a short timeout,
and tells lipgloss the result before any Bubble Tea program starts.

`go.mod` at the repository root points the module here with a `replace`
directive. To move to a newer v1 release, copy that release's non-test `.go`
files, `go.mod`, `go.sum` and `LICENSE` here, delete `tea_init.go` again, and
update the version in this file and in the root `go.mod`. Upstream removes the
query in v2.
