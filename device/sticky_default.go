//go:build !linux

package device

import (
	"github.com/BARGHEST-ngo/amnezia-wireguard-go/conn"
	"github.com/BARGHEST-ngo/amnezia-wireguard-go/rwcancel"
)

func (device *Device) startRouteListener(_ conn.Bind) (*rwcancel.RWCancel, error) {
	return nil, nil
}
