import { useCallback, useEffect, useState } from "react";
import { navigate } from "../../../../shared/lib/router";
import { teacherActions } from "../../model/teacherStore";
import { api } from "../../../../shared/api/client";
import { accessStateLabels } from "../../../../entities/github/model/types";
import type {
  TeamContribution,
  TeamGitHub,
} from "../../../../entities/github/model/types";
import { MemberContribution } from "../../../../entities/github/ui/MemberContribution";
import { TeamCommits } from "../../../../entities/github/ui/TeamCommits";
import { TeamBoardView } from "../../../../widgets/kanban/ui/TeamBoardView";
import { TeamReadme } from "../../../../entities/github/ui/TeamReadme";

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
  const [actionError, setActionError] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [github, setGithub] = useState<Record<string, TeamGitHub>>({});
  const [contribution, setContribution] = useState<Record<string, TeamContribution>>({});
  // Вкладка и фильтр коммитов запоминаются отдельно для каждой команды.
  const [tabs, setTabs] = useState<Record<string, TeamTab>>({});
  const [commitFilters, setCommitFilters] = useState<Record<string, string>>({});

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

  useEffect(() => {
    let isActive = true;
    api<TeamGitHub[]>("/api/teacher/teams/github")
      .then((data) => {
        if (isActive) setGithub(Object.fromEntries(data.map((t) => [t.teamId, t])));
      })
      .catch(() => {
        // GitHub необязателен: без него страница работает как раньше
      });
    return () => {
      isActive = false;
    };
  }, []);

  const loadContribution = useCallback(() => {
    api<TeamContribution[]>("/api/teacher/teams/contribution")
      .then((data) => setContribution(Object.fromEntries(data.map((t) => [t.teamId, t]))))
      .catch(() => {
        // статистика вклада необязательна: без неё страница работает как раньше
      });
  }, []);

  useEffect(() => {
    loadContribution();
  }, [loadContribution]);

  const showCommits = (teamId: string, filter: string) => {
    setTabs((current) => ({ ...current, [teamId]: "commits" }));
    setCommitFilters((current) => ({ ...current, [teamId]: filter }));
  };

  const assignLeader = async (teamId: string, userId: string) => {
    setActionError("");
    try {
      await api(`/api/teacher/teams/${teamId}/leader`, {
        method: "PUT",
        body: { userId },
      });
      setTeams((current) =>
        current.map((team) =>
          team.id === teamId ? { ...team, leaderId: userId } : team,
        ),
      );
    } catch (requestError) {
      setActionError(`Не удалось назначить лидера: ${errorMessage(requestError)}`);
    }
  };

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
        Здесь отображаются все действующие команды и их состав. Лидера команды
        назначаете вы. История сообщений доступна в чате каждой команды.
      </p>

      {(error || actionError) && (
        <p className="mt-4 rounded-lg bg-red-50 p-3 text-body-sm text-red-700" role="alert">
          {error || actionError}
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
                  <li className="text-body-sm" key={member.id}>
                    <div className="flex min-w-0 items-center gap-3">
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
                    {github[team.id]?.enabled && (
                      <span
                        className={`shrink-0 rounded-full px-2 py-0.5 text-[10px] font-bold ${accessStateLabels[github[team.id].members.find((m) => m.userId === member.id)?.state ?? "unknown"].className}`}
                      >
                        {
                          accessStateLabels[
                            github[team.id].members.find((m) => m.userId === member.id)?.state ?? "unknown"
                          ].label
                        }
                      </span>
                    )}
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
                    </div>
                    {github[team.id]?.repo && (
                      <MemberContribution
                        active={
                          tabs[team.id] === "commits" &&
                          commitFilters[team.id] === member.id
                        }
                        onShowCommits={() => showCommits(team.id, member.id)}
                        stat={
                          contribution[team.id]?.members.find(
                            (m) => m.userId === member.id,
                          ) ?? { commits: 0, percent: 0, additions: 0, deletions: 0 }
                        }
                      />
                    )}
                  </li>
                ))}
              </ul>
              {github[team.id]?.enabled && (
                <p className="mt-3 text-body-xs text-ink-600">
                  {github[team.id].repo ? (
                    <>
                      Репозиторий:{" "}
                      <a
                        className="font-semibold text-brand-700 underline"
                        href={github[team.id].repo!.url}
                        rel="noreferrer"
                        target="_blank"
                      >
                        {github[team.id].repo!.name}
                      </a>
                    </>
                  ) : (
                    "Репозиторий ещё не создан"
                  )}
                </p>
              )}
              <TeamTabs
                commitTotal={contribution[team.id]?.total ?? 0}
                tab={tabs[team.id] ?? "readme"}
                onTab={(tab) => setTabs((current) => ({ ...current, [team.id]: tab }))}
              >
                {(tabs[team.id] ?? "readme") === "readme" ? (
                  <TeamReadme embedded path={`/api/teacher/teams/${team.id}/readme`} />
                ) : (tabs[team.id] ?? "readme") === "board" ? (
                  <TeamBoardView teamId={team.id} />
                ) : (
                  <TeamCommits
                    contribution={contribution[team.id]}
                    filter={commitFilters[team.id] ?? ""}
                    members={team.members}
                    onFilterChange={(filter) =>
                      setCommitFilters((current) => ({ ...current, [team.id]: filter }))
                    }
                    onSynced={loadContribution}
                    teamId={team.id}
                  />
                )}
              </TeamTabs>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

type TeamTab = "readme" | "commits" | "board";

function TeamTabs({
  tab,
  onTab,
  commitTotal,
  children,
}: {
  tab: TeamTab;
  onTab: (tab: TeamTab) => void;
  commitTotal: number;
  children: React.ReactNode;
}) {
  const button = (value: TeamTab, label: string) => (
    <button
      aria-selected={tab === value}
      className={`border-b-2 px-3 py-1.5 text-body-xs font-bold uppercase transition ${
        tab === value
          ? "border-brand-600 text-brand-700"
          : "border-transparent text-ink-500 hover:text-ink-800"
      }`}
      onClick={() => onTab(value)}
      role="tab"
      type="button"
    >
      {label}
    </button>
  );
  return (
    <div className="mt-4 border-t border-(--color-border) pt-2">
      <div className="mb-2 flex gap-1 border-b border-(--color-border)" role="tablist">
        {button("readme", "README.MD")}
        {button("commits", `Коммиты (${commitTotal})`)}
        {button("board", "Канбан")}
      </div>
      {children}
    </div>
  );
}
