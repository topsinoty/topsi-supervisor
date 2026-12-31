package core

import (
	"cmp"
	"errors"
	"slices"

	"github.com/topsinoty/topsi-lib/go/values"
)

const (
	RestartLimit = 3
	recordLimit  = 16
)

func (supervisor *Supervisor) Investigate() error {
	caller, err := supervisor.processes.Caller()

	if err != nil {
		return err
	}

	refused := supervisor.unrecorded
	supervisor.unrecorded = nil

	var failed error

	for _, kept := range refused {
		failed = cmp.Or(failed, supervisor.record(kept))
	}

	for {
		expired, found := supervisor.takeExpired(caller.Tick)

		if !found {
			return failed
		}

		made := report{finding: supervisor.recoverTarget(expired)}
		failed = cmp.Or(failed, supervisor.record(made))
	}
}

func (supervisor *Supervisor) takeExpired(tick uint64) (watch, bool) {
	index := slices.IndexFunc(supervisor.watches, func(made watch) bool { return made.deadline <= tick })

	if index < 0 {
		return watch{}, false
	}

	expired := supervisor.watches[index]
	supervisor.watches = slices.Delete(supervisor.watches, index, index+1)

	return expired, true
}

func (supervisor *Supervisor) recoverTarget(expired watch) Finding {
	finding := Finding{Target: expired.target}
	finding.State, finding.Uninspected = supervisor.processes.State(expired.target)

	if finding.Uninspected != nil {
		return finding
	}

	finding.StopRequested = true

	if finding.State != Terminated {
		finding.StopRequested = supervisor.isolateAndKill(expired.target) == nil
	}

	finding.End, finding.Unconfirmed = supervisor.processes.ConfirmEnd(expired.target)

	if finding.Unconfirmed != nil {
		return finding
	}

	supervisor.watches = slices.DeleteFunc(supervisor.watches, expired.covers)

	if expired.role != nil {
		finding.Restart = supervisor.restart(*expired.role, expired.module)
	}

	return finding
}

func (supervisor *Supervisor) isolateAndKill(target string) error {
	if err := supervisor.processes.Suspend(target); err != nil {
		return err
	}

	return supervisor.processes.Kill(target)
}

func (supervisor *Supervisor) restart(role values.Contract, module string) Restart {
	if supervisor.restarts[role] >= RestartLimit {
		return Restart{Role: &role, LimitReached: true}
	}

	instance, err := supervisor.processes.Spawn(module)

	if !hadNoEffect(err) {
		supervisor.restarts[role]++
	}

	return Restart{Role: &role, Instance: instance, Failure: err}
}

func (supervisor *Supervisor) record(made report) error {
	err := supervisor.journal.Record(made.finding)
	made.attempts++

	if hadNoEffect(err) && made.attempts < recordLimit {
		supervisor.unrecorded = append(supervisor.unrecorded, made)
	}

	return err
}

func hadNoEffect(err error) bool {
	_, refused := errors.AsType[values.Reason](err)

	return refused || errors.Is(err, values.Cancelled)
}
