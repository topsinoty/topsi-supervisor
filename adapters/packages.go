package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	displaymanager "github.com/topsinoty/topsi-supervisor/bindings/display-manager"
	"github.com/topsinoty/topsi-supervisor/bindings/packages"
	"github.com/topsinoty/topsi-supervisor/core"
)

type Packages struct{}

func (Packages) Install(address string) (string, error) {
	return wire.ID(packages.Install(address))
}

func (Packages) Allow(module string) error {
	return wire.Ended(packages.Allow(types.ID(module)))
}

func (Packages) Resume(after string) (core.Resumed, error) {
	given := cm.Some(types.ID(after))

	if after == "" {
		given = cm.None[types.ID]()
	}

	resumed, err := wire.Take(packages.Resume(given))
	name := resumed.Name.Some()

	if err != nil || name == nil {
		return core.Resumed{}, err
	}

	return core.Resumed{Module: string(*name), Failure: unready(resumed)}, nil
}

func unready(resumed packages.ResumeOutput) error {
	if reason := resumed.Reason.Some(); reason != nil {
		return values.Reason(*reason)
	}

	if outcome := resumed.Outcome.Some(); outcome != nil {
		return values.Ending(*outcome)
	}

	return nil
}

type Desktop struct{}

func (Desktop) OpenDesktop() error {
	return wire.Ended(displaymanager.OpenDesktop())
}
