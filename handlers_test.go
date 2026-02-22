package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestHandlers_FullFlow(t *testing.T) {
	s := NewStore()
	mux := http.NewServeMux()
	RegisterHandlers(mux, s)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Create
	createBody := `{"title":"買い物","description":"牛乳"}`
	res, err := http.Post(ts.URL+"/tasks", "application/json", strings.NewReader(createBody))
	if err != nil {
		t.Fatalf("post create failed: %v", err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}
	var created Task
	_ = json.NewDecoder(res.Body).Decode(&created)
	res.Body.Close()
	if created.ID == 0 || created.Title != "買い物" {
		t.Fatalf("create returned unexpected task: %+v", created)
	}

	idStr := strconv.FormatInt(created.ID, 10)

	// List
	res, err = http.Get(ts.URL + "/tasks")
	if err != nil {
		t.Fatalf("get list failed: %v", err)
	}
	var list []Task
	_ = json.NewDecoder(res.Body).Decode(&list)
	res.Body.Close()
	if len(list) != 1 || list[0].Title != "買い物" {
		t.Fatalf("unexpected list: %+v", list)
	}

	// Toggle
	req, _ := http.NewRequest(http.MethodPatch, ts.URL+"/tasks/"+idStr+"/toggle", nil)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("patch toggle failed: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("toggle status: %d", res.StatusCode)
	}
	var toggled Task
	_ = json.NewDecoder(res.Body).Decode(&toggled)
	res.Body.Close()
	if !toggled.Completed {
		t.Fatalf("expected completed true after toggle, got %+v", toggled)
	}

	// Update
	updateBody := `{"title":"買い物2","description":"卵"}`
	req, _ = http.NewRequest(http.MethodPut, ts.URL+"/tasks/"+idStr, bytes.NewReader([]byte(updateBody)))
	req.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put update failed: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update status: %d", res.StatusCode)
	}
	var updated Task
	_ = json.NewDecoder(res.Body).Decode(&updated)
	res.Body.Close()
	if updated.Title != "買い物2" {
		t.Fatalf("update did not change title: %+v", updated)
	}

	// Delete
	req, _ = http.NewRequest(http.MethodDelete, ts.URL+"/tasks/"+idStr, nil)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status: %d", res.StatusCode)
	}

	// Get after delete
	res, err = http.Get(ts.URL + "/tasks/" + idStr)
	if err != nil {
		t.Fatalf("get after delete failed: %v", err)
	}
	if res.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("expected 404 after delete, got %d: %s", res.StatusCode, string(body))
	}
}

func TestCreateValidation(t *testing.T) {
	s := NewStore()
	mux := http.NewServeMux()
	RegisterHandlers(mux, s)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Empty title
	res, err := http.Post(ts.URL+"/tasks", "application/json", strings.NewReader(`{"title":"   "}`))
	if err != nil {
		t.Fatalf("post create failed: %v", err)
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty title, got %d", res.StatusCode)
	}
}
