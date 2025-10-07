package virt

import "context"

type Result struct {
	IsVirtualized bool     `json:"isVirtualized"`
	Hypervisor    string   `json:"hypervisor,omitempty"`
	Evidences     []string `json:"evidences,omitempty"`
}

func Detect(ctx context.Context) (Result, error) {
	return detectPlatform(ctx)
}
