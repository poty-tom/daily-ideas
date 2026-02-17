package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"daily-ideas/internal/model"
)

const (
	appDirName = "IdeaSticky"
	fileName   = "notes.json"
)

type notesFile struct {
	Notes []model.Note `json:"notes"`
}

// FileNoteStore persists notes as JSON on local disk.
type FileNoteStore struct {
	path string
}

func NewDefaultFileNoteStore() (*FileNoteStore, error) {
	dir, err := appDataDir()
	if err != nil {
		return nil, err
	}
	return &FileNoteStore{path: filepath.Join(dir, fileName)}, nil
}

func NewFileNoteStore(path string) *FileNoteStore {
	return &FileNoteStore{path: path}
}

func (s *FileNoteStore) LoadNotes() ([]model.Note, error) {
	payload, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []model.Note{}, nil
		}
		return nil, fmt.Errorf("read notes file: %w", err)
	}

	var file notesFile
	if err := json.Unmarshal(payload, &file); err != nil {
		return nil, fmt.Errorf("decode notes file: %w", err)
	}

	for i, note := range file.Notes {
		if note.ID == "" || note.CreatedAt == "" || note.UpdatedAt == "" {
			return nil, fmt.Errorf("invalid note at index %d: required fields are missing", i)
		}
	}

	return file.Notes, nil
}

func (s *FileNoteStore) SaveNotes(notes []model.Note) error {
	payload, err := json.MarshalIndent(notesFile{Notes: notes}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode notes: %w", err)
	}

	if err := writeAtomic(s.path, append(payload, '\n')); err != nil {
		return fmt.Errorf("save notes file: %w", err)
	}
	return nil
}

func (s *FileNoteStore) Path() string {
	return s.path
}

func appDataDir() (string, error) {
	home, _ := os.UserHomeDir()

	var base string
	switch runtime.GOOS {
	case "linux":
		if home == "" {
			return "", errors.New("home directory is unavailable")
		}
		base = filepath.Join(home, ".local", "share")
	default:
		configDir, err := os.UserConfigDir()
		if err == nil {
			base = configDir
		} else {
			if home == "" {
				return "", fmt.Errorf("resolve config directory: %w", err)
			}
			base = filepath.Join(home, ".config")
		}
	}

	dir := filepath.Join(base, appDirName)
	if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
		return "", fmt.Errorf("create app data directory: %w", mkErr)
	}
	return dir, nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}

	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}
