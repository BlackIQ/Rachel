export type MessageRole = "user" | "assistant" | "tool" | "system";

export interface Message {
  id: string;
  chat_id: string;
  content: string;
  thinking?: string;
  role: MessageRole;
  tool_name: string | null;
  tool_error?: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateMessageRequest {
  content: string;
}
