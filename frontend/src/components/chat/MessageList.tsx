"use client";

import {
  useEffect,
  useRef,
} from "react";

import { useAuth } from "@/src/context/AuthContext";
import { useChat } from "@/src/context/ChatContext";

import MessageBubble from "./MessageBubble";

export default function MessageList() {
  const {
    messages,
    loading,
    selectedConversation,
  } = useChat();

  const { user } = useAuth();

  const bottomRef =
    useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({
      behavior: "smooth",
    });
  }, [messages]);

  if (loading) {
    return (
      <div className="flex flex-1 items-center justify-center bg-[#efeae2] text-gray-500">
        Loading messages...
      </div>
    );
  }

  const conversationMessages =
    messages.filter(
      (message) =>
        message.conversation_id ===
        selectedConversation?.id
    );

  if (
    conversationMessages.length === 0
  ) {
    return (
      <div className="flex flex-1 items-center justify-center bg-[#efeae2]">
        <p className="rounded-lg bg-white/80 px-4 py-2 text-sm text-gray-500 shadow-sm">
          No messages yet. Say hello 👋
        </p>
      </div>
    );
  }

  return (
    <div className="flex-1 overflow-y-auto bg-[#efeae2] p-5">
      <div className="space-y-2">
        {conversationMessages.map(
          (message) => (
            <MessageBubble
              key={message.id}
              message={message}
              isOwn={
                message.sender_id ===
                user?.id
              }
            />
          )
        )}

        <div ref={bottomRef} />
      </div>
    </div>
  );
}