"use client";

import SearchBar from "./SearchBar";
import ConversationList from "./ConversationList";

import { useChat } from "@/src/context/ChatContext";
import { useAuth } from "@/src/context/AuthContext";

export default function Sidebar() {
  const {
    conversations,
    selectedConversation,
    selectConversation,
  } = useChat();

  const { user, logout } = useAuth();

  return (
    <aside className="flex h-full w-full flex-col border-r border-gray-200 bg-white md:w-[350px]">

      {/* Header */}
      <div className="flex items-center justify-between border-b border-gray-200 px-5 py-4">

        <div className="flex items-center gap-3">

          {/* Avatar */}
          <div className="flex h-12 w-12 items-center justify-center rounded-full bg-green-600 text-lg font-semibold text-white">
            {user?.name
              ?.charAt(0)
              .toUpperCase() || "U"}
          </div>

          {/* User */}
          <div>
            <h2 className="font-semibold text-gray-900">
              {user?.name || "User"}
            </h2>

            <p className="text-sm text-green-600">
              Online
            </p>
          </div>

        </div>

        <button
          onClick={logout}
          className="text-sm text-gray-600 transition hover:text-gray-900"
        >
          Logout
        </button>

      </div>

      {/* Search */}
      <div className="border-b border-gray-100 p-4">
        <SearchBar />
      </div>

      {/* Conversations */}
      <div className="flex-1 overflow-y-auto">

        <ConversationList
          conversations={conversations}
          selectedConversation={
            selectedConversation
          }
          selectConversation={
            selectConversation
          }
        />

      </div>

    </aside>
  );
}