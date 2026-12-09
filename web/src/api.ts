import type {
  AdminProvider,
  AppConfig,
  Chat,
  ChatDetail,
  CompletionBody,
  CustomModel,
  Group,
  KnowledgeBase,
  KnowledgeFile,
  Memory,
  Message,
  Prompt,
  ProviderInfo,
  User,
} from "./types";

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
  searchChats: (q: string) => json<Chat[]>(`/api/chats/search?q=${encodeURIComponent(q)}`),
  chat: (id: string) => json<ChatDetail>(`/api/chats/${id}`),
  createChat: (body: Partial<Chat>) => json<Chat>("/api/chats", { method: "POST", body: JSON.stringify(body) }),
  updateChat: (id: string, body: Partial<Chat>) =>
    json<Chat>(`/api/chats/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
  deleteChat: (id: string) => json<void>(`/api/chats/${id}`, { method: "DELETE" }),
  variants: (chatId: string, msgId: string) =>
    json<Message[]>(`/api/chats/${chatId}/messages/${msgId}/variants`),
  activateVariant: (chatId: string, msgId: string) =>
    json<ChatDetail>(`/api/chats/${chatId}/messages/${msgId}/activate`, { method: "POST" }),
  login: (username: string, password: string) =>
    json<{ ok: boolean; role: string }>("/api/login", { method: "POST", body: JSON.stringify({ username, password }) }),
  register: (name: string, email: string, password: string) =>
    json<{ ok: boolean; role: string }>("/api/register", { method: "POST", body: JSON.stringify({ name, email, password }) }),
  logout: () => json<{ ok: boolean }>("/api/logout", { method: "POST" }),
  health: () => json<{ ok: boolean }>("/api/health"),
  admin: {
    users: () => json<User[]>("/api/admin/users"),
    createUser: (body: { name: string; email: string; password: string; role: string }) =>
      json<User>("/api/admin/users", { method: "POST", body: JSON.stringify(body) }),
    updateUser: (id: string, body: { name?: string; email?: string; role?: string; password?: string }) =>
      json<User>(`/api/admin/users/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
    deleteUser: (id: string) => json<void>(`/api/admin/users/${id}`, { method: "DELETE" }),
    providers: () => json<AdminProvider[]>("/api/admin/providers"),
    createProvider: (body: { name: string; baseUrl: string; apiKey: string }) =>
      json<AdminProvider>("/api/admin/providers", { method: "POST", body: JSON.stringify(body) }),
    updateProvider: (id: string, body: { name?: string; baseUrl?: string; apiKey?: string }) =>
      json<AdminProvider>(`/api/admin/providers/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
    deleteProvider: (id: string) => json<void>(`/api/admin/providers/${id}`, { method: "DELETE" }),
    testProvider: (id: string) =>
      json<{ models: string[]; error: string }>(`/api/admin/providers/${id}/test`, { method: "POST" }),
    settings: () => json<Record<string, string>>("/api/admin/settings"),
    putSettings: (body: Record<string, string>) =>
      json<Record<string, string>>("/api/admin/settings", { method: "PUT", body: JSON.stringify(body) }),
    groups: () => json<Group[]>("/api/admin/groups"),
    group: (id: string) => json<Group>(`/api/admin/groups/${id}`),
    createGroup: (name: string) =>
      json<Group>("/api/admin/groups", { method: "POST", body: JSON.stringify({ name }) }),
    updateGroup: (id: string, body: { name?: string; members?: string[]; models?: string[] }) =>
      json<Group>(`/api/admin/groups/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
    deleteGroup: (id: string) => json<void>(`/api/admin/groups/${id}`, { method: "DELETE" }),
    models: () => json<CustomModel[]>("/api/admin/models"),
    createModel: (body: { providerId: string; modelId: string; name: string }) =>
      json<CustomModel>("/api/admin/models", { method: "POST", body: JSON.stringify(body) }),
    updateModel: (id: string, body: { providerId?: string; modelId?: string; name?: string }) =>
      json<CustomModel>(`/api/admin/models/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
    deleteModel: (id: string) => json<void>(`/api/admin/models/${id}`, { method: "DELETE" }),
  },
  prompts: {
    list: () => json<Prompt[]>("/api/prompts"),
    create: (body: { title: string; description: string; content: string }) =>
      json<Prompt>("/api/prompts", { method: "POST", body: JSON.stringify(body) }),
    update: (id: string, body: { title?: string; description?: string; content?: string }) =>
      json<Prompt>(`/api/prompts/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
    delete: (id: string) => json<void>(`/api/prompts/${id}`, { method: "DELETE" }),
  },
  account: {
    get: () => json<User>("/api/account"),
    update: (body: { name?: string; email?: string; currentPassword?: string; newPassword?: string }) =>
      json<User>("/api/account", { method: "PATCH", body: JSON.stringify(body) }),
  },
  knowledge: {
    list: () => json<KnowledgeBase[]>("/api/knowledge"),
    create: (name: string) =>
      json<KnowledgeBase>("/api/knowledge", { method: "POST", body: JSON.stringify({ name }) }),
    remove: (id: string) => json<void>(`/api/knowledge/${id}`, { method: "DELETE" }),
    files: (id: string) => json<KnowledgeFile[]>(`/api/knowledge/${id}/files`),
    deleteFile: (id: string) => json<void>(`/api/knowledge/files/${id}`, { method: "DELETE" }),
    upload: async (kbId: string, file: File): Promise<KnowledgeFile> => {
      const fd = new FormData();
      fd.append("file", file);
      const res = await fetch(`/api/knowledge/${kbId}/files`, { method: "POST", body: fd });
      if (!res.ok) {
        let msg = `Fehler ${res.status}`;
        try {
          const b = await res.json();
          if (b?.error) msg = b.error;
        } catch {
          /* ignore */
        }
        throw new ApiError(msg, res.status);
      }
      return (await res.json()) as KnowledgeFile;
    },
  },
  memories: {
    list: () => json<Memory[]>("/api/memories"),
    create: (content: string) =>
      json<Memory>("/api/memories", { method: "POST", body: JSON.stringify({ content }) }),
    update: (id: string, content: string) =>
      json<Memory>(`/api/memories/${id}`, { method: "PATCH", body: JSON.stringify({ content }) }),
    remove: (id: string) => json<void>(`/api/memories/${id}`, { method: "DELETE" }),
  },
  // tts liefert Audio-Bytes vom Provider-Endpunkt /v1/audio/speech.
  tts: async (text: string, providerId?: string): Promise<Blob> => {
    const res = await fetch("/api/tts", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ text, providerId }),
    });
    if (!res.ok) {
      let msg = `Fehler ${res.status}`;
      try {
        const b = await res.json();
        if (b?.error) msg = b.error;
      } catch {
        /* ignore */
      }
      throw new ApiError(msg, res.status);
    }
    return res.blob();
  },
  // stt schickt eine Aufnahme als Multipart und liefert den Text.
  stt: async (blob: Blob, providerId?: string): Promise<{ text: string }> => {
    const fd = new FormData();
    fd.append("file", blob, "aufnahme.webm");
    const url = `/api/stt${providerId ? `?providerId=${encodeURIComponent(providerId)}` : ""}`;
    const res = await fetch(url, { method: "POST", body: fd });
    if (!res.ok) {
      let msg = `Fehler ${res.status}`;
      try {
        const b = await res.json();
        if (b?.error) msg = b.error;
      } catch {
        /* ignore */
      }
      throw new ApiError(msg, res.status);
    }
    return res.json();
  },
};

