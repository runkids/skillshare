package launch

import "errors"

// Supported reports whether Exec can start an Agent on this system.
const Supported = false

// Exec is not supported on Windows, which cannot replace a process.
func (p *Plan) Exec([]string) error {
	return errors.New("skillshare run cannot start Agents on Windows yet; 'skillshare target list --json' shows the variables an account needs")
}
