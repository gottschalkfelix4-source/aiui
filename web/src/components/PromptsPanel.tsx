import { useCallback, useEffect, useState } from "react";
import { api } from "../api";
import type { Chat, Prompt } from "../types";
import { IconChevronLeft, IconMessage, IconPencil, IconPlus, IconTrash } from "./icons";

const inputCls =
  "w-full rounded-lg border border-line bg-canvas px-2.5 py-1.5 text-sm outline-none placeholder:text-faint focus:border-faint";
const primaryBtn =
  "rounded-full bg-ink px-3 py-1.5 text-xs font-medium text-canvas transition-opacity hover:opacity-80 disabled:opacity-40";
const ghostBtn =
  "rounded-full border border-line px-3 py-1.5 text-xs hover:bg-raised disabled:opacity-40";

export function PromptsPanel({
  onBack,
  role,
  chat,
  onInsert,
  onUseAsSystem,
}: {
  onBack: () => void;
  role: string;
  chat: Chat | null;
  onInsert: (text: string) => void;
  onUseAsSystem: (text: string) => void;
}) {
  const [prompts, setPrompts] = useState<Prompt[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      setPrompts(await api.prompts.list());
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    load();
  }, [load]);

  const globals = (prompts ?? []).filter((p) => p.global);
  const mine = (prompts ?? []).filter((p) => !p.global);
  const canEdit = (p: Prompt) => !p.global || role === "admin";

  const remove = async (p: Prompt) => {
    if (!window.confirm(`Prompt „${p.title}“ wirklich löschen?`)) return;
    setError(null);
    try {
      await api.prompts.delete(p.id);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  const renderCard = (p: Prompt) => (
    <div key={p.id} className="rounded-xl border border-line bg-surface p-3">
      <div className="flex items-center gap-2">
        <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar">
          <IconMessage className="h-4 w-4 text-soft" />
        </span>
        <div className="min-w-0 flex-1">
          <div className="truncate text-sm font-medium">{p.title}</div>
          {p.description && <div className="truncate text-xs text-soft">{p.description}</div>}
        </div>
        {p.global && (
          <span className="rounded-full bg-raised px-2 py-0.5 text-[11px] font-medium">Global</span>
        )}
        <div className="flex items-center gap-1">
          <button
            onClick={() => onInsert(p.content)}
            disabled={!chat}
            title={chat ? "In die Eingabe übernehmen" : "Erst einen Chat öffnen"}
            className={ghostBtn}
          >
            Einfügen
          </button>
          <button
            onClick={() => onUseAsSystem(p.content)}
            disabled={!chat}
            title={chat ? "Als System-Prompt des Chats setzen" : "Erst einen Chat öffnen"}
            className={ghostBtn}
          >
            Als System-Prompt
          </button>
          {canEdit(p) && (
            <>
              <button
                title="Bearbeiten"
                onClick={() => {
                  setEditingId(p.id);
                  setAdding(false);
                }}
                className="rounded p-1.5 text-soft hover:bg-raised hover:text-ink"
              >
                <IconPencil className="h-3.5 w-3.5" />
              </button>
              <button
                title="Löschen"
                onClick={() => remove(p)}
                className="rounded p-1.5 text-soft hover:bg-raised hover:text-danger"
              >
                <IconTrash className="h-3.5 w-3.5" />
              </button>
            </>
          )}
        </div>
      </div>
      <p className="mt-2 whitespace-pre-wrap pl-10 font-mono text-xs text-soft">{p.content}</p>
    </div>
  );

  const editing = (prompts ?? []).find((p) => p.id === editingId);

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
        <h1 className="text-sm font-semibold">Prompts</h1>
      </header>
      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-3xl p-6">
          <div className="mb-4 flex items-center justify-between gap-3">
            <div>
              <h2 className="text-base font-semibold">Prompt-Bibliothek</h2>
              <p className="text-xs text-soft">Wiederverwendbare Eingaben — global oder persönlich.</p>
            </div>
            <button
              onClick={() => {
                setAdding(true);
                setEditingId(null);
              }}
              className={`flex items-center gap-1.5 ${primaryBtn}`}
            >
              <IconPlus className="h-3.5 w-3.5" /> Neuer Prompt
            </button>
          </div>
          {error && (
            <p className="mb-3 rounded-lg border border-line bg-raised px-3 py-2 text-xs text-danger">
              {error}
            </p>
          )}
          {adding && (
            <PromptForm
              onClose={() => setAdding(false)}
              onSaved={() => {
                setAdding(false);
                load();
              }}
            />
          )}
          {editing && (
            <PromptForm
              prompt={editing}
              onClose={() => setEditingId(null)}
              onSaved={() => {
                setEditingId(null);
                load();
              }}
            />
          )}
          {globals.length > 0 && (
            <>
              <div className="mb-2 mt-4 text-[11px] font-medium uppercase tracking-wider text-faint">
                Global
              </div>
              <div className="space-y-2">{globals.map(renderCard)}</div>
            </>
          )}
          <div className="mb-2 mt-4 text-[11px] font-medium uppercase tracking-wider text-faint">
            Meine Prompts
          </div>
          <div className="space-y-2">
            {mine.map(renderCard)}
            {mine.length === 0 && (
              <p className="py-4 text-center text-xs text-faint">Noch keine eigenen Prompts.</p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function PromptForm({
  prompt,
  onClose,
  onSaved,
}: {
  prompt?: Prompt;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [title, setTitle] = useState(prompt?.title ?? "");
  const [description, setDescription] = useState(prompt?.description ?? "");
  const [content, setContent] = useState(prompt?.content ?? "");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      if (prompt) {
        await api.prompts.update(prompt.id, { title, description, content });
      } else {
        await api.prompts.create({ title, description, content });
      }
      onSaved();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="mb-3 space-y-2 rounded-xl border border-line bg-surface p-3">
      <div className="grid gap-2 sm:grid-cols-2">
        <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Titel" className={inputCls} />
        <input
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Beschreibung (optional)"
          className={inputCls}
        />
      </div>
      <textarea
        value={content}
        onChange={(e) => setContent(e.target.value)}
        rows={4}
        placeholder="Prompt-Inhalt"
        className={`${inputCls} resize-y`}
      />
      {error && <p className="text-xs text-danger">{error}</p>}
      <div className="flex gap-2">
        <button onClick={save} disabled={busy || !title.trim() || !content.trim()} className={primaryBtn}>
          Speichern
        </button>
        <button onClick={onClose} className={ghostBtn}>
          Abbrechen
        </button>
      </div>
    </div>
  );
}