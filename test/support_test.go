package core_test

import (
	"slices"
	"testing"

	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-supervisor/core"
)

var files = values.Contract{Service: "os.files#Files", Version: "0.5.0", Pin: "sha256:files"}

type system struct {
	caller  core.Caller
	state   core.State
	failing map[string]error
	calls   []string
	found   []core.Finding
	resumed []core.Resumed
	noted   []string
}

func (system *system) asked(operation, subject string) error {
	system.calls = append(system.calls, operation+" "+subject)

	return system.failing[operation]
}

func (system *system) Caller() (core.Caller, error) {
	return system.caller, system.failing["Caller"]
}

func (system *system) State(process string) (core.State, error) {
	return system.state, system.asked("State", process)
}

func (system *system) Suspend(process string) error { return system.asked("Suspend", process) }

func (system *system) Kill(process string) error { return system.asked("Kill", process) }

func (system *system) ConfirmEnd(process string) (core.End, error) {
	return core.Killed, system.asked("ConfirmEnd", process)
}

func (system *system) Spawn(module string) (string, error) {
	return "p1", system.asked("Spawn", module)
}

func (system *system) Install(address string) (string, error) {
	return "installed", system.asked("Install", address)
}

func (system *system) Allow(module string) error { return system.asked("Allow", module) }

func (system *system) Resume(after string) (core.Resumed, error) {
	err := system.asked("Resume", after)

	if err != nil || len(system.resumed) == 0 {
		return core.Resumed{}, err
	}

	next := system.resumed[0]
	system.resumed = system.resumed[1:]

	return next, nil
}

func (system *system) OpenDesktop() error { return system.asked("OpenDesktop", "") }

func (system *system) Record(finding core.Finding) error {
	system.found = append(system.found, finding)

	return system.asked("Record", finding.Target)
}

func (system *system) Failed(subject string, failure error) error {
	system.noted = append(system.noted, subject+" "+failure.Error())

	return system.asked("Failed", subject)
}

func opened() (*core.Supervisor, *system) {
	system := &system{
		caller:  core.Caller{Process: "p1", Module: "fs", Roles: []string{files.Service}},
		state:   core.Active,
		failing: map[string]error{},
	}
	return core.New(system, system, system, system), system
}

func watches(t *testing.T, supervisor *core.Supervisor, role *values.Contract) string {
	t.Helper()

	id, err := supervisor.Watch("p1", 10, role)
	test.Expect(t, err, "ok")

	return id
}

func expires(t *testing.T, supervisor *core.Supervisor, system *system, role *values.Contract) core.Finding {
	t.Helper()

	watches(t, supervisor, role)
	system.caller.Tick += 10
	test.Expect(t, supervisor.Investigate(), "ok")

	return system.found[len(system.found)-1]
}

func (system *system) count(call string) int {
	return len(slices.DeleteFunc(slices.Clone(system.calls), func(found string) bool { return found != call }))
}
