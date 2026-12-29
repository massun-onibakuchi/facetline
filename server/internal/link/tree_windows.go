package link

import (
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

// tree is a program with all it has started: a job object, which ends them when it is closed.
type tree struct{ job windows.Handle }

func (*tree) prepare(*exec.Cmd) {}

func (t *tree) started(command *exec.Cmd) (err error) {
	if t.job, err = windows.CreateJobObject(nil, nil); err != nil {
		return err
	}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE},
	}
	defer func() {
		if err != nil {
			windows.CloseHandle(t.job)
		}
	}()
	if _, err = windows.SetInformationJobObject(t.job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return err
	}
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(command.Process.Pid))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(process)
	return windows.AssignProcessToJobObject(t.job, process)
}

func (t *tree) kill(*exec.Cmd) { windows.TerminateJobObject(t.job, 1) }

func (t *tree) ended(*exec.Cmd) { windows.CloseHandle(t.job) }
