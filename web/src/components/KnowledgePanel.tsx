import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api";
import type { KnowledgeBase, KnowledgeFile } from "../types";
import { IconBook, IconChevronLeft, IconPlus, IconTrash } from "./icons";

const inputCls =
  "w-full rounded-lg border border-line bg-canvas px-2.5 py-1.5 text-sm outline-none placeholder:text-faint focus:border-faint";
const primaryBtn =
  "rounded-full bg-ink px-3 py-1.5 text-xs font-medium text-canvas transition-opacity hover:opacity-80 disabled:opacity-40";
const ghostBtn =
  "rounded-full border border-line px-3 py-1.5 text-xs hover:bg-raised disabled:opacity-40";

// Wissensbasen verwalten (wie die Knowledge-Bases von Open WebUI):
// Dateien hochladen, Chunks einsehen, Basen löschen.
export function KnowledgePanel({ onBack }: { onBack: () => void }) {
  const [kbs, setKbs] = useState<KnowledgeBase[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [newName, setNewName] = useState("");
  const [adding, setAdding] = useState(false);
  const [openId, setOpenId] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      setKbs(await api.knowledge.list());
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    load();
  }, [load]);

  const create = async () => {
    if (!newName.trim()) return;
    setError(null);
    try {
      await api.knowledge.create(newName.trim());
      setNewName("");
      setAdding(false);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  const remove = async (kb: KnowledgeBase) => {
    if (!window.confirm(`Wissensbasis „${kb.name}“ mit allen Dateien löschen?`)) return;
    setError(null);
    try {
      await api.knowledge.remove(kb.id);
      if (openId === kb.id) setOpenId(null);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <div className="flex h-full flex-col bg-canvas">
      <header className="flex items-center gap-2 border-b border-line px-3 py-2.5">
        <button
          onClick={onBack}
          title="Zurück zum Chat"
          className="rounded-lg p-1.5 text-soft transition-colors hover:bg-raised hover:text-ink"
        >
          <IconChevronLeft />
        </button>
        <h1 className="text-sm font-semibold">Wissensbasen</h1>
      </header>
      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-3xl p-6">
          <div className="mb-4 flex items-center justify-between gap-3">
            <div>
              <h2 className="text-base font-semibold">Wissensbasen</h2>
              <p className="text-xs text-soft">
                Textdateien als Kontext für Chats — Retrieval über Embeddings des Providers.
              </p>
            </div>
            <button
              onClick={() => setAdding((v) => !v)}
              className={`flex items-center gap-1.5 ${primaryBtn}`}
            >
              <IconPlus className="h-3.5 w-3.5" /> Neue Wissensbasis
            </button>
          </div>
          {error && (
            <p className="mb-3 rounded-lg border border-line bg-raised px-3 py-2 text-xs text-danger">
              {error}
            </p>
          )}
          {adding && (
            <div className="mb-3 flex gap-2">
              <input
                autoFocus
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") create();
                }}
                placeholder="Name der Wissensbasis"
                className={inputCls}
              />
              <button onClick={create} disabled={!newName.trim()} className={primaryBtn}>
                Anlegen
              </button>
            </div>
          )}
          <div className="space-y-2">
            {(kbs ?? []).map((kb) => (
              <KbCard
                key={kb.id}
                kb={kb}
                open={openId === kb.id}
                onToggle={() => setOpenId(openId === kb.id ? null : kb.id)}
                onDelete={() => remove(kb)}
                onChanged={load}
                onError={setError}
              />
            ))}
            {(kbs ?? []).length === 0 && (
              <p className="py-6 text-center text-xs text-faint">
                Noch keine Wissensbasen — lege eine an und lade Textdateien hoch.
              </p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function KbCard({
  kb,
  open,
  onToggle,
  onDelete,
  onChanged,
  onError,
}: {
  kb: KnowledgeBase;
  open: boolean;
  onToggle: () => void;
  onDelete: () => void;
  onChanged: () => void;
  onError: (msg: string) => void;
}) {
  const [files, setFiles] = useState<KnowledgeFile[] | null>(null);
  const [busy, setBusy] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);

  const loadFiles = useCallback(async () => {
    try {
      setFiles(await api.knowledge.files(kb.id));
    } catch (e) {
      onError((e as Error).message);
    }
  }, [kb.id, onError]);
  useEffect(() => {
    if (open) loadFiles();
  }, [open, loadFiles]);

  const upload = async (file: File) => {
    setBusy(true);
    onError("");
    try {
      await api.knowledge.upload(kb.id, file);
      await loadFiles();
      onChanged();
    } catch (e) {
      onError((e as Error).message);
    } finally {
      setBusy(false);
      if (fileRef.current) fileRef.current.value = "";
    }
  };

  const removeFile = async (f: KnowledgeFile) => {
    onError("");
    try {
      await api.knowledge.deleteFile(f.id);
      await loadFiles();
      onChanged();
    } catch (e) {
      onError((e as Error).message);
    }
  };

  return (
    <div className="rounded-xl border border-line bg-surface p-3">
      <div className="flex items-center gap-2">
        <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar">
          <IconBook className="h-4 w-4 text-soft" />
        </span>
        <button onClick={onToggle} className="min-w-0 flex-1 text-left">
          <div className="truncate text-sm font-medium">{kb.name}</div>
          <div className="text-xs text-soft">
            {kb.fileCount} Datei(en) · {kb.chunkCount} Chunk(s)
          </div>
        </button>
        <button
          onClick={() => fileRef.current?.click()}
          disabled={busy}
          className={ghostBtn}
          title="Textdatei hochladen"
        >
          {busy ? "Lädt …" : "Datei hochladen"}
        </button>
        <input
          ref={fileRef}
          type="file"
          accept=".txt,.md,.csv,.json,.log,text/*"
          className="hidden"
          onChange={(e) => {
            const f = e.target.files?.[0];
            if (f) upload(f);
          }}
        />
        <button
          title="Wissensbasis löschen"
          onClick={onDelete}
          className="rounded p-1.5 text-soft hover:bg-raised hover:text-danger"
        >
          <IconTrash className="h-3.5 w-3.5" />
        </button>
      </div>
      {open && (
        <div className="mt-2 space-y-1 pl-10">
          {(files ?? []).map((f) => (
            <div key={f.id} className="flex items-center gap-2 text-xs">
              <IconBook className="h-3 w-3 shrink-0 text-faint" />
              <span className="min-w-0 flex-1 truncate">{f.name}</span>
              <span className="shrink-0 text-faint">{f.chunkCount} Chunk(s)</span>
              <button
                title="Datei löschen"
                onClick={() => removeFile(f)}
                className="rounded p-1 text-faint hover:bg-raised hover:text-danger"
              >
                <IconTrash className="h-3 w-3" />
              </button>
            </div>
          ))}
          {files !== null && files.length === 0 && (
            <p className="text-xs text-faint">Noch keine Dateien.</p>
          )}
        </div>
      )}
    </div>
  );
}