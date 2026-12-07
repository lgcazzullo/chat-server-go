//go:build smoke && linux

package smoke

import "syscall"

// dieWithParent makes the kernel SIGKILL the server if the test process dies.
func dieWithParent() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
}