export interface CompletionHandlers {
  onDelta: (content: string) => void;
  onDone: (messageId: string, content: string) => void;
  onError: (message: string) => void;
}

// readSSE parst das SSE-Protokoll (event: delta|done|error) direkt aus dem
// Fetch-Stream – kein Polling.
async function readSSE(res: Response, handlers: CompletionHandlers): Promise<void> {
  const reader = res.body!.getReader();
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
}

async function postSSE(url: string, body: unknown, signal?: AbortSignal): Promise<Response> {
  const res = await fetch(url, {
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
  return res;
}

// streamCompletion POSTet eine Completion und streamt die Antwort als SSE.
export function streamCompletion(
  chatId: string,
  body: CompletionBody,
  handlers: CompletionHandlers,
  signal?: AbortSignal,
): Promise<void> {
  return postSSE(`/api/chats/${chatId}/completions`, body, signal)
    .then((res) => readSSE(res, handlers))
    .catch((err) => {
      if ((err as Error).name === "AbortError") return;
      handlers.onError((err as Error).message || String(err));
    });
}

export interface TempCompletionBody {
  messages: { role: string; content: string }[];
  system?: string;
  prefill?: string;
  providerId?: string;
  model?: string;
}

// streamTempCompletion läuft wie streamCompletion, aber der Verlauf wird im
// Request mitgegeben und nichts wird persistiert (temporäre Chats).
export function streamTempCompletion(
  body: TempCompletionBody,
  handlers: CompletionHandlers,
  signal?: AbortSignal,
): Promise<void> {
  return postSSE("/api/temp-completions", body, signal)
    .then((res) => readSSE(res, handlers))
    .catch((err) => {
      if ((err as Error).name === "AbortError") return;
      handlers.onError((err as Error).message || String(err));
    });
}