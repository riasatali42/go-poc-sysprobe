//go:build darwin

package virt

import (
	"context"
	"os/exec"
	"strings"
)

type spVirt struct { IsVirtualized bool `json:"isVirtualized"`; Hypervisor string `json:"hypervisor"`; Evidences []string `json:"evidences"` }

func detectPlatform(ctx context.Context) (Result, error) {
	var r Result
	modelOut, _ := exec.CommandContext(ctx, "sysctl", "-n", "hw.model").Output()
	model := strings.TrimSpace(string(modelOut))
	spOut, _ := exec.CommandContext(ctx, "system_profiler", "SPHardwareDataType", "-json").Output()
	// simple heuristics
	checks := []string{"virtualbox", "vmware", "parallels", "qemu", "kvm"}
	lowModel := strings.ToLower(model)
	for _, c := range checks {
		if strings.Contains(lowModel, c) {
			r.IsVirtualized = true
			r.Hypervisor = strings.Title(c)
			r.Evidences = append(r.Evidences, model)
			return r, nil
		}
	}
	lowSp := strings.ToLower(string(spOut))
	for _, c := range checks {
		if strings.Contains(lowSp, c) {
			r.IsVirtualized = true
			r.Hypervisor = strings.Title(c)
			r.Evidences = append(r.Evidences, "system_profiler match: "+c)
			return r, nil
		}
	}
	return r, nil
}
