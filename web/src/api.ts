import type { AppConfig, Chat, ChatDetail, CompletionBody, Message, ProviderInfo } from "./types";

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

async function json<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
  });
  if (!res.ok) {
    // Fehlermeldung des Servers bevorzugen (z. B. "falsches Passwort")
    let msg = `Fehler ${res.status}`;
    try {
      const b = await res.json();
      if (b?.error) msg = b.error;
    } catch {
      /* ignore */
    }
    throw new ApiError(msg, res.status);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export const api = {
  config: () => json<AppConfig>("/api/config"),
  providers: () => json<ProviderInfo[]>("/api/providers"),
  chats: () => json<Chat[]>("/api/chats"),
  chat: (id: string) => json<ChatDetail>(`/api/chats/${id}`),
  createChat: (body: Partial<Chat>) => json<Chat>("/api/chats", { method: "POST", body: JSON.stringify(body) }),
  updateChat: (id: string, body: Partial<Chat>) =>
    json<Chat>(`/api/chats/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
  deleteChat: (id: string) => json<void>(`/api/chats/${id}`, { method: "DELETE" }),
  variants: (chatId: string, msgId: string) =>
    json<Message[]>(`/api/chats/${chatId}/messages/${msgId}/variants`),
  activateVariant: (chatId: string, msgId: string) =>
    json<ChatDetail>(`/api/chats/${chatId}/messages/${msgId}/activate`, { method: "POST" }),
  login: (password: string) => json<{ ok: boolean }>("/api/login", { method: "POST", body: JSON.stringify({ password }) }),
};

export interface CompletionHandlers {
  onDelta: (content: string) => void;
  onDone: (messageId: string, content: string) => void;
  onError: (message: string) => void;
}

// streamCompletion POSTet eine Completion und parst das SSE-Protokoll
// (event: delta|done|error) direkt aus dem Fetch-Stream – kein Polling.
export function streamCompletion(
  chatId: string,
  body: CompletionBody,
  handlers: CompletionHandlers,
  signal?: AbortSignal,
): Promise<void> {
  return (async () => {
    const res = await fetch(`/api/chats/${chatId}/completions`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "text/event-stream" },
      body: JSON.stringify(body),
      signal,
    });
    if (!res.ok || !res.body) {
      let msg = `Fehler ${res.status}`;
      try {
        const b = await res.json();
        if (b?.error) msg = b.error;
      } catch {
        /* ignore */
      }
      throw new ApiError(msg, res.status);
    }
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      buf += decoder.decode(value, { stream: true });
      let sep: number;
      while ((sep = buf.indexOf("\n\n")) >= 0) {
        const raw = buf.slice(0, sep);
        buf = buf.slice(sep + 2);
        let event = "message";
        let data = "";
        for (const line of raw.split("\n")) {
          if (line.startsWith("event: ")) event = line.slice(7).trim();
          else if (line.startsWith("data: ")) data = line.slice(6);
        }
        if (!data) continue;
        let parsed: Record<string, string>;
        try {
          parsed = JSON.parse(data);
        } catch {
          continue;
        }
        if (event === "delta") handlers.onDelta(parsed.content ?? "");
        else if (event === "done") handlers.onDone(parsed.messageId ?? "", parsed.content ?? "");
        else if (event === "error") handlers.onError(parsed.message ?? "Unbekannter Fehler");
      }
    }
  })().catch((err) => {
    if ((err as Error).name === "AbortError") return;
    handlers.onError((err as Error).message || String(err));
  });
}