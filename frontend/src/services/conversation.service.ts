import api from "@/src/lib/axios";

export const getConversations = async () => {
  const response = await api.get("/conversations");

  return response.data;
};

export const createConversation = async (
  userId: string
) => {
  const response = await api.post(
    "/conversations",
    {
      user_id: userId,
    }
  );

  return response.data;
};

export const createGroup = async (
  name: string,
  members: string[]
) => {
  const response = await api.post(
    "/conversations/group",
    {
      name,
      members,
    }
  );

  return response.data;
};

export const addGroupMember = async (
  conversationId: string,
  userId: string
) => {
  const response = await api.post(
    `/conversations/${conversationId}/members`,
    {
      user_id: userId,
    }
  );

  return response.data;
};

export const removeGroupMember = async (
  conversationId: string,
  userId: string
) => {
  const response = await api.delete(
    `/conversations/${conversationId}/members/${userId}`
  );

  return response.data;
};

export const leaveGroup = async (
  conversationId: string
) => {
  const response = await api.post(
    `/conversations/${conversationId}/leave`
  );

  return response.data;
};