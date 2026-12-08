import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api, ApiError, streamCompletion } from "./api";
import type { AppConfig, Chat, ChatDetail, Message, ProviderInfo } from "./types";
import { Sidebar } from "./components/Sidebar";
import { Composer } from "./components/Composer";
import { MessageItem } from "./components/MessageItem";
import { Login } from "./components/Login";

export default function App() {
  const [config, setConfig] = useState<AppConfig | null>(null);
  const [providers, setProviders] = useState<ProviderInfo[]>([]);
  const [chats, setChats] = useState<Chat[]>([]);
  const [detail, setDetail] = useState<ChatDetail | null>(null);
  const [streaming, setStreaming] = useState<string | null>(null); // akkumulierter Stream-Text
  const [error, setError] = useState<string | null>(null);
  const [prefill, setPrefill] = useState(() => localStorage.getItem("aiui.prefill") ?? "");
  const [showSystem, setShowSystem] = useState(false);
  const abortRef = useRef<AbortController | null>(null);
  const scrollRef = useRef<HTMLDivElement>(null);
  const stickToBottom = useRef(true);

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
        const [ps, cs] = await Promise.all([api.providers(), api.chats()]);
        setProviders(ps);
        setChats(cs);
      } catch (err) {
        setError((err as Error).message);
      }
    })();
  }, []);

  const selectChat = useCallback(async (id: string) => {
    setError(null);
    setDetail(await api.chat(id));
    stickToBottom.current = true;
  }, []);

  // ------------------------------------------------------- Chat-Aktionen

  const defaultModel = useMemo(() => {
    for (const p of providers) if (p.models.length) return { providerId: p.id, model: p.models[0] };
    return { providerId: "", model: "" };
  }, [providers]);

  const newChat = async () => {
    const c = await api.createChat({ ...defaultModel });
    await loadChats();
    await selectChat(c.id);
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

  const patchChat = async (patch: Partial<Chat>) => {
    if (!detail) return;
    const updated = await api.updateChat(detail.chat.id, patch);
    setDetail({ ...detail, chat: updated });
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

  const send = (content: string) => runCompletion({ content });

  const stop = () => {
    abortRef.current?.abort();
    setStreaming(null);
  };

  const regenerate = (messageId: string) => runCompletion({ messageId });

  const editMessage = (messageId: string, content: string) => runCompletion({ messageId, content });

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
    stickToBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
  };

  useEffect(() => {
    const el = scrollRef.current;
    if (el && stickToBottom.current) el.scrollTop = el.scrollHeight;
  }, [detail?.messages, streaming]);

  // ---------------------------------------------------------------- UI

  if (config && config.authRequired && !config.authed) {
    return (
      <div className="h-full">
        <Login onSuccess={() => window.location.reload()} />
      </div>
    );
  }

  if (!config) {
    return <div className="flex h-full items-center justify-center text-zinc-500">Lade …</div>;
  }

  const chat = detail?.chat;
  const activeProvider = providers.find((p) => p.id === chat?.providerId) ?? providers[0];

  return (
    <div className="flex h-full">
      <Sidebar
        chats={chats}
        activeId={detail?.chat.id ?? null}
        onSelect={selectChat}
        onNew={newChat}
        onRename={renameChat}
        onDelete={deleteChat}
      />

      <main className="flex min-w-0 flex-1 flex-col">
        {/* Kopfzeile */}
        <header className="flex items-center gap-2 border-b border-zinc-800 px-4 py-2">
          <h1 className="min-w-0 flex-1 truncate text-sm font-medium text-zinc-300">
            {chat?.title ?? "aiui"}
          </h1>

          {chat && (
            <>
              {providers.length > 1 && (
                <select
                  value={chat.providerId}
                  onChange={(e) => patchChat({ providerId: e.target.value, model: "" })}
                  className="rounded-lg border border-zinc-700 bg-zinc-900 px-2 py-1 text-xs"
                  data-provider-select
                >
                  {providers.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
                </select>
              )}
              <select
                value={chat.model}
                onChange={(e) => patchChat({ model: e.target.value })}
                className="max-w-[220px] rounded-lg border border-zinc-700 bg-zinc-900 px-2 py-1 text-xs"
                data-model-select
              >
                {!chat.model && <option value="">Modell wählen …</option>}
                {chat.model && activeProvider && !activeProvider.models.includes(chat.model) && (
                  <option value={chat.model}>{chat.model}</option>
                )}
                {activeProvider?.models.map((m) => (
                  <option key={m} value={m}>
                    {m}
                  </option>
                ))}
              </select>
              <button
                onClick={() => setShowSystem((v) => !v)}
                title="System-Prompt"
                className={`rounded-lg px-2 py-1 text-xs ${
                  chat.systemPrompt ? "bg-emerald-900/60 text-emerald-300" : "text-zinc-500 hover:bg-zinc-800"
                }`}
                data-system-toggle
              >
                ⚙
              </button>
            </>
          )}
        </header>

        {showSystem && chat && (
          <div className="border-b border-zinc-800 bg-zinc-900/50 p-3" data-system-panel>
            <label className="mb-1 block text-xs text-zinc-500">System-Prompt</label>
            <textarea
              defaultValue={chat.systemPrompt}
              onBlur={(e) => {
                if (e.target.value !== chat.systemPrompt) patchChat({ systemPrompt: e.target.value });
              }}
              rows={3}
              placeholder="z. B. Du bist ein hilfreicher Assistent."
              className="w-full resize-y rounded-lg border border-zinc-700 bg-zinc-900 p-2 text-sm outline-none focus:border-emerald-500"
            />
          </div>
        )}

        {providers.length === 0 && (
          <div className="border-b border-amber-900 bg-amber-950/40 px-4 py-2 text-xs text-amber-300">
            Kein Provider konfiguriert. aiui mit Umgebungsvariablen starten, z. B.{" "}
            <code>AIUI_BASE_URL=http://localhost:11434/v1</code>.
          </div>
        )}
        {activeProvider?.error && (
          <div className="border-b border-red-900 bg-red-950/40 px-4 py-2 text-xs text-red-300">
            Provider „{activeProvider.name}“ nicht erreichbar: {activeProvider.error}
          </div>
        )}
        {error && (
          <div className="border-b border-red-900 bg-red-950/40 px-4 py-2 text-xs text-red-300" data-error>
            {error}
          </div>
        )}

        {/* Nachrichten */}
        <div ref={scrollRef} onScroll={onScroll} className="flex-1 overflow-y-auto" data-messages>
          {!detail && (
            <div className="flex h-full flex-col items-center justify-center gap-2 text-zinc-600">
              <div className="text-4xl">⚡</div>
              <p className="text-sm">Wähle links einen Chat aus oder starte einen neuen.</p>
            </div>
          )}
          {detail?.messages.map((m) => (
            <MessageItem
              key={m.id}
              message={m}
              variantCount={detail.variantCounts?.[m.id] ?? 1}
              onEdit={editMessage}
              onRegenerate={regenerate}
              onVariant={gotoVariant}
            />
          ))}
          {streaming !== null && (
            <div className="group flex gap-3 px-4 py-3" data-role="assistant" data-streaming>
              <div className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-zinc-700 text-xs font-semibold">
                AI
              </div>
              <div className="min-w-0 flex-1 text-sm">
                {streaming ? (
                  <div className="stream-cursor whitespace-pre-wrap break-words" data-stream-text>
                    {streaming}
                  </div>
                ) : (
                  <span className="text-zinc-500">Denke …</span>
                )}
              </div>
            </div>
          )}
        </div>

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
          />
        ) : (
          <div className="border-t border-zinc-800 p-3 text-center text-xs text-zinc-600">
            Kein Chat ausgewählt
          </div>
        )}
      </main>
    </div>
  );
}