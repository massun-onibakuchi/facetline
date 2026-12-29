//go:build unix

package link

import (
	"os/exec"
	"syscall"
)

// tree is a program with all it has started: a process group.
type tree struct{}

func (tree) prepare(command *exec.Cmd) { command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func (tree) started(*exec.Cmd) error { return nil }

func (tree) kill(command *exec.Cmd) { syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }

func (tree) ended() {}
