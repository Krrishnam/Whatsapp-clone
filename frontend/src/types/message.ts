export type MessageType =
  | "text"
  | "image"
  | "file";

export type MessageStatus =
  | "sent"
  | "delivered"
  | "read";

export interface Message {
  id: string;
  conversation_id: string;
  sender_id: string;
  content: string;
  message_type: MessageType | string;
  status: MessageStatus | string;
  created_at: string;
}