import { useState } from "react";
import type { ReactNode } from "react";
import type { Message } from "../types";
import { Markdown } from "./Markdown";
import { IconBolt, IconCheck, IconChevronLeft, IconChevronRight, IconCopy, IconPencil, IconRefresh, IconSpeaker, IconStop, IconUser } from "./icons";

interface Props {
  message: Message;
  variantCount: number;
  onEdit: (id: string, content: string) => void;
  onRegenerate: (id: string) => void;
  onVariant: (msg: Message, dir: -1 | 1) => void;
  onSpeak?: (m: Message) => void;
  speaking?: boolean;
  // Einstieg-Animation; false für die Nachricht, die direkt aus dem
  // Stream entsteht (sonst flackert sie beim Übergabe vom Platzhalter).
  enter?: boolean;
}

function ActionButton({
  onClick,
  title,
  children,
}: {
  onClick: () => void;
  title: string;
  children: ReactNode;
}) {
  return (
    <button
      title={title}
      onClick={onClick}
      className="flex items-center gap-1 rounded-lg px-2 py-1 text-xs text-soft transition-colors hover:bg-raised hover:text-ink"
    >
      {children}
    </button>
  );
}

export function MessageItem({ message: m, variantCount, onEdit, onRegenerate, onVariant, onSpeak, speaking, enter = true }: Props) {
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

  const variants = variantCount > 1 && (
    <span className="flex items-center gap-0.5 text-xs text-soft" data-variants>
      <button
        title="Vorherige Version"
        onClick={() => onVariant(m, -1)}
        className="rounded p-0.5 hover:bg-raised hover:text-ink"
      >
        <IconChevronLeft className="h-3.5 w-3.5" />
      </button>
      <span className="px-0.5">{variantCount} Varianten</span>
      <button
        title="Nächste Version"
        onClick={() => onVariant(m, 1)}
        className="rounded p-0.5 hover:bg-raised hover:text-ink"
      >
        <IconChevronRight className="h-3.5 w-3.5" />
      </button>
    </span>
  );

  // ---------------------------------------------------------- User-Nachricht
  if (m.role === "user") {
    return (
      <div className={`group flex justify-end gap-3 py-3 ${enter ? "msg-enter" : ""}`} data-role="user" data-message-id={m.id}>
        <div className="flex max-w-[75%] flex-col items-end">
          {editing ? (
            <div className="w-full space-y-2">
              <textarea
                autoFocus
                value={draft}
                onChange={(e) => setDraft(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) saveEdit();
                  if (e.key === "Escape") setEditing(false);
                }}
                rows={Math.min(12, draft.split("\n").length + 1)}
                className="w-full resize rounded-xl border border-line bg-surface p-3 text-[15px] outline-none focus:border-faint"
              />
              <div className="flex justify-end gap-2">
                <button
                  onClick={saveEdit}
                  className="rounded-full bg-ink px-3 py-1.5 text-xs font-medium text-canvas transition-opacity hover:opacity-80"
                >
                  Speichern &amp; neu antworten
                </button>
                <button
                  onClick={() => setEditing(false)}
                  className="rounded-full border border-line px-3 py-1.5 text-xs transition-colors hover:bg-raised"
                >
                  Abbrechen
                </button>
              </div>
            </div>
          ) : (
            <div className="whitespace-pre-wrap break-words rounded-2xl rounded-br-md bg-raised px-4 py-2.5 text-[15px] leading-relaxed">
              {m.content}
            </div>
          )}

          {m.error && (
            <p className="mt-1 rounded-lg border border-line bg-raised px-2 py-1 text-xs text-danger">
              Fehler: {m.error}
            </p>
          )}

          {!editing && (
            <div className="mt-1 flex gap-1 opacity-0 transition-opacity group-hover:opacity-100">
              <ActionButton title="Kopieren" onClick={copy}>
                {copied ? <IconCheck className="h-3.5 w-3.5" /> : <IconCopy className="h-3.5 w-3.5" />}
                {copied ? "Kopiert" : "Kopieren"}
              </ActionButton>
              <ActionButton title="Bearbeiten" onClick={startEdit}>
                <IconPencil className="h-3.5 w-3.5" />
                Bearbeiten
              </ActionButton>
            </div>
          )}
        </div>
        <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar text-soft">
          <IconUser className="h-4 w-4" />
        </div>
      </div>
    );
  }

  // ------------------------------------------------------ Assistent-Nachricht
  return (
    <div className={`group flex gap-3 py-3 ${enter ? "msg-enter" : ""}`} data-role="assistant" data-message-id={m.id}>
      <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar text-soft">
        <IconBolt className="h-4 w-4" />
      </div>

      <div className="min-w-0 flex-1">
        <div className="mb-1 flex items-center gap-2 text-xs text-soft">
          <span className="font-medium text-ink/80">{m.model || "Assistent"}</span>
          {variants}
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
              className="w-full resize rounded-xl border border-line bg-surface p-3 font-mono text-sm outline-none focus:border-faint"
            />
            <div className="flex gap-2">
              <button
                onClick={saveEdit}
                className="rounded-full bg-ink px-3 py-1.5 text-xs font-medium text-canvas transition-opacity hover:opacity-80"
              >
                Speichern &amp; neu antworten
              </button>
              <button
                onClick={() => setEditing(false)}
                className="rounded-full border border-line px-3 py-1.5 text-xs transition-colors hover:bg-raised"
              >
                Abbrechen
              </button>
            </div>
          </div>
        ) : (
          <div className="break-words" data-content>
            <Markdown content={m.content} />
          </div>
        )}

        {m.error && (
          <p className="mt-1 rounded-lg border border-line bg-raised px-2 py-1 text-xs text-danger">
            Fehler: {m.error}
          </p>
        )}

        {!editing && (
          <div className="mt-1 flex gap-1 opacity-0 transition-opacity group-hover:opacity-100">
            {onSpeak && (
              <ActionButton title={speaking ? "Vorlesen stoppen" : "Vorlesen"} onClick={() => onSpeak(m)}>
                {speaking ? <IconStop className="h-3.5 w-3.5" /> : <IconSpeaker className="h-3.5 w-3.5" />}
                {speaking ? "Stopp" : "Vorlesen"}
              </ActionButton>
            )}
            <ActionButton title="Kopieren" onClick={copy}>
              {copied ? <IconCheck className="h-3.5 w-3.5" /> : <IconCopy className="h-3.5 w-3.5" />}
              {copied ? "Kopiert" : "Kopieren"}
            </ActionButton>
            <ActionButton title="Neu generieren" onClick={() => onRegenerate(m.id)}>
              <IconRefresh className="h-3.5 w-3.5" />
              Neu generieren
            </ActionButton>
          </div>
        )}
      </div>
    </div>
  );
}