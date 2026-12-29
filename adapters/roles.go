package adapters

import (
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-supervisor/bindings/loader"
)

type Roles struct{}

func (Roles) Server(role values.Contract) (string, error) {
	instance, err := wire.Take(loader.Require(wire.ToContract(role)))

	if err != nil {
		return "", err
	}

	return wire.ID(loader.Locate(instance))
}

func (Roles) Start(role values.Contract) (string, error) {
	return wire.ID(loader.Require(wire.ToContract(role)))
}
