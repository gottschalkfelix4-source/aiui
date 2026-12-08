import { useState } from "react";
import type { Chat } from "../types";

interface Props {
  chats: Chat[];
  activeId: string | null;
  onSelect: (id: string) => void;
  onNew: () => void;
  onRename: (id: string, title: string) => void;
  onDelete: (id: string) => void;
}

export function Sidebar({ chats, activeId, onSelect, onNew, onRename, onDelete }: Props) {
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editValue, setEditValue] = useState("");

  const startEdit = (c: Chat) => {
    setEditingId(c.id);
    setEditValue(c.title);
  };

  const commitEdit = () => {
    if (editingId && editValue.trim()) onRename(editingId, editValue.trim());
    setEditingId(null);
  };

  return (
    <aside className="flex h-full w-64 shrink-0 flex-col border-r border-zinc-800 bg-zinc-900/50">
      <div className="p-3">
        <button
          onClick={onNew}
          className="w-full rounded-lg bg-emerald-600 px-3 py-2 text-sm font-medium hover:bg-emerald-500"
        >
          + Neuer Chat
        </button>
      </div>
      <nav className="flex-1 space-y-0.5 overflow-y-auto px-2 pb-2">
        {chats.map((c) => (
          <div
            key={c.id}
            className={`group flex cursor-pointer items-center gap-1 rounded-lg px-2 py-1.5 text-sm ${
              c.id === activeId ? "bg-zinc-800" : "hover:bg-zinc-800/50"
            }`}
            onClick={() => onSelect(c.id)}
          >
            {editingId === c.id ? (
              <input
                autoFocus
                value={editValue}
                onChange={(e) => setEditValue(e.target.value)}
                onBlur={commitEdit}
                onKeyDown={(e) => {
                  if (e.key === "Enter") commitEdit();
                  if (e.key === "Escape") setEditingId(null);
                }}
                onClick={(e) => e.stopPropagation()}
                className="w-full rounded border border-zinc-600 bg-zinc-800 px-1 py-0.5 text-sm outline-none"
              />
            ) : (
              <>
                <span className="flex-1 truncate" onDoubleClick={(e) => { e.stopPropagation(); startEdit(c); }}>
                  {c.title}
                </span>
                <button
                  title="Umbenennen"
                  onClick={(e) => { e.stopPropagation(); startEdit(c); }}
                  className="hidden rounded px-1 text-zinc-500 hover:text-zinc-200 group-hover:block"
                >
                  ✎
                </button>
                <button
                  title="Löschen"
                  onClick={(e) => { e.stopPropagation(); onDelete(c.id); }}
                  className="hidden rounded px-1 text-zinc-500 hover:text-red-400 group-hover:block"
                >
                  ✕
                </button>
              </>
            )}
          </div>
        ))}
        {chats.length === 0 && (
          <p className="px-2 py-4 text-center text-xs text-zinc-500">Noch keine Chats</p>
        )}
      </nav>
      <div className="border-t border-zinc-800 p-3 text-xs text-zinc-500">
        ⚡ aiui — schnell &amp; schlank
      </div>
    </aside>
  );
}