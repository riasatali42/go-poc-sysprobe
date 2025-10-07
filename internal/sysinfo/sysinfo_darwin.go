package sysinfo

import (
	"context"
	"os"
	"os/exec"
	"strings"
)

func infoPlatform(ctx context.Context) (InfoResult, error) {
	var r InfoResult
	r.Hostname, _ = os.Hostname()
	modelOut, _ := exec.CommandContext(ctx, "sysctl", "-n", "hw.model").Output()
	r.Manufacturer = "Apple"
	r.Model = strings.TrimSpace(string(modelOut))
	ioregOut, _ := exec.CommandContext(ctx, "ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
	for _, line := range strings.Split(string(ioregOut), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "IOPlatformSerialNumber") {
			parts := strings.Split(line, "\"")
			if len(parts) >= 2 { r.SerialNumber = parts[len(parts)-2] }
		}
		if strings.Contains(line, "IOPlatformUUID") {
			parts := strings.Split(line, "\"")
			if len(parts) >= 2 { r.UUID = parts[len(parts)-2] }
		}
	}
	return r, nil
}
