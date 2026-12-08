import { useEffect, useRef, useState } from "react";

interface Props {
  streaming: boolean;
  prefill: string;
  onPrefillChange: (v: string) => void;
  onSend: (content: string) => void;
  onStop: () => void;
}

export function Composer({ streaming, prefill, onPrefillChange, onSend, onStop }: Props) {
  const [value, setValue] = useState("");
  const [showPrefill, setShowPrefill] = useState(false);
  const ref = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = Math.min(el.scrollHeight, 300) + "px";
  }, [value]);

  const send = () => {
    const text = value.trim();
    if (!text || streaming) return;
    setValue("");
    onSend(text);
  };

  return (
    <div className="border-t border-zinc-800 bg-zinc-950 p-3">
      <div className="mx-auto max-w-3xl">
        {showPrefill && (
          <div className="mb-2 flex items-center gap-2" data-prefill-row>
            <span className="shrink-0 text-xs text-zinc-500">Prefill</span>
            <textarea
              value={prefill}
              onChange={(e) => onPrefillChange(e.target.value)}
              placeholder='z. B. "```json" oder "Antwort:" — wird als assistant-Präfix an die API gereicht'
              rows={2}
              className="w-full resize rounded-lg border border-zinc-700 bg-zinc-900 p-2 font-mono text-xs outline-none focus:border-emerald-500"
            />
          </div>
        )}
        <div className="flex items-end gap-2 rounded-xl border border-zinc-700 bg-zinc-900 p-2 focus-within:border-emerald-600">
          <textarea
            ref={ref}
            value={value}
            onChange={(e) => setValue(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                send();
              }
            }}
            rows={1}
            placeholder="Nachricht (Enter = senden, Shift+Enter = Zeilenumbruch)"
            className="max-h-[300px] flex-1 resize-none bg-transparent px-1 py-1.5 text-sm outline-none placeholder:text-zinc-600"
            data-composer
          />
          <button
            title={showPrefill ? "Prefill ausblenden" : "Prefill einblenden"}
            onClick={() => setShowPrefill((v) => !v)}
            className={`rounded-lg px-2 py-1.5 text-xs ${
              showPrefill || prefill ? "bg-emerald-900/60 text-emerald-300" : "text-zinc-500 hover:bg-zinc-800"
            }`}
            data-prefill-toggle
          >
            Prefill
          </button>
          {streaming ? (
            <button
              onClick={onStop}
              title="Stopp"
              className="rounded-lg bg-red-600/80 px-3 py-1.5 text-sm font-medium hover:bg-red-500"
              data-stop
            >
              ■ Stopp
            </button>
          ) : (
            <button
              onClick={send}
              disabled={!value.trim()}
              title="Senden"
              className="rounded-lg bg-emerald-600 px-3 py-1.5 text-sm font-medium hover:bg-emerald-500 disabled:opacity-40"
              data-send
            >
              ↑
            </button>
          )}
        </div>
      </div>
    </div>
  );
}