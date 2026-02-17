package storage

import (
	"path/filepath"
	"testing"

	"daily-ideas/internal/model"
)

func TestFileNoteStoreSaveLoadRoundTrip(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "notes.json")
	store := NewFileNoteStore(path)
	archivedAt := "2026-02-17T15:04:05Z"

	in := []model.Note{
		{
			ID:         "n1",
			Content:    "first",
			CreatedAt:  "2026-02-17T15:04:05Z",
			UpdatedAt:  "2026-02-17T15:04:05Z",
			ArchivedAt: nil,
		},
		{
			ID:         "n2",
			Content:    "second",
			CreatedAt:  "2026-02-17T16:04:05Z",
			UpdatedAt:  "2026-02-17T16:04:05Z",
			ArchivedAt: &archivedAt,
		},
	}

	if err := store.SaveNotes(in); err != nil {
		t.Fatalf("SaveNotes() error = %v", err)
	}

	out, err := store.LoadNotes()
	if err != nil {
		t.Fatalf("LoadNotes() error = %v", err)
	}

	if len(out) != len(in) {
		t.Fatalf("LoadNotes() len = %d, want %d", len(out), len(in))
	}
	if out[0].ID != in[0].ID || out[1].ID != in[1].ID {
		t.Fatalf("LoadNotes() IDs mismatch: got %q, %q", out[0].ID, out[1].ID)
	}
}

func TestFileNoteStoreLoadMissingReturnsEmpty(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "notes.json")
	store := NewFileNoteStore(path)

	out, err := store.LoadNotes()
	if err != nil {
		t.Fatalf("LoadNotes() error = %v", err)
	}
	if len(out) != 0 {
		t.Fatalf("LoadNotes() len = %d, want 0", len(out))
	}
}

func TestFileNoteStoreSaveOverwritesFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "notes.json")
	store := NewFileNoteStore(path)

	first := []model.Note{{ID: "n1", Content: "first", CreatedAt: "2026-02-17T15:04:05Z", UpdatedAt: "2026-02-17T15:04:05Z"}}
	second := []model.Note{{ID: "n2", Content: "second", CreatedAt: "2026-02-17T16:04:05Z", UpdatedAt: "2026-02-17T16:04:05Z"}}

	if err := store.SaveNotes(first); err != nil {
		t.Fatalf("SaveNotes(first) error = %v", err)
	}
	if err := store.SaveNotes(second); err != nil {
		t.Fatalf("SaveNotes(second) error = %v", err)
	}

	out, err := store.LoadNotes()
	if err != nil {
		t.Fatalf("LoadNotes() error = %v", err)
	}
	if len(out) != 1 || out[0].ID != "n2" {
		t.Fatalf("LoadNotes() got %#v, want only n2", out)
	}
}
