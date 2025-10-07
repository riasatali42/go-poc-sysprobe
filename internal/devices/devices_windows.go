//go:build windows

package devices

import (
	"context"
	"encoding/json"
	"strings"
	"os/exec"
)

type winUSB struct{
	Name string `json:"Name"`
	HardwareID []string `json:"HardwareID"`
	Status string `json:"Status"`
}

type winBT struct{ Name string `json:"Name"`; Status string `json:"Status"`; InstanceId string `json:"InstanceId"` }

type winMon struct{ Name string `json:"Name"`; PNPDeviceID string `json:"PNPDeviceID"` }

func listUSB(ctx context.Context) ([]Device, error) {
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
		`Get-CimInstance Win32_PnPEntity | Where-Object { $_.PNPClass -eq 'USB' } | Select-Object Name,HardwareID,Status | ConvertTo-Json -Depth 4`)
	out, err := cmd.Output()
	if err != nil { return []Device{}, nil }
	var arr []winUSB
	if err := json.Unmarshal(out, &arr); err != nil {
		// try single object
		var one winUSB
		if e2 := json.Unmarshal(out, &one); e2 == nil { arr = []winUSB{one} }
	}
	var res []Device
	for _, u := range arr {
		vid, pid := parseVIDPID(u.HardwareID)
		res = append(res, Device{ Name: u.Name, VendorID: vid, ProductID: pid, Status: u.Status })
	}
	return res, nil
}

func parseVIDPID(hids []string) (string,string) {
	var vid, pid string
	for _, h := range hids {
		lh := strings.ToLower(h)
		if strings.Contains(lh, "vid_") {
			if i := strings.Index(lh, "vid_"); i >=0 && i+8 <= len(lh) { vid = lh[i+4:i+8] }
		}
		if strings.Contains(lh, "pid_") {
			if i := strings.Index(lh, "pid_"); i >=0 && i+8 <= len(lh) { pid = lh[i+4:i+8] }
		}
	}
	return vid, pid
}

func listBluetooth(ctx context.Context) ([]Device, error) {
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
		`Get-PnpDevice -Class Bluetooth | Select-Object Name,Status,InstanceId | ConvertTo-Json`)
	out, err := cmd.Output()
	if err != nil { return []Device{}, nil }
	var arr []winBT
	if err := json.Unmarshal(out, &arr); err != nil {
		var one winBT
		if e2 := json.Unmarshal(out, &one); e2 == nil { arr = []winBT{one} }
	}
	res := make([]Device, 0, len(arr))
	for _, b := range arr { res = append(res, Device{Name: b.Name, Status: b.Status, Extra: b.InstanceId}) }
	return res, nil
}

func listDisplays(ctx context.Context) ([]Device, error) {
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
		`Get-CimInstance Win32_DesktopMonitor | Select-Object Name,PNPDeviceID | ConvertTo-Json`)
	out, err := cmd.Output()
	if err != nil { return []Device{}, nil }
	var arr []winMon
	if err := json.Unmarshal(out, &arr); err != nil {
		var one winMon
		if e2 := json.Unmarshal(out, &one); e2 == nil { arr = []winMon{one} }
	}
	res := make([]Device, 0, len(arr))
	for _, m := range arr { res = append(res, Device{Name: m.Name, Extra: m.PNPDeviceID}) }
	return res, nil
}
