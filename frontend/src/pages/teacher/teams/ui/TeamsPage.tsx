import { useEffect, useState } from "react";
import { navigate } from "../../../../shared/lib/router";
import { teacherActions } from "../../model/teacherStore";
import { api } from "../../../../shared/api/client";

type Team = {
  id: string;
  name: string;
  createdAt: string;
  leaderId?: string;
  members: { id: string; name: string; email: string }[];
};

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "неизвестная ошибка";
}

export function TeamsPage() {
  return (
    <TeamsPanel
      onOpenChat={(teamId) => {
        teacherActions.selectChatTeam(teamId);
        navigate("/dashboard/chat");
      }}
    />
  );
}

function TeamsPanel({
  onOpenChat,
}: {
  onOpenChat: (teamId: string) => void;
}) {
  const [teams, setTeams] = useState<Team[]>([]);
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    let isActive = true;
    api<Team[]>("/api/teacher/teams")
      .then((data) => {
        if (isActive) setTeams(data);
      })
      .catch((requestError: unknown) => {
        if (isActive) {
          setError(`Не удалось загрузить команды: ${errorMessage(requestError)}`);
        }
      })
      .finally(() => {
        if (isActive) setIsLoading(false);
      });
    return () => {
      isActive = false;
    };
  }, []);

  return (
    <section
      className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="teacher-teams-title"
    >
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Командная работа
      </p>
      <div className="mt-3 flex items-center justify-between gap-4">
        <h1
          className="font-display text-heading-xl font-bold tracking-tight text-ink-950"
          id="teacher-teams-title"
        >
          Команды студентов
        </h1>
        <span className="rounded-pill bg-brand-50 px-3 py-1.5 text-body-xs font-bold text-brand-700">
          {teams.length}
        </span>
      </div>
      <p className="mt-2 max-w-2xl text-body-md text-ink-600">
        Здесь отображаются все действующие команды и их состав. История
        сообщений доступна в чате каждой команды.
      </p>

      {error && (
        <p className="mt-4 rounded-lg bg-red-50 p-3 text-body-sm text-red-700" role="alert">
          {error}
        </p>
      )}
      {isLoading ? (
        <p className="mt-5 text-body-sm text-ink-500" role="status">
          Загружаем команды…
        </p>
      ) : teams.length === 0 ? (
        <p className="mt-5 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
          Пока студенты не создали команды.
        </p>
      ) : (
        <ul className="mt-5 grid gap-4 lg:grid-cols-2">
          {teams.map((team) => (
            <li
              className="rounded-xl border border-(--color-border) p-5"
              key={team.id}
            >
              <div className="flex items-start justify-between gap-3">
                <div>
                  <h3 className="font-bold text-ink-900">{team.name}</h3>
                  <p className="mt-1 text-body-xs text-ink-500">
                    Участников: {team.members.length}
                  </p>
                  {team.leaderId ? (
                    <p className="mt-1 text-body-xs font-semibold text-brand-700">
                      Лидер:{" "}
                      {team.members.find((m) => m.id === team.leaderId)?.name ??
                        "—"}
                    </p>
                  ) : (
                    <p className="mt-1 text-body-xs font-semibold text-amber-700">
                      Лидер не назначен
                    </p>
                  )}
                </div>
                <button
                  className="shrink-0 rounded-lg border border-brand-200 px-3 py-2 text-body-xs font-bold text-brand-700 transition hover:bg-brand-50"
                  onClick={() => onOpenChat(team.id)}
                  type="button"
                >
                  Открыть чат
                </button>
              </div>
              <ul className="mt-4 space-y-2">
                {team.members.map((member) => (
                  <li
                    className="flex min-w-0 items-center gap-3 text-body-sm"
                    key={member.id}
                  >
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-brand-50 text-body-xs font-bold text-brand-700">
                      {member.name.trim().charAt(0).toUpperCase()}
                    </span>
                    <span className="min-w-0">
                      <span className="block truncate font-semibold text-ink-800">
                        {member.name}
                      </span>
                      <span className="block truncate text-body-xs text-ink-500">
                        {member.email}
                      </span>
                    </span>
                    {member.id === team.leaderId && (
                      <span className="ml-auto shrink-0 rounded-full bg-brand-600 px-2.5 py-1 text-[10px] font-bold text-white">
                        Лидер
                      </span>
                    )}
                  </li>
                ))}
              </ul>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
