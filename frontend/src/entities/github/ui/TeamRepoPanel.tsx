import { useCallback, useEffect, useState } from "react";
import { api } from "../../../shared/api/client";
import { navigate } from "../../../shared/lib/router";
import { accessStateLabels } from "../model/types";
import type { TeamGitHub } from "../model/types";
import { TeamReadme } from "./TeamReadme";

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "неизвестная ошибка";
}

/** Репозиторий команды: ссылка, статусы участников, кнопки лидера. */
export function TeamRepoPanel({
  teamId,
  currentUserId,
}: {
  teamId: string;
  currentUserId: string;
}) {
  const [data, setData] = useState<TeamGitHub | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      setData(await api<TeamGitHub>(`/api/teams/${teamId}/github`));
      setError("");
    } catch (requestError) {
      setError(`Не удалось загрузить GitHub: ${errorMessage(requestError)}`);
    }
  }, [teamId]);

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void load();
  }, [load]);

  const act = async (path: string, failure: string) => {
    setBusy(true);
    setError("");
    try {
      setData(await api<TeamGitHub>(path, { method: "POST" }));
    } catch (requestError) {
      setError(`${failure}: ${errorMessage(requestError)}`);
    } finally {
      setBusy(false);
    }
  };

  if (!data) {
    return error ? (
      <p className="mt-3 text-body-xs text-red-700" role="alert">
        {error}
      </p>
    ) : null;
  }
  if (!data.enabled) return null;

  const me = data.members.find((m) => m.userId === currentUserId);
  const iAmLeader = !!me?.leader;
  const hasLeader = data.members.some((m) => m.leader);
  const unlinked = data.members.filter((m) => m.state === "not_linked");

  return (
    <div className="mt-4 rounded-lg border border-(--color-border) bg-ink-50/50 p-3">
      <p className="text-label font-bold uppercase text-ink-500">GitHub</p>

      {me?.state === "not_linked" && (
        <p className="mt-2 rounded-lg bg-amber-50 p-2.5 text-body-xs text-amber-800">
          Привяжите свой GitHub в{" "}
          <button
            className="font-semibold underline"
            onClick={() => navigate("/dashboard/profile")}
            type="button"
          >
            профиле
          </button>
          , чтобы получить доступ к репозиторию.
        </p>
      )}

      {data.repo ? (
        <p className="mt-2 text-body-sm">
          Репозиторий:{" "}
          <a
            className="font-semibold text-brand-700 underline"
            href={data.repo.url}
            rel="noreferrer"
            target="_blank"
          >
            {data.repo.name}
          </a>
        </p>
      ) : !hasLeader ? (
        <p className="mt-2 text-body-xs text-ink-500">
          Репозиторий появится после того, как преподаватель назначит лидера, а
          лидер его создаст.
        </p>
      ) : data.canCreate ? (
        <button
          className="mt-2 rounded-lg bg-brand-600 px-4 py-2 text-body-xs font-bold text-white transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
          disabled={busy}
          onClick={() => void act(`/api/teams/${teamId}/repo`, "Не удалось создать репозиторий")}
          type="button"
        >
          {busy ? "Создаём…" : "Создать репозиторий"}
        </button>
      ) : (
        <p className="mt-2 text-body-xs text-ink-500">
          Репозиторий пока не создан — это делает лидер команды.
        </p>
      )}

      <ul className="mt-3 space-y-1.5">
        {data.members.map((member) => {
          const state = accessStateLabels[member.state];
          return (
            <li
              className="flex min-w-0 items-center gap-2 text-body-xs"
              key={member.userId}
            >
              <span className="min-w-0 truncate font-semibold text-ink-800">
                {member.name}
                {member.githubLogin && (
                  <span className="font-normal text-ink-500">
                    {" "}
                    @{member.githubLogin}
                  </span>
                )}
              </span>
              <span
                className={`ml-auto shrink-0 rounded-full px-2 py-0.5 text-[10px] font-bold ${state.className}`}
              >
                {state.label}
              </span>
            </li>
          );
        })}
      </ul>

      {data.repo && iAmLeader && (
        <div className="mt-3 flex flex-wrap items-center gap-2">
          <button
            className="rounded-md border border-brand-200 px-3 py-1.5 text-body-xs font-semibold text-brand-700 transition hover:bg-brand-50 disabled:opacity-50"
            disabled={busy}
            onClick={() =>
              void act(`/api/teams/${teamId}/repo/invites`, "Не удалось отправить приглашения")
            }
            type="button"
          >
            {busy ? "Отправляем…" : "Обновить доступы и приглашения"}
          </button>
          {unlinked.length > 0 && (
            <span className="text-body-xs text-ink-500">
              Приглашены будут только те, кто привязал GitHub.
            </span>
          )}
        </div>
      )}

      <TeamReadme path={`/api/teams/${teamId}/readme`} />

      {error && (
        <p className="mt-2 text-body-xs text-red-700" role="alert">
          {error}
        </p>
      )}
    </div>
  );
}
