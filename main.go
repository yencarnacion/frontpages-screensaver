package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
)

const defaultConfigPath = "config.yaml"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <frontpages-api-base-url>\n", os.Args[0])
		os.Exit(1)
	}

	rawBaseURL := strings.TrimSpace(os.Args[1])
	if rawBaseURL == "" {
		fmt.Fprintln(os.Stderr, "frontpages API base URL must not be empty")
		os.Exit(1)
	}

	// Normalise base URL to avoid trailing slashes causing double-slash joins.
	apiBaseURL := strings.TrimRight(rawBaseURL, "/")

	cfg, err := LoadConfig(defaultConfigPath)
	if err != nil {
		log.Printf("failed to load config: %v", err)
		os.Exit(1)
	}

	log.Printf("starting screensaver using API base %s on %s:%d (rotation %ds)",
		apiBaseURL, cfg.Screensaver.Host, cfg.Screensaver.Port, cfg.Screensaver.RotationSeconds)

	ctx := context.Background()
	client := NewAPIClient(apiBaseURL)

	frontpages, err := LoadLatestFrontpages(ctx, client)
	if err != nil {
		// Treat API failures as non-fatal: we'll still start the server and let
		// the UI show "No front pages available".
		log.Printf("error loading front pages from API: %v", err)
	}
	if len(frontpages) == 0 {
		log.Printf("no front pages available; UI will display a placeholder message")
	} else {
		log.Printf("loaded %d front pages", len(frontpages))
	}

	server := NewServer(frontpages, cfg.Screensaver.RotationSeconds)
	addr := net.JoinHostPort(cfg.Screensaver.Host, fmt.Sprintf("%d", cfg.Screensaver.Port))

	log.Printf("HTTP screensaver server listening on http://%s/", addr)
	if err := http.ListenAndServe(addr, server.Handler()); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}
}


