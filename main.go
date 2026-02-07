package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"time"
)

func main() {
	workspace := flag.String("workspace", ".", "path to agent workspace")
	sessionID := flag.String("session", "", "session ID (default: generate new)")
	flag.Parse()

	cfg, err := LoadConfig(*workspace)
	if err != nil {
		log.Fatal(err)
	}

	if *sessionID == "" {
		*sessionID = generateSessionID()
	}

	store, err := OpenStore(filepath.Join(*workspace, "data", "store.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	agent := &Agent{
		Config:    cfg,
		Store:     store,
		Channel:   NewCLIChannel(),
		SessionID: *sessionID,
	}

	if err := agent.Run(); err != nil {
		if errors.Is(err, io.EOF) {
			fmt.Println("\nBye!")
			return
		}
		log.Fatal(err)
	}
}

func generateSessionID() string {
	return time.Now().Format("20060102-150405")
}
