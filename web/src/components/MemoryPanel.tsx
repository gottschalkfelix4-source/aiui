import { useCallback, useEffect, useState } from "react";
import { api } from "../api";
import type { Memory } from "../types";
import { IconBrain, IconChevronLeft, IconPencil, IconPlus, IconTrash } from "./icons";

const inputCls =
  "w-full rounded-lg border border-line bg-canvas px-2.5 py-1.5 text-sm outline-none placeholder:text-faint focus:border-faint";
const primaryBtn =
  "rounded-full bg-ink px-3 py-1.5 text-xs font-medium text-canvas transition-opacity hover:opacity-80 disabled:opacity-40";
const ghostBtn =
  "rounded-full border border-line px-3 py-1.5 text-xs hover:bg-raised disabled:opacity-40";

// Gedächtnis verwalten (wie das Memory-Feature von Open WebUI): Merknotizen
// über den Nutzer, die dem Assistenten in jedem Chat als Kontext mitgegeben
// werden.
export function MemoryPanel({ onBack }: { onBack: () => void }) {
  const [mems, setMems] = useState<Memory[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [newContent, setNewContent] = useState("");
  const [adding, setAdding] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editValue, setEditValue] = useState("");

  const load = useCallback(async () => {
    try {
      setMems(await api.memories.list());
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    load();
  }, [load]);

  const create = async () => {
    if (!newContent.trim()) return;
    setError(null);
    try {
      await api.memories.create(newContent.trim());
      setNewContent("");
      setAdding(false);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  const saveEdit = async (id: string) => {
    if (!editValue.trim()) return;
    setError(null);
    try {
      await api.memories.update(id, editValue.trim());
      setEditingId(null);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  const remove = async (m: Memory) => {
    if (!window.confirm("Diesen Memory-Eintrag löschen?")) return;
    setError(null);
    try {
      await api.memories.remove(m.id);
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
        <h1 className="text-sm font-semibold">Gedächtnis</h1>
      </header>
      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-3xl p-6">
          <div className="mb-4 flex items-center justify-between gap-3">
            <div>
              <h2 className="text-base font-semibold">Gedächtnis</h2>
              <p className="text-xs text-soft">
                Fakten über dich, die der Assistent in jedem Chat als Kontext berücksichtigt.
              </p>
            </div>
            <button
              onClick={() => setAdding((v) => !v)}
              className={`flex items-center gap-1.5 ${primaryBtn}`}
            >
              <IconPlus className="h-3.5 w-3.5" /> Neuer Eintrag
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
                value={newContent}
                onChange={(e) => setNewContent(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") create();
                }}
                placeholder="z. B. „Ich nutze Unraid und Ollama mit Qwen3."
                className={inputCls}
              />
              <button onClick={create} disabled={!newContent.trim()} className={primaryBtn}>
                Speichern
              </button>
            </div>
          )}
          <div className="space-y-2">
            {(mems ?? []).map((m) => (
              <div
                key={m.id}
                className="group flex items-start gap-2 rounded-xl border border-line bg-surface px-3 py-2.5"
              >
                <span className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar">
                  <IconBrain className="h-3.5 w-3.5 text-soft" />
                </span>
                {editingId === m.id ? (
                  <>
                    <input
                      autoFocus
                      value={editValue}
                      onChange={(e) => setEditValue(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === "Enter") saveEdit(m.id);
                        if (e.key === "Escape") setEditingId(null);
                      }}
                      className={inputCls}
                    />
                    <button
                      onClick={() => saveEdit(m.id)}
                      disabled={!editValue.trim()}
                      className={primaryBtn}
                    >
                      Speichern
                    </button>
                    <button onClick={() => setEditingId(null)} className={ghostBtn}>
                      Abbrechen
                    </button>
                  </>
                ) : (
                  <>
                    <p className="min-w-0 flex-1 whitespace-pre-wrap break-words text-sm">
                      {m.content}
                    </p>
                    <div className="flex shrink-0 gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                      <button
                        title="Bearbeiten"
                        onClick={() => {
                          setEditingId(m.id);
                          setEditValue(m.content);
                        }}
                        className="rounded p-1.5 text-soft hover:bg-raised hover:text-ink"
                      >
                        <IconPencil className="h-3.5 w-3.5" />
                      </button>
                      <button
                        title="Löschen"
                        onClick={() => remove(m)}
                        className="rounded p-1.5 text-soft hover:bg-raised hover:text-danger"
                      >
                        <IconTrash className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </>
                )}
              </div>
            ))}
            {(mems ?? []).length === 0 && (
              <p className="py-6 text-center text-xs text-faint">
                Noch keine Einträge — merke dir hier, was der Assistent über dich wissen soll.
              </p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}