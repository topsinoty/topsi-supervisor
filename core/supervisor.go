package core

import (
	"fmt"
	"slices"

	"github.com/topsinoty/topsi-lib/go/values"
)

type Supervisor struct {
	processes  Processes
	packages   Packages
	desktop    Desktop
	journal    Journal
	issued     uint64
	watches    []watch
	restarts   map[values.Contract]int
	unrecorded []report
}

type watch struct {
	id       string
	target   string
	module   string
	interval uint64
	deadline uint64
	role     *values.Contract
}

func (expired watch) covers(made watch) bool {
	if made.target != expired.target {
		return false
	}

	return made.role == nil || expired.role != nil && *made.role == *expired.role
}

type report struct {
	finding  Finding
	attempts int
}

func New(processes Processes, packages Packages, desktop Desktop, journal Journal) *Supervisor {
	return &Supervisor{
		processes: processes,
		packages:  packages,
		desktop:   desktop,
		journal:   journal,
		restarts:  map[values.Contract]int{},
	}
}

func (supervisor *Supervisor) Watch(target string, interval uint64, role *values.Contract) (string, error) {
	caller, err := supervisor.processes.Caller()

	if err != nil {
		return "", err
	}

	if caller.Process != target {
		return "", values.Denied
	}

	deadline, err := values.Deadline(caller.Tick, interval)

	if err != nil {
		return "", err
	}

	if role != nil && !slices.Contains(caller.Roles, role.Service) {
		return "", values.Denied
	}

	supervisor.issued++
	id := fmt.Sprintf("watch-%d", supervisor.issued)

	supervisor.watches = append(supervisor.watches, watch{
		id:       id,
		target:   target,
		module:   caller.Module,
		interval: interval,
		deadline: deadline,
		role:     role,
	})

	return id, nil
}

func (supervisor *Supervisor) Progress(id string) error {
	caller, err := supervisor.processes.Caller()

	if err != nil {
		return err
	}

	index, err := supervisor.watchOwnedBy(caller, id)

	if err != nil {
		return err
	}

	renewed := &supervisor.watches[index]
	deadline, err := values.Deadline(caller.Tick, renewed.interval)

	if err != nil {
		return err
	}

	renewed.deadline = deadline

	return nil
}

func (supervisor *Supervisor) Unwatch(id string) error {
	caller, err := supervisor.processes.Caller()

	if err != nil {
		return err
	}

	index, err := supervisor.watchOwnedBy(caller, id)

	if err != nil {
		return err
	}

	supervisor.watches = slices.Delete(supervisor.watches, index, index+1)

	return nil
}

func (supervisor *Supervisor) watchOwnedBy(caller Caller, id string) (int, error) {
	index := slices.IndexFunc(supervisor.watches, func(made watch) bool { return made.id == id })

	if index < 0 {
		return index, values.Missing
	}

	if supervisor.watches[index].target != caller.Process {
		return index, values.Denied
	}

	return index, nil
}
