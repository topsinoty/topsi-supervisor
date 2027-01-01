package adapters

import (
	"fmt"

	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-supervisor/modules/bindings/journal"
	"github.com/topsinoty/topsi-supervisor/modules/bindings/process"
	"github.com/topsinoty/topsi-supervisor/src/core"
)

type Journal struct{}

func (Journal) Record(finding core.Finding) error {
	return wire.Ended(journal.Record("supervisor", findingText(finding)))
}

func (Journal) Failed(subject string, failure error) error {
	return wire.Ended(journal.Record("supervisor", fmt.Sprintf("%s: %s", subject, wire.Described(failure))))
}

func (Journal) Unfinished(subject string, ran core.Ran) error {
	return wire.Ended(journal.Record("supervisor", fmt.Sprintf("%s ended with %d: %s", subject, ran.Code, ran.Text)))
}

func findingText(finding core.Finding) string {
	if finding.Uninspected != nil {
		return fmt.Sprintf(
			"%s missed its deadline and cannot be inspected: %s",
			finding.Target,
			wire.Described(finding.Uninspected),
		)
	}

	state := process.State(finding.State)

	if finding.Unconfirmed != nil {
		return fmt.Sprintf(
			"%s missed its deadline while %s; stop requested: %t; cleanup unconfirmed (%s), so it is not restarted",
			finding.Target,
			state,
			finding.StopRequested,
			wire.Described(finding.Unconfirmed),
		)
	}

	return fmt.Sprintf(
		"%s missed its deadline while %s; ended %s; %s",
		finding.Target,
		state,
		process.End(finding.End),
		restartText(finding.Restart),
	)
}

func restartText(restart core.Restart) string {
	switch {
	case restart.Role == nil:
		return "no role to restart"

	case restart.LimitReached:
		return fmt.Sprintf("%s not restarted: %d restarts used", restart.Role.Service, core.RestartLimit)

	case restart.Failure != nil:
		return fmt.Sprintf("%s restart failed: %s", restart.Role.Service, wire.Described(restart.Failure))
	}

	return fmt.Sprintf("%s restarted as %s", restart.Role.Service, restart.Instance)
}
