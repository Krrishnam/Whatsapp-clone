"use client";

import { useEffect, useState } from "react";

import { searchUsers } from "@/src/services/user.service";
import {
  createConversation,
} from "@/src/services/conversation.service";

import { useChat } from "@/src/context/ChatContext";
import { useAuth } from "@/src/context/AuthContext";

interface SearchUser {
  id: string;
  name: string;
  email: string;
}

export default function SearchBar() {
  const [search, setSearch] = useState("");
  const [users, setUsers] = useState<SearchUser[]>([]);
  const [loading, setLoading] = useState(false);
  const [creating, setCreating] = useState(false);

  const { user } = useAuth();

  const {
    refreshConversations,
    selectConversation,
  } = useChat();

  useEffect(() => {
    const query = search.trim();

    if (!query) {
      setUsers([]);
      return;
    }

    const timer = setTimeout(async () => {
      try {
        setLoading(true);

        const data = await searchUsers(query);

        const results =
          data.users || data || [];

        setUsers(
          results.filter(
            (searchedUser: SearchUser) =>
              searchedUser.id !== user?.id
          )
        );
      } catch (error) {
        console.error(
          "Failed to search users:",
          error
        );

        setUsers([]);
      } finally {
        setLoading(false);
      }
    }, 400);

    return () => {
      clearTimeout(timer);
    };
  }, [search, user?.id]);

  const handleUserClick = async (
    selectedUser: SearchUser
  ) => {
    try {
      setCreating(true);

      const data =
        await createConversation(
          selectedUser.id
        );

      /*
       * Backend may return:
       * { conversation: {...} }
       * or directly {...}
       */
      const conversation =
        data.conversation || data;

      await refreshConversations();

      if (conversation?.id) {
        await selectConversation(
          conversation
        );
      }

      setSearch("");
      setUsers([]);
    } catch (error) {
      console.error(
        "Failed to create conversation:",
        error
      );
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className="relative">
      {/* Search input */}
      <div className="relative">
        <span className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400">
          🔍
        </span>

        <input
          type="text"
          value={search}
          onChange={(e) =>
            setSearch(e.target.value)
          }
          placeholder="Search or start new chat"
          className="w-full rounded-lg bg-gray-100 py-2.5 pl-10 pr-4 text-sm text-black outline-none placeholder:text-gray-500 focus:bg-white focus:ring-1 focus:ring-green-500"
        />
      </div>

      {/* Search results */}
      {search.trim() && (
        <div className="absolute left-0 right-0 top-full z-50 mt-1 overflow-hidden rounded-lg border border-gray-200 bg-white shadow-lg">
          {loading && (
            <div className="px-4 py-3 text-sm text-gray-500">
              Searching...
            </div>
          )}

          {!loading &&
            users.length === 0 && (
              <div className="px-4 py-3 text-sm text-gray-500">
                No users found
              </div>
            )}

          {!loading &&
            users.length > 0 && (
              <div>
                {users.map(
                  (searchedUser) => (
                    <button
                      key={searchedUser.id}
                      type="button"
                      disabled={creating}
                      onClick={() =>
                        handleUserClick(
                          searchedUser
                        )
                      }
                      className="flex w-full items-center gap-3 px-4 py-3 text-left transition hover:bg-gray-50 disabled:opacity-50"
                    >
                      {/* Avatar */}
                      <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-green-600 font-semibold text-white">
                        {searchedUser.name
                          ?.charAt(0)
                          .toUpperCase() ??
                          "U"}
                      </div>

                      {/* User info */}
                      <div className="min-w-0">
                        <p className="truncate font-medium text-gray-900">
                          {searchedUser.name}
                        </p>

                        <p className="truncate text-xs text-gray-500">
                          {searchedUser.email}
                        </p>
                      </div>
                    </button>
                  )
                )}
              </div>
            )}
        </div>
      )}
    </div>
  );
}