//go:build !linux

package operator

import "syscall"

// sysProcAttr gives the operator its own process group. Only Linux can kill a child when its
// parent dies; elsewhere a killed tool can leave the operator running until it exits.
func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}
