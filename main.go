package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DueDate     string    `json:"due_date"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
}

func main() {
	var dataFile string
	var mode string
	var addr string
	flag.StringVar(&dataFile, "data-file", "", "path to JSON data file for persistence")
	flag.StringVar(&mode, "mode", "tui", "run mode: tui or server")
	flag.StringVar(&addr, "addr", ":8080", "server listen address (server mode only)")
	flag.Parse()
	if dataFile == "" {
		dataFile = os.Getenv("TODO_DATA_FILE")
	}

	var store StoreInterface
	if dataFile != "" {
		fs, err := NewFileStore(dataFile)
		if err != nil {
			log.Fatalf("failed to open data file %s: %v", dataFile, err)
		}
		store = fs
		log.Printf("using file store: %s", dataFile)
	} else {
		store = NewStore()
		log.Printf("using in-memory store (no persistence)")
	}

	switch mode {
	case "tui":
		if err := RunTUI(store); err != nil {
			log.Fatal(err)
		}
	case "server":
		runServer(store, addr)
	default:
		log.Fatal(fmt.Errorf("invalid mode %q: use tui or server", mode))
	}
}

func runServer(store StoreInterface, addr string) {
	mux := http.NewServeMux()
	RegisterHandlers(mux, store)
	mux.HandleFunc("/health", healthHandler)
	log.Printf("starting server on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode([]Task{})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "time": time.Now().Format(time.RFC3339)})
}
