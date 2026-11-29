import type { ReactNode } from "react";
import { Icon } from "../../../../shared/ui/Icon";
import {
  mockStats,
  onTimeLevels,
  perfectAchievements,
  streakAchievements,
  type Achievement,
  type Tone,
} from "../model/achievements";

const toneStyles: Record<Tone, { icon: string; bar: string }> = {
  brand: { icon: "bg-brand-50 text-brand-600", bar: "bg-brand-500" },
  bronze: { icon: "bg-orange-100 text-orange-700", bar: "bg-orange-500" },
  silver: { icon: "bg-slate-200 text-slate-600", bar: "bg-slate-500" },
  gold: { icon: "bg-amber-100 text-amber-600", bar: "bg-amber-500" },
  diamond: { icon: "bg-cyan-100 text-cyan-600", bar: "bg-cyan-500" },
};
const lockedIcon = "bg-ink-100 text-ink-400";

function ProgressBar({
  value,
  max,
  tone,
  label,
}: {
  value: number;
  max: number;
  tone: Tone;
  label: string;
}) {
  return (
    <div
      aria-label={label}
      aria-valuemax={max}
      aria-valuemin={0}
      aria-valuenow={value}
      className="h-2 overflow-hidden rounded-full bg-ink-100"
      role="progressbar"
    >
      <div
        className={`h-full rounded-full transition-all ${toneStyles[tone].bar}`}
        style={{ width: `${Math.min(100, (value / max) * 100)}%` }}
      />
    </div>
  );
}

function XpTooltip({ xp }: { xp: number }) {
  return (
    <span
      className="pointer-events-none absolute -top-2 left-1/2 z-10 -translate-x-1/2 -translate-y-full whitespace-nowrap rounded-md bg-ink-900 px-2.5 py-1.5 text-body-xs font-bold text-white opacity-0 shadow-lg transition-opacity group-focus-visible:opacity-100 group-hover:opacity-100"
      role="tooltip"
    >
      +{xp} XP
    </span>
  );
}

function AchievementCard({
  item,
  badge,
}: {
  item: Omit<Achievement, "id">;
  badge?: string;
}) {
  const done = item.current >= item.target;
  return (
    <li
      className={`group relative rounded-xl border p-4 outline-none transition focus-visible:ring-2 focus-visible:ring-brand-300 ${
        done
          ? "border-brand-200 bg-white shadow-(--shadow-card)"
          : "border-(--color-border) bg-ink-50/60"
      }`}
      tabIndex={0}
    >
      <XpTooltip xp={item.xp} />
      <div className="flex items-start gap-3">
        <span
          className={`flex size-12 shrink-0 items-center justify-center rounded-lg ${done ? toneStyles[item.tone].icon : lockedIcon}`}
        >
          <Icon name={item.icon} className="size-6" />
        </span>
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <h3
              className={`truncate font-semibold ${done ? "text-ink-900" : "text-ink-600"}`}
            >
              {item.title}
            </h3>
            {badge && (
              <span className="shrink-0 rounded-full bg-ink-100 px-2 py-0.5 text-[10px] font-bold uppercase text-ink-600">
                {badge}
              </span>
            )}
          </div>
          <p className="mt-0.5 text-body-xs text-ink-500">{item.description}</p>
        </div>
        {done && (
          <span
            aria-label="Получено"
            className="flex size-6 shrink-0 items-center justify-center rounded-full bg-success-100 text-success-600"
          >
            <Icon name="check" className="size-4" />
          </span>
        )}
      </div>
      <div className="mt-4 flex items-center gap-3">
        <div className="flex-1">
          <ProgressBar
            label={item.title}
            max={item.target}
            tone={item.tone}
            value={item.current}
          />
        </div>
        <span className="text-body-xs font-semibold tabular-nums text-ink-500">
          {item.current}/{item.target}
        </span>
      </div>
    </li>
  );
}

function OnTimeCard() {
  const count = mockStats.onTimeTasks;
  const reached = onTimeLevels.filter((level) => count >= level.target);
  const current = reached[reached.length - 1];
  const next = onTimeLevels.find((level) => count < level.target);
  const shown = next ?? onTimeLevels[onTimeLevels.length - 1];
  return (
    <AchievementCard
      badge={current ? current.name : "Не открыто"}
      item={{
        title: "Всегда в срок",
        description: next
          ? `Сдайте ${next.target} задач вовремя — уровень «${next.name}»`
          : "Максимальный уровень достигнут",
        icon: "clock",
        tone: current ? current.tone : shown.tone,
        xp: shown.xp,
        current: Math.min(count, shown.target),
        target: shown.target,
      }}
    />
  );
}

function Section({
  title,
  hint,
  children,
}: {
  title: string;
  hint: string;
  children: ReactNode;
}) {
  return (
    <section className="mt-10">
      <h2 className="text-heading-md font-bold text-ink-900">{title}</h2>
      <p className="mt-1 text-body-sm text-ink-500">{hint}</p>
      <ul className="mt-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        {children}
      </ul>
    </section>
  );
}

export function AchievementsPage() {
  const earnedList = [...streakAchievements, ...perfectAchievements].filter(
    (item) => item.current >= item.target,
  );
  const earnedOnTime = onTimeLevels.filter(
    (level) => mockStats.onTimeTasks >= level.target,
  );
  const earnedXp =
    earnedList.reduce((sum, item) => sum + item.xp, 0) +
    earnedOnTime.reduce((sum, level) => sum + level.xp, 0);

  const stats = [
    { label: "Получено XP", value: String(earnedXp) },
    { label: "Серия входов", value: `${mockStats.loginStreakDays} дн.` },
    {
      label: "Достижений открыто",
      value: String(earnedList.length + earnedOnTime.length),
    },
  ];

  return (
    <section
      className="min-h-112 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="student-achievements-title"
    >
      <p className="text-label font-bold uppercase text-brand-600">
        Раздел студента
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="student-achievements-title"
      >
        Достижения
      </h1>
      <p className="mt-2 text-body-md text-ink-500">
        Наведите на достижение, чтобы увидеть, сколько XP оно даёт.
      </p>

      <dl className="mt-6 grid gap-3 sm:grid-cols-3">
        {stats.map((stat) => (
          <div className="rounded-lg bg-brand-50 px-4 py-3" key={stat.label}>
            <dt className="text-body-xs font-semibold text-brand-700">
              {stat.label}
            </dt>
            <dd className="mt-1 text-heading-md font-bold text-ink-900">
              {stat.value}
            </dd>
          </div>
        ))}
      </dl>

      <Section
        title="Постоянство"
        hint="Заходите на платформу каждый день, чтобы не прерывать серию."
      >
        {streakAchievements.map((item) => (
          <AchievementCard item={item} key={item.id} />
        ))}
      </Section>

      <Section
        title="Идеальные задания"
        hint="Задания, закрытые на 100%, накапливаются."
      >
        {perfectAchievements.map((item) => (
          <AchievementCard item={item} key={item.id} />
        ))}
      </Section>

      <Section
        title="Дисциплина"
        hint="Чем больше задач сдано вовремя, тем круче цвет иконки."
      >
        <OnTimeCard />
      </Section>
    </section>
  );
}
