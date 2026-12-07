import { useState } from "react";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";

type BonusKind = "absence" | "score_bonus" | "retake";
type RequestStatus = "pending" | "approved" | "rejected";
type BonusRequest = {
  id: string;
  kind: BonusKind;
  target: string;
  amount: number;
  cost: number;
  status: RequestStatus;
  reviewNote: string;
  createdAt: string;
};
type BonusShop = {
  earnedPoints: number;
  availablePoints: number;
  reservedPoints: number;
  requests: BonusRequest[];
};

const scoreSlots = [
  { value: "rk1", label: "Рубежный контроль 1" },
  { value: "rk2", label: "Рубежный контроль 2" },
  { value: "exam", label: "Экзамен" },
];
const scorePointCost = 75;
const scoreSlotLabels = Object.fromEntries(
  scoreSlots.map(({ value, label }) => [value, label]),
);
const statusLabels: Record<RequestStatus, string> = {
  pending: "На рассмотрении",
  approved: "Одобрена",
  rejected: "Отклонена",
};
const inputClass =
  "mt-2 w-full rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm text-ink-900 outline-none focus:border-brand-500";
const cardClass =
  "rounded-xl border border-(--color-border) bg-white p-5 shadow-(--shadow-card)";

function requestTarget(request: BonusRequest) {
  if (request.kind === "score_bonus") {
    return scoreSlotLabels[request.target] ?? request.target;
  }
  return request.target;
}

