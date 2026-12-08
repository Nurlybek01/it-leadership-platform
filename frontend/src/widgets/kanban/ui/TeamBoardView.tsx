import { useEffect, useState } from "react";
import { api } from "../../../shared/api/client";
import { columnsOf } from "../model/board";
import type { TeamBoard } from "../model/board";
import { KanbanBoard } from "./KanbanBoard";

/** Доска команды только для просмотра (страница преподавателя). */
export function TeamBoardView({ teamId }: { teamId: string }) {
  const [board, setBoard] = useState<TeamBoard | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    api<TeamBoard>(`/api/teacher/teams/${teamId}/board`)
      .then((data) => {
        if (active) setBoard(data);
      })
      .catch((requestError: unknown) => {
        if (active) {
          const reason =
            requestError instanceof Error ? requestError.message : "неизвестная ошибка";
          setError(`Не удалось загрузить доску: ${reason}`);
        }
      });
    return () => {
      active = false;
    };
  }, [teamId]);

  if (error) {
    return (
      <p className="text-body-xs text-red-700" role="alert">
        {error}
      </p>
    );
  }
  if (!board) return <p className="text-body-xs text-ink-500">Загружаем доску…</p>;
  return (
    <div>
      {board.version === 0 && (
        <p className="mb-2 rounded-lg bg-amber-50 p-2.5 text-body-xs text-amber-800">
          Команда ещё не меняла доску: показаны стартовые демо-карточки.
        </p>
      )}
      <KanbanBoard embedded initialColumns={columnsOf(board)} readOnly />
    </div>
  );
}
