package main

import (
	"encoding/json"
	"flag"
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
	flag.StringVar(&dataFile, "data-file", "", "path to JSON data file for persistence")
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

	mux := http.NewServeMux()
	RegisterHandlers(mux, store)
	mux.HandleFunc("/health", healthHandler)

	addr := ":8080"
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
