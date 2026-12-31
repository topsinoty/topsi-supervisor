package core

import (
	"errors"
	"fmt"
	"strings"
)

const usage = "supervisor [--start <module>] [--resume] [--install <address>] [--open-desktop] ..."

type Misuse string

func (misuse Misuse) Error() string { return string(misuse) + "\n" + usage }

type step struct {
	flag  string
	value string
}

func (made step) String() string { return strings.TrimSpace(made.flag + " " + made.value) }

func (supervisor *Supervisor) Run(arguments []string) error {
	steps, err := planned(arguments)

	if err != nil {
		return err
	}

	for _, next := range steps {
		if err := supervisor.carryOut(next); err != nil {
			failure := fmt.Errorf("%s: %w", next, err)

			if unrecorded := supervisor.journal.Failed(next.String(), err); unrecorded != nil {
				return errors.Join(failure, fmt.Errorf("not recorded in the journal: %w", unrecorded))
			}

			return failure
		}
	}

	return nil
}

func planned(arguments []string) ([]step, error) {
	var steps []step

	for index := 0; index < len(arguments); index++ {
		made := step{flag: arguments[index]}

		switch made.flag {
		case "--start", "--install":
			index++

			if index == len(arguments) {
				return nil, Misuse(made.flag + " needs a value")
			}

			made.value = arguments[index]

		case "--resume", "--open-desktop":

		default:
			return nil, Misuse("unknown argument " + made.flag)
		}

		steps = append(steps, made)
	}

	return steps, nil
}

func (supervisor *Supervisor) carryOut(next step) error {
	switch next.flag {
	case "--start":
		_, err := supervisor.processes.Spawn(next.value)

		return err

	case "--resume":
		return supervisor.resume()

	case "--install":
		module, err := supervisor.packages.Install(next.value)

		if err != nil {
			return err
		}

		return supervisor.packages.Allow(module)
	}

	return supervisor.desktop.OpenDesktop()
}

func (supervisor *Supervisor) resume() error {
	after := ""

	for {
		resumed, err := supervisor.packages.Resume(after)

		if err != nil || resumed.Module == "" {
			return err
		}

		if resumed.Failure != nil {
			if err := supervisor.journal.Failed(resumed.Module, resumed.Failure); err != nil {
				return err
			}
		}

		after = resumed.Module
	}
}
