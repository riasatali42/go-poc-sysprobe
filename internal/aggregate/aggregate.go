package aggregate

import (
	"context"

	"sysprobe/internal/process"
	"sysprobe/internal/virt"
	"sysprobe/internal/sysinfo"
	"sysprobe/internal/devices"
	"sysprobe/internal/network"
)

type Dump struct {
	Processes []process.Proc   `json:"processes"`
	Virt      virt.Result      `json:"virtualization"`
	Sys       sysinfo.InfoResult `json:"system"`
	USB       []devices.Device `json:"usb"`
	Bluetooth []devices.Device `json:"bluetooth"`
	Displays  []devices.Device `json:"displays"`
	Adapters  []network.Adapter `json:"networkAdapters"`
}

func CollectAll(ctx context.Context) (Dump, error) {
	var d Dump
	var err error

	if d.Processes, err = process.List(ctx); err != nil { d.Processes = nil }
	if d.Virt, err = virt.Detect(ctx); err != nil { d.Virt = virt.Result{} }
	if d.Sys, err = sysinfo.Info(ctx); err != nil { d.Sys = sysinfo.InfoResult{} }
	if d.USB, err = devices.ListUSB(ctx); err != nil { d.USB = nil }
	if d.Bluetooth, err = devices.ListBluetooth(ctx); err != nil { d.Bluetooth = nil }
	if d.Displays, err = devices.ListDisplays(ctx); err != nil { d.Displays = nil }
	if d.Adapters, err = network.Adapters(ctx); err != nil { d.Adapters = nil }
	return d, nil
}
