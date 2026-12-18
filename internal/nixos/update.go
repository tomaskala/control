package nixos

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
)

type NixosCommand func(context.Context, Flake, io.Writer, io.Writer) ([]ClosureDiff, error)

func Switch(ctx context.Context, flake Flake, stdout, stderr io.Writer) ([]ClosureDiff, error) {
	before, err := filepath.EvalSymlinks(CurrentSystem)
	if err != nil {
		return nil, fmt.Errorf("error resolving current system path: %w", err)
	}

	after, cleanup, err := Build(ctx, flake, stderr)
	if err != nil {
		return nil, fmt.Errorf("error building flake: %w", err)
	}
	defer cleanup()

	if err := SetProfile(ctx, after, stdout, stderr); err != nil {
		return nil, fmt.Errorf("error setting profile: %w", err)
	}

	if err := SwitchToConfiguration(ctx, after, stdout, stderr); err != nil {
		return nil, fmt.Errorf("error running switch to configuration: %w", err)
	}

	diff, err := DiffClosures(ctx, before, after, stderr)
	if err != nil {
		return nil, fmt.Errorf("error calculating closure diff: %w", err)
	}

	return diff, nil
}

func Boot(ctx context.Context, flake Flake, stdout, stderr io.Writer) ([]ClosureDiff, error) {
	before, err := filepath.EvalSymlinks(CurrentSystem)
	if err != nil {
		return nil, fmt.Errorf("error resolving current system path: %w", err)
	}

	after, cleanup, err := Build(ctx, flake, stderr)
	if err != nil {
		return nil, fmt.Errorf("error building flake: %w", err)
	}
	defer cleanup()

	if err := SetProfile(ctx, after, stdout, stderr); err != nil {
		return nil, fmt.Errorf("error setting profile: %w", err)
	}

	if err := BootToConfiguration(ctx, after, stdout, stderr); err != nil {
		return nil, fmt.Errorf("error running boot to configuration: %w", err)
	}

	diff, err := DiffClosures(ctx, before, after, stderr)
	if err != nil {
		return nil, fmt.Errorf("error calculating closure diff: %w", err)
	}

	return diff, nil
}

func Test(ctx context.Context, flake Flake, stdout, stderr io.Writer) ([]ClosureDiff, error) {
	before, err := filepath.EvalSymlinks(CurrentSystem)
	if err != nil {
		return nil, fmt.Errorf("error resolving current system path: %w", err)
	}

	after, cleanup, err := Build(ctx, flake, stderr)
	if err != nil {
		return nil, fmt.Errorf("error building flake: %w", err)
	}
	defer cleanup()

	if err := TestConfiguration(ctx, after, stdout, stderr); err != nil {
		return nil, fmt.Errorf("error running test configuration: %w", err)
	}

	diff, err := DiffClosures(ctx, before, after, stderr)
	if err != nil {
		return nil, fmt.Errorf("error calculating closure diff: %w", err)
	}

	return diff, nil
}

func Preview(ctx context.Context, flake Flake, stdout, stderr io.Writer) ([]ClosureDiff, error) {
	before, err := filepath.EvalSymlinks(CurrentSystem)
	if err != nil {
		return nil, fmt.Errorf("error resolving current system path: %w", err)
	}

	after, cleanup, err := Build(ctx, flake, stderr)
	if err != nil {
		return nil, fmt.Errorf("error building flake: %w", err)
	}
	defer cleanup()

	diff, err := DiffClosures(ctx, before, after, stderr)
	if err != nil {
		return nil, fmt.Errorf("error calculating closure diff: %w", err)
	}

	return diff, nil
}