export function BonusShopPage() {
  const [reloadKey, setReloadKey] = useState(0);
  const [kind, setKind] = useState<BonusKind | null>(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [absenceTarget, setAbsenceTarget] = useState("");
  const [retakeTarget, setRetakeTarget] = useState("");
  const [scoreSlot, setScoreSlot] = useState("rk1");
  const [scoreAmount, setScoreAmount] = useState(1);
  const { data: shop, error: shopError, loading } = useApiData<BonusShop>(
    "/api/me/bonus-shop",
    reloadKey,
  );
  const requestedForSlot =
    shop?.requests
      .filter(
        (request) =>
          request.kind === "score_bonus" &&
          request.target === scoreSlot &&
          request.status !== "rejected",
      )
      .reduce((sum, request) => sum + request.amount, 0) ?? 0;
  const scoreLimit = Math.max(0, 15 - requestedForSlot);
  const scoreCost = scoreAmount * scorePointCost;

  const submitRequest = async (
    requestKind: BonusKind,
    target: string,
    amount: number,
  ) => {
    setKind(requestKind);
    setError("");
    setMessage("");
    try {
      await api<BonusRequest>("/api/me/bonus-requests", {
        method: "POST",
        body: { kind: requestKind, target, amount },
      });
      setReloadKey((key) => key + 1);
      setMessage(
        "Заявка отправлена. Баллы сразу заморожены и недоступны для других заявок. При отказе они вернутся.",
      );
      if (requestKind === "absence") setAbsenceTarget("");
      if (requestKind === "retake") setRetakeTarget("");
    } catch (requestError) {
      setError(
        requestError instanceof Error
          ? requestError.message
          : "Не удалось отправить заявку.",
      );
    } finally {
      setKind(null);
    }
  };

  return (
    <section
      className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="student-bonus-shop-title"
    >
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Магазин достижений
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="student-bonus-shop-title"
      >
        Бонусы
      </h1>
      <p className="mt-2 max-w-3xl text-body-md text-ink-600">
        Получайте бонусные баллы за достижения и обменивайте их на заявки.
        При отправке заявки баллы сразу резервируются: повторно потратить их
        нельзя. При одобрении они остаются списанными, при отказе возвращаются.
        Баллы уровня XP не расходуются.
      </p>

      {loading ? (
        <p className="mt-6 text-body-sm text-ink-500" role="status">
          Загружаем баланс…
        </p>
      ) : shopError ? (
        <p className="mt-6 text-body-sm text-red-600" role="alert">
          Не удалось загрузить баланс: {shopError}
        </p>
      ) : shop ? (
        <dl className="mt-6 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <BalanceStat label="Доступно" value={shop.availablePoints} />
          <BalanceStat label="Получено за достижения" value={shop.earnedPoints} />
          <BalanceStat
            label="Заморожено до решения"
            value={shop.reservedPoints}
          />
          <BalanceStat
            label="Списано за одобренные заявки"
            value={
              shop.earnedPoints -
              shop.availablePoints -
              shop.reservedPoints
            }
          />
        </dl>
      ) : null}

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

      <div className="mt-8 grid gap-4 xl:grid-cols-3">
        <article className={cardClass}>
          <h2 className="text-heading-md font-bold text-ink-900">
            Закрыть пропуск
          </h2>
          <p className="mt-2 text-body-sm text-ink-600">
            Укажите дату и занятие. Стоимость одной заявки — 150 бонусов.
          </p>
          <label className="mt-5 block text-body-sm font-semibold text-ink-700">
            Пропущенное занятие
            <input
              className={inputClass}
              maxLength={250}
              onChange={(event) => setAbsenceTarget(event.target.value)}
              placeholder="Например, 12 октября, лекция по Git"
              value={absenceTarget}
            />
          </label>
          <button
            className="mt-5 w-full rounded-lg bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
            disabled={
              !shop ||
              shop.availablePoints < 150 ||
              !absenceTarget.trim() ||
              kind !== null
            }
            onClick={() => void submitRequest("absence", absenceTarget, 1)}
            type="button"
          >
            Подать заявку · 150
          </button>
        </article>

        <article className={cardClass}>
          <h2 className="text-heading-md font-bold text-ink-900">
            Баллы к РК или экзамену
          </h2>
          <p className="mt-2 text-body-sm text-ink-600">
            75 бонусов за каждый балл; не более 15 баллов к одной оценке.
            После одобрения преподаватель самостоятельно решит, как внести
            изменение.
          </p>
          <label className="mt-5 block text-body-sm font-semibold text-ink-700">
            Контроль
            <select
              className={inputClass}
              onChange={(event) => setScoreSlot(event.target.value)}
              value={scoreSlot}
            >
              {scoreSlots.map((slot) => (
                <option key={slot.value} value={slot.value}>
                  {slot.label}
                </option>
              ))}
            </select>
          </label>
          <p className="mt-3 text-body-xs text-ink-500">
            Можно запросить ещё: {scoreLimit} баллов к этому контролю.
          </p>
          <label className="mt-4 block text-body-sm font-semibold text-ink-700">
            Добавить баллов
            <input
              className={inputClass}
              max={scoreLimit}
              min={1}
              onChange={(event) =>
                setScoreAmount(Math.max(1, Number(event.target.value) || 1))
              }
              type="number"
              value={scoreAmount}
            />
          </label>
          <button
            className="mt-5 w-full rounded-lg bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
            disabled={
              !shop ||
              scoreLimit < 1 ||
              scoreAmount > scoreLimit ||
              shop.availablePoints < scoreCost ||
              kind !== null
            }
            onClick={() =>
              void submitRequest("score_bonus", scoreSlot, scoreAmount)
            }
            type="button"
          >
            Запросить +{scoreAmount} · {scoreCost} бонусов
          </button>
        </article>

        <article className={cardClass}>
          <h2 className="text-heading-md font-bold text-ink-900">
            Дополнительная попытка
          </h2>
          <p className="mt-2 text-body-sm text-ink-600">
            Запросите пересдачу или повторную попытку. Стоимость — 300 бонусов.
          </p>
          <label className="mt-5 block text-body-sm font-semibold text-ink-700">
            Что хотите пересдать
            <input
              className={inputClass}
              maxLength={250}
              onChange={(event) => setRetakeTarget(event.target.value)}
              placeholder="Название задания или контроля"
              value={retakeTarget}
            />
          </label>
          <button
            className="mt-5 w-full rounded-lg bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
            disabled={
              !shop ||
              shop.availablePoints < 300 ||
              !retakeTarget.trim() ||
              kind !== null
            }
            onClick={() => void submitRequest("retake", retakeTarget, 1)}
            type="button"
          >
            Подать заявку · 300
          </button>
        </article>
      </div>

      <p className="mt-5 text-body-xs leading-relaxed text-ink-500">
        Одобрение заявки фиксирует решение и списывает бонусы, но не меняет
        журнал, посещаемость или число попыток автоматически. Необходимые
        изменения преподаватель вносит самостоятельно.
      </p>

      <section className="mt-10" aria-labelledby="bonus-history-title">
        <h2
          className="text-heading-md font-bold text-ink-900"
          id="bonus-history-title"
        >
          Мои заявки
        </h2>
        {shop?.requests.length === 0 && (
          <p className="mt-4 text-body-sm text-ink-500">
            Пока заявок нет.
          </p>
        )}
        {shop?.requests && shop.requests.length > 0 && (
          <ul className="mt-4 space-y-3">
            {shop.requests.map((request) => (
              <li
                className="flex flex-col gap-2 rounded-lg border border-(--color-border) p-4 sm:flex-row sm:items-center sm:justify-between"
                key={request.id}
              >
                <div>
                  <p className="text-body-sm font-semibold text-ink-800">
                    {kindLabel(request.kind)}: {requestTarget(request)}
                  </p>
                  <p className="mt-1 text-body-xs text-ink-500">
                    {request.amount > 1 ? `+${request.amount} баллов · ` : ""}
                    {request.cost} бонусов ·{" "}
                    {new Date(request.createdAt).toLocaleDateString("ru-RU")}
                  </p>
                  {request.reviewNote && (
                    <p className="mt-1 text-body-xs text-ink-600">
                      Комментарий преподавателя: {request.reviewNote}
                    </p>
                  )}
                </div>
                <span
                  className={`w-fit rounded-full px-3 py-1 text-body-xs font-bold ${request.status === "approved" ? "bg-success-50 text-success-700" : request.status === "rejected" ? "bg-red-50 text-red-700" : "bg-warning-50 text-warning-700"}`}
                >
                  {statusLabels[request.status]}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </section>
  );
}

function BalanceStat({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-lg bg-brand-50 px-4 py-3">
      <dt className="text-body-xs font-semibold text-brand-700">{label}</dt>
      <dd className="mt-1 text-heading-md font-bold tabular-nums text-ink-900">
        {value}
      </dd>
    </div>
  );
}

function kindLabel(kind: BonusKind) {
  switch (kind) {
    case "absence":
      return "Закрытие пропуска";
    case "score_bonus":
      return "Дополнительные баллы";
    case "retake":
      return "Пересдача";
  }
}
