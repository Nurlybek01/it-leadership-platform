import { useCallback, useEffect, useState } from "react";
import { api } from "../../../shared/api/client";

type UnreadRoomCount = {
  teamId: string | null;
  count: number;
};

export type ChatUnreadCounts = Record<string, number>;

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "неизвестная ошибка";
}

export function useChatUnreadCounts(userId: string | undefined) {
  const [unreadCounts, setUnreadCounts] = useState<ChatUnreadCounts>({});
  const [error, setError] = useState("");

  const refreshUnreadCounts = useCallback(async () => {
    if (!userId) return;

    try {
      const rooms = await api<UnreadRoomCount[]>("/api/chat/unread");
      setUnreadCounts(
        Object.fromEntries(
          rooms.map(({ teamId, count }) => [teamId ?? "general", count]),
        ),
      );
      setError("");
    } catch (requestError) {
      setError(
        `Не удалось загрузить количество непрочитанных сообщений: ${errorMessage(requestError)}`,
      );
    }
  }, [userId]);

  useEffect(() => {
    if (!userId) return;

    const initialLoad = window.setTimeout(
      () => void refreshUnreadCounts(),
      0,
    );
    const timer = window.setInterval(() => void refreshUnreadCounts(), 5000);
    return () => {
      window.clearTimeout(initialLoad);
      window.clearInterval(timer);
    };
  }, [refreshUnreadCounts, userId]);

  return {
    unreadCounts: userId ? unreadCounts : {},
    unreadError: userId ? error : "",
    refreshUnreadCounts,
  };
}
