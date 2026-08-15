"use client";

import { Message } from "@/src/types/message";

interface Props {
  message: Message;
  isOwn: boolean;
}

export default function MessageBubble({
  message,
  isOwn,
}: Props) {
  const time = new Date(
    message.created_at
  ).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
  });

  return (
    <div
      className={`flex ${
        isOwn
          ? "justify-end"
          : "justify-start"
      }`}
    >
      <div
        className={`max-w-[70%] rounded-2xl px-4 py-2 shadow-sm ${
          isOwn
            ? "rounded-br-sm bg-[#d9fdd3]"
            : "rounded-bl-sm bg-white"
        }`}
      >
        <p className="break-words text-sm text-gray-800">
          {message.content}
        </p>

        <div className="mt-1 flex items-center justify-end gap-1">
          <span className="text-[10px] text-gray-400">
            {time}
          </span>

          {isOwn && (
            <span
              className={`text-xs ${
                message.status ===
                "read"
                  ? "text-blue-500"
                  : "text-gray-400"
              }`}
            >
              {message.status ===
              "read"
                ? "✓✓"
                : message.status ===
                  "delivered"
                ? "✓✓"
                : "✓"}
            </span>
          )}
        </div>
      </div>
    </div>
  );
}