"use client";

import { useChat } from "@/src/context/ChatContext";

import ChatHeader from "./ChatHeader";
import MessageList from "./MessageList";
import MessageInput from "./MessageInput";
import TypingIndicator from "./TypingIndicator";

export default function ChatWindow() {
  const {
    selectedConversation,
    typing,
  } = useChat();

  if (!selectedConversation) {
    return (
      <section className="hidden flex-1 items-center justify-center md:flex">
        <div className="text-center">
          <div className="mb-5 text-7xl">
            💬
          </div>

          <h1 className="text-3xl font-semibold text-gray-700">
            ChatFlow
          </h1>

          <p className="mt-2 text-gray-500">
            Select a conversation to start
            chatting.
          </p>
        </div>
      </section>
    );
  }

  return (
    <section className="flex min-w-0 flex-1 flex-col">
      {/* Chat Header */}
      <ChatHeader />

      {/* Messages */}
      <MessageList />

      {/* Typing Indicator */}
      {typing && <TypingIndicator />}

      {/* Message Input */}
      <MessageInput />
    </section>
  );
}