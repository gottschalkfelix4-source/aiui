import { useState } from "react";
import type { Message } from "../types";
import { Markdown } from "./Markdown";

interface Props {
  message: Message;
  variantCount: number;
  onEdit: (id: string, content: string) => void;
  onRegenerate: (id: string) => void;
  onVariant: (msg: Message, dir: -1 | 1) => void;
}

export function MessageItem({ message: m, variantCount, onEdit, onRegenerate, onVariant }: Props) {
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(m.content);
  const [copied, setCopied] = useState(false);

  const copy = async () => {
    await navigator.clipboard.writeText(m.content);
    setCopied(true);
    setTimeout(() => setCopied(false), 1200);
  };

  const startEdit = () => {
    setDraft(m.content);
    setEditing(true);
  };

  const saveEdit = () => {
    setEditing(false);
    if (draft.trim() && draft !== m.content) onEdit(m.id, draft);
  };

  return (
    <div className="group flex gap-3 px-4 py-3 hover:bg-zinc-900/40" data-role={m.role} data-message-id={m.id}>
      <div
        className={`mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-xs font-semibold ${
          m.role === "user" ? "bg-emerald-700" : "bg-zinc-700"
        }`}
      >
        {m.role === "user" ? "Du" : "AI"}
      </div>

      <div className="min-w-0 flex-1">
        <div className="mb-1 flex items-center gap-2 text-xs text-zinc-500">
          <span className="font-medium text-zinc-400">{m.role === "user" ? "Du" : m.model || "Assistent"}</span>
          {variantCount > 1 && (
            <span className="flex items-center gap-0.5" data-variants>
              <button
                title="Vorherige Version"
                onClick={() => onVariant(m, -1)}
                className="rounded px-1 hover:bg-zinc-800 hover:text-zinc-200"
              >
                ‹
              </button>
              <span>
                {variantCount} Varianten
              </span>
              <button
                title="Nächste Version"
                onClick={() => onVariant(m, 1)}
                className="rounded px-1 hover:bg-zinc-800 hover:text-zinc-200"
              >
                ›
              </button>
            </span>
          )}
        </div>

        {editing ? (
          <div className="space-y-2">
            <textarea
              autoFocus
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) saveEdit();
                if (e.key === "Escape") setEditing(false);
              }}
              rows={Math.min(12, draft.split("\n").length + 1)}
              className="w-full resize rounded-lg border border-zinc-700 bg-zinc-900 p-2 text-sm outline-none focus:border-emerald-500"
            />
            <div className="flex gap-2">
              <button
                onClick={saveEdit}
                className="rounded-lg bg-emerald-600 px-3 py-1 text-xs font-medium hover:bg-emerald-500"
              >
                Speichern &amp; neu antworten
              </button>
              <button
                onClick={() => setEditing(false)}
                className="rounded-lg border border-zinc-700 px-3 py-1 text-xs hover:bg-zinc-800"
              >
                Abbrechen
              </button>
            </div>
          </div>
        ) : m.role === "user" ? (
          <div className="whitespace-pre-wrap break-words rounded-lg bg-zinc-800/70 px-3 py-2 text-sm">
            {m.content}
          </div>
        ) : (
          <div className="break-words text-sm" data-content>
            <Markdown content={m.content} />
          </div>
        )}

        {m.error && (
          <p className="mt-1 rounded-lg border border-red-900 bg-red-950/50 px-2 py-1 text-xs text-red-400">
            Fehler: {m.error}
          </p>
        )}

        {!editing && (
          <div className="mt-1 flex gap-1 opacity-0 transition-opacity group-hover:opacity-100">
            <button title="Kopieren" onClick={copy} className="rounded px-1.5 py-0.5 text-xs text-zinc-500 hover:bg-zinc-800 hover:text-zinc-200">
              {copied ? "✓" : "Kopieren"}
            </button>
            {m.role === "user" && (
              <button title="Bearbeiten" onClick={startEdit} className="rounded px-1.5 py-0.5 text-xs text-zinc-500 hover:bg-zinc-800 hover:text-zinc-200">
                Bearbeiten
              </button>
            )}
            {m.role === "assistant" && (
              <button
                title="Neu generieren"
                onClick={() => onRegenerate(m.id)}
                className="rounded px-1.5 py-0.5 text-xs text-zinc-500 hover:bg-zinc-800 hover:text-zinc-200"
              >
                ⟳ Neu generieren
              </button>
            )}
          </div>
        )}
      </div>
    </div>
  );
}