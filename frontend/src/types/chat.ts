export interface Conversation {
  id: string;
  type: "private" | "group";
  name?: string;
  created_at?: string;
  updated_at?: string;

  members?: ConversationMember[];

  latest_message?: LatestMessage | null;
}

export interface ConversationMember {
  id: string;
  user_id: string;

  name?: string;
  email?: string;

  is_admin?: boolean;
  is_online?: boolean;
  last_seen?: string;

  user?: {
    id: string;
    name: string;
    email: string;
    is_online?: boolean;
    last_seen?: string;
  };
}

export interface LatestMessage {
  id: string;
  conversation_id: string;
  sender_id: string;
  content: string;
  message_type: string;
  status: string;
  created_at: string;
}

export interface Message {
  id: string;
  conversation_id: string;
  sender_id: string;
  content: string;
  message_type: string;
  status: string;
  created_at: string;
}

export interface SendMessageRequest {
  conversation_id: string;
  content: string;
  message_type: string;
}