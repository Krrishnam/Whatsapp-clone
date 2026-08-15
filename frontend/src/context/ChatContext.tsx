"use client";

import {
  createContext,
  useContext,
  useEffect,
  useState,
  ReactNode,
} from "react";

import { useAuth } from "@/src/context/AuthContext";

import {
  getConversations,
} from "@/src/services/conversation.service";

import {
  getMessages,
} from "@/src/services/message.service";

import {
  createWebSocket,
} from "@/src/lib/websockets";

import {
  Conversation,
} from "@/src/types/chat";

import {
  Message,
} from "@/src/types/message";

interface ChatContextType {
  conversations: Conversation[];
  selectedConversation: Conversation | null;
  messages: Message[];

  loading: boolean;
  typing: boolean;

  selectConversation: (
    conversation: Conversation
  ) => Promise<void>;

  sendMessage: (
    content: string
  ) => void;

  sendTyping: () => void;

  sendStopTyping: () => void;

  refreshConversations: () => Promise<void>;
}

const ChatContext =
  createContext<ChatContextType | undefined>(
    undefined
  );

export function ChatProvider({
  children,
}: {
  children: ReactNode;
}) {
  const { token } = useAuth();

  const [
    conversations,
    setConversations,
  ] = useState<Conversation[]>([]);

  const [
    selectedConversation,
    setSelectedConversation,
  ] = useState<Conversation | null>(null);

  const [
    messages,
    setMessages,
  ] = useState<Message[]>([]);

  const [
    loading,
    setLoading,
  ] = useState(false);

  const [
    typing,
    setTyping,
  ] = useState(false);

  const [
    socket,
    setSocket,
  ] = useState<WebSocket | null>(null);

  const refreshConversations =
    async (): Promise<void> => {
      try {
        const data =
          await getConversations();

        if (Array.isArray(data)) {
          setConversations(data);
        } else {
          setConversations(
            data?.conversations ?? []
          );
        }
      } catch (error) {
        console.error(
          "Failed to load conversations:",
          error
        );
      }
    };

  useEffect(() => {
    if (!token) {
      return;
    }

    refreshConversations();
  }, [token]);

  useEffect(() => {
    if (!token) {
      return;
    }

    let ws: WebSocket | null = null;
    let cancelled = false;

    const connect = () => {
      if (cancelled) {
        return;
      }

      ws = createWebSocket(token);

      ws.onopen = () => {
        if (cancelled) {
          return;
        }

        console.log(
          "WebSocket connected"
        );

        setSocket(ws);
      };

      ws.onmessage = (
        event: MessageEvent
      ) => {
        if (cancelled) {
          return;
        }

        try {
          const data = JSON.parse(
            event.data
          );

          // Typing indicator
          if (
            data.type === "typing"
          ) {
            setTyping(true);
            return;
          }

          // Stop typing indicator
          if (
            data.type ===
            "stop_typing"
          ) {
            setTyping(false);
            return;
          }

          // Incoming message
          if (
            data.id &&
            data.conversation_id
          ) {
            const incomingMessage =
              data as Message;

            setMessages((previous) => {
              const exists =
                previous.some(
                  (message) =>
                    message.id ===
                    incomingMessage.id
                );

              if (exists) {
                return previous;
              }

              return [
                ...previous,
                incomingMessage,
              ];
            });
          }
        } catch (error) {
          console.error(
            "Invalid WebSocket message:",
            error
          );
        }
      };

      ws.onclose = (
        event: CloseEvent
      ) => {
        if (cancelled) {
          return;
        }

        console.log(
          "WebSocket disconnected:",
          event.code,
          event.reason
        );

        setSocket(null);
      };

      ws.onerror = () => {
        if (cancelled) {
          return;
        }

        console.log(
          "WebSocket connection failed"
        );
      };
    };

    // Small delay prevents React Strict Mode
    // from creating a false connection error
    const timeout = setTimeout(
      connect,
      100
    );

    return () => {
      cancelled = true;

      clearTimeout(timeout);

      if (ws) {
        ws.onopen = null;
        ws.onmessage = null;
        ws.onclose = null;
        ws.onerror = null;

        if (
          ws.readyState ===
            WebSocket.CONNECTING ||
          ws.readyState ===
            WebSocket.OPEN
        ) {
          ws.close();
        }
      }

      setSocket(null);
    };
  }, [token]);

  const selectConversation =
    async (
      conversation: Conversation
    ): Promise<void> => {
      setSelectedConversation(
        conversation
      );

      setMessages([]);

      setLoading(true);

      try {
        const data =
          await getMessages(
            conversation.id
          );

        if (Array.isArray(data)) {
          setMessages(data);
        } else {
          setMessages(
            data?.messages ?? []
          );
        }
      } catch (error) {
        console.error(
          "Failed to load messages:",
          error
        );
      } finally {
        setLoading(false);
      }
    };

  const sendMessage = (
    content: string
  ): void => {
    if (
      !socket ||
      socket.readyState !==
        WebSocket.OPEN ||
      !selectedConversation ||
      !content.trim()
    ) {
      return;
    }

    socket.send(
      JSON.stringify({
        conversation_id:
          selectedConversation.id,

        content:
          content.trim(),

        message_type: "text",
      })
    );
  };

  const sendTyping = (): void => {
    if (
      !socket ||
      socket.readyState !==
        WebSocket.OPEN ||
      !selectedConversation
    ) {
      return;
    }

    socket.send(
      JSON.stringify({
        type: "typing",

        conversation_id:
          selectedConversation.id,
      })
    );
  };

  const sendStopTyping = (): void => {
    if (
      !socket ||
      socket.readyState !==
        WebSocket.OPEN ||
      !selectedConversation
    ) {
      return;
    }

    socket.send(
      JSON.stringify({
        type: "stop_typing",

        conversation_id:
          selectedConversation.id,
      })
    );
  };

  return (
    <ChatContext.Provider
      value={{
        conversations,
        selectedConversation,
        messages,
        loading,
        typing,

        selectConversation,
        sendMessage,

        sendTyping,
        sendStopTyping,

        refreshConversations,
      }}
    >
      {children}
    </ChatContext.Provider>
  );
}

export function useChat(): ChatContextType {
  const context =
    useContext(ChatContext);

  if (context === undefined) {
    throw new Error(
      "useChat must be used inside ChatProvider"
    );
  }

  return context;
}