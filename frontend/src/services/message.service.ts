import api from "@/src/lib/axios";

export const getMessages = async (
  conversationId: string,
  page = 1,
  limit = 30
) => {
  const response = await api.get(
    `/messages/${conversationId}`,
    {
      params: {
        page,
        limit,
      },
    }
  );

  return response.data;
};

export const sendMessage = async (
  conversationId: string,
  content: string
) => {
  const response = await api.post(
    "/messages",
    {
      conversation_id: conversationId,
      content,
      message_type: "text",
    }
  );

  return response.data;
};

export const deleteMessage = async (
  messageId: string
) => {
  const response = await api.delete(
    `/messages/${messageId}`
  );

  return response.data;
};

export const markDelivered = async (
  messageId: string
) => {
  const response = await api.post(
    `/messages/${messageId}/delivered`
  );

  return response.data;
};

export const markRead = async (
  messageId: string
) => {
  const response = await api.post(
    `/messages/${messageId}/read`
  );

  return response.data;
};