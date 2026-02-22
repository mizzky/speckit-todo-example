package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func RegisterHandlers(mux *http.ServeMux, s StoreInterface) {
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleListTasks(w, r, s)
		case http.MethodPost:
			handleCreateTask(w, r, s)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		// path after /tasks/
		tail := strings.TrimPrefix(r.URL.Path, "/tasks/")
		if tail == "" {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(tail, "/toggle") {
			idStr := strings.TrimSuffix(tail, "/toggle")
			idStr = strings.TrimSuffix(idStr, "/")
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err != nil {
				http.Error(w, "invalid id", http.StatusBadRequest)
				return
			}
			if r.Method != http.MethodPatch {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			t, err := s.Toggle(id)
			if err != nil {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, t)
			return
		}

		// /tasks/{id}
		idStr := strings.TrimSuffix(tail, "/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodGet:
			t, ok := s.Get(id)
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, t)
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			var in Task
			if err := json.Unmarshal(body, &in); err != nil {
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			if strings.TrimSpace(in.Title) == "" {
				http.Error(w, "title required", http.StatusBadRequest)
				return
			}
			t, err := s.Update(id, &in)
			if err != nil {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, t)
		case http.MethodDelete:
			ok := s.Delete(id)
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

func handleListTasks(w http.ResponseWriter, r *http.Request, s StoreInterface) {
	// optional filter: ?completed=true/false
	q := r.URL.Query().Get("completed")
	list := s.List()
	if q == "" {
		writeJSON(w, http.StatusOK, list)
		return
	}
	want := false
	if q == "true" {
		want = true
	}
	filtered := make([]*Task, 0, len(list))
	for _, t := range list {
		if t.Completed == want {
			filtered = append(filtered, t)
		}
	}
	writeJSON(w, http.StatusOK, filtered)
}

func handleCreateTask(w http.ResponseWriter, r *http.Request, s StoreInterface) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var in Task
	if err := json.Unmarshal(body, &in); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Title) == "" {
		http.Error(w, "title required", http.StatusBadRequest)
		return
	}
	out := s.Create(&in)
	writeJSON(w, http.StatusCreated, out)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
