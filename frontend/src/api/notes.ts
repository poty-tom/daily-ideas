export type Note = {
  id: string;
  content: string;
  createdAt: string;
  updatedAt: string;
  archivedAt?: string | null;
};

type AppBridge = {
  GetNotes: (showArchived: boolean, query: string) => Promise<Note[]>;
  CreateNote: () => Promise<Note>;
  UpdateNote: (id: string, content: string) => Promise<Note>;
  ArchiveNote: (id: string) => Promise<Note>;
  SaveNotes: () => Promise<void>;
};

declare global {
  interface Window {
    go?: {
      main?: {
        App?: AppBridge;
      };
    };
  }
}

function appBridge(): AppBridge {
  const bridge = window.go?.main?.App;
  if (!bridge) {
    throw new Error("Wails bridge is not available");
  }
  return bridge;
}

export function getNotes(showArchived: boolean, query: string): Promise<Note[]> {
  return appBridge().GetNotes(showArchived, query);
}

export function createNote(): Promise<Note> {
  return appBridge().CreateNote();
}

export function updateNote(id: string, content: string): Promise<Note> {
  return appBridge().UpdateNote(id, content);
}

export function archiveNote(id: string): Promise<Note> {
  return appBridge().ArchiveNote(id);
}

export function saveNotes(): Promise<void> {
  return appBridge().SaveNotes();
}
