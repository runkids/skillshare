//go:build !windows

package utils

import (
	"errors"
	"fmt"
	"syscall"
)

// platformIsJunction returns false: junctions exist only on Windows.
func platformIsJunction(string) bool { return false }

// CreateJunction cannot recreate a Windows junction on another platform.
func CreateJunction(linkPath, sourcePath string) error {
	return fmt.Errorf("cannot restore Windows junction %s to %s on this platform", linkPath, sourcePath)
}

// isLinkLoop reports a link that leads to itself.
func isLinkLoop(err error) bool {
	return errors.Is(err, syscall.ELOOP)
}
