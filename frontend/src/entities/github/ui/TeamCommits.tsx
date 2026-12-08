import { useCallback, useEffect, useState } from "react";
import { api } from "../../../shared/api/client";
import { UNLINKED_FILTER, pluralCommits, relativeTime } from "../model/types";
import type { CommitItem, CommitList, TeamContribution } from "../model/types";

const PAGE_SIZE = 30;

const fileStatusStyle: Record<CommitItem["files"][number]["status"], string> = {
  added: "bg-success-50 text-success-700",
  modified: "bg-ink-100 text-ink-600",
  removed: "bg-red-50 text-red-700",
};
const fileStatusLabel: Record<CommitItem["files"][number]["status"], string> = {
  added: "новый",
  modified: "изменён",
  removed: "удалён",
};

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "неизвестная ошибка";
}

/** История коммитов команды (для преподавателя): фильтр по автору, список, синхронизация. */
export function TeamCommits({
  teamId,
  members,
  contribution,
  filter,
  onFilterChange,
  onSynced,
}: {
  teamId: string;
  members: { id: string; name: string }[];
  contribution?: TeamContribution;
  filter: string;
  onFilterChange: (filter: string) => void;
  onSynced: () => void;
}) {
  const [list, setList] = useState<CommitList | null>(null);
  const [error, setError] = useState("");
  const [loadingMore, setLoadingMore] = useState(false);
  const [syncing, setSyncing] = useState(false);
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    let active = true;
    const query = new URLSearchParams({ limit: String(PAGE_SIZE) });
    if (filter) query.set("author", filter);
    api<CommitList>(`/api/teacher/teams/${teamId}/commits?${query}`)
      .then((data) => {
        if (!active) return;
        setList(data);
        setError("");
      })
      .catch((requestError: unknown) => {
        if (active) setError(`Не удалось загрузить коммиты: ${errorMessage(requestError)}`);
      });
    return () => {
      active = false;
    };
  }, [teamId, filter, reloadKey]);

  const loadMore = useCallback(async () => {
    if (!list) return;
    setLoadingMore(true);
    try {
      const query = new URLSearchParams({
        limit: String(PAGE_SIZE),
        offset: String(list.commits.length),
      });
      if (filter) query.set("author", filter);
      const more = await api<CommitList>(`/api/teacher/teams/${teamId}/commits?${query}`);
      setList({ total: more.total, commits: [...list.commits, ...more.commits] });
    } catch (requestError) {
      setError(`Не удалось загрузить коммиты: ${errorMessage(requestError)}`);
    } finally {
      setLoadingMore(false);
    }
  }, [list, filter, teamId]);

  const sync = async () => {
    setSyncing(true);
    setError("");
    try {
      await api(`/api/teacher/teams/${teamId}/commits/sync`, { method: "POST" });
      setReloadKey((key) => key + 1);
      onSynced();
    } catch (requestError) {
      setError(`Не удалось синхронизировать: ${errorMessage(requestError)}`);
    } finally {
      setSyncing(false);
    }
  };

  const chip = (value: string, label: string, count?: number) => (
    <button
      aria-pressed={filter === value}
      className={`rounded-full border px-2.5 py-1 text-[11px] font-semibold transition ${
        filter === value
          ? "border-brand-600 bg-brand-600 text-white"
          : "border-(--color-border) text-ink-600 hover:bg-ink-50"
      }`}
      key={value || "all"}
      onClick={() => onFilterChange(value)}
      type="button"
    >
      {label}
      {count !== undefined && <span className="opacity-70"> · {count}</span>}
    </button>
  );

  const counts = new Map(contribution?.members.map((m) => [m.userId, m.commits]));

  return (
    <div>
      <div className="flex flex-wrap items-center gap-1.5">
        {chip("", "Все", contribution?.total)}
        {members.map((m) => chip(m.id, m.name, counts.get(m.id) ?? 0))}
        {contribution?.unlinked &&
          chip(UNLINKED_FILTER, "Непривязанные", contribution.unlinked.commits)}
        <button
          className="ml-auto rounded-md border border-brand-200 px-2.5 py-1 text-[11px] font-semibold text-brand-700 transition hover:bg-brand-50 disabled:opacity-50"
          disabled={syncing}
          onClick={() => void sync()}
          type="button"
        >
          {syncing ? "Синхронизируем…" : "Синхронизировать коммиты"}
        </button>
      </div>

      {error && (
        <p className="mt-2 text-body-xs text-red-700" role="alert">
          {error}
        </p>
      )}

      <div className="mt-2 max-h-96 overflow-auto rounded-lg bg-white">
        {!list ? (
          <p className="p-3 text-body-xs text-ink-500">Загружаем коммиты…</p>
        ) : list.commits.length === 0 ? (
          <p className="p-3 text-body-xs text-ink-500">
            Коммитов нет. Если репозиторий уже создан, нажмите «Синхронизировать коммиты».
          </p>
        ) : (
          <ul className="divide-y divide-(--color-border)">
            {list.commits.map((commit) => (
              <CommitRow commit={commit} key={commit.sha} />
            ))}
          </ul>
        )}
        {list && list.commits.length < list.total && (
          <div className="p-2 text-center">
            <button
              className="rounded-md border border-brand-200 px-3 py-1 text-[11px] font-semibold text-brand-700 hover:bg-brand-50 disabled:opacity-50"
              disabled={loadingMore}
              onClick={() => void loadMore()}
              type="button"
            >
              {loadingMore
                ? "Загружаем…"
                : `Показать ещё (${pluralCommits(list.total - list.commits.length)})`}
            </button>
          </div>
        )}
      </div>
    </div>
  );
}

function CommitRow({ commit }: { commit: CommitItem }) {
  const title = commit.message.split("\n")[0];
  return (
    <li className="p-2.5 text-body-xs">
      <p className="font-semibold wrap-break-word text-ink-900">{title}</p>
      <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-ink-500">
        <span className="font-semibold text-ink-700">{commit.authorName}</span>
        {commit.branch && (
          <span className="rounded bg-ink-100 px-1.5 font-mono text-[10px]">{commit.branch}</span>
        )}
        {commit.hasDetails && (
          <span>
            <span className="text-success-700">+{commit.additions}</span>
            {" / "}
            <span className="text-red-600">−{commit.deletions}</span>
          </span>
        )}
        <time dateTime={commit.committedAt} title={new Date(commit.committedAt).toLocaleString("ru-RU")}>
          {relativeTime(commit.committedAt)}
        </time>
        <a
          className="ml-auto font-mono text-brand-700 underline"
          href={commit.url}
          rel="noreferrer noopener"
          target="_blank"
        >
          {commit.sha.slice(0, 7)}
        </a>
      </div>
      {commit.files.length > 0 && (
        <details className="mt-1">
          <summary className="cursor-pointer text-ink-600">
            Файлы ({commit.files.length})
          </summary>
          <ul className="mt-1 space-y-0.5">
            {commit.files.map((file) => (
              <li className="flex items-center gap-2" key={file.path}>
                <span
                  className={`shrink-0 rounded px-1.5 text-[10px] font-bold ${fileStatusStyle[file.status]}`}
                >
                  {fileStatusLabel[file.status]}
                </span>
                <span className="min-w-0 font-mono wrap-break-word text-ink-700">{file.path}</span>
              </li>
            ))}
          </ul>
        </details>
      )}
    </li>
  );
}
