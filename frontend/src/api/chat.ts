import { api } from "../lib/api";

import type { Chat, CreateChatRequest, UpdateChatRequest } from "../types/chat";

export async function getChats(): Promise<Chat[]> {
  const { data } = await api.get<Chat[]>("/api/chats");

  return data;
}

export async function createChat(payload: CreateChatRequest): Promise<Chat> {
  const { data } = await api.post<Chat>("/api/chats", payload);

  return data;
}

export async function getChat(chatId: string): Promise<Chat> {
  const { data } = await api.get<Chat>(`/api/chats/${chatId}`);

  return data;
}

export async function updateChat(
  chatId: string,
  payload: UpdateChatRequest,
): Promise<Chat> {
  const { data } = await api.patch<Chat>(`/api/chats/${chatId}`, payload);

  return data;
}

export async function deleteChat(chatId: string): Promise<void> {
  await api.delete(`/api/chats/${chatId}`);
}
