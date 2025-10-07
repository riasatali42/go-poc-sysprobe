//go:build windows

package process

import (
	"os"
)

func killPID(pid int32) error {
	p, err := os.FindProcess(int(pid))
	if err != nil { return err }
	return p.Kill()
}
