package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-supervisor/modules/bindings/process"
	"github.com/topsinoty/topsi-supervisor/src/core"
)

type Processes struct{}

func (Processes) Caller() (core.Caller, error) {
	origin, err := wire.Take(process.Origin())

	return core.Caller{
		Process: string(origin.Process),
		Module:  string(origin.Module),
		Tick:    uint64(origin.Tick),
		Roles:   wire.Names(origin.Roles),
	}, err
}

func (Processes) State(target string) (core.State, error) {
	state, err := wire.Take(process.Inspect(types.ID(target)))

	return core.State(state), err
}

func (Processes) Suspend(target string) error {
	return wire.Ended(process.Suspend(types.ID(target)))
}

func (Processes) Kill(target string) error {
	return wire.Ended(process.Kill(types.ProcessID(target)))
}

func (Processes) ConfirmEnd(target string) (core.End, error) {
	waited, err := wire.Take(process.Wait(types.ProcessID(target)))

	return core.End(waited.End), err
}

func (Processes) Spawn(module string) (string, error) {
	spawned, err := wire.Take(process.Spawn(types.Arguments{}, types.ID(module)))

	return string(spawned.Process), err
}

func (Processes) Run(module string, arguments []string) (core.Ran, error) {
	spawned, err := wire.Take(process.Spawn(types.Arguments(cm.ToList(arguments)), types.ID(module)))

	if err != nil {
		return core.Ran{}, err
	}

	waited, err := wire.Take(process.Wait(spawned.Process))
	code, text := waited.Code.Some(), waited.Text.Some()

	if err != nil || code == nil || text == nil {
		return core.Ran{Code: -1, Text: waited.End.String()}, err
	}

	return core.Ran{Code: *code, Text: *text}, nil
}
