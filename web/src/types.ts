export interface Chat {
  id: string;
  title: string;
  systemPrompt: string;
  providerId: string;
  model: string;
  createdAt: number;
  updatedAt: number;
}

export interface Message {
  id: string;
  chatId: string;
  parentId: string;
  role: "user" | "assistant";
  content: string;
  active: boolean;
  model: string;
  error: string;
  createdAt: number;
}

export interface ChatDetail {
  chat: Chat;
  messages: Message[];
  variantCounts: Record<string, number>;
}

export interface ProviderInfo {
  id: string;
  name: string;
  models: string[];
  error?: string;
  hasKey: boolean;
}

export interface AppConfig {
  authRequired: boolean;
  authed: boolean;
}

export interface CompletionBody {
  content?: string;
  prefill?: string;
  messageId?: string;
  providerId?: string;
  model?: string;
}