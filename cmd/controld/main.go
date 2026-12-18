package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"tomaskala.com/control/internal/server"
)

var (
	address      string
	readTimeout  time.Duration
	writeTimeout time.Duration
)

func init() {
	const (
		defaultAddress      = ":8080"
		defaultReadTimeout  = 60 * time.Second
		defaultWriteTimeout = 60 * time.Second
	)

	flag.StringVar(&address, "addr", defaultAddress, "server listen address")
	flag.DurationVar(&readTimeout, "read-timeout", defaultReadTimeout, "read timeout")
	flag.DurationVar(&writeTimeout, "write-timeout", defaultWriteTimeout, "write timeout")
}

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) != 1 {
		log.Fatalf("usage: %s FLAKE", os.Args[0])
	}
	flakePath := args[0]

	handler, err := server.NewHandler(flakePath)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}

	s := http.Server{
		Addr:         address,
		Handler:      handler,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}

	log.Fatal(s.ListenAndServe())
}
