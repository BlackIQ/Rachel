import { api } from "../lib/api";

import type { Message, CreateMessageRequest } from "../types/message";

export async function getMessages(chatId: string): Promise<Message[]> {
  const { data } = await api.get<Message[]>(`/api/messages/${chatId}`);

  return data;
}

export async function createMessage(
  chatId: string,
  payload: CreateMessageRequest,
): Promise<Message[]> {
  const { data } = await api.post<Message[]>(
    `/api/messages/${chatId}`,
    payload,
  );

  return data;
}
