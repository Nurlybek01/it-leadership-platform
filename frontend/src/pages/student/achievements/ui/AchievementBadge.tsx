import type { ReactNode } from "react";
import type { BadgeState } from "../model/badgeCatalog";

// Скелет достижения-бейджа. Форма (шестиугольник), рамка-карточка и
// затемнение с XP зафиксированы здесь; снаружи задаются только:
//  - colorOuter / colorInner — цвета контура и заливки шестиугольника;
//  - icon — рисунок внутри (иконка lucide или собственный <svg>), всегда белый;
//  - title, description, xp;
//  - state (необязательно): earned — получено (по умолчанию), locked — не получено
//    (чёрно-белое), secret — скрыто за «???» до получения.
// Пример собственного рисунка:
//   icon={<svg viewBox="0 0 24 24"><path d="M12 2 2 22h20L12 2Z" /></svg>}
const stateLabels: Record<BadgeState, string> = {
  earned: "Получено",
  locked: "Не получено",
  secret: "Секретное достижение",
};

export type AchievementBadgeProps = {
  colorOuter: string;
  colorInner: string;
  icon: ReactNode;
  title: string;
  description: string;
  xp: number;
  state?: BadgeState;
};

const OUTER_POINTS = "50 1, 95 26, 95 75, 50 99, 5 75, 5 26";
const INNER_POINTS = "50 10, 87 31, 87 69, 50 90, 13 69, 13 31";

export function AchievementBadge({
  colorOuter,
  colorInner,
  icon,
  title,
  description,
  xp,
  state = "earned",
}: AchievementBadgeProps) {
  const isSecret = state === "secret";
  return (
    <div
      className={`group relative flex h-full flex-col items-center overflow-hidden rounded-xl border p-4 text-center outline-none focus-visible:ring-2 focus-visible:ring-brand-300 ${
        state === "earned"
          ? "border-brand-200 bg-white shadow-(--shadow-card)"
          : "border-(--color-border) bg-ink-50/60"
      }`}
      tabIndex={0}
    >
      <span className="sr-only">{stateLabels[state]}</span>
      <div
        className={`relative flex size-28 items-center justify-center drop-shadow-lg ${state === "earned" ? "" : "opacity-60 grayscale"}`}
      >
        <svg aria-hidden="true" className="size-full" viewBox="0 0 100 100">
          <polygon
            fill={colorOuter}
            points={OUTER_POINTS}
            stroke={colorOuter}
            strokeLinejoin="round"
            strokeWidth="2"
          />
          <polygon fill={colorInner} points={INNER_POINTS} />
        </svg>
        <span className="absolute flex items-center justify-center text-white [&>svg]:size-12 [&>svg]:fill-white [&>svg]:stroke-white [&>svg]:stroke-[1.5]">
          {isSecret ? <span className="text-4xl font-bold">?</span> : icon}
        </span>
      </div>

      <h3
        className={`mt-4 text-xl font-bold ${state === "earned" ? "text-ink-900" : "text-ink-600"}`}
      >
        {isSecret ? "???" : title}
      </h3>
      <p className="mt-1 max-w-xs text-sm text-ink-600">
        {isSecret
          ? "Секретное достижение. Условие откроется после получения."
          : description}
      </p>

      <div
        className="pointer-events-none absolute inset-0 flex items-center justify-center bg-ink-900/80 opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100"
        role="tooltip"
      >
        <span className="text-heading-lg font-bold text-white">
          {isSecret ? "???" : `+${xp} XP`}
        </span>
      </div>
    </div>
  );
}
