import { useState } from "react";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";

type BonusKind = "absence" | "score_bonus" | "retake";
type RequestStatus = "pending" | "approved" | "rejected";
type BonusRequest = {
  id: string;
  studentId: string;
  studentName: string;
  studentEmail: string;
  kind: BonusKind;
  target: string;
  amount: number;
  cost: number;
  status: RequestStatus;
  reviewNote: string;
  createdAt: string;
};

const scoreSlotLabels: Record<string, string> = {
  rk1: "Рубежный контроль 1",
  rk2: "Рубежный контроль 2",
  exam: "Экзамен",
};
const statusLabels: Record<RequestStatus, string> = {
  pending: "На рассмотрении",
  approved: "Одобрена",
  rejected: "Отклонена",
};

function requestKindLabel(kind: BonusKind) {
  switch (kind) {
    case "absence":
      return "Закрытие пропуска";
    case "score_bonus":
      return "Дополнительные баллы";
    case "retake":
      return "Пересдача";
  }
}

function requestTarget(request: BonusRequest) {
  if (request.kind === "score_bonus") {
    return scoreSlotLabels[request.target] ?? request.target;
  }
  return request.target;
}

export function BonusRequestsPage() {
  const [reloadKey, setReloadKey] = useState(0);
  const [reviewingId, setReviewingId] = useState<string | null>(null);
  const [reviewNotes, setReviewNotes] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const { data: requests, error: loadError, loading } = useApiData<
    BonusRequest[]
  >("/api/teacher/bonus-requests", reloadKey);

  const reviewRequest = async (
    requestId: string,
    decision: "approved" | "rejected",
  ) => {
    setReviewingId(requestId);
    setError("");
    setMessage("");
    try {
      await api<void>(`/api/teacher/bonus-requests/${requestId}/review`, {
        method: "POST",
        body: { decision, reviewNote: reviewNotes[requestId] ?? "" },
      });
      setReloadKey((key) => key + 1);
      setMessage(
        decision === "approved"
          ? "Заявка одобрена."
          : "Заявка отклонена, бонусы возвращены студенту.",
      );
    } catch (reviewError) {
      setError(
        reviewError instanceof Error
          ? reviewError.message
          : "Не удалось рассмотреть заявку.",
      );
    } finally {
      setReviewingId(null);
    }
  };

  const pendingCount =
    requests?.filter((request) => request.status === "pending").length ?? 0;

  return (
    <section
      className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="teacher-bonus-requests-title"
    >
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Бонусный магазин
      </p>
      <div className="mt-3 flex flex-wrap items-baseline justify-between gap-3">
        <h1
          className="font-display text-heading-xl font-bold tracking-tight text-ink-950"
          id="teacher-bonus-requests-title"
        >
          Заявки студентов
        </h1>
        {requests && (
          <span className="rounded-full bg-brand-50 px-3 py-1 text-body-xs font-bold text-brand-700">
            На рассмотрении: {pendingCount}
          </span>
        )}
      </div>
      <p className="mt-2 max-w-3xl text-body-sm text-ink-600">
        Проверьте основание заявки, при необходимости оставьте комментарий и
        примите решение. Одобрение фиксирует согласование, но не меняет оценки
        или посещаемость автоматически.
      </p>
      <p className="mt-2 text-body-xs text-ink-500">
        После одобрения самостоятельно внесите изменения в журнал или другие
        системы, если это необходимо. Посещаемость и попытки пересдачи пока
        отдельно не ведутся в системе.
      </p>

      {error && (
        <p className="mt-5 rounded-lg bg-red-50 p-3 text-body-sm text-red-700" role="alert">
          {error}
        </p>
      )}
      {message && (
        <p className="mt-5 rounded-lg bg-success-50 p-3 text-body-sm text-success-700" role="status">
          {message}
        </p>
      )}
      {loading ? (
        <p className="mt-6 text-body-sm text-ink-500" role="status">
          Загружаем заявки…
        </p>
      ) : loadError ? (
        <p className="mt-6 text-body-sm text-red-600" role="alert">
          Не удалось загрузить заявки: {loadError}
        </p>
      ) : requests?.length === 0 ? (
        <p className="mt-6 rounded-lg bg-brand-50 p-4 text-body-sm text-ink-600">
          Заявок пока нет.
        </p>
      ) : (
        <ul className="mt-6 space-y-4">
          {requests?.map((request) => {
            const isPending = request.status === "pending";
            return (
              <li
                className="rounded-xl border border-(--color-border) p-5"
                key={request.id}
              >
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div>
                    <p className="text-body-md font-bold text-ink-900">
                      {requestKindLabel(request.kind)}
                    </p>
                    <p className="mt-1 text-body-sm text-ink-700">
                      {requestTarget(request)}
                      {request.kind === "score_bonus" &&
                        ` · +${request.amount} балл${request.amount === 1 ? "" : "ов"}`}
                    </p>
                    <p className="mt-2 text-body-xs text-ink-500">
                      {request.studentName} · {request.studentEmail}
                    </p>
                    <p className="mt-1 text-body-xs text-ink-500">
                      {request.cost} бонусов ·{" "}
                      {new Date(request.createdAt).toLocaleString("ru-RU")}
                    </p>
                  </div>
                  <span
                    className={`w-fit rounded-full px-3 py-1 text-body-xs font-bold ${request.status === "approved" ? "bg-success-50 text-success-700" : request.status === "rejected" ? "bg-red-50 text-red-700" : "bg-warning-50 text-warning-700"}`}
                  >
                    {statusLabels[request.status]}
                  </span>
                </div>

                {request.reviewNote && !isPending && (
                  <p className="mt-3 rounded-lg bg-brand-50 p-3 text-body-xs text-ink-700">
                    Комментарий: {request.reviewNote}
                  </p>
                )}

                {isPending && (
                  <>
                    <label className="mt-4 block text-body-xs font-semibold text-ink-700">
                      Комментарий студенту (необязательно)
                      <textarea
                        className="mt-2 min-h-20 w-full resize-y rounded-lg border border-(--color-border) px-3 py-2 text-body-sm text-ink-900 outline-none focus:border-brand-500"
                        maxLength={500}
                        onChange={(event) =>
                          setReviewNotes((notes) => ({
                            ...notes,
                            [request.id]: event.target.value,
                          }))
                        }
                        value={reviewNotes[request.id] ?? ""}
                      />
                    </label>
                    <div className="mt-4 flex flex-wrap gap-3">
                      <button
                        className="rounded-lg bg-success-600 px-4 py-2.5 text-body-sm font-bold text-white transition hover:bg-success-700 disabled:cursor-not-allowed disabled:opacity-50"
                        disabled={reviewingId !== null}
                        onClick={() =>
                          void reviewRequest(request.id, "approved")
                        }
                        type="button"
                      >
                        {reviewingId === request.id
                          ? "Сохраняем…"
                          : "Одобрить"}
                      </button>
                      <button
                        className="rounded-lg border border-red-200 px-4 py-2.5 text-body-sm font-bold text-red-700 transition hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-50"
                        disabled={reviewingId !== null}
                        onClick={() =>
                          void reviewRequest(request.id, "rejected")
                        }
                        type="button"
                      >
                        Отклонить
                      </button>
                    </div>
                  </>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
