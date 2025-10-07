//go:build darwin

package devices

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

type spUSB struct{ SPUSBDataType []struct{ _name string `json:"_name"`; Items []map[string]any `json:"_items"` } `json:"SPUSBDataType"` }

type spBT struct{ SPBluetoothDataType []struct{ _name string `json:"_name"`; Items []map[string]any `json:"_items"` } `json:"SPBluetoothDataType"` }

type spDisp struct{ SPDisplaysDataType []struct{ _name string `json:"_name"`; Items []map[string]any `json:"_items"` } `json:"SPDisplaysDataType"` }

func listUSB(ctx context.Context) ([]Device, error) {
	cmd := exec.CommandContext(ctx, "system_profiler", "SPUSBDataType", "-json")
	out, err := cmd.Output()
	if err != nil { return []Device{}, nil }
	var sp spUSB
	if err := json.Unmarshal(out, &sp); err != nil { return []Device{}, nil }
	var res []Device
	for _, s := range sp.SPUSBDataType {
		for _, it := range s.Items {
			name, _ := it["_name"].(string)
			vid := toString(it["vendor_id"])
			pid := toString(it["device_id"])
			serial := toString(it["serial_num"])
			res = append(res, Device{Name: name, VendorID: vid, ProductID: pid, Serial: serial})
		}
	}
	return res, nil
}

func listBluetooth(ctx context.Context) ([]Device, error) {
	cmd := exec.CommandContext(ctx, "system_profiler", "SPBluetoothDataType", "-json")
	out, err := cmd.Output()
	if err != nil { return []Device{}, nil }
	var sp spBT
	if err := json.Unmarshal(out, &sp); err != nil { return []Device{}, nil }
	var res []Device
	for _, s := range sp.SPBluetoothDataType {
		for _, it := range s.Items {
			name := toString(it["device_title"]) 
			if name == "" { name = toString(it["_name"]) }
			connected := toString(it["device_connected"])
			addr := toString(it["device_address"])
			res = append(res, Device{Name: name, Address: addr, Status: connected})
		}
	}
	return res, nil
}

func listDisplays(ctx context.Context) ([]Device, error) {
	cmd := exec.CommandContext(ctx, "system_profiler", "SPDisplaysDataType", "-json")
	out, err := cmd.Output()
	if err != nil { return []Device{}, nil }
	var sp spDisp
	if err := json.Unmarshal(out, &sp); err != nil { return []Device{}, nil }
	var res []Device
	for _, s := range sp.SPDisplaysDataType {
		for _, it := range s.Items {
			name := toString(it["_name"]) 
			if name == "" { name = toString(it["spdisplays_display-vendor"])}
			serial := toString(it["spdisplays_display-serial-number"])
			res = append(res, Device{Name: name, Serial: serial})
		}
	}
	return res, nil
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%g", t)
	default:
		return ""
	}
}
