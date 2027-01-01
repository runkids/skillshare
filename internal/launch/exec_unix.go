//go:build !windows

package launch

import (
	"fmt"

	"syscall"
)

// Supported reports whether Exec can start an Agent on this system.
const Supported = true

// Exec replaces this process with the Agent, so the terminal, signals and exit code are its
// own. It returns only when the Agent could not be started.
func (p *Plan) Exec(environ []string) error {
	return fmt.Errorf("cannot start %s: %w", p.Path, syscall.Exec(p.Path, p.Args, p.Env.Apply(environ)))
}
