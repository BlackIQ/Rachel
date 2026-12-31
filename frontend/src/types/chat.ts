export interface Chat {
  id: string;
  title: string;
  created_at: string;
  updated_at: string;
}

export interface CreateChatRequest {
  title: string;
}

export interface UpdateChatRequest {
  title?: string | null;
}
