package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"daily-ideas/internal/model"
	"daily-ideas/internal/storage"

	"github.com/google/uuid"
)

type noteStore interface {
	LoadNotes() ([]model.Note, error)
	SaveNotes([]model.Note) error
}

// App struct
type App struct {
	ctx    context.Context
	store  noteStore
	mu     sync.Mutex
	loaded bool
	notes  []model.Note
}

// NewApp creates a new App application struct
func NewApp() *App {
	store, err := storage.NewDefaultFileNoteStore()
	if err != nil {
		// Fallback path in case OS directory resolution fails.
		store = storage.NewFileNoteStore("notes.json")
	}

	return &App{store: store}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) GetNotes(showArchived bool, query string) ([]model.Note, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.ensureLoaded(); err != nil {
		return nil, err
	}

	filtered := make([]model.Note, 0, len(a.notes))
	needle := strings.ToLower(strings.TrimSpace(query))
	for _, note := range a.notes {
		if !showArchived && note.ArchivedAt != nil {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(note.Content), needle) {
			continue
		}
		filtered = append(filtered, note)
	}

	sortNotesByUpdatedAtDesc(filtered)
	return filtered, nil
}

func (a *App) CreateNote() (model.Note, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.ensureLoaded(); err != nil {
		return model.Note{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	note := model.Note{
		ID:        uuid.NewString(),
		Content:   "",
		CreatedAt: now,
		UpdatedAt: now,
	}

	a.notes = append(a.notes, note)
	sortNotesByUpdatedAtDesc(a.notes)
	return note, nil
}

func (a *App) UpdateNote(id, content string) (model.Note, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.ensureLoaded(); err != nil {
		return model.Note{}, err
	}

	for i := range a.notes {
		if a.notes[i].ID == id {
			a.notes[i].Content = content
			a.notes[i].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			sortNotesByUpdatedAtDesc(a.notes)
			return a.notes[i], nil
		}
	}
	return model.Note{}, fmt.Errorf("note not found: %s", id)
}

func (a *App) ArchiveNote(id string) (model.Note, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.ensureLoaded(); err != nil {
		return model.Note{}, err
	}

	for i := range a.notes {
		if a.notes[i].ID == id {
			now := time.Now().UTC().Format(time.RFC3339)
			a.notes[i].ArchivedAt = &now
			a.notes[i].UpdatedAt = now
			sortNotesByUpdatedAtDesc(a.notes)
			return a.notes[i], nil
		}
	}
	return model.Note{}, fmt.Errorf("note not found: %s", id)
}

func (a *App) SaveNotes() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.ensureLoaded(); err != nil {
		return err
	}
	return a.store.SaveNotes(a.notes)
}

func (a *App) ensureLoaded() error {
	if a.loaded {
		return nil
	}

	notes, err := a.store.LoadNotes()
	if err != nil {
		return err
	}
	a.notes = notes
	a.loaded = true
	return nil
}

func sortNotesByUpdatedAtDesc(notes []model.Note) {
	sort.Slice(notes, func(i, j int) bool {
		it := parseRFC3339(notes[i].UpdatedAt)
		jt := parseRFC3339(notes[j].UpdatedAt)
		return it.After(jt)
	})
}

func parseRFC3339(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return t
}

func (a *App) Shutdown(_ context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.loaded {
		return
	}
	_ = a.store.SaveNotes(a.notes)
}
