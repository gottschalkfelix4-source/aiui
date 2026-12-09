export interface Chat {
  id: string;
  title: string;
  systemPrompt: string;
  providerId: string;
  model: string;
  temperature: number;
  topP: number;
  maxTokens: number;
  pinned: boolean;
  archived: boolean;
  knowledgeIds: string[];
  webSearch: boolean;
  createdAt: number;
  updatedAt: number;
}

export interface KnowledgeBase {
  id: string;
  name: string;
  createdAt: number;
  fileCount: number;
  chunkCount: number;
}

export interface KnowledgeFile {
  id: string;
  kbId: string;
  name: string;
  createdAt: number;
  chunkCount: number;
}

export interface Memory {
  id: string;
  userId: string;
  content: string;
  createdAt: number;
  updatedAt: number;
}

export interface Group {
  id: string;
  name: string;
  createdAt: number;
  memberCount: number;
  modelCount: number;
  members?: string[];
  models?: string[];
}

export interface CustomModel {
  id: string;
  providerId: string;
  providerName: string;
  modelId: string;
  name: string;
  createdAt: number;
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
  custom?: { modelId: string; name: string }[];
  error?: string;
  hasKey: boolean;
}

export interface AppConfig {
  authRequired: boolean;
  authed: boolean;
  role: string;
  name: string;
  defaultTheme: string;
  userName: string;
  signup: boolean;
  webSearch: boolean;
  tts: boolean;
  stt: boolean;
}

export interface User {
  id: string;
  name: string;
  email: string;
  role: "admin" | "user";
  createdAt: number;
  lastActiveAt: number;
}

export interface Prompt {
  id: string;
  title: string;
  description: string;
  content: string;
  global: boolean;
  createdAt: number;
  updatedAt: number;
}

export interface AdminProvider {
  id: string;
  name: string;
  baseUrl: string;
  apiKey: string;
  createdAt: number;
}

export interface CompletionBody {
  content?: string;
  prefill?: string;
  messageId?: string;
  providerId?: string;
  model?: string;
}