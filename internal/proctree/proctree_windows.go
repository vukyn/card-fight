//go:build windows

package proctree

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

// sysTree holds the Job Object the child was assigned to; 0 when that failed, and
// Kill then ends the direct child only.
type sysTree struct{ job windows.Handle }

func prepare(*exec.Cmd) {}

// attach puts the started child in a new Job Object that kills every process in it
// when terminated or when its last handle closes. Descendants the child creates join
// the job. A grandchild spawned in the instant before assignment is not covered.
func attach(cmd *exec.Cmd) sysTree {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		log.Printf("proctree: create job object: %v", err)
		return sysTree{}
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		log.Printf("proctree: configure job object: %v", err)
		windows.CloseHandle(job)
		return sysTree{}
	}
	proc, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err != nil {
		log.Printf("proctree: open process %d: %v", cmd.Process.Pid, err)
		windows.CloseHandle(job)
		return sysTree{}
	}
	defer windows.CloseHandle(proc)
	if err := windows.AssignProcessToJobObject(job, proc); err != nil {
		log.Printf("proctree: assign process %d to job: %v", cmd.Process.Pid, err)
		windows.CloseHandle(job)
		return sysTree{}
	}
	return sysTree{job: job}
}

func (t sysTree) kill(cmd *exec.Cmd) error {
	if t.job != 0 {
		if err := windows.TerminateJobObject(t.job, 1); err == nil {
			return nil
		}
	}
	if cmd.Process == nil {
		return nil
	}
	if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	return nil
}

func (t sysTree) close() {
	if t.job != 0 {
		windows.CloseHandle(t.job) // KILL_ON_JOB_CLOSE ends anything still in the job
	}
}
