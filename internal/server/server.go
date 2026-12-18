package server

import (
	"context"
	"embed"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"tomaskala.com/control/internal/nixos"
)

//go:embed static/*
var static embed.FS

type server struct {
	flake nixos.Flake
}

type logs struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

type response struct {
	Logs        logs                `json:"logs"`
	ClosureDiff []nixos.ClosureDiff `json:"closureDiff"`
}

func (s *server) runCommand(ctx context.Context, cmd nixos.NixosCommand) (response, error) {
	var stdout, stderr strings.Builder
	diff, err := cmd(ctx, s.flake, &stdout, &stderr)
	if err != nil {
		return response{}, err
	}

	return response{
		Logs: logs{
			Stdout: stdout.String(),
			Stderr: stderr.String(),
		},
		ClosureDiff: diff,
	}, nil
}

func (s *server) handleSwitch(w http.ResponseWriter, r *http.Request) {
	response, err := s.runCommand(r.Context(), nixos.Switch)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.MarshalWrite(w, response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *server) handleBoot(w http.ResponseWriter, r *http.Request) {
	response, err := s.runCommand(r.Context(), nixos.Boot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.MarshalWrite(w, response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *server) handleTest(w http.ResponseWriter, r *http.Request) {
	response, err := s.runCommand(r.Context(), nixos.Test)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.MarshalWrite(w, response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *server) handlePreview(w http.ResponseWriter, r *http.Request) {
	response, err := s.runCommand(r.Context(), nixos.Preview)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.MarshalWrite(w, response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func NewHandler(flakePath string) (http.Handler, error) {
	site, err := fs.Sub(static, "static")
	if err != nil {
		return nil, fmt.Errorf("error locating static data: %w", err)
	}

	flake, err := nixos.ParseFlake(flakePath)
	if err != nil {
		return nil, fmt.Errorf("error parsing flake: %w", err)
	}

	s := server{flake}
	mux := http.NewServeMux()

	mux.Handle("GET /{$}", http.FileServerFS(site))
	mux.HandleFunc("POST /switch", s.handleSwitch)
	mux.HandleFunc("POST /boot", s.handleBoot)
	mux.HandleFunc("POST /test", s.handleTest)
	mux.HandleFunc("POST /preview", s.handlePreview)

	return mux, nil
}
