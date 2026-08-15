import api from "@/src/lib/axios";

export const getCurrentUser = async () => {
  const response = await api.get("/users/me");

  return response.data;
};

export const searchUsers = async (
  query: string
) => {
  const response = await api.get(
    "/users/search",
    {
      params: {
        query,
      },
    }
  );

  return response.data;
};