package main

import (
	"os"
	"testing"
)

func TestFileStore_PersistLoad(t *testing.T) {
	tmp, err := os.CreateTemp("", "todo_store_*.json")
	if err != nil {
		t.Fatal(err)
	}
	path := tmp.Name()
	tmp.Close()
	// start fresh
	os.Remove(path)
	defer os.Remove(path)

	fs, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore error: %v", err)
	}

	a := fs.Create(&Task{Title: "one"})
	b := fs.Create(&Task{Title: "two"})

	if a.ID == 0 || b.ID == 0 {
		t.Fatalf("invalid ids: %d, %d", a.ID, b.ID)
	}

	// reopen
	fs2, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("reload error: %v", err)
	}
	list := fs2.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 tasks after reload, got %d", len(list))
	}

	// create another in reopened store to ensure nextID continued
	c := fs2.Create(&Task{Title: "three"})
	if c.ID <= b.ID {
		t.Fatalf("expected new id > previous, got %d <= %d", c.ID, b.ID)
	}
}

func TestFileStore_CRUD(t *testing.T) {
	tmp, err := os.CreateTemp("", "todo_store_*.json")
	if err != nil {
		t.Fatal(err)
	}
	path := tmp.Name()
	tmp.Close()
	// remove empty temp file so NewFileStore treats it as non-existent
	os.Remove(path)
	defer os.Remove(path)

	fs, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore error: %v", err)
	}

	created := fs.Create(&Task{Title: "task"})
	if created.Title != "task" {
		t.Fatalf("unexpected title: %s", created.Title)
	}

	// update
	up, err := fs.Update(created.ID, &Task{Title: "updated", Description: "d"})
	if err != nil {
		t.Fatalf("update error: %v", err)
	}
	if up.Title != "updated" || up.Description != "d" {
		t.Fatalf("update didn't apply: %+v", up)
	}

	// toggle
	tog, err := fs.Toggle(created.ID)
	if err != nil {
		t.Fatalf("toggle error: %v", err)
	}
	if !tog.Completed {
		t.Fatalf("expected completed true after toggle")
	}

	// delete
	ok := fs.Delete(created.ID)
	if !ok {
		t.Fatalf("delete returned false")
	}

	// ensure gone after reload
	fs2, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("reload error: %v", err)
	}
	if _, ok := fs2.Get(created.ID); ok {
		t.Fatalf("expected task to be gone after delete and reload")
	}
}
