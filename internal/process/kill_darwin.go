//go:build darwin

package process

import (
	"syscall"
	"time"

	ps "github.com/shirou/gopsutil/v4/process"
)

func killPID(pid int32) error {
	p, err := ps.NewProcess(pid)
	if err != nil { return err }
	_ = p.SendSignal(syscall.SIGTERM)
	time.Sleep(200 * time.Millisecond)
	return p.Kill()
}
