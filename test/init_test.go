package core_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-supervisor/core"
)

func Test_s16_the_plan_is_carried_out_in_the_order_given(t *testing.T) {
	supervisor, system := opened()
	test.Expect(t, supervisor.Run([]string{
		"--open-desktop", "--install", "https://example.org/notes", "--start", "journal", "--resume", "--start", "fs",
	}), "ok")

	if !slices.Equal(system.calls, []string{
		"OpenDesktop ",
		"Install https://example.org/notes",
		"Allow installed",
		"Spawn journal",
		"Resume ",
		"Spawn fs",
	}) {
		t.Fatal(system.calls)
	}

	test.Expect(t, supervisor.Run(nil), "ok")
}

func Test_s17_wrong_arguments_are_misuse_and_nothing_is_carried_out(t *testing.T) {
	supervisor, system := opened()

	for _, given := range [][]string{
		{"--resume", "--start"},
		{"--install"},
		{"--resume", "--open"},
		{"fs"},
	} {
		_, misused := errors.AsType[core.Misuse](supervisor.Run(given))

		if !misused || len(system.calls) > 0 {
			t.Fatal(given, system.calls)
		}
	}
}

func Test_s18_resume_continues_after_each_name_until_none_and_records_each_reason(t *testing.T) {
	supervisor, system := opened()
	system.resumed = []core.Resumed{
		{Module: "fs"},
		{Module: "notes", Failure: values.Invalid},
		{Module: "tally", Failure: values.Unknown},
	}
	test.Expect(t, supervisor.Run([]string{"--resume"}), "ok")

	if !slices.Equal(system.calls, []string{
		"Resume ", "Resume fs", "Failed notes", "Resume notes", "Failed tally", "Resume tally",
	}) {
		t.Fatal(system.calls)
	}

	if !slices.Equal(system.noted, []string{"notes INVALID", "tally UNKNOWN"}) {
		t.Fatal(system.noted)
	}
}

func Test_s19_an_install_is_allowed_under_the_name_it_returns(t *testing.T) {
	supervisor, system := opened()
	system.failing["Install"] = values.Invalid
	test.Expect(t, supervisor.Run([]string{"--install", "notes.tar.gz"}), "--install notes.tar.gz: INVALID")

	if system.count("Allow installed") != 0 {
		t.Fatal(system.calls)
	}
}

func Test_s20_a_failing_step_is_recorded_and_ends_the_plan(t *testing.T) {
	for failing, step := range map[string]string{
		"Spawn":       "--start fs",
		"Resume":      "--resume",
		"Allow":       "--install notes",
		"OpenDesktop": "--open-desktop",
	} {
		supervisor, system := opened()
		system.failing[failing] = values.Busy
		plan := []string{"--start", "fs", "--resume", "--install", "notes", "--open-desktop", "--start", "after"}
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
