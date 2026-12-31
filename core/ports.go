package core

import "github.com/topsinoty/topsi-lib/go/values"

type State uint8

const (
	Suspended State = iota
	Ready
	Running
	Waiting
	Active
	Terminated
)

type End uint8

const (
	Exited End = iota
	Killed
	Faulted
)

type Processes interface {
	Caller() (Caller, error)
	State(process string) (State, error)
	Suspend(process string) error
	Kill(process string) error
	ConfirmEnd(process string) (End, error)
	Spawn(module string) (process string, err error)
}

type Packages interface {
	Install(address string) (module string, err error)
	Allow(module string) error
	Resume(after string) (Resumed, error)
}

type Desktop interface {
	OpenDesktop() error
}

type Journal interface {
	Record(finding Finding) error
	Failed(subject string, failure error) error
}

type Caller struct {
	Process string
	Module  string
	Tick    uint64
	Roles   []string
}

type Resumed struct {
	Module  string
	Failure error
}

type Finding struct {
	Target        string
	State         State
	Uninspected   error
	StopRequested bool
	End           End
	Unconfirmed   error
	Restart       Restart
}

type Restart struct {
	Role         *values.Contract
	LimitReached bool
	Instance     string
	Failure      error
}
