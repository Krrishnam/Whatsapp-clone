"use client";

import { Conversation } from "@/src/types/chat";
import { useAuth } from "@/src/context/AuthContext";

interface Props {
  conversation: Conversation;
  selected: boolean;
  onClick: () => void;
}

export default function ConversationItem({
  conversation,
  selected,
  onClick,
}: Props) {
  const { user } = useAuth();

  const otherMember = conversation.members?.find(
    (member) => member.user_id !== user?.id
  );

  const displayName =
    conversation.type === "group"
      ? conversation.name || "Group"
      : otherMember?.user?.name || "Unknown User";

  const initial = displayName
    .charAt(0)
    .toUpperCase();

  const isOnline =
    otherMember?.user?.is_online ??
    otherMember?.is_online ??
    false;

  const latestMessage =
    conversation.latest_message;

  const messagePreview =
    latestMessage?.content || "No messages yet";

  const messageTime = latestMessage?.created_at
    ? new Date(
        latestMessage.created_at
      ).toLocaleTimeString([], {
        hour: "2-digit",
        minute: "2-digit",
      })
    : "";

  return (
    <button
      type="button"
      onClick={onClick}
      className={`flex w-full items-center gap-3 border-b border-gray-100 px-4 py-3 text-left transition ${
        selected
          ? "bg-gray-100"
          : "bg-white hover:bg-gray-50"
      }`}
    >
      {/* Avatar */}
      <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-green-600 text-lg font-semibold text-white">
        {initial}
      </div>

      {/* Conversation info */}
      <div className="min-w-0 flex-1">
        <div className="flex items-center justify-between gap-2">
          <h3 className="truncate font-medium text-gray-900">
            {displayName}
          </h3>

          {messageTime && (
            <span className="shrink-0 text-xs text-gray-400">
              {messageTime}
            </span>
          )}
        </div>

        <div className="mt-1 flex items-center justify-between gap-2">
          <p className="truncate text-sm text-gray-500">
            {messagePreview}
          </p>

          {isOnline && (
            <span className="shrink-0 text-xs text-green-600">
              Online
            </span>
          )}
        </div>
      </div>
    </button>
  );
}