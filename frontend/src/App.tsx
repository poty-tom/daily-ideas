import { useCallback, useEffect, useMemo, useState } from "react";
import "./App.css";
import { archiveNote, createNote, getNotes, type Note, saveNotes, updateNote } from "./api/notes";

function normalizeTitle(content: string): string {
  const line = content.replace(/\s+/g, " ").trim();
  if (!line) {
    return "（無題）";
  }
  return line.length <= 40 ? line : `${line.slice(0, 40)}...`;
}

function formatDateLocal(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return new Intl.DateTimeFormat("ja-JP", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).format(date);
}

function App() {
  const [notes, setNotes] = useState<Note[]>([]);
  const [selectedNoteId, setSelectedNoteId] = useState<string | null>(null);
  const [draft, setDraft] = useState("");
  const [isDirty, setIsDirty] = useState(false);
  const [query, setQuery] = useState("");
  const [showArchived, setShowArchived] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const selectedNote = useMemo(
    () => notes.find((note) => note.id === selectedNoteId) ?? null,
    [notes, selectedNoteId],
  );

  const fetchNotes = useCallback(
    async (
      preferredId?: string | null,
      forceSyncDraft = false,
      override?: { query?: string; showArchived?: boolean },
    ): Promise<void> => {
      try {
        const activeQuery = override?.query ?? query;
        const activeShowArchived = override?.showArchived ?? showArchived;
        const fetched = await getNotes(activeShowArchived, activeQuery);
        setNotes(fetched);

        const requestedId = preferredId ?? selectedNoteId;
        const nextSelectedId = requestedId && fetched.some((note) => note.id === requestedId)
          ? requestedId
          : (fetched[0]?.id ?? null);

        setSelectedNoteId(nextSelectedId);
        const nextSelected = fetched.find((note) => note.id === nextSelectedId) ?? null;

        if (!nextSelected) {
          setDraft("");
          setIsDirty(false);
          return;
        }

        if (forceSyncDraft || nextSelectedId !== selectedNoteId || !isDirty) {
          setDraft(nextSelected.content);
          setIsDirty(false);
        }
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : "ノート取得に失敗しました");
      }
    },
    [isDirty, query, selectedNoteId, showArchived],
  );

  useEffect(() => {
    void fetchNotes();
  }, [fetchNotes]);

  const onSelectNote = useCallback(
    (note: Note): void => {
      if (isDirty && !window.confirm("未保存の変更があります。破棄して切り替えますか？")) {
        return;
      }
      setSelectedNoteId(note.id);
      setDraft(note.content);
      setIsDirty(false);
    },
    [isDirty],
  );

  const onCreate = useCallback(async (): Promise<void> => {
    try {
      const created = await createNote();
      setQuery("");
      setShowArchived(false);
      await fetchNotes(created.id, true, { query: "", showArchived: false });
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "ノート作成に失敗しました");
    }
  }, [fetchNotes]);

  const onSave = useCallback(async (): Promise<void> => {
    if (!selectedNoteId) {
      return;
    }
    try {
      await updateNote(selectedNoteId, draft);
      await saveNotes();
      await fetchNotes(selectedNoteId, true);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "保存に失敗しました");
    }
  }, [draft, fetchNotes, selectedNoteId]);

  const onArchive = useCallback(async (): Promise<void> => {
    if (!selectedNoteId) {
      return;
    }
    try {
      await archiveNote(selectedNoteId);
      await saveNotes();
      await fetchNotes(null, true);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "アーカイブに失敗しました");
    }
  }, [fetchNotes, selectedNoteId]);

  return (
    <div className="app-shell">
      <header className="toolbar">
        <input
          className="search-input"
          type="search"
          placeholder="検索"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
        />
        <label className="archived-toggle">
          <input
            type="checkbox"
            checked={showArchived}
            onChange={(event) => setShowArchived(event.target.checked)}
          />
          アーカイブ表示
        </label>
        <button className="action-btn" type="button" disabled={!selectedNoteId || !isDirty} onClick={() => void onSave()}>
          保存
        </button>
        <button className="action-btn danger" type="button" disabled={!selectedNoteId} onClick={() => void onArchive()}>
          アーカイブ
        </button>
      </header>

      {error ? <div className="error-banner">{error}</div> : null}

      <main className="content-grid">
        <aside className="note-list" aria-label="ノート一覧">
          {notes.map((note) => (
            <button
              className={`note-item ${note.id === selectedNoteId ? "active" : ""}`}
              key={note.id}
              type="button"
              onClick={() => onSelectNote(note)}
            >
              <span className="note-title">{normalizeTitle(note.content)}</span>
              <span className="note-date">{formatDateLocal(note.updatedAt)}</span>
            </button>
          ))}
          {notes.length === 0 ? <div className="empty-list">ノートがありません</div> : null}
        </aside>

        <section className="editor-pane" aria-label="エディタ">
          <textarea
            className="editor"
            value={draft}
            placeholder="アイデアを書き留める"
            onChange={(event) => {
              setDraft(event.target.value);
              setIsDirty(selectedNote?.content !== event.target.value);
            }}
            disabled={!selectedNote}
          />
        </section>
      </main>

      <button className="fab" type="button" onClick={() => void onCreate()} aria-label="ノート追加">
        +
      </button>
    </div>
  );
}

export default App;
