package core_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-supervisor/src/core"
)

func Test_s16_the_plan_is_carried_out_in_the_order_given(t *testing.T) {
	supervisor, system := opened()
	test.Expect(t, supervisor.Run([]string{
		"--open-desktop", "--run", "pkgm install --allow https://example.org/notes", "--start", "journal", "--run", " pkgm  resume ",
	}), "ok")

	if !slices.Equal(system.calls, []string{
		"OpenDesktop ",
		"Run pkgm install --allow https://example.org/notes",
		"Spawn journal",
		"Run pkgm resume",
	}) {
		t.Fatal(system.calls)
	}

	test.Expect(t, supervisor.Run(nil), "ok")
}

func Test_s17_wrong_arguments_are_misuse_and_nothing_is_carried_out(t *testing.T) {
	supervisor, system := opened()

	for _, given := range [][]string{
		{"--open-desktop", "--start"},
		{"--run"},
		{"--run", "  "},
		{"--resume"},
		{"fs"},
	} {
		_, misused := errors.AsType[core.Misuse](supervisor.Run(given))

		if !misused || len(system.calls) > 0 {
			t.Fatal(given, system.calls)
		}
	}
}

func Test_s18_a_command_that_ends_nonzero_is_recorded_and_the_plan_goes_on(t *testing.T) {
	supervisor, system := opened()
	system.ran["pkgm resume"] = core.Ran{Code: 3, Text: "notes is not ready: refused INVALID"}
	test.Expect(t, supervisor.Run([]string{"--run", "pkgm resume", "--start", "fs"}), "ok")

	if !slices.Equal(system.calls, []string{"Run pkgm resume", "Unfinished --run pkgm resume", "Spawn fs"}) {
		t.Fatal(system.calls)
	}

	if !slices.Equal(system.noted, []string{"--run pkgm resume notes is not ready: refused INVALID"}) {
		t.Fatal(system.noted)
	}
}

func Test_s20_a_failing_step_is_recorded_and_ends_the_plan(t *testing.T) {
	for failing, step := range map[string]string{
		"Spawn":       "--start fs",
		"Run":         "--run pkgm resume",
		"OpenDesktop": "--open-desktop",
	} {
		supervisor, system := opened()
		system.failing[failing] = values.Busy
		plan := []string{"--start", "fs", "--run", "pkgm resume", "--open-desktop", "--start", "after"}
		test.Expect(t, supervisor.Run(plan), step+": BUSY")

		if system.count("Spawn after") != 0 || !slices.Equal(system.noted, []string{step + " BUSY"}) {
			t.Fatal(failing, system.calls, system.noted)
		}
	}
}

func Test_s20_a_step_whose_failure_cannot_be_recorded_says_so(t *testing.T) {
	supervisor, system := opened()
	system.failing["OpenDesktop"] = values.Missing
	system.failing["Failed"] = values.Closed
	test.Expect(t, supervisor.Run([]string{"--open-desktop"}), "--open-desktop: MISSING\nnot recorded in the journal: CLOSED")
}
