"use client";

import { Conversation } from "@/src/types/chat";
import ConversationItem from "./ConversationItem";

interface Props {
  conversations: Conversation[];
  selectedConversation: Conversation | null;
  selectConversation: (
    conversation: Conversation
  ) => Promise<void>;
  search?: string;
}

export default function ConversationList({
  conversations,
  selectedConversation,
  selectConversation,
  search = "",
}: Props) {
  const filteredConversations = conversations.filter(
    (conversation) => {
      if (!search.trim()) return true;

      const currentUserName =
        conversation.members?.find(
          (member) => member.user_id !== undefined
        )?.user?.name || "";

      return currentUserName
        .toLowerCase()
        .includes(search.toLowerCase());
    }
  );

  if (filteredConversations.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center px-6 py-16 text-center">
        <div className="mb-4 text-5xl">💬</div>

        <h3 className="font-semibold text-gray-800">
          No conversations
        </h3>

        <p className="mt-2 text-sm text-gray-500">
          Search for a user to start a new chat.
        </p>
      </div>
    );
  }

  return (
    <div className="divide-y divide-gray-100">
      {filteredConversations.map(
        (conversation, index) => {
          const otherMember =
            conversation.members?.find(
              (member) =>
                member.user_id !== undefined
            );

          /*
           * conversation.id should normally be unique.
           * Adding the other user's ID makes the key
           * safe even if the backend accidentally
           * returns duplicate conversation IDs.
           */
          const uniqueKey = `${conversation.id}-${
            otherMember?.user_id ?? index
          }`;

          return (
            <ConversationItem
              key={uniqueKey}
              conversation={conversation}
              selected={
                selectedConversation?.id ===
                conversation.id
              }
              onClick={() =>
                selectConversation(conversation)
              }
            />
          );
        }
      )}
    </div>
  );
}