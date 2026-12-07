import { useEffect, useState } from "react";
import { api } from "../../../shared/api/client";
import type { TeamReadme as TeamReadmeData } from "../model/types";

/** README из корня репозитория команды, показывается обычным текстом. */
export function TeamReadme({ path }: { path: string }) {
  const [readme, setReadme] = useState<TeamReadmeData | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    api<TeamReadmeData>(path)
      .then((data) => {
        if (active) setReadme(data);
      })
      .catch((requestError: unknown) => {
        if (active) {
          const reason =
            requestError instanceof Error ? requestError.message : "неизвестная ошибка";
          setError(`Не удалось загрузить README: ${reason}`);
        }
      });
    return () => {
      active = false;
    };
  }, [path]);

  return (
    <div className="mt-4 border-t border-(--color-border) pt-3">
      <p className="text-label font-bold uppercase text-ink-500">
        {readme?.name ?? "README"}
      </p>
      {error ? (
        <p className="mt-2 text-body-xs text-red-700" role="alert">
          {error}
        </p>
      ) : !readme ? (
        <p className="mt-2 text-body-xs text-ink-500">Загружаем README…</p>
      ) : !readme.exists ? (
        <p className="mt-2 rounded-lg bg-amber-50 p-2.5 text-body-xs text-amber-800">
          {readme.hasRepo
            ? "README нет: в корне репозитория нет файла README."
            : "README нет: репозиторий ещё не создан."}
        </p>
      ) : (
        <>
          <pre className="mt-2 max-h-96 overflow-auto whitespace-pre-wrap wrap-break-word rounded-lg bg-white p-3 font-sans text-body-xs text-ink-800">
            {readme.content}
          </pre>
          {readme.truncated && (
            <p className="mt-1 text-body-xs text-ink-500">
              README длинный, показано только начало.
            </p>
          )}
        </>
      )}
    </div>
  );
}
