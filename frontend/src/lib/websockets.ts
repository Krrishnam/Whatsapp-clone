const WS_URL =
  process.env.NEXT_PUBLIC_WS_URL;

export const createWebSocket = (
  token: string
): WebSocket => {
  if (!WS_URL) {
    throw new Error(
      "NEXT_PUBLIC_WS_URL is not configured"
    );
  }

  return new WebSocket(
    `${WS_URL}?token=${encodeURIComponent(token)}`
  );
};