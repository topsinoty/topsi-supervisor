package adapters

import (
	"errors"

	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-supervisor/modules/bindings/program"
	provided "github.com/topsinoty/topsi-supervisor/modules/bindings/supervisor"
	"github.com/topsinoty/topsi-supervisor/src/core"
)

func Export(supervisor *core.Supervisor) {
	provided.Exports.Watch = wire.Serve3(
		func(interval types.Amount, target types.ProcessID, role cm.Option[types.Contract]) wire.Named[types.ID] {
			return wire.Identified[types.ID](
				supervisor.Watch(string(target), uint64(interval), servedRole(role)),
			)
		},
	)

	provided.Exports.Progress = wire.Serve1(func(id types.ID) wire.Unit {
		return wire.Done(supervisor.Progress(string(id)))
	})

	provided.Exports.Unwatch = wire.Serve1(func(id types.ID) wire.Unit {
		return wire.Done(supervisor.Unwatch(string(id)))
	})

	provided.Exports.Investigate = wire.Serve0(func() wire.Unit {
		return wire.Done(supervisor.Investigate())
	})

	program.Exports.Run = wire.Serve1(func(arguments program.Arguments) exited {
		return exit(supervisor.Run(arguments.Slice()))
	})
}

type exited = cm.Result[program.RunOutputShape, program.RunOutput, types.Error]

func exit(err error) exited {
	output := program.RunOutput{Code: wire.Success}

	if err != nil {
		output = program.RunOutput{Code: wire.Refused, Text: err.Error()}
	}

	if _, misused := errors.AsType[core.Misuse](err); misused {
		output.Code = wire.Misused
	}

	return cm.OK[exited](output)
}

func servedRole(given cm.Option[types.Contract]) *values.Contract {
	contract := given.Some()

	if contract == nil {
		return nil
	}

	role := wire.FromContract(*contract)

	return &role
}
