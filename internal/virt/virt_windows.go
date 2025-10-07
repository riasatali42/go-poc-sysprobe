//go:build windows

package virt

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
)

type psCim struct { Manufacturer string `json:"Manufacturer"`; Model string `json:"Model"` }

type psBios struct { SMBIOSBIOSVersion string `json:"SMBIOSBIOSVersion"`; SerialNumber string `json:"SerialNumber"`; Version string `json:"Version"` }

func detectPlatform(ctx context.Context) (Result, error) {
	var r Result
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
		`$cs = Get-CimInstance Win32_ComputerSystem; $bios = Get-CimInstance Win32_BIOS; $prod = Get-CimInstance Win32_ComputerSystemProduct; 
$h=@(); $e=@();
if ($cs.Manufacturer -match 'Microsoft|VMware|innotek|VirtualBox|QEMU|Xen|Parallels') { $h+='match-manufacturer'; $e+=$cs.Manufacturer }
if ($cs.Model -match 'Virtual|VMware|VirtualBox|KVM|Hyper-V|Parallels') { $h+='match-model'; $e+=$cs.Model }
if ($prod.Vendor -match 'VMware|VirtualBox|QEMU|Xen|Parallels|Microsoft') { $h+='match-vendor'; $e+=$prod.Vendor }
$hv=$null; if ($cs.Model -match 'VirtualBox') { $hv='VirtualBox' } elseif ($cs.Model -match 'VMware') { $hv='VMware' } elseif ($cs.Model -match 'KVM|QEMU') { $hv='KVM' } elseif ($cs.Model -match 'Hyper-V') { $hv='Hyper-V' } elseif ($cs.Model -match 'Parallels') { $hv='Parallels' }
[pscustomobject]@{ isVirtualized = ($h.Count -gt 0); hypervisor=$hv; evidences=$e }
| ConvertTo-Json -Depth 4`)
	out, err := cmd.Output()
	if err != nil { return r, nil }
	// tolerate non-JSON on older systems
	dec := json.NewDecoder(strings.NewReader(string(out)))
	_ = dec.Decode(&r)
	return r, nil
}
