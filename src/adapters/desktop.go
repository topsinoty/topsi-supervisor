package adapters

import (
	"github.com/topsinoty/topsi-lib/go/wire"
	displaymanager "github.com/topsinoty/topsi-supervisor/src/bindings/display-manager"
)

type Desktop struct{}

func (Desktop) OpenDesktop() error {
	return wire.Ended(displaymanager.OpenDesktop())
}
