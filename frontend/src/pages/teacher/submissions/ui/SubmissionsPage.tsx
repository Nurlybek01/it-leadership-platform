import { useEffect, useState } from "react";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";
import type {
  Submission,
  SubmissionStatus,
} from "../../../../entities/submission/model/types";
import { StatusChip } from "../../../../entities/submission/ui/StatusChip";
import { SUBMISSIONS_UPDATED } from "../../../../widgets/notifications/ui/TeacherNotifications";

type Response = { pending: number; submissions: Submission[] };
type Filter = SubmissionStatus | "all";

const filters: { id: Filter; label: string }[] = [
  { id: "submitted", label: "На проверке" },
  { id: "returned", label: "Возвращено" },
  { id: "accepted", label: "Принято" },
  { id: "all", label: "Все" },
];

const formatDate = (iso: string) =>
  new Date(iso).toLocaleString("ru-RU", {
    day: "numeric",
    month: "long",
    hour: "2-digit",
    minute: "2-digit",
  });

export function SubmissionsPage() {
  const [reloadKey, setReloadKey] = useState(0);
  const [filter, setFilter] = useState<Filter>("submitted");
  const { data, error, loading } = useApiData<Response>(
    "/api/teacher/submissions",
    reloadKey,
  );

  // Пришла новая сдача (уведомление) — обновляем список.
  useEffect(() => {
    const refresh = () => setReloadKey((key) => key + 1);
    window.addEventListener(SUBMISSIONS_UPDATED, refresh);
    return () => window.removeEventListener(SUBMISSIONS_UPDATED, refresh);
  }, []);

  const visible = (data?.submissions ?? []).filter(
    (item) => filter === "all" || item.status === filter,
  );

  return (
    <section className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Проверка работ
      </p>
      <h1 className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950">
        Сдачи проектов
      </h1>
      <p className="mt-2 max-w-2xl text-body-md text-ink-600">
        Работы, которые сдали команды. Примите её или верните на доработку с
        комментарием: команда увидит его в своём проекте.
      </p>

      <div className="mt-6 flex flex-wrap gap-2" role="tablist">
        {filters.map((item) => {
          const count =
            item.id === "all"
              ? data?.submissions.length
              : data?.submissions.filter((s) => s.status === item.id).length;
          return (
            <button
              aria-selected={filter === item.id}
              className={`rounded-pill px-4 py-2 text-body-xs font-bold transition-colors ${filter === item.id ? "bg-brand-600 text-white" : "bg-ink-100 text-ink-600 hover:bg-ink-200"}`}
              key={item.id}
              onClick={() => setFilter(item.id)}
              role="tab"
              type="button"
            >
              {item.label}
              {count !== undefined && ` · ${count}`}
            </button>
          );
        })}
      </div>

      {loading && (
        <p className="mt-6 text-body-sm text-ink-500" role="status">
          Загружаем сдачи…
        </p>
      )}
      {error && (
        <p className="mt-6 text-body-sm text-red-600" role="alert">
          Не удалось загрузить сдачи: {error}
        </p>
      )}
      {data && visible.length === 0 && (
        <p className="mt-6 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
          {filter === "submitted"
            ? "Работ на проверке нет."
            : "В этой категории пока ничего нет."}
        </p>
      )}

      <ul className="mt-6 space-y-4">
        {visible.map((item) => (
          <SubmissionCard
            item={item}
            key={`${item.id}:${item.updatedAt}`}
            onReviewed={() => setReloadKey((key) => key + 1)}
          />
        ))}
      </ul>
    </section>
  );
}

function SubmissionCard({
  item,
  onReviewed,
}: {
  item: Submission;
  onReviewed: () => void;
}) {
  const [comment, setComment] = useState(item.reviewComment);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const review = async (status: "accepted" | "returned") => {
    setBusy(true);
    setError("");
    try {
      await api(`/api/teacher/submissions/${item.id}/review`, {
        method: "PUT",
        body: { status, comment },
      });
      onReviewed();
    } catch (requestError) {
      setError(
        requestError instanceof Error
          ? requestError.message
          : "Не удалось сохранить решение.",
      );
    } finally {
      setBusy(false);
    }
  };

  return (
    <li className="rounded-xl border border-(--color-border) p-5">
      <div className="flex flex-wrap items-center gap-3">
        <span className="rounded-md bg-brand-50 px-2.5 py-1 text-[11px] font-bold text-brand-700">
          Неделя {item.taskWeek}
        </span>
        <h2 className="min-w-0 flex-1 text-body-md font-bold text-ink-900">
          {item.taskTitle}
        </h2>
        <StatusChip status={item.status} />
      </div>
      <p className="mt-2 text-body-xs text-ink-500">
        Команда «{item.teamName}»
        {item.submittedBy && ` · сдал(а) ${item.submittedBy}`} ·{" "}
        {formatDate(item.updatedAt)}
      </p>
      {item.url && (
        <p className="mt-3 text-body-sm">
          <a
            className="break-all font-semibold text-brand-700 underline"
            href={item.url}
            rel="noreferrer"
            target="_blank"
          >
            {item.url}
          </a>
        </p>
      )}
      {item.comment && (
        <p className="mt-2 whitespace-pre-wrap text-body-sm text-ink-700">
          {item.comment}
        </p>
      )}

      <label className="mt-4 block text-body-sm font-semibold text-ink-700">
        Комментарий преподавателя
        <textarea
          className="mt-1.5 min-h-20 w-full resize-y rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm font-normal text-ink-900 outline-none focus:border-brand-500"
          maxLength={2000}
          onChange={(event) => setComment(event.target.value)}
          placeholder="Обязателен, если возвращаете на доработку"
          value={comment}
        />
      </label>
      {error && (
        <p className="mt-3 text-body-sm text-red-600" role="alert">
          {error}
        </p>
      )}
      <div className="mt-4 flex flex-wrap gap-3">
        <button
          className="rounded-lg bg-success-600 px-5 py-2.5 text-body-sm font-semibold text-white hover:opacity-90 disabled:opacity-50"
          disabled={busy || item.status === "accepted"}
          onClick={() => void review("accepted")}
          type="button"
        >
          Принять
        </button>
        <button
          className="rounded-lg border border-warning-600 px-5 py-2.5 text-body-sm font-semibold text-warning-600 hover:bg-warning-50 disabled:opacity-50"
          disabled={busy}
          onClick={() => void review("returned")}
          type="button"
        >
          Вернуть на доработку
        </button>
      </div>
    </li>
  );
}
