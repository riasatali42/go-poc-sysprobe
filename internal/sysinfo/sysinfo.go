package sysinfo

import "context"

type InfoResult struct {
	Hostname     string `json:"hostname"`
	Manufacturer string `json:"manufacturer,omitempty"`
	Model        string `json:"model,omitempty"`
	SerialNumber string `json:"serialNumber,omitempty"`
	UUID         string `json:"uuid,omitempty"`
}

func Info(ctx context.Context) (InfoResult, error) { return infoPlatform(ctx) }
