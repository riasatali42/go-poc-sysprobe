//go:build windows

package sysinfo

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
)

type cs struct{ Manufacturer, Model, Name string }

type bios struct{ SerialNumber string }

type prod struct{ UUID string }

func infoPlatform(ctx context.Context) (InfoResult, error) {
	var r InfoResult
	// hostname
	r.Hostname, _ = os.Hostname()
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
		`$cs=Get-CimInstance Win32_ComputerSystem; $bios=Get-CimInstance Win32_BIOS; $prod=Get-CimInstance Win32_ComputerSystemProduct; 
[pscustomobject]@{ Manufacturer=$cs.Manufacturer; Model=$cs.Model; SerialNumber=$bios.SerialNumber; UUID=$prod.UUID } | ConvertTo-Json`)
	out, err := cmd.Output()
	if err == nil {
		_ = json.Unmarshal(out, &r)
		r.Hostname, _ = os.Hostname()
	}
	return r, nil
}
