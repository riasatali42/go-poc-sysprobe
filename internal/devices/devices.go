package devices

import "context"

type Device struct {
	Name       string `json:"name,omitempty"`
	VendorID   string `json:"vendorId,omitempty"`
	ProductID  string `json:"productId,omitempty"`
	Serial     string `json:"serial,omitempty"`
	Address    string `json:"address,omitempty"`
	Status     string `json:"status,omitempty"`
	Extra      string `json:"extra,omitempty"`
}

func ListUSB(ctx context.Context) ([]Device, error) { return listUSB(ctx) }
func ListBluetooth(ctx context.Context) ([]Device, error) { return listBluetooth(ctx) }
func ListDisplays(ctx context.Context) ([]Device, error) { return listDisplays(ctx) }
