package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"tomaskala.com/control/internal/control"
)

type action string

const (
	actionSwitch  action = "switch"
	actionBoot    action = "boot"
	actionTest    action = "test"
	actionPreview action = "preview"
)

func parseAction(s string) (action, error) {
	switch a := action(s); a {
	case actionSwitch, actionBoot, actionTest, actionPreview:
		return a, nil
	default:
		return "", fmt.Errorf("unrecognized action: %s", s)
	}
}

func printDiff(diff []control.ClosureDiff) {
	for _, d := range diff {
		fmt.Printf("%s: %s -> %s", d.Name, d.OldVersion, d.NewVersion)

		if d.Delta != "" {
			fmt.Printf(" (%s)", d.Delta)
		}

		fmt.Print("\n")
	}
}

func runSwitchAction(ctx context.Context, flake control.Flake, before string) {
	after, cleanup, err := control.Build(ctx, flake, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building flake: %v", err)
		os.Exit(1)
	}
	defer cleanup()

	if err := control.SetProfile(ctx, after, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "error setting profile: %v", err)
		os.Exit(1)
	}

	if err := control.SwitchToConfiguration(ctx, after, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "error switching to configuration: %v", err)
		os.Exit(1)
	}

	diff, err := control.DiffClosures(ctx, before, after, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error calculating closure diff: %v", err)
		os.Exit(1)
	}

	printDiff(diff)
}

func runBootAction(ctx context.Context, flake control.Flake, before string) {
	after, cleanup, err := control.Build(ctx, flake, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building flake: %v", err)
		os.Exit(1)
	}
	defer cleanup()

	if err := control.SetProfile(ctx, after, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "error setting profile: %v", err)
		os.Exit(1)
	}

	if err := control.BootToConfiguration(ctx, after, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "error switching to configuration: %v", err)
		os.Exit(1)
	}

	diff, err := control.DiffClosures(ctx, before, after, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error calculating closure diff: %v", err)
		os.Exit(1)
	}

	printDiff(diff)
}

func runTestAction(ctx context.Context, flake control.Flake, before string) {
	after, cleanup, err := control.Build(ctx, flake, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building flake: %v", err)
		os.Exit(1)
	}
	defer cleanup()

	if err := control.TestConfiguration(ctx, after, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "error switching to configuration: %v", err)
		os.Exit(1)
	}

	diff, err := control.DiffClosures(ctx, before, after, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error calculating closure diff: %v", err)
		os.Exit(1)
	}

	printDiff(diff)
}

func runPreviewAction(ctx context.Context, flake control.Flake, before string) {
	after, cleanup, err := control.Build(ctx, flake, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building flake: %v", err)
		os.Exit(1)
	}
	defer cleanup()

	diff, err := control.DiffClosures(ctx, before, after, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error calculating closure diff: %v", err)
		os.Exit(1)
	}

	printDiff(diff)
}

func main() {
	if len(os.Args) != 1+2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Fprintf(os.Stderr, "usage: %s <%s|%s|%s|%s> FLAKE\n", os.Args[0], actionSwitch, actionBoot, actionTest, actionPreview)
		os.Exit(1)
	}

	action, err := parseAction(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing action: %v", err)
		os.Exit(1)
	}

	flake, err := control.ParseFlake(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing flake: %v", err)
		os.Exit(1)
	}

	before, err := filepath.EvalSymlinks(control.CurrentSystem)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error resolving current system path: %v", err)
		os.Exit(1)
	}
	ctx := context.Background()

	switch action {
	case actionSwitch:
		runSwitchAction(ctx, flake, before)
	case actionBoot:
		runBootAction(ctx, flake, before)
	case actionTest:
		runTestAction(ctx, flake, before)
	case actionPreview:
		runPreviewAction(ctx, flake, before)
	}
}
