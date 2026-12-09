import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api, ApiError, streamCompletion, streamTempCompletion } from "./api";
import type { AppConfig, Chat, ChatDetail, KnowledgeBase, Message, ProviderInfo } from "./types";
import { Sidebar } from "./components/Sidebar";
import { Composer } from "./components/Composer";
import { MessageItem } from "./components/MessageItem";
import { Login } from "./components/Login";
import { AdminPanel } from "./components/AdminPanel";
import { PromptsPanel } from "./components/PromptsPanel";
import { AccountPanel } from "./components/AccountPanel";
import { KnowledgePanel } from "./components/KnowledgePanel";
import { MemoryPanel } from "./components/MemoryPanel";
import {
  IconArchive,
  IconBolt,
  IconChevronDown,
  IconDownload,
  IconMenu,
  IconMore,
  IconPanelLeft,
  IconPencil,
  IconPin,
  IconTrash,
} from "./components/icons";

type Theme = "light" | "dark";

const MOBILE_QUERY = "(max-width: 767px)";

export default function App() {
  const [config, setConfig] = useState<AppConfig | null>(null);
  const [providers, setProviders] = useState<ProviderInfo[]>([]);
  const [speakingId, setSpeakingId] = useState<string | null>(null);
  const audioRef = useRef<HTMLAudioElement | null>(null);

  // Read-Aloud: Antwort über den Provider-TTS-Endpoint abspielen (wie bei Open WebUI).
  const speak = async (m: Message, providerId?: string) => {
    if (speakingId === m.id) {
      audioRef.current?.pause();
      audioRef.current = null;
      setSpeakingId(null);
      return;
    }
    audioRef.current?.pause();
    try {
      const blob = await api.tts(m.content, providerId);
      const url = URL.createObjectURL(blob);
      const audio = new Audio(url);
      audioRef.current = audio;
      audio.onended = () => {
        URL.revokeObjectURL(url);
        setSpeakingId(null);
      };
      audio.onerror = () => {
        URL.revokeObjectURL(url);
        setSpeakingId(null);
      };
      setSpeakingId(m.id);
      await audio.play();
    } catch {
      setSpeakingId(null);
    }
  };
  const [chats, setChats] = useState<Chat[]>([]);
  const [detail, setDetail] = useState<ChatDetail | null>(null);
  const [streaming, setStreaming] = useState<string | null>(null); // akkumulierter Stream-Text
  // ID der Nachricht, deren Einstieg-Animation übersprungen wird: die
  // Stream-Fortsetzung mounted direkt nach dem Platzhalter mit identischem
  // Text — ein erneutes Einblenden würde flackern.
  const skipEnterRef = useRef<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [prefill, setPrefill] = useState(() => localStorage.getItem("aiui.prefill") ?? "");
  const [showSystem, setShowSystem] = useState(false);
  const [theme, setTheme] = useState<Theme>(() =>
    document.documentElement.dataset.theme === "light" ? "light" : "dark",
  );
  const [view, setView] = useState<"chat" | "admin" | "prompts" | "account" | "knowledge" | "memory">("chat");
  const [knowledgeBases, setKnowledgeBases] = useState<KnowledgeBase[]>([]);
  const [draft, setDraft] = useState("");
  // Temporäre Chats: der Verlauf lebt nur im Browser, nie in der Datenbank.
  const [tempMessages, setTempMessages] = useState<Message[] | null>(null);
  const tempSeq = useRef(0);
  const [chatQuery, setChatQuery] = useState("");
  const [searchResults, setSearchResults] = useState<Chat[] | null>(null);

  // ------------------------------------------------------------ Sidebar
  const [sidebarOpen, setSidebarOpen] = useState(
    () =>
      localStorage.getItem("aiui.sidebar") !== "closed" &&
      !window.matchMedia(MOBILE_QUERY).matches,
  );
  const [sidebarWidth, setSidebarWidth] = useState(
    () => Number(localStorage.getItem("aiui.sidebarWidth")) || 260,
  );
  const [isMobile, setIsMobile] = useState(() => window.matchMedia(MOBILE_QUERY).matches);

  useEffect(() => {
    const mq = window.matchMedia(MOBILE_QUERY);
    const onChange = (e: MediaQueryListEvent) => setIsMobile(e.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);

  useEffect(() => {
    localStorage.setItem("aiui.sidebar", sidebarOpen ? "open" : "closed");
  }, [sidebarOpen]);

  useEffect(() => {
    localStorage.setItem("aiui.sidebarWidth", String(sidebarWidth));
  }, [sidebarWidth]);

  // ------------------------------------------------------- Chat-UI-States
  const [chatMenu, setChatMenu] = useState(false);
  const [renaming, setRenaming] = useState(false);
  const [renameValue, setRenameValue] = useState("");
  const [atBottom, setAtBottom] = useState(true);
  const abortRef = useRef<AbortController | null>(null);
  const scrollRef = useRef<HTMLDivElement>(null);
  const stickToBottom = useRef(true);

  const toggleTheme = () => {
    const next: Theme = theme === "dark" ? "light" : "dark";
    setTheme(next);
    document.documentElement.dataset.theme = next;
    localStorage.setItem("aiui.theme", next);
  };

  // ------------------------------------------------------------ Laden

  const loadChats = useCallback(async () => {
    setChats(await api.chats());
  }, []);

  useEffect(() => {
    (async () => {
      try {
        const cfg = await api.config();
        setConfig(cfg);
        if (cfg.authRequired && !cfg.authed) return;
        const [ps, cs, kbs] = await Promise.all([api.providers(), api.chats(), api.knowledge.list()]);
        setProviders(ps);
        setChats(cs);
        setKnowledgeBases(kbs);
      } catch (err) {
        setError((err as Error).message);
      }
    })();
  }, []);

  // Sidebar-Suche: ab zwei Zeichen serverseitig über Titel und Inhalt suchen.
  useEffect(() => {
    const q = chatQuery.trim();
    if (q.length < 2) {
      setSearchResults(null);
      return;
    }
    const t = setTimeout(async () => {
      try {
        setSearchResults(await api.searchChats(q));
      } catch {
        setSearchResults(null);
      }
    }, 250);
    return () => clearTimeout(t);
  }, [chatQuery]);

  // Instanz-Default-Theme übernehmen, solange der Nutzer nie selbst umgeschaltet hat
  useEffect(() => {
    if (config?.defaultTheme === "light" && !localStorage.getItem("aiui.theme")) {
      setTheme("light");
      document.documentElement.dataset.theme = "light";
    }
  }, [config]);

  const selectChat = useCallback(
    async (id: string) => {
      setError(null);
      setTempMessages(null);
      skipEnterRef.current = null;
      setDetail(await api.chat(id));
      stickToBottom.current = true;
      setAtBottom(true);
      if (window.matchMedia(MOBILE_QUERY).matches) setSidebarOpen(false);
    },
    [],
  );

  // ------------------------------------------------------- Chat-Aktionen

  const defaultModel = useMemo(() => {
    for (const p of providers) if (p.models.length) return { providerId: p.id, model: p.models[0] };
    return { providerId: "", model: "" };
  }, [providers]);

  const newChat = async () => {
    setTempMessages(null);
    const c = await api.createChat({ ...defaultModel });
    await loadChats();
    await selectChat(c.id);
  };

  // Temporären Chat starten: synthetisches Chat-Detail, Verlauf nur lokal.
  const startTempChat = () => {
    setTempMessages([]);
    setError(null);
    setStreaming(null);
    skipEnterRef.current = null;
    setDetail({
      chat: {
        id: "temp",
        title: "Temporärer Chat",
        systemPrompt: "",
        providerId: defaultModel.providerId,
        model: defaultModel.model,
        temperature: 0,
        topP: 0,
        maxTokens: 0,
        pinned: false,
        archived: false,
        knowledgeIds: [],
        webSearch: false,
        createdAt: 0,
        updatedAt: 0,
      },
      messages: [],
      variantCounts: {},
    });
    if (window.matchMedia(MOBILE_QUERY).matches) setSidebarOpen(false);
  };

  const deleteChat = async (id: string) => {
    await api.deleteChat(id);
    if (detail?.chat.id === id) setDetail(null);
    await loadChats();
  };

  const renameChat = async (id: string, title: string) => {
    await api.updateChat(id, { title });
    await loadChats();
  };

  const togglePin = async (id: string) => {
    const c = chats.find((x) => x.id === id);
    if (!c) return;
    await api.updateChat(id, { pinned: !c.pinned });
    await loadChats();
    if (detail?.chat.id === id) {
      setDetail({ ...detail, chat: { ...detail.chat, pinned: !c.pinned } });
    }
  };

  const toggleArchive = async (id: string) => {
    const c = chats.find((x) => x.id === id);
    if (!c) return;
    await api.updateChat(id, { archived: !c.archived });
    await loadChats();
    if (detail?.chat.id === id) {
      setDetail({ ...detail, chat: { ...detail.chat, archived: !c.archived } });
    }
  };

  // Chat als Markdown-Datei herunterladen (aktiver Pfad, wie bei Open WebUI).
  const exportChat = () => {
    if (!detail) return;
    const lines: string[] = [`# ${detail.chat.title}`, ""];
    for (const m of tempMessages ?? detail.messages) {
      lines.push(`## ${m.role === "user" ? "Du" : m.model || "Assistent"}`, "", m.content, "");
    }
    const blob = new Blob([lines.join("\n")], { type: "text/markdown;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${detail.chat.title.replace(/[^\p{L}\p{N}\- ]+/gu, "").trim() || "chat"}.md`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const patchChat = async (patch: Partial<Chat>) => {
    if (tempMessages !== null) {
      setDetail((d) => (d ? { ...d, chat: { ...d.chat, ...patch } } : d));
      return;
    }
    if (!detail) return;
    const updated = await api.updateChat(detail.chat.id, patch);
    setDetail({ ...detail, chat: updated });
  };

  const commitRename = () => {
    const chat = detail?.chat;
    setRenaming(false);
    if (chat && renameValue.trim() && renameValue.trim() !== chat.title) {
      renameChat(chat.id, renameValue.trim());
    }
  };

  // ------------------------------------------------------------- Senden

  const runCompletion = useCallback(
    async (body: Parameters<typeof streamCompletion>[1]) => {
      if (!detail) return;
      setError(null);
      setStreaming("");
      const ac = new AbortController();
      abortRef.current = ac;

      // Deltas bündeln: max. ein React-Render pro Frame (60 fps), egal wie
      // schnell Tokens eintreffen.
      let pending = "";
      let raf = 0;
      const flush = () => {
        raf = 0;
        if (!pending) return;
        setStreaming((prev) => (prev ?? "") + pending);
        pending = "";
      };

      try {
        await streamCompletion(
          detail.chat.id,
          { ...body, prefill: prefill || undefined, providerId: body.providerId ?? detail.chat.providerId, model: body.model ?? detail.chat.model },
          {
            onDelta: (c) => {
              pending += c;
              if (!raf) raf = requestAnimationFrame(flush);
            },
            onDone: async () => {
              if (raf) cancelAnimationFrame(raf);
              setStreaming(null);
              const d = await api.chat(detail.chat.id);
              skipEnterRef.current = d.messages[d.messages.length - 1]?.id ?? null;
              setDetail(d);
              loadChats();
            },
            onError: (msg) => {
              if (raf) cancelAnimationFrame(raf);
              setStreaming(null);
              setError(msg);
              api.chat(detail.chat.id).then(setDetail).catch(() => {});
            },
          },
          ac.signal,
        );
      } catch (err) {
        if (raf) cancelAnimationFrame(raf);
        setStreaming(null);
        if (err instanceof ApiError && err.status === 401) {
          setConfig((c) => (c ? { ...c, authed: false } : c));
        } else {
          setError((err as Error).message);
        }
      } finally {
        abortRef.current = null;
      }
    },
    [detail, prefill, loadChats],
  );

  // runTemp streamt eine Completion für den temporären Chat; der Assistenten-
  // Turn wird am Ende des Verlaufs angehängt (nichts wird persistiert).
  const runTemp = (history: Message[]) => {
    setError(null);
    setStreaming("");
    const ac = new AbortController();
    abortRef.current = ac;
    let pending = "";
    let raf = 0;
    const flush = () => {
      raf = 0;
      if (!pending) return;
      setStreaming((prev) => (prev ?? "") + pending);
      pending = "";
    };
    streamTempCompletion(
      {
        messages: history.map((m) => ({ role: m.role, content: m.content })),
        system: detail?.chat.systemPrompt || undefined,
        prefill: prefill || undefined,
        providerId: detail?.chat.providerId,
        model: detail?.chat.model,
      },
      {
        onDelta: (c) => {
          pending += c;
          if (!raf) raf = requestAnimationFrame(flush);
        },
        onDone: (_id, content) => {
          if (raf) cancelAnimationFrame(raf);
          setStreaming(null);
          const assistant: Message = {
            id: `t${++tempSeq.current}`,
            chatId: "temp",
            parentId: "",
            role: "assistant",
            content,
            active: true,
            model: detail?.chat.model ?? "",
            error: "",
            createdAt: Date.now(),
          };
          skipEnterRef.current = assistant.id;
          setTempMessages((prev) => (prev ? [...prev, assistant] : [assistant]));
        },
        onError: (msg) => {
          if (raf) cancelAnimationFrame(raf);
          setStreaming(null);
          setError(msg);
        },
      },
      ac.signal,
    );
  };

  const send = (content: string) => {
    setDraft("");
    if (tempMessages !== null) {
      const userMsg: Message = {
        id: `t${++tempSeq.current}`,
        chatId: "temp",
        parentId: "",
        role: "user",
        content,
        active: true,
        model: "",
        error: "",
        createdAt: Date.now(),
      };
      const next = [...tempMessages, userMsg];
      setTempMessages(next);
      runTemp(next);
      return;
    }
    runCompletion({ content });
  };

  const stop = () => {
    abortRef.current?.abort();
    setStreaming(null);
  };

  const regenerate = (messageId: string) => {
    if (tempMessages !== null) {
      const idx = tempMessages.findIndex((m) => m.id === messageId);
      if (idx < 0) return;
      const history = tempMessages.slice(0, idx);
      setTempMessages(history);
      runTemp(history);
      return;
    }
    runCompletion({ messageId });
  };

  const editMessage = (messageId: string, content: string) => {
    if (tempMessages !== null) {
      const idx = tempMessages.findIndex((m) => m.id === messageId);
      if (idx < 0) return;
      const history = [...tempMessages.slice(0, idx), { ...tempMessages[idx], content }];
      setTempMessages(history);
      runTemp(history);
      return;
    }
    runCompletion({ messageId, content });
  };

  const gotoVariant = async (m: Message, dir: -1 | 1) => {
    if (!detail) return;
    const vars = await api.variants(detail.chat.id, m.id);
    const idx = vars.findIndex((v) => v.id === m.id);
    const target = vars[idx + dir];
    if (!target) return;
    setDetail(await api.activateVariant(detail.chat.id, target.id));
  };

  // ------------------------------------------------------------- Scroll

  const onScroll = () => {
    const el = scrollRef.current;
    if (!el) return;
    const at = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
    stickToBottom.current = at;
    setAtBottom(at);
  };

  const scrollToBottom = () => {
    const el = scrollRef.current;
    if (!el) return;
    stickToBottom.current = true;
    setAtBottom(true);
    el.scrollTo({ top: el.scrollHeight, behavior: "smooth" });
  };

  useEffect(() => {
    const el = scrollRef.current;
    if (el && stickToBottom.current) el.scrollTop = el.scrollHeight;
  }, [detail?.messages, tempMessages, streaming]);

  // ---------------------------------------------------------------- UI

  if (config && config.authRequired && !config.authed) {
    return (
      <div className="h-full">
        <Login signup={config.signup} onSuccess={() => window.location.reload()} />
      </div>
    );
  }

  if (!config) {
    return <div className="flex h-full items-center justify-center text-faint">Lade …</div>;
  }

  if (view === "admin" && config.role === "admin") {
    return (
      <AdminPanel
        onBack={() => {
          setView("chat");
          // Modellisten und Instanz-Konfiguration können sich im Admin-Panel
          // geändert haben — beim Zurückkehren neu laden.
          api.providers().then(setProviders).catch(() => {});
          api.config().then(setConfig).catch(() => {});
        }}
        instanceName={config.name}
      />
    );
  }

  if (view === "prompts") {
    return (
      <PromptsPanel
        onBack={() => setView("chat")}
        role={config.role}
        chat={detail?.chat ?? null}
        onInsert={(text) => {
          setDraft(text);
          setView("chat");
        }}
        onUseAsSystem={(text) => {
          patchChat({ systemPrompt: text });
          setView("chat");
        }}
      />
    );
  }

  if (view === "account" && config.authRequired) {
    return (
      <AccountPanel
        onBack={() => setView("chat")}
        onSaved={(name) => setConfig((c) => (c ? { ...c, userName: name } : c))}
      />
    );
  }

  if (view === "knowledge") {
    return (
      <KnowledgePanel
        onBack={() => {
          api.knowledge.list().then(setKnowledgeBases).catch(() => {});
          setView("chat");
        }}
      />
    );
  }

  if (view === "memory") {
    return <MemoryPanel onBack={() => setView("chat")} />;
  }

  const chat = detail?.chat;
  const isTemp = tempMessages !== null;
  const msgList = isTemp ? tempMessages : detail?.messages ?? [];

  return (
    <div className="flex h-full">
      {sidebarOpen && (
        <>
          {isMobile && (
            <div className="fixed inset-0 z-30 bg-black/50" onClick={() => setSidebarOpen(false)} />
          )}
          <Sidebar
            chats={chats}
            activeId={detail?.chat.id ?? null}
            onSelect={selectChat}
            onNew={newChat}
            onNewTemp={startTempChat}
            onRename={renameChat}
            onDelete={deleteChat}
            onTogglePin={togglePin}
            onToggleArchive={toggleArchive}
            onOpenPrompts={() => setView("prompts")}
            onOpenKnowledge={() => setView("knowledge")}
            onOpenMemory={() => setView("memory")}
            onOpenAccount={() => setView("account")}
            query={chatQuery}
            onQueryChange={setChatQuery}
            results={searchResults}
            theme={theme}
            onToggleTheme={toggleTheme}
            width={sidebarWidth}
            onResize={setSidebarWidth}
            isMobile={isMobile}
            userName={config.userName}
            userRole={config.role}
            authRequired={config.authRequired}
            onOpenAdmin={() => setView("admin")}
            onLogout={async () => {
              await api.logout();
              window.location.reload();
            }}
          />
        </>
      )}

      <main className="relative flex min-w-0 flex-1 flex-col">
        {/* Kopfzeile: schlank, wie bei Open WebUI */}
        <header className="flex items-center gap-2 px-3 py-2.5">
          <button
            onClick={() => setSidebarOpen((v) => !v)}
            title={sidebarOpen ? "Seitenleiste einklappen" : "Seitenleiste ausklappen"}
            className="rounded-lg p-1.5 text-faint transition-colors hover:bg-raised hover:text-ink"
          >
            {isMobile ? <IconMenu /> : <IconPanelLeft />}
          </button>

          {renaming && chat ? (
            <input
              autoFocus
              value={renameValue}
              onChange={(e) => setRenameValue(e.target.value)}
              onBlur={commitRename}
              onKeyDown={(e) => {
                if (e.key === "Enter") commitRename();
                if (e.key === "Escape") setRenaming(false);
              }}
              className="min-w-0 flex-1 rounded-lg border border-line bg-surface px-2 py-1 text-sm outline-none focus:border-faint"
            />
          ) : (
            <h1 className="min-w-0 flex-1 truncate text-sm font-medium text-soft">
              {chat?.title || config.name || "aiui"}
            </h1>
          )}

          {chat && (
            <>
              <button
                onClick={() => setShowSystem((v) => !v)}
                title="System-Prompt"
                className={`rounded-lg p-1.5 transition-colors ${
                  chat.systemPrompt
                    ? "bg-raised text-ink"
                    : "text-faint hover:bg-raised hover:text-ink"
                }`}
                data-system-toggle
              >
                ⚙
              </button>
              <div className="relative">
                <button
                  onClick={() => setChatMenu((v) => !v)}
                  title="Chat-Aktionen"
                  className="rounded-lg p-1.5 text-faint transition-colors hover:bg-raised hover:text-ink"
                >
                  <IconMore />
                </button>
                {chatMenu && (
                  <>
                    <div className="fixed inset-0 z-10" onClick={() => setChatMenu(false)} />
                    <div className="absolute right-0 top-full z-20 mt-1 w-44 rounded-xl border border-line bg-surface p-1 shadow-lg">
                      {!isTemp && (
                        <button
                          className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                          onClick={() => {
                            setChatMenu(false);
                            togglePin(chat.id);
                          }}
                        >
                          <IconPin className="h-3.5 w-3.5" />
                          {chat.pinned ? "Lospinnen" : "Anpinnen"}
                        </button>
                      )}
                      <button
                        className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                        onClick={() => {
                          setChatMenu(false);
                          exportChat();
                        }}
                      >
                        <IconDownload className="h-3.5 w-3.5" />
                        Exportieren
                      </button>
                      {!isTemp && (
                        <>
                          <button
                            className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                            onClick={() => {
                              setChatMenu(false);
                              toggleArchive(chat.id);
                            }}
                          >
                            <IconArchive className="h-3.5 w-3.5" />
                            {chat.archived ? "Wiederherstellen" : "Archivieren"}
                          </button>
                          <button
                            className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised"
                            onClick={() => {
                              setChatMenu(false);
                              setRenameValue(chat.title);
                              setRenaming(true);
                            }}
                          >
                            <IconPencil className="h-3.5 w-3.5" />
                            Umbenennen
                          </button>
                          <button
                            className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm text-danger hover:bg-raised"
                            onClick={() => {
                              setChatMenu(false);
                              deleteChat(chat.id);
                            }}
                          >
                            <IconTrash className="h-3.5 w-3.5" />
                            Löschen
                          </button>
                        </>
                      )}
                    </div>
                  </>
                )}
              </div>
            </>
          )}
        </header>

        {showSystem && chat && (
          <div className="px-4 pb-2" data-system-panel>
            <div className="mx-auto w-full max-w-3xl rounded-xl border border-line bg-surface p-3">
              <label className="mb-1 block text-xs text-soft">System-Prompt</label>
              <textarea
                defaultValue={chat.systemPrompt}
                onBlur={(e) => {
                  if (e.target.value !== chat.systemPrompt) patchChat({ systemPrompt: e.target.value });
                }}
                rows={3}
                placeholder="z. B. Du bist ein hilfreicher Assistent."
                className="w-full resize-y rounded-lg border border-line bg-canvas p-2 text-sm outline-none focus:border-faint"
              />
              <div className="mt-3 grid gap-2 sm:grid-cols-3">
                <label className="block text-xs text-soft">
                  Temperatur
                  <input
                    type="number"
                    step="0.1"
                    min="0"
                    max="2"
                    defaultValue={chat.temperature}
                    onBlur={(e) => {
                      const v = Number(e.target.value);
                      if (v !== chat.temperature) patchChat({ temperature: v });
                    }}
                    className="mt-1 w-full rounded-lg border border-line bg-canvas px-2 py-1 text-sm outline-none focus:border-faint"
                  />
                </label>
                <label className="block text-xs text-soft">
                  Top-p
                  <input
                    type="number"
                    step="0.05"
                    min="0"
                    max="1"
                    defaultValue={chat.topP}
                    onBlur={(e) => {
                      const v = Number(e.target.value);
                      if (v !== chat.topP) patchChat({ topP: v });
                    }}
                    className="mt-1 w-full rounded-lg border border-line bg-canvas px-2 py-1 text-sm outline-none focus:border-faint"
                  />
                </label>
                <label className="block text-xs text-soft">
                  Max Tokens (0 = aus)
                  <input
                    type="number"
                    step="1"
                    min="0"
                    defaultValue={chat.maxTokens}
                    onBlur={(e) => {
                      const v = Math.round(Number(e.target.value));
                      if (v !== chat.maxTokens) patchChat({ maxTokens: v });
                    }}
                    className="mt-1 w-full rounded-lg border border-line bg-canvas px-2 py-1 text-sm outline-none focus:border-faint"
                  />
                </label>
              </div>
              <div className="mt-3 border-t border-line pt-3">
                <div className="mb-1 text-xs font-medium text-soft">Wissensbasen (RAG-Kontext)</div>
                {knowledgeBases.length === 0 && (
                  <p className="text-xs text-faint">
                    Noch keine Wissensbasen — im Benutzermenü unter „Wissensbasen“ anlegen.
                  </p>
                )}
                {knowledgeBases.map((kb) => (
                  <label key={kb.id} className="flex items-center gap-2 py-0.5 text-xs text-soft">
                    <input
                      type="checkbox"
                      checked={(chat.knowledgeIds ?? []).includes(kb.id)}
                      onChange={(e) => {
                        const current = chat.knowledgeIds ?? [];
                        const next = e.target.checked
                          ? [...current, kb.id]
                          : current.filter((x) => x !== kb.id);
                        patchChat({ knowledgeIds: next });
                      }}
                    />
                    {kb.name}
                  </label>
                ))}
                <label className="mt-2 flex items-center gap-2 text-xs text-soft">
                  <input
                    type="checkbox"
                    checked={chat.webSearch}
                    onChange={(e) => patchChat({ webSearch: e.target.checked })}
                  />
                  Websuche (SearxNG)
                </label>
                {!config.webSearch && (
                  <p className="mt-1 text-xs text-faint">
                    Nicht konfiguriert — URL im Admin-Panel unter „Einstellungen“ setzen.
                  </p>
                )}
              </div>
            </div>
          </div>
        )}

        {providers.length === 0 && (
          <div className="border-b border-line bg-raised/60 px-4 py-2 text-xs text-soft">
            Kein Provider konfiguriert. aiui mit Umgebungsvariablen starten, z. B.{" "}
            <code className="rounded bg-raised px-1">AIUI_BASE_URL=http://localhost:11434/v1</code>.
          </div>
        )}
        {(() => {
          const activeProvider = providers.find((p) => p.id === chat?.providerId) ?? providers[0];
          return activeProvider?.error ? (
            <div className="border-b border-line bg-raised/60 px-4 py-2 text-xs text-danger">
              Provider „{activeProvider.name}“ nicht erreichbar: {activeProvider.error}
            </div>
          ) : null;
        })()}
        {error && (
          <div className="border-b border-line bg-raised/60 px-4 py-2 text-xs text-danger" data-error>
            {error}
          </div>
        )}

        {/* Nachrichten */}
        <div ref={scrollRef} onScroll={onScroll} className="flex-1 overflow-y-auto" data-messages>
          {!detail ? (
            <div className="flex h-full flex-col items-center justify-center gap-3 px-4 text-center">
              <div className="flex h-14 w-14 items-center justify-center rounded-full border border-line bg-sidebar">
                <IconBolt className="h-6 w-6" />
              </div>
              <p className="text-lg font-medium">Wie kann ich helfen?</p>
              <p className="text-sm text-soft">Wähle links einen Chat aus oder starte einen neuen.</p>
              <button
                onClick={newChat}
                className="mt-1 rounded-full bg-ink px-4 py-2 text-sm font-medium text-canvas transition-opacity hover:opacity-80"
              >
                Neuer Chat
              </button>
            </div>
          ) : (
            <div className="mx-auto w-full max-w-3xl px-4 py-4">
              {msgList.map((m) => (
                <MessageItem
                  key={m.id}
                  enter={m.id !== skipEnterRef.current}
                  message={m}
                  variantCount={detail.variantCounts?.[m.id] ?? 1}
                  onEdit={editMessage}
                  onRegenerate={regenerate}
                  onVariant={gotoVariant}
                  onSpeak={config.tts ? (m) => speak(m, chat?.providerId) : undefined}
                  speaking={speakingId === m.id}
                />
              ))}
              {streaming !== null && (
                <div className="group msg-enter flex gap-3 py-3" data-role="assistant" data-streaming>
                  <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar text-soft">
                    <IconBolt className="h-4 w-4" />
                  </div>
                  <div className="min-w-0 flex-1 pt-1">
                    <div className="mb-1 text-xs font-medium text-ink/80">Assistent</div>
                    {streaming ? (
                      <div className="stream-cursor whitespace-pre-wrap break-words text-[15px] leading-relaxed" data-stream-text>
                        {streaming}
                      </div>
                    ) : (
                      <span className="flex items-center gap-1 py-1.5" role="status" aria-label="Assistent denkt nach">
                        <span className="thinking-dot" />
                        <span className="thinking-dot" />
                        <span className="thinking-dot" />
                      </span>
                    )}
                  </div>
                </div>
              )}
            </div>
          )}
        </div>

        {/* Runter-Button, wenn nicht mehr unten */}
        {detail && !atBottom && (
          <button
            onClick={scrollToBottom}
            title="Nach unten scrollen"
            className="absolute bottom-28 left-1/2 z-10 flex h-9 w-9 -translate-x-1/2 items-center justify-center rounded-full border border-line bg-surface text-soft shadow-lg transition-colors hover:text-ink"
          >
            <IconChevronDown />
          </button>
        )}

        {/* Eingabe */}
        {chat ? (
          <Composer
            streaming={streaming !== null}
            prefill={prefill}
            onPrefillChange={(v) => {
              setPrefill(v);
              localStorage.setItem("aiui.prefill", v);
            }}
            onSend={send}
            onStop={stop}
            providers={providers}
            chat={chat}
            onPatch={patchChat}
            value={draft}
            onValueChange={setDraft}
            sttEnabled={Boolean(config.stt)}
          />
        ) : (
          <div className="px-4 pb-4 pt-1 text-center text-xs text-faint">Kein Chat ausgewählt</div>
        )}
      </main>
    </div>
  );
}