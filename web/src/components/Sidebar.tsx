import { useState, type PointerEvent as ReactPointerEvent } from "react";
import type { Chat } from "../types";
import {
  IconArchive,
  IconBook,
  IconBrain,
  IconChevronDown,
  IconClock,
  IconLogout,
  IconMessage,
  IconMore,
  IconMoon,
  IconPencil,
  IconPin,
  IconPlus,
  IconSearch,
  IconSettings,
  IconSun,
  IconTrash,
  IconUser,
} from "./icons";

interface Props {
  chats: Chat[];
  activeId: string | null;
  onSelect: (id: string) => void;
  onNew: () => void;
  onNewTemp: () => void;
  onRename: (id: string, title: string) => void;
  onDelete: (id: string) => void;
  onTogglePin: (id: string) => void;
  onToggleArchive: (id: string) => void;
  onOpenPrompts: () => void;
  onOpenKnowledge: () => void;
  onOpenMemory: () => void;
  onOpenAccount: () => void;
  query: string;
  onQueryChange: (q: string) => void;
  results: Chat[] | null;
  theme: "light" | "dark";
  onToggleTheme: () => void;
  width: number;
  onResize: (w: number) => void;
  isMobile: boolean;
  userName: string;
  userRole: string;
  authRequired: boolean;
  onOpenAdmin: () => void;
  onLogout: () => void;
}

