//go:build smoke && !linux

package smoke

import "syscall"

// dieWithParent has no portable equivalent outside Linux: there, only the
// test's cleanup stops the server.
func dieWithParent() *syscall.SysProcAttr { return nil }
