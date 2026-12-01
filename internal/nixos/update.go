package control

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type rebuildCommand string

const (
	commandSwitch rebuildCommand = "switch"
	commandBoot   rebuildCommand = "boot"
	commandTest   rebuildCommand = "test"
)

const (
	CurrentSystem = "/run/current-system"

	systemProfile = "/nix/var/nix/profiles/system"
)

type Flake struct {
	Ref  string
	Name string
}

func (f Flake) TopLevel() string {
	return fmt.Sprintf("%s#nixosConfigurations.%q.config.system.build.toplevel", f.Ref, f.Name)
}

func ParseFlake(s string) (Flake, error) {
	ref, name, _ := strings.Cut(s, "#")

	if !strings.ContainsRune(ref, ':') {
		abs, err := filepath.Abs(ref)
		if err != nil {
			return Flake{}, fmt.Errorf("error resolving path %s: %w", ref, err)
		}
		ref = abs
	}

	if name == "" {
		hostname, err := os.Hostname()
		if err != nil {
			return Flake{}, fmt.Errorf("error retrieving system hostname: %w", err)
		}
		name = hostname
	}

	return Flake{Ref: ref, Name: name}, nil
}

type buildOutput struct {
	DrvPath string `json:"drvPath"`
	Outputs struct {
		Out string `json:"out"`
	} `json:"outputs"`
}

func Build(ctx context.Context, flake Flake, stderr io.Writer) (string, func(), error) {
	dir, err := os.MkdirTemp("", "control-")
	if err != nil {
		return "", nil, fmt.Errorf("error creating a temporary directory: %w", err)
	}
	cleanup := func() {
		os.RemoveAll(dir)
	}

	args := []string{"build", "--out-link", filepath.Join(dir, "result"), "--json", flake.TopLevel()}
	cmd := exec.CommandContext(ctx, "nix", args...)
	cmd.Stderr = stderr

	stdout, err := cmd.Output()
	if err != nil {
		cleanup()
		return "", nil, fmt.Errorf("error running %s %s: %w", cmd.Path, cmd.Args, err)
	}

	var buildOutputs []buildOutput
	if err := json.Unmarshal(stdout, &buildOutputs); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("error unmarshaling nix build JSON: %w", err)
	}

	if len(buildOutputs) != 1 {
		cleanup()
		return "", nil, fmt.Errorf("expected a single build output, got %v", buildOutputs)
	}

	return buildOutputs[0].Outputs.Out, cleanup, nil
}

func SetProfile(ctx context.Context, path string, stdout, stderr io.Writer) error {
	args := []string{"build", "--no-link", "--profile", systemProfile, path}
	cmd := exec.CommandContext(ctx, "nix", args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error running %s %s: %w", cmd.Path, cmd.Args, err)
	}
	return nil
}

func SwitchToConfiguration(ctx context.Context, path string, stdout, stderr io.Writer) error {
	return switchToConfiguration(ctx, path, commandSwitch, stdout, stderr)
}

func BootToConfiguration(ctx context.Context, path string, stdout, stderr io.Writer) error {
	return switchToConfiguration(ctx, path, commandBoot, stdout, stderr)
}

func TestConfiguration(ctx context.Context, path string, stdout, stderr io.Writer) error {
	return switchToConfiguration(ctx, path, commandTest, stdout, stderr)
}

func switchToConfiguration(ctx context.Context, path string, command rebuildCommand, stdout, stderr io.Writer) error {
	args := []string{
		"--collect",
		"--no-ask-password",
		"--pipe",
		"--quiet",
		"--service-type=exec",
		"--unit=nixos-rebuild-switch-to-configuration",
		filepath.Join(path, "bin", "switch-to-configuration"),
		string(command),
	}
	cmd := exec.CommandContext(ctx, "systemd-run", args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error running %s %s: %w", cmd.Path, cmd.Args, err)
	}
	return nil
}

type ClosureDiff struct {
	Name       string `json:"name"`
	OldVersion string `json:"oldVersion"`
	NewVersion string `json:"newVersion"`
	Delta      string `json:"delta"`
}

var closureDiff = regexp.MustCompile(`^(?P<name>[^:]+):\s*((?P<old>[^\s]+)\s*→\s*(?P<new>[^,\s]+))?(,\s*)?(?P<delta>.*)$`)

func parseClosureDiff(s string) (ClosureDiff, bool) {
	match := closureDiff.FindStringSubmatch(s)
	if match == nil {
		return ClosureDiff{}, false
	}

	return ClosureDiff{
		Name:       match[closureDiff.SubexpIndex("name")],
		OldVersion: match[closureDiff.SubexpIndex("old")],
		NewVersion: match[closureDiff.SubexpIndex("new")],
		Delta:      match[closureDiff.SubexpIndex("delta")],
	}, true
}

func DiffClosures(ctx context.Context, before, after string, stderr io.Writer) ([]ClosureDiff, error) {
	var stdout bytes.Buffer
	args := []string{"store", "diff-closures", before, after}
	cmd := exec.CommandContext(ctx, "nix", args...)
	cmd.Stdout = &stdout

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("error running %s %s: %w", cmd.Path, cmd.Args, err)
	}

	var diff []ClosureDiff
	scanner := bufio.NewScanner(&stdout)

	for scanner.Scan() {
		d, ok := parseClosureDiff(scanner.Text())
		if !ok {
			fmt.Fprintf(stderr, "error parsing closure diff from %s\n", scanner.Text())
			continue
		}
		diff = append(diff, d)
	}

	return diff, nil
}
