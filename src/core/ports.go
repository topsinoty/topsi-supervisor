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
	Run(module string, arguments []string) (Ran, error)
}

type Ran struct {
	Code int32
	Text string
}

type Desktop interface {
	OpenDesktop() error
}

type Journal interface {
	Record(finding Finding) error
	Failed(subject string, failure error) error
	Unfinished(subject string, ran Ran) error
}

type Caller struct {
	Process string
	Module  string
	Tick    uint64
	Roles   []string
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
