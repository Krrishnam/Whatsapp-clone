"use client";

import { useChat } from "@/src/context/ChatContext";
import { useAuth } from "@/src/context/AuthContext";

export default function ChatHeader() {
  const {
    selectedConversation,
    typing,
  } = useChat();

  const { user } = useAuth();

  if (!selectedConversation) {
    return null;
  }

  const otherMember =
    selectedConversation.members?.find(
      (member) =>
        member.user_id !== user?.id
    );

  const displayName =
    selectedConversation.type === "group"
      ? selectedConversation.name ||
        "Group"
      : otherMember?.user?.name ||
        "Unknown User";

  const initial =
    displayName.charAt(0).toUpperCase();

  const isOnline =
    otherMember?.user?.is_online ??
    otherMember?.is_online ??
    false;

  return (
    <header className="flex h-20 items-center border-b border-gray-200 bg-white px-5">
      {/* Avatar */}
      <div className="flex h-12 w-12 items-center justify-center rounded-full bg-green-500 text-lg font-semibold text-white">
        {initial}
      </div>

      {/* User info */}
      <div className="ml-3">
        <h2 className="font-semibold text-gray-900">
          {displayName}
        </h2>

        {typing ? (
          <p className="text-sm text-green-600">
            typing...
          </p>
        ) : isOnline ? (
          <p className="text-sm text-green-600">
            Online
          </p>
        ) : (
          <p className="text-sm text-gray-500">
            Offline
          </p>
        )}
      </div>
    </header>
  );
}