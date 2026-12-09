import { useEffect, useMemo, useRef, useState } from "react";
import { api } from "../api";
import type { Chat, ProviderInfo } from "../types";
import { IconChevronDown, IconMic, IconMessage, IconSend, IconStop } from "./icons";

interface Props {
  streaming: boolean;
  prefill: string;
  onPrefillChange: (v: string) => void;
  onSend: (content: string) => void;
  onStop: () => void;
  providers: ProviderInfo[];
  chat: Chat;
  onPatch: (patch: Partial<Chat>) => void;
  value: string;
  onValueChange: (v: string) => void;
  sttEnabled: boolean;
}

export function Composer({
  streaming,
  prefill,
  onPrefillChange,
  onSend,
  onStop,
  providers,
  chat,
  onPatch,
  value,
  onValueChange,
  sttEnabled,
}: Props) {
  const [showPrefill, setShowPrefill] = useState(false);
  const [modelMenu, setModelMenu] = useState(false);
  const [modelQuery, setModelQuery] = useState("");
  // Auf schmalen Screens ist der lange Hinweis-Placeholder sonst mehrzeilig.
  const [narrow, setNarrow] = useState(() => window.matchMedia("(max-width: 767px)").matches);
  const [recording, setRecording] = useState(false);
  const recRef = useRef<MediaRecorder | null>(null);
  const recChunksRef = useRef<Blob[]>([]);
  const ref = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = Math.min(el.scrollHeight, 300) + "px";
  }, [value]);

  useEffect(() => {
    const mq = window.matchMedia("(max-width: 767px)");
    const onChange = (e: MediaQueryListEvent) => setNarrow(e.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);

  const send = () => {
    const text = value.trim();
    if (!text || streaming) return;
    onValueChange("");
    onSend(text);
  };

  // Diktat: Mikrofonaufnahme aufzeichnen und über /api/stt transkribieren.
  const toggleRecord = async () => {
    if (recording) {
      recRef.current?.stop();
      return;
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const rec = new MediaRecorder(stream);
      recChunksRef.current = [];
      rec.ondataavailable = (e) => {
        if (e.data.size) recChunksRef.current.push(e.data);
      };
      rec.onstop = async () => {
        stream.getTracks().forEach((t) => t.stop());
        setRecording(false);
        const blob = new Blob(recChunksRef.current, { type: rec.mimeType || "audio/webm" });
        if (!blob.size) return;
        try {
          const { text } = await api.stt(blob, chat.providerId || undefined);
          if (text) onValueChange(value ? value + " " + text : text);
        } catch {
          // Fehler bleibt stumm — die Aufnahme kann erneut gestartet werden.
        }
      };
      recRef.current = rec;
      rec.start();
      setRecording(true);
    } catch {
      // Mikrofon nicht verfügbar — der Button tut dann nichts.
    }
  };

  const activeProvider = useMemo(
    () => providers.find((p) => p.id === chat.providerId) ?? providers[0],
    [providers, chat.providerId],
  );

  const q = modelQuery.trim().toLowerCase();
  const customEntries = (activeProvider?.custom ?? []).filter(
    (c) => c.name.toLowerCase().includes(q) || c.modelId.toLowerCase().includes(q),
  );
  const visibleModels = (activeProvider?.models ?? []).filter((m) => m.toLowerCase().includes(q));
  const currentCustom = (activeProvider?.custom ?? []).find((c) => c.modelId === chat.model);
  const showCurrent =
    Boolean(chat.model) &&
    activeProvider != null &&
    !visibleModels.includes(chat.model) &&
    !currentCustom;
  const modelName = currentCustom?.name ?? chat.model;

  return (
    <div className="px-4 pb-4 pt-1">
      <div className="mx-auto w-full max-w-3xl">
        {showPrefill && (
          <div className="mb-2 rounded-xl border border-line bg-surface p-2" data-prefill-row>
            <div className="mb-1 flex items-center gap-1.5 text-xs text-soft">
              <IconMessage className="h-3.5 w-3.5" />
              Prefill — wird als assistant-Präfix an die API gereicht
            </div>
            <textarea
              value={prefill}
              onChange={(e) => onPrefillChange(e.target.value)}
              placeholder='z. B. "```json" oder "Antwort:"'
              rows={2}
              className="w-full resize rounded-lg border border-line bg-canvas p-2 font-mono text-xs outline-none focus:border-faint"
            />
          </div>
        )}

        {/* Eingabe-Pille im Open-WebUI-Stil */}
        <div className="flex items-end gap-1.5 rounded-3xl border border-line bg-surface p-2 shadow-sm transition-colors focus-within:border-faint">
          {/* Modellauswahl sitzt wie bei Open WebUI v0.11 in der Eingabe */}
          <div className="relative shrink-0 pb-0.5">
            <button
              onClick={() => {
                setModelMenu((v) => !v);
                setModelQuery("");
              }}
              title="Modell wählen"
              className="flex max-w-[160px] items-center gap-1 rounded-full px-2.5 py-1.5 text-xs text-soft transition-colors hover:bg-raised hover:text-ink"
            >
              <span className="truncate">{modelName || "Modell wählen"}</span>
              <IconChevronDown className="h-3 w-3" />
            </button>
            {modelMenu && (
              <>
                <div className="fixed inset-0 z-10" onClick={() => setModelMenu(false)} />
                <div className="absolute bottom-full left-0 z-20 mb-2 w-64 rounded-xl border border-line bg-surface p-1 shadow-lg">
                  <div className="p-1">
                    <input
                      value={modelQuery}
                      onChange={(e) => setModelQuery(e.target.value)}
                      placeholder="Modelle durchsuchen"
                      className="w-full rounded-lg border border-line bg-canvas px-2 py-1 text-xs outline-none placeholder:text-faint focus:border-faint"
                    />
                  </div>
                  <div className="max-h-64 overflow-y-auto">
                    {providers.length > 1 && (
                      <div className="px-2 pb-1 pt-1.5 text-[11px] font-medium uppercase tracking-wider text-faint">
                        Anbieter
                      </div>
                    )}
                    {providers.map((p) => (
                      <button
                        key={p.id}
                        onClick={() => {
                          if (p.id !== chat.providerId) onPatch({ providerId: p.id, model: "" });
                          setModelMenu(false);
                        }}
                        className={`flex w-full items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised ${
                          p.id === chat.providerId ? "font-medium" : "text-soft"
                        }`}
                      >
                        <span className="truncate">{p.name}</span>
                        {p.error && <span className="shrink-0 text-xs text-danger">Fehler</span>}
                      </button>
                    ))}
                    <div className="px-2 pb-1 pt-1.5 text-[11px] font-medium uppercase tracking-wider text-faint">
                      Modell
                    </div>
                    {customEntries.map((c) => (
                      <button
                        key={c.modelId}
                        onClick={() => {
                          onPatch({ model: c.modelId });
                          setModelMenu(false);
                        }}
                        className={`flex w-full items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised ${
                          c.modelId === chat.model ? "font-medium" : "text-soft"
                        }`}
                      >
                        <span className="truncate">{c.name}</span>
                        {c.modelId === chat.model && (
                          <span className="shrink-0 text-xs text-faint">✓</span>
                        )}
                      </button>
                    ))}
                    {showCurrent && (
                      <div className="rounded-lg px-2 py-1.5 text-sm text-soft">{chat.model}</div>
                    )}
                    {customEntries.length === 0 && visibleModels.length === 0 && !showCurrent && (
                      <div className="px-2 py-1.5 text-sm text-faint">Keine Modelle gefunden</div>
                    )}
                    {visibleModels.map((m) => (
                      <button
                        key={m}
                        onClick={() => {
                          onPatch({ model: m });
                          setModelMenu(false);
                        }}
                        className={`flex w-full items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-raised ${
                          m === chat.model ? "font-medium" : "text-soft"
                        }`}
                      >
                        <span className="truncate">{m}</span>
                        {m === chat.model && <span className="shrink-0 text-xs text-faint">✓</span>}
                      </button>
                    ))}
                  </div>
                </div>
              </>
            )}
          </div>

          <textarea
            ref={ref}
            value={value}
            onChange={(e) => onValueChange(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                send();
              }
            }}
            rows={1}
            title="Enter = senden, Shift+Enter = Zeilenumbruch"
            placeholder={narrow ? "Nachricht…" : "Nachricht (Enter = senden, Shift+Enter = Zeilenumbruch)"}
            className="max-h-[300px] flex-1 resize-none bg-transparent px-1 py-1.5 text-[15px] outline-none placeholder:text-faint"
            data-composer
          />

          {sttEnabled && (
            <button
              title={recording ? "Aufnahme beenden" : "Diktieren"}
              onClick={toggleRecord}
              className={`shrink-0 rounded-full p-2 transition-colors hover:bg-raised hover:text-ink ${
                recording ? "text-danger" : "text-faint"
              }`}
              data-mic
            >
              <IconMic />
            </button>
          )}

          <button
            title={showPrefill ? "Prefill ausblenden" : "Prefill einblenden"}
            onClick={() => setShowPrefill((v) => !v)}
            className={`shrink-0 rounded-full p-2 transition-colors hover:bg-raised hover:text-ink ${
              showPrefill || prefill ? "text-ink" : "text-faint"
            }`}
            data-prefill-toggle
          >
            <IconMessage />
          </button>

          {streaming ? (
            <button
              onClick={onStop}
              title="Stopp"
              className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-ink text-canvas transition-opacity hover:opacity-80"
              data-stop
            >
              <IconStop />
            </button>
          ) : (
            <button
              onClick={send}
              disabled={!value.trim()}
              title="Senden"
              className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-ink text-canvas transition-opacity hover:opacity-80 disabled:opacity-30"
              data-send
            >
              <IconSend />
            </button>
          )}
        </div>
      </div>
    </div>
  );
}