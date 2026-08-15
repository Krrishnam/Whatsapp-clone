"use client";

import { useAuth } from "@/src/context/AuthContext";
import { ChatProvider } from "@/src/context/ChatContext";
import ChatLayout from "@/src/components/chat/ChatLayout";

export default function ChatPage() {
  const { loading, isAuthenticated } = useAuth();

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[#f0f2f5]">
        <p className="text-gray-600">Loading...</p>
      </div>
    );
  }

  if (!isAuthenticated) {
    return null;
  }

  return (
    <ChatProvider>
      <ChatLayout />
    </ChatProvider>
  );
}