import { useCallback, useEffect, useRef, useState } from "react";
import type { User } from "../../../../entities/user/model/types";
import { ApiError, api } from "../../../../shared/api/client";
import { columnsOf } from "../../../../widgets/kanban/model/board";
import type { TeamBoard } from "../../../../widgets/kanban/model/board";
import { KanbanBoard } from "../../../../widgets/kanban/ui/KanbanBoard";
import type { Column } from "../../../../widgets/kanban/ui/KanbanBoard";

type Team = { id: string; name: string };
type SaveState = "saved" | "saving" | "error";

const SAVE_DELAY_MS = 600;
const POLL_MS = 15_000;

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "неизвестная ошибка";
}

export function KanbanPage({ user }: { user: User }) {
  const [teams, setTeams] = useState<Team[] | null>(null);
  const [teamId, setTeamId] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    api<Team[]>("/api/teams")
      .then((data) => {
        if (!active) return;
        setTeams(data);
        setTeamId((current) => current || data[0]?.id || "");
      })
      .catch((requestError: unknown) => {
        if (active) setError(`Не удалось загрузить команды: ${errorMessage(requestError)}`);
      });
    return () => {
      active = false;
    };
  }, []);

  if (error) {
    return (
      <p className="rounded-lg bg-red-50 p-4 text-body-sm text-red-700" role="alert">
        {error}
      </p>
    );
  }
  if (!teams) return <p className="text-body-sm text-ink-500">Загружаем команды…</p>;
  if (teams.length === 0) {
    return (
      <section className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
        <p className="text-label font-bold uppercase text-brand-600">Раздел студента</p>
        <h1 className="mt-3 font-display text-heading-xl font-bold text-ink-950">
          Kanban-доска
        </h1>
        <p className="mt-3 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-600">
          Доска принадлежит команде. Создайте команду на вкладке «Команды» — и доска
          появится здесь, а преподаватель сможет её видеть.
        </p>
      </section>
    );
  }

  const team = teams.find((t) => t.id === teamId) ?? teams[0];
  return (
    <div>
      {teams.length > 1 && (
        <label className="mb-3 flex items-center gap-2 text-body-sm font-semibold text-ink-700">
          Команда
          <select
            className="rounded-lg border border-(--color-border) bg-white px-3 py-2 text-body-sm"
            onChange={(event) => setTeamId(event.target.value)}
            value={team.id}
          >
            {teams.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name}
              </option>
            ))}
          </select>
        </label>
      )}
      <TeamBoardEditor
        key={team.id}
        teamId={team.id}
        teamName={team.name}
        userName={user.name}
      />
    </div>
  );
}

/**
 * Доска команды с сохранением на сервере. Правки уходят с задержкой одним запросом;
 * чужие изменения подтягиваются раз в 15 секунд. Если доску успели изменить раньше,
 * сервер отвечает 409 — тогда берём актуальную версию и просим повторить правку.
 */
function TeamBoardEditor({
  teamId,
  teamName,
  userName,
}: {
  teamId: string;
  teamName: string;
  userName: string;
}) {
  const path = `/api/teams/${teamId}/board`;
  const [board, setBoard] = useState<TeamBoard | null>(null);
  const [boardKey, setBoardKey] = useState(0); // меняется, когда доска заменена данными с сервера
  const [saveState, setSaveState] = useState<SaveState>("saved");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  const version = useRef(0);
  const pending = useRef<Column[] | null>(null);
  const saving = useRef(false);
  const timer = useRef<number | undefined>(undefined);

  const applyRemote = useCallback((data: TeamBoard) => {
    version.current = data.version;
    setBoard(data);
    setBoardKey((key) => key + 1);
  }, []);

  useEffect(() => {
    let active = true;
    api<TeamBoard>(path)
      .then((data) => {
        if (active) applyRemote(data);
      })
      .catch((requestError: unknown) => {
        if (active) setError(`Не удалось загрузить доску: ${errorMessage(requestError)}`);
      });
    return () => {
      active = false;
    };
  }, [path, applyRemote]);

  // Подтягиваем изменения других участников, пока у нас нет несохранённых правок.
  useEffect(() => {
    const id = window.setInterval(() => {
      if (pending.current || saving.current) return;
      api<TeamBoard>(path)
        .then((data) => {
          if (!pending.current && !saving.current && data.version !== version.current) {
            applyRemote(data);
          }
        })
        .catch(() => undefined);
    }, POLL_MS);
    return () => window.clearInterval(id);
  }, [path, applyRemote]);

  const flush = useCallback(async () => {
    if (saving.current || !pending.current) return;
    saving.current = true;
    setSaveState("saving");
    try {
      while (pending.current) {
        const columns = pending.current;
        pending.current = null;
        const saved = await api<TeamBoard>(path, {
          method: "PUT",
          body: { version: version.current, columns },
        });
        version.current = saved.version;
      }
      setSaveState("saved");
      setNotice("");
    } catch (requestError) {
      pending.current = null;
      if (requestError instanceof ApiError && requestError.status === 409) {
        setNotice(
          "Доску только что изменил другой участник команды. Показана актуальная версия — повторите последнюю правку.",
        );
        try {
          applyRemote(await api<TeamBoard>(path));
          setSaveState("saved");
        } catch {
          setSaveState("error");
        }
      } else {
        setSaveState("error");
        setNotice(`Не удалось сохранить доску: ${errorMessage(requestError)}`);
      }
    } finally {
      saving.current = false;
    }
  }, [path, applyRemote]);

  const onChange = (columns: Column[]) => {
    pending.current = columns;
    setSaveState("saving");
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => void flush(), SAVE_DELAY_MS);
  };

  // При уходе со страницы отправляем несохранённые правки сразу.
  useEffect(
    () => () => {
      window.clearTimeout(timer.current);
      void flush();
    },
    [flush],
  );

  if (error) {
    return (
      <p className="rounded-lg bg-red-50 p-4 text-body-sm text-red-700" role="alert">
        {error}
      </p>
    );
  }
  if (!board) return <p className="text-body-sm text-ink-500">Загружаем доску…</p>;

  const statusText: Record<SaveState, string> = {
    saved: "Сохранено",
    saving: "Сохраняем…",
    error: "Не сохранено",
  };

  return (
    <div>
      <div className="mb-2 flex flex-wrap items-center gap-3 text-body-xs">
        <span className="font-semibold text-ink-700">Доска команды «{teamName}»</span>
        <span
          className={saveState === "error" ? "font-semibold text-red-700" : "text-ink-500"}
          role="status"
        >
          {statusText[saveState]}
        </span>
      </div>
      {notice && (
        <p className="mb-3 rounded-lg bg-amber-50 p-3 text-body-xs text-amber-800" role="alert">
          {notice}
        </p>
      )}
      <KanbanBoard
        defaultAssignee={userName}
        eyebrow="Раздел студента"
        initialColumns={columnsOf(board)}
        key={boardKey}
        onChange={onChange}
        title="Kanban-доска"
      />
    </div>
  );
}
