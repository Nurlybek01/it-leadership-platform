import { useCallback, useEffect, useState } from "react";
import type { FormEvent } from "react";
import type { User } from "../../../../entities/user/model/types";
import { api } from "../../../../shared/api/client";

type TeamMember = { id: string; name: string; email: string };
type StudentTeam = {
  id: string;
  name: string;
  createdAt: string;
  leaderId?: string;
  members: TeamMember[];
};

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "неизвестная ошибка";
}

export function TeamPage({ user }: { user: User }) {
  const [teams, setTeams] = useState<StudentTeam[]>([]);
  const [teamName, setTeamName] = useState("");
  const [email, setEmail] = useState("");
  const [members, setMembers] = useState<TeamMember[]>([]);
  const [error, setError] = useState("");
  const [leaderError, setLeaderError] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [isLookingUp, setIsLookingUp] = useState(false);
  const [isCreating, setIsCreating] = useState(false);

  const loadTeams = useCallback(async () => {
    try {
      setTeams(await api<StudentTeam[]>("/api/teams"));
      setError("");
    } catch (requestError) {
      setError(`Не удалось загрузить команды: ${errorMessage(requestError)}`);
    }
  }, []);

  useEffect(() => {
    let isActive = true;
    api<StudentTeam[]>("/api/teams")
      .then((data) => {
        if (isActive) setTeams(data);
      })
      .catch((requestError: unknown) => {
        if (isActive)
          setError(`Не удалось загрузить группы: ${errorMessage(requestError)}`);
      })
      .finally(() => {
        if (isActive) setIsLoading(false);
      });
    return () => {
      isActive = false;
    };
  }, []);

  const addMember = async () => {
    const normalizedEmail = email.trim().toLowerCase();
    if (!normalizedEmail) {
      setError("Введите email участника.");
      return;
    }
    if (members.length >= 4) {
      setError("В группе может быть не больше 5 человек, включая вас.");
      return;
    }
    if (
      normalizedEmail === user.email.toLowerCase() ||
      members.some((member) => member.email === normalizedEmail)
    ) {
      setError("Этот аккаунт уже добавлен в группу.");
      return;
    }

    setIsLookingUp(true);
    setError("");
    try {
      const found = await api<TeamMember>(
        `/api/students/lookup?email=${encodeURIComponent(normalizedEmail)}`,
      );
      setMembers((current) => [...current, found]);
      setEmail("");
    } catch (requestError) {
      setError(`Не удалось найти студента: ${errorMessage(requestError)}`);
    } finally {
      setIsLookingUp(false);
    }
  };

  const assignLeader = async (teamId: string, userId: string) => {
    setLeaderError("");
    try {
      await api(`/api/teams/${teamId}/leader`, {
        method: "PUT",
        body: { userId },
      });
      await loadTeams();
    } catch (requestError) {
      setLeaderError(`Не удалось назначить лидера: ${errorMessage(requestError)}`);
    }
  };

  const createTeam = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setIsCreating(true);
    setError("");
    try {
      await api("/api/teams", {
        method: "POST",
        body: {
          name: teamName.trim(),
          memberEmails: members.map((member) => member.email),
        },
      });
      setTeamName("");
      setMembers([]);
      await loadTeams();
    } catch (requestError) {
      setError(`Не удалось создать команду: ${errorMessage(requestError)}`);
    } finally {
      setIsCreating(false);
    }
  };

  return (
    <section
      className="min-h-112 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="student-team-title"
    >
      <p className="text-label font-bold uppercase text-brand-600">
        Раздел студента
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="student-team-title"
      >
        Команды
      </h1>
      <p className="mt-2 text-body-md text-ink-500">
        Создайте команду до 5 человек, включая вас. Приглашать можно любых
        студентов платформы, независимо от учебной группы; участвовать можно в
        нескольких командах. Участники сами выбирают лидера команды — его видит
        преподаватель.
      </p>

      {(
        <div className="mt-8 grid gap-8 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
          <form
            className="rounded-xl border border-(--color-border) p-5 sm:p-6"
            onSubmit={(event) => void createTeam(event)}
          >
            <h2 className="text-heading-md font-bold text-ink-900">
              Новая команда
            </h2>
            <label
              className="mt-5 block text-body-sm font-semibold text-ink-700"
              htmlFor="student-team-name"
            >
              Название команды
            </label>
            <input
              autoComplete="off"
              className="mt-2 w-full rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm text-ink-900 outline-none focus:border-brand-500"
              id="student-team-name"
              maxLength={80}
              onChange={(event) => setTeamName(event.target.value)}
              placeholder="Например, Команда проекта"
              required
              value={teamName}
            />

            <label
              className="mt-5 block text-body-sm font-semibold text-ink-700"
              htmlFor="student-team-member-email"
            >
              Добавить участника по email
            </label>
            <div className="mt-2 flex gap-2">
              <input
                autoComplete="email"
                className="min-w-0 flex-1 rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm text-ink-900 outline-none focus:border-brand-500"
                id="student-team-member-email"
                onChange={(event) => setEmail(event.target.value)}
                placeholder="student@example.com"
                type="email"
                value={email}
              />
              <button
                className="rounded-lg border border-brand-200 px-4 py-2 text-body-sm font-semibold text-brand-700 transition hover:bg-brand-50 disabled:cursor-not-allowed disabled:opacity-50"
                disabled={isLookingUp || members.length >= 4}
                onClick={() => void addMember()}
                type="button"
              >
                {isLookingUp ? "Поиск…" : "Добавить"}
              </button>
            </div>
            <p className="mt-2 text-body-xs text-ink-500">
              Мест занято: {members.length + 1} из 5 (вы — создатель команды).
            </p>

            {members.length > 0 && (
              <ul className="mt-4 space-y-2" aria-label="Добавленные участники">
                {members.map((member) => (
                  <li
                    className="flex items-center justify-between gap-3 rounded-lg bg-ink-50 px-3 py-2"
                    key={member.id}
                  >
                    <span className="min-w-0">
                      <span className="block truncate text-body-sm font-semibold text-ink-800">
                        {member.name}
                      </span>
                      <span className="block truncate text-body-xs text-ink-500">
                        {member.email}
                      </span>
                    </span>
                    <button
                      aria-label={`Удалить ${member.name}`}
                      className="shrink-0 rounded px-2 py-1 text-body-xs font-semibold text-ink-500 hover:bg-white hover:text-red-600"
                      onClick={() =>
                        setMembers((current) =>
                          current.filter(
                            (item) => item.id !== member.id,
                          ),
                        )
                      }
                      type="button"
                    >
                      Удалить
                    </button>
                  </li>
                ))}
              </ul>
            )}

            {error && (
              <p
                className="mt-4 rounded-lg bg-red-50 p-3 text-body-sm text-red-700"
                role="alert"
              >
                {error}
              </p>
            )}

            <button
              className="mt-6 w-full rounded-lg bg-brand-600 px-4 py-3 text-body-sm font-bold text-white transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
              disabled={isCreating || isLookingUp || !teamName.trim()}
              type="submit"
            >
              {isCreating ? "Создание…" : "Создать команду"}
            </button>
          </form>

          <div>
            <div className="flex items-center justify-between gap-3">
              <h2 className="text-heading-md font-bold text-ink-900">
                Мои команды
              </h2>
              <span className="rounded-full bg-brand-50 px-3 py-1 text-body-xs font-bold text-brand-700">
                {teams.length}
              </span>
            </div>
            {leaderError && (
              <p className="mt-4 rounded-lg bg-red-50 p-3 text-body-sm text-red-700" role="alert">
                {leaderError}
              </p>
            )}
            {isLoading ? (
              <p className="mt-5 text-body-sm text-ink-500">
                Загружаем команды…
              </p>
            ) : teams.length === 0 ? (
              <p className="mt-5 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
                Пока нет команд. Создайте первую — она появится здесь.
              </p>
            ) : (
              <ul className="mt-4 space-y-3">
                {teams.map((team) => (
                  <li
                    className="rounded-xl border border-(--color-border) p-4"
                    key={team.id}
                  >
                    <h3 className="font-semibold text-ink-900">{team.name}</h3>
                    <p className="mt-1 text-body-xs text-ink-500">
                      Участников: {team.members.length}
                    </p>
                    {!team.leaderId && (
                      <p className="mt-2 rounded-lg bg-amber-50 p-2.5 text-body-xs text-amber-800">
                        Лидер не назначен — выберите одного из участников.
                      </p>
                    )}
                    <ul className="mt-3 space-y-2">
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
                              {member.email.toLowerCase() ===
                              user.email.toLowerCase()
                                ? " (вы)"
                                : ""}
                            </span>
                            <span className="block truncate text-body-xs text-ink-500">
                              {member.email}
                            </span>
                          </span>
                          {member.id === team.leaderId ? (
                            <span className="ml-auto shrink-0 rounded-full bg-brand-600 px-2.5 py-1 text-[10px] font-bold text-white">
                              Лидер
                            </span>
                          ) : (
                            <button
                              className="ml-auto shrink-0 rounded-md border border-brand-200 px-2.5 py-1 text-[11px] font-semibold text-brand-700 transition hover:bg-brand-50"
                              onClick={() => void assignLeader(team.id, member.id)}
                              type="button"
                            >
                              Назначить лидером
                            </button>
                          )}
                        </li>
                      ))}
                    </ul>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      )}
    </section>
  );
}
