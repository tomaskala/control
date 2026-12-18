package main

import (
	"context"
	"fmt"
	"os"

	"tomaskala.com/control/internal/nixos"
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

func printDiff(diff []nixos.ClosureDiff) {
	for _, d := range diff {
		fmt.Printf("%s: %s -> %s", d.Name, d.OldVersion, d.NewVersion)

		if d.Delta != "" {
			fmt.Printf(" (%s)", d.Delta)
		}

		fmt.Print("\n")
	}
}

func runSwitchAction(ctx context.Context, flake nixos.Flake) {
	diff, err := nixos.Switch(ctx, flake, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
	}

	printDiff(diff)
}

func runBootAction(ctx context.Context, flake nixos.Flake) {
	diff, err := nixos.Boot(ctx, flake, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
	}

	printDiff(diff)
}

func runTestAction(ctx context.Context, flake nixos.Flake) {
	diff, err := nixos.Test(ctx, flake, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
	}

	printDiff(diff)
}

func runPreviewAction(ctx context.Context, flake nixos.Flake) {
	diff, err := nixos.Preview(ctx, flake, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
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

	flake, err := nixos.ParseFlake(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing flake: %v", err)
		os.Exit(1)
	}

	ctx := context.Background()

	switch action {
	case actionSwitch:
		runSwitchAction(ctx, flake)
	case actionBoot:
		runBootAction(ctx, flake)
	case actionTest:
		runTestAction(ctx, flake)
	case actionPreview:
		runPreviewAction(ctx, flake)
	}
}
