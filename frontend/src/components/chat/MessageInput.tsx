"use client";

import {
  useEffect,
  useRef,
  useState,
} from "react";

import { useChat } from "@/src/context/ChatContext";

export default function MessageInput() {
  const {
    sendMessage,
    sendTyping,
    sendStopTyping,
  } = useChat();

  const [value, setValue] =
    useState("");

  const typingTimeout =
    useRef<ReturnType<
      typeof setTimeout
    > | null>(null);

  useEffect(() => {
    return () => {
      if (typingTimeout.current) {
        clearTimeout(
          typingTimeout.current
        );
      }

      sendStopTyping();
    };
  }, [sendStopTyping]);

  const handleChange = (
    newValue: string
  ) => {
    setValue(newValue);

    if (!newValue.trim()) {
      sendStopTyping();

      if (typingTimeout.current) {
        clearTimeout(
          typingTimeout.current
        );
      }

      return;
    }

    sendTyping();

    if (typingTimeout.current) {
      clearTimeout(
        typingTimeout.current
      );
    }

    typingTimeout.current =
      setTimeout(() => {
        sendStopTyping();
      }, 1000);
  };

  const submit = () => {
    const message =
      value.trim();

    if (!message) {
      return;
    }

    sendMessage(message);

    setValue("");

    sendStopTyping();

    if (typingTimeout.current) {
      clearTimeout(
        typingTimeout.current
      );

      typingTimeout.current = null;
    }
  };

  return (
    <div className="border-t border-gray-200 bg-[#f0f2f5] p-3">
      <div className="flex items-center gap-3">
        <button
          type="button"
          className="text-2xl text-gray-500 transition hover:text-gray-700"
        >
          😊
        </button>

        <input
          type="text"
          value={value}
          onChange={(e) =>
            handleChange(
              e.target.value
            )
          }
          onKeyDown={(e) => {
            if (
              e.key === "Enter" &&
              !e.shiftKey
            ) {
              e.preventDefault();
              submit();
            }
          }}
          placeholder="Type a message"
          className="flex-1 rounded-xl bg-white px-4 py-3 text-sm text-black outline-none placeholder:text-gray-400 focus:ring-1 focus:ring-green-500"
        />

        <button
          type="button"
          onClick={submit}
          disabled={!value.trim()}
          className="flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-[#25D366] text-white transition hover:bg-[#20bd5a] disabled:cursor-not-allowed disabled:opacity-40"
        >
          ➤
        </button>
      </div>
    </div>
  );
}