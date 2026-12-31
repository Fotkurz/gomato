package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// DefaultStoragePath is the default JSON file used for task persistence.
const DefaultStoragePath = "tasks.json"

// StoreData represents the persisted tasks.json payload.
type StoreData struct {
	LastOpenedDate string `json:"last_opened_date,omitempty"`
	Tasks          []Task `json:"tasks"`
}

// LoadStore reads StoreData from path, supporting legacy v0.1/v0.2 array-only files.
func LoadStore(path string) (StoreData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return StoreData{Tasks: []Task{}}, nil
		}
		return StoreData{}, err
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return StoreData{Tasks: []Task{}}, nil
	}

	// Backwards-compatibility: legacy tasks.json was a top-level JSON array.
	if trimmed[0] == '[' {
		var tasks []Task
		if err := json.Unmarshal(trimmed, &tasks); err != nil {
			return StoreData{}, err
		}
		if tasks == nil {
			tasks = []Task{}
		}
		return StoreData{Tasks: tasks}, nil
	}

	var store StoreData
	if err := json.Unmarshal(trimmed, &store); err != nil {
		return StoreData{}, err
	}
	if store.Tasks == nil {
		store.Tasks = []Task{}
	}
	return store, nil
}

// SaveStore writes StoreData to path as formatted JSON using an atomic rename.
func SaveStore(path string, store StoreData) error {
	if store.Tasks == nil {
		store.Tasks = []Task{}
	}

	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tasks-*.json.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}

	cleanup = false
	return nil
}

// LoadTasks reads tasks from the given JSON file path.
func LoadTasks(path string) ([]Task, error) {
	store, err := LoadStore(path)
	if err != nil {
		return nil, err
	}
	return store.Tasks, nil
}

// SaveTasks writes tasks to the given path as formatted JSON.
func SaveTasks(path string, tasks []Task) error {
	return SaveStore(path, StoreData{Tasks: tasks})
}