export function Sidebar({
  chats,
  activeId,
  onSelect,
  onNew,
  onNewTemp,
  onRename,
  onDelete,
  onTogglePin,
  onToggleArchive,
  onOpenPrompts,
  onOpenKnowledge,
  onOpenMemory,
  onOpenAccount,
  query,
  onQueryChange,
  results,
  theme,
  onToggleTheme,
  width,
  onResize,
  isMobile,
  userName,
  userRole,
  authRequired,
  onOpenAdmin,
  onLogout,
}: Props) {
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editValue, setEditValue] = useState("");
  const [menuFor, setMenuFor] = useState<string | null>(null);
  const [userMenu, setUserMenu] = useState(false);

  // Bei aktivem Suchtext liefert der Server die Treffer (Titel + Inhalt),
  // sonst wird lokal nach Titel gefiltert.
  const visible = results ?? chats.filter((c) => c.title.toLowerCase().includes(query.trim().toLowerCase()));
  const pinnedChats = visible.filter((c) => c.pinned && !c.archived);
  const unpinnedChats = visible.filter((c) => !c.pinned && !c.archived);
  const archivedChats = results === null ? chats.filter((c) => c.archived) : [];

  const startEdit = (c: Chat) => {
    setEditingId(c.id);
    setEditValue(c.title);
  };

  const commitEdit = () => {
    if (editingId && editValue.trim()) onRename(editingId, editValue.trim());
    setEditingId(null);
  };

  // Breite per Ziehen anpassen (wie bei Open WebUI: 220–480 px)
  const startResize = (e: ReactPointerEvent<HTMLDivElement>) => {
    e.preventDefault();
    const startX = e.clientX;
    const startW = width;
    const move = (ev: PointerEvent) =>
      onResize(Math.min(480, Math.max(220, startW + ev.clientX - startX)));
    const up = () => {
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerup", up);
      document.body.style.userSelect = "";
    };
    window.addEventListener("pointermove", move);
    window.addEventListener("pointerup", up);
    document.body.style.userSelect = "none";
  };

  const renderRow = (c: Chat) => (
    <div
      key={c.id}
      className={`group relative flex cursor-pointer items-center gap-1 rounded-lg pl-2 pr-1 text-sm ${
        c.id === activeId ? "bg-raised font-medium" : "hover:bg-raised/60"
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
          className="my-1 w-full rounded border border-line bg-canvas px-1.5 py-0.5 text-sm outline-none focus:border-faint"
        />
      ) : (
        <>
          {c.pinned && <IconPin className="h-3 w-3 shrink-0 text-faint" />}
          <span
            className="flex-1 truncate py-1.5"
            onDoubleClick={(e) => {
              e.stopPropagation();
              startEdit(c);
            }}
          >
            {c.title}
          </span>
          <button
            title="Chat-Menü"
            onClick={(e) => {
              e.stopPropagation();
              setMenuFor(menuFor === c.id ? null : c.id);
            }}
            className={`rounded p-1 text-faint transition-opacity hover:text-ink ${
              menuFor === c.id ? "" : "opacity-0 group-hover:opacity-100"
            }`}
          >
            <IconMore className="h-3.5 w-3.5" />
          </button>
          {menuFor === c.id && (
            <>
              <div className="fixed inset-0 z-10" onClick={(e) => { e.stopPropagation(); setMenuFor(null); }} />
              <div
                className="absolute right-1 top-full z-20 mt-1 w-44 rounded-xl border border-line bg-surface p-1 shadow-lg"
                onClick={(e) => e.stopPropagation()}
              >
                <button
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                  onClick={() => {
                    setMenuFor(null);
                    onTogglePin(c.id);
                  }}
                >
                  <IconPin className="h-3.5 w-3.5" />
                  {c.pinned ? "Lospinnen" : "Anpinnen"}
                </button>
                <button
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                  onClick={() => {
                    setMenuFor(null);
                    onToggleArchive(c.id);
                  }}
                >
                  <IconArchive className="h-3.5 w-3.5" />
                  {c.archived ? "Wiederherstellen" : "Archivieren"}
                </button>
                <button
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                  onClick={() => {
                    setMenuFor(null);
                    startEdit(c);
                  }}
                >
                  <IconPencil className="h-3.5 w-3.5" />
                  Umbenennen
                </button>
                <button
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm text-danger hover:bg-raised"
                  onClick={() => {
                    setMenuFor(null);
                    onDelete(c.id);
                  }}
                >
                  <IconTrash className="h-3.5 w-3.5" />
                  Löschen
                </button>
              </div>
            </>
          )}
        </>
      )}
    </div>
  );

  return (
    <aside
      className={
        isMobile
          ? "fixed inset-y-0 left-0 z-40 flex w-[280px] shrink-0 flex-col border-r border-line bg-sidebar shadow-2xl"
          : "relative z-20 flex h-full shrink-0 flex-col border-r border-line bg-sidebar"
      }
      style={isMobile ? undefined : { width }}
    >
      {/* Oben: Neuer Chat + Suche */}
      <div className="space-y-2 p-3">
        <div className="flex items-center gap-1">
          <button
            onClick={onNew}
            className="flex flex-1 items-center gap-2 rounded-lg px-2 py-2 text-sm font-medium transition-colors hover:bg-raised"
          >
            <IconPlus />
            Neuer Chat
          </button>
          <button
            onClick={onNewTemp}
            title="Neuer temporärer Chat — wird nicht gespeichert"
            className="rounded-lg p-2 text-faint transition-colors hover:bg-raised hover:text-ink"
          >
            <IconClock />
          </button>
        </div>
        <div className="relative">
          <IconSearch className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-faint" />
          <input
            value={query}
            onChange={(e) => onQueryChange(e.target.value)}
            placeholder="Chats durchsuchen"
            className="w-full rounded-lg border border-line bg-canvas py-1.5 pl-8 pr-2 text-sm outline-none placeholder:text-faint focus:border-faint"
          />
        </div>
      </div>

      <nav className="flex-1 space-y-0.5 overflow-y-auto px-2 pb-2">
        {pinnedChats.length > 0 && (
          <div className="px-4 pb-1 pt-2 text-[11px] font-medium uppercase tracking-wider text-faint">
            Angepinnt
          </div>
        )}
        {pinnedChats.map(renderRow)}
        {unpinnedChats.length > 0 && (
          <div className="px-4 pb-1 pt-2 text-[11px] font-medium uppercase tracking-wider text-faint">
            Chats
          </div>
        )}
        {unpinnedChats.map(renderRow)}
        {archivedChats.length > 0 && (
          <div className="px-4 pb-1 pt-2 text-[11px] font-medium uppercase tracking-wider text-faint">
            Archiv
          </div>
        )}
        {archivedChats.map(renderRow)}
        {visible.length === 0 && archivedChats.length === 0 && (
          <p className="px-2 py-4 text-center text-xs text-faint">
            {chats.length === 0 ? "Noch keine Chats" : "Keine Treffer"}
          </p>
        )}
      </nav>

      {/* Unten: Benutzermenü (Theme, Admin-Panel, Abmelden) */}
      <div className="border-t border-line p-2">
        <div className="relative">
          <button
            onClick={() => setUserMenu((v) => !v)}
            title="Benutzermenü"
            className="flex w-full items-center gap-2 rounded-lg px-2 py-2 text-sm transition-colors hover:bg-raised"
          >
            <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full border border-line bg-canvas text-xs font-semibold">
              {(userName || "L").slice(0, 1).toUpperCase()}
            </span>
            <span className="min-w-0 flex-1 truncate text-left text-soft">{userName || "Lokal"}</span>
            <IconChevronDown
              className={`h-3.5 w-3.5 text-faint transition-transform ${userMenu ? "rotate-180" : ""}`}
            />
          </button>
          {userMenu && (
            <>
              <div className="fixed inset-0 z-10" onClick={() => setUserMenu(false)} />
              <div className="absolute bottom-full left-0 z-20 mb-1 w-full rounded-xl border border-line bg-surface p-1 shadow-lg">
                {authRequired && (
                  <button
                    className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                    onClick={() => {
                      setUserMenu(false);
                      onOpenAccount();
                    }}
                  >
                    <IconUser className="h-3.5 w-3.5" /> Konto
                  </button>
                )}
                <button
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                  onClick={() => {
                    setUserMenu(false);
                    onOpenKnowledge();
                  }}
                >
                  <IconBook className="h-3.5 w-3.5" /> Wissensbasen
                </button>
                <button
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                  onClick={() => {
                    setUserMenu(false);
                    onOpenMemory();
                  }}
                >
                  <IconBrain className="h-3.5 w-3.5" /> Gedächtnis
                </button>
                <button
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                  onClick={() => {
                    setUserMenu(false);
                    onOpenPrompts();
                  }}
                >
                  <IconMessage className="h-3.5 w-3.5" /> Prompts
                </button>
                {userRole === "admin" && (
                  <button
                    className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                    onClick={() => {
                      setUserMenu(false);
                      onOpenAdmin();
                    }}
                  >
                    <IconSettings className="h-3.5 w-3.5" /> Admin-Panel
                  </button>
                )}
                <button
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                  onClick={onToggleTheme}
                >
                  {theme === "dark" ? <IconSun className="h-3.5 w-3.5" /> : <IconMoon className="h-3.5 w-3.5" />}
                  {theme === "dark" ? "Heller Modus" : "Dunkler Modus"}
                </button>
                {authRequired && (
                  <button
                    className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm text-danger hover:bg-raised"
                    onClick={() => {
                      setUserMenu(false);
                      onLogout();
                    }}
                  >
                    <IconLogout className="h-3.5 w-3.5" /> Abmelden
                  </button>
                )}
              </div>
            </>
          )}
        </div>
      </div>

      {/* Griff zum Breiten-Ändern (nur Desktop) */}
      {!isMobile && (
        <div
          onPointerDown={startResize}
          title="Breite ändern"
          className="absolute -right-0.5 top-0 z-30 h-full w-1 cursor-col-resize transition-colors hover:bg-line"
        />
      )}
    </aside>
  );
}