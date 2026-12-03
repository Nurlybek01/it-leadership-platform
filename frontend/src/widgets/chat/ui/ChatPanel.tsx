import { useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import type { User } from "../../../entities/user/model/types";
import { api } from "../../../shared/api/client";
import { UnreadBadge } from "./UnreadBadge";
import type { ChatUnreadCounts } from "./useChatUnreadCounts";

type ChatTeam = {
  id: string;
  name: string;
};

type ChatRoom = {
  id: string | null;
  name: string;
};

type ChatMessage = {
  id: string;
  senderId: string;
  senderName: string;
  senderRole: User["role"];
  content: string;
  createdAt: string;
};

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "неизвестная ошибка";
}

export function ChatPanel({
  user,
  selectedTeamId = null,
  unreadCounts,
  onMessagesRead,
}: {
  user: User;
  selectedTeamId?: string | null;
  unreadCounts: ChatUnreadCounts;
  onMessagesRead: () => void;
}) {
  const [rooms, setRooms] = useState<ChatRoom[]>([]);
  const [selectedRoomId, setSelectedRoomId] = useState<string | null>(
    selectedTeamId,
  );
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [draft, setDraft] = useState("");
  const [roomError, setRoomError] = useState("");
  const [error, setError] = useState("");
  const [isLoadingRooms, setIsLoadingRooms] = useState(true);
  const [isLoadingMessages, setIsLoadingMessages] = useState(true);
  const [isSending, setIsSending] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let isActive = true;
    const loadRooms = async () => {
      try {
        const teams = await api<ChatTeam[]>(
          user.role === "teacher" ? "/api/teacher/teams" : "/api/teams",
        );
        if (isActive) {
          setRooms([
            { id: null, name: "Общий чат" },
            ...teams.map((team) => ({
              id: team.id,
              name: `Команда: ${team.name}`,
            })),
          ]);
          setRoomError("");
        }
      } catch (requestError) {
        if (isActive) {
          setRooms([{ id: null, name: "Общий чат" }]);
          setRoomError(`Не удалось загрузить список чатов: ${errorMessage(requestError)}`);
        }
      } finally {
        if (isActive) setIsLoadingRooms(false);
      }
    };
    void loadRooms();
    return () => {
      isActive = false;
    };
  }, [user.role]);

  const activeRoom =
    rooms.find((room) => room.id === selectedRoomId) ?? rooms[0];
  const activeRoomId = activeRoom?.id ?? null;
  const messagesPath = activeRoomId
    ? `/api/chat/messages?teamId=${encodeURIComponent(activeRoomId)}`
    : "/api/chat/messages";

  useEffect(() => {
    let isActive = true;
    const loadMessages = async () => {
      try {
        const data = await api<ChatMessage[]>(messagesPath);
        if (isActive) {
          setMessages(data);
          setError("");
          onMessagesRead();
        }
      } catch (requestError) {
        if (isActive) {
          setError(`Не удалось загрузить сообщения: ${errorMessage(requestError)}`);
        }
      } finally {
        if (isActive) setIsLoadingMessages(false);
      }
    };
    void loadMessages();
    const timer = window.setInterval(() => void loadMessages(), 5000);
    return () => {
      isActive = false;
      window.clearInterval(timer);
    };
  }, [messagesPath, onMessagesRead]);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const selectRoom = (room: ChatRoom) => {
    if (room.id === activeRoom?.id) return;
    setSelectedRoomId(room.id);
    setMessages([]);
    setIsLoadingMessages(true);
    setError("");
  };

  const sendMessage = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const content = draft.trim();
    if (!content || !activeRoom) return;

    setIsSending(true);
    setError("");
    try {
      const message = await api<ChatMessage>("/api/chat/messages", {
        method: "POST",
        body: {
          ...(activeRoom.id ? { teamId: activeRoom.id } : {}),
          content,
        },
      });
      setMessages((current) => [...current, message]);
      setDraft("");
    } catch (requestError) {
      setError(`Не удалось отправить сообщение: ${errorMessage(requestError)}`);
    } finally {
      setIsSending(false);
    }
  };

  const canSend = user.role === "teacher" || activeRoomId !== null;

  return (
    <section
      className="mt-8 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="chat-title"
    >
      <p className="text-label font-bold uppercase text-brand-600">
        Общение
      </p>
      <h1
        className="mt-2 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="chat-title"
      >
        Чат
      </h1>
      <div className="mt-6 grid gap-5 lg:grid-cols-[15rem_minmax(0,1fr)]">
        <nav
          aria-label="Список чатов"
          className="rounded-xl border border-(--color-border) p-3"
        >
          <h2 className="px-2 py-2 text-body-sm font-bold text-ink-800">
            Ваши чаты
          </h2>
          {isLoadingRooms ? (
            <p className="px-2 py-3 text-body-sm text-ink-500" role="status">
              Загружаем чаты…
            </p>
          ) : (
            <ul className="space-y-1">
              {rooms.map((room) => (
                <li key={room.id ?? "general"}>
                  <button
                    aria-current={activeRoom?.id === room.id ? "page" : undefined}
                    className={`w-full rounded-lg px-3 py-2.5 text-left text-body-sm font-semibold ${activeRoom?.id === room.id ? "bg-brand-50 text-brand-700" : "text-ink-600 hover:bg-ink-50"}`}
                    onClick={() => selectRoom(room)}
                    type="button"
                  >
                    <span>{room.name}</span>
                    <UnreadBadge
                      count={unreadCounts[room.id ?? "general"] ?? 0}
                    />
                  </button>
                </li>
              ))}
            </ul>
          )}
          {roomError && (
            <p className="mt-3 rounded-lg bg-red-50 p-3 text-body-xs text-red-700" role="alert">
              {roomError}
            </p>
          )}
        </nav>

        <div className="min-w-0 rounded-xl border border-(--color-border) p-4 sm:p-5">
          <div className="border-b border-(--color-border) pb-3">
            <h2 className="font-bold text-ink-900">
              {activeRoom?.name ?? "Чат"}
            </h2>
            <p className="mt-1 text-body-xs text-ink-500">
              {activeRoomId
                ? "Сообщения доступны участникам команды; преподаватель видит историю всех команд."
                : user.role === "teacher"
                  ? "Объявления видны всем студентам. Публиковать может только преподаватель."
                  : "Объявления для всех студентов; писать может только преподаватель."}
            </p>
          </div>

          <div
            aria-live="polite"
            className="mt-4 flex min-h-72 max-h-[60vh] flex-col gap-3 overflow-y-auto rounded-lg bg-ink-50 p-3 sm:p-4"
            role="log"
            aria-label="Сообщения чата"
          >
            {isLoadingMessages ? (
              <p className="m-auto text-body-sm text-ink-500" role="status">
                Загружаем сообщения…
              </p>
            ) : messages.length === 0 ? (
              <p className="m-auto text-body-sm text-ink-500">
                Сообщений пока нет.
              </p>
            ) : (
              messages.map((message) => {
                const isOwnMessage = message.senderId === user.id;
                return (
                  <div
                    className={`flex ${isOwnMessage ? "justify-end" : "justify-start"}`}
                    key={message.id}
                  >
                    <article
                      className={`max-w-[85%] rounded-xl px-4 py-3 ${isOwnMessage ? "bg-brand-600 text-white" : "bg-white text-ink-900"}`}
                    >
                      <p
                        className={`text-body-xs font-bold ${isOwnMessage ? "text-brand-100" : "text-ink-600"}`}
                      >
                        {isOwnMessage ? "Вы" : message.senderName}
                        {message.senderRole === "teacher" ? " · преподаватель" : ""}
                      </p>
                      <p className="mt-1 whitespace-pre-wrap wrap-break-word text-body-sm">
                        {message.content}
                      </p>
                      <time
                        className={`mt-2 block text-right text-[10px] ${isOwnMessage ? "text-brand-100" : "text-ink-400"}`}
                        dateTime={message.createdAt}
                      >
                        {new Date(message.createdAt).toLocaleString("ru-RU", {
                          dateStyle: "short",
                          timeStyle: "short",
                        })}
                      </time>
                    </article>
                  </div>
                );
              })
            )}
            <div ref={messagesEndRef} />
          </div>

          {error && (
            <p className="mt-3 rounded-lg bg-red-50 p-3 text-body-sm text-red-700" role="alert">
              {error}
            </p>
          )}

          {canSend ? (
            <form className="mt-4" onSubmit={(event) => void sendMessage(event)}>
              <label className="sr-only" htmlFor="chat-message">
                Новое сообщение
              </label>
              <textarea
                className="w-full resize-y rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm text-ink-900 outline-none focus:border-brand-500 disabled:bg-ink-50"
                disabled={isSending || !activeRoom}
                id="chat-message"
                maxLength={4000}
                onChange={(event) => setDraft(event.target.value)}
                placeholder="Напишите сообщение…"
                rows={3}
                value={draft}
              />
              <div className="mt-2 flex items-center justify-between gap-3">
                <span className="text-body-xs text-ink-400">
                  {draft.length}/4000
                </span>
                <button
                  className="rounded-lg bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
                  disabled={isSending || !draft.trim() || !activeRoom}
                  type="submit"
                >
                  {isSending ? "Отправка…" : "Отправить"}
                </button>
              </div>
            </form>
          ) : (
            <p className="mt-4 rounded-lg bg-ink-50 p-3 text-body-sm text-ink-500">
              В общем чате публиковать сообщения может только преподаватель.
            </p>
          )}
        </div>
      </div>
    </section>
  );
}
