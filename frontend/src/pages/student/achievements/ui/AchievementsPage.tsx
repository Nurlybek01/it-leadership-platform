import type { ReactNode } from "react";
import { allBadges, getLevelInfo } from "../model/achievements";
import { useAchievements } from "../model/useAchievements";
import { badgeGroups, badgeState } from "../model/badgeCatalog";
import { AchievementBadge } from "./AchievementBadge";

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
  const { earnedIds, earnedBadges, totalXp, loading, error } = useAchievements();
  const stats = [
    {
      label: "Получено XP",
      value: loading ? "…" : error ? "—" : String(totalXp),
    },
    {
      label: "Уровень",
      value: loading
        ? "…"
        : error
          ? "—"
          : String(getLevelInfo(totalXp).level),
    },
    {
      label: "Достижений открыто",
      value: loading
        ? "…"
        : error
          ? "—"
          : `${earnedBadges.length} из ${allBadges.length}`,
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
      <p
        className="mt-3 rounded-lg border border-warning-100 bg-warning-50 p-3 text-body-sm text-ink-700"
        role="note"
      >
        <b>Демо-раздел.</b> Достижения и XP пока не связаны с вашими реальными
        действиями на платформе — это макет будущей системы.
      </p>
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
      {error && (
        <p className="mt-4 text-body-sm text-red-600" role="alert">
          Не удалось загрузить достижения: {error}
        </p>
      )}

      {!loading && !error && badgeGroups.map((group) => (
        <Section hint={group.hint} key={group.id} title={group.title}>
          {group.badges.map((badge) => (
            <li className="list-none" key={badge.id}>
              <AchievementBadge
                colorInner={(badge.colors ?? group).colorInner}
                colorOuter={(badge.colors ?? group).colorOuter}
                description={badge.description}
                icon={badge.icon}
                state={badgeState(badge, earnedIds)}
                title={badge.title}
                xp={badge.xp}
              />
            </li>
          ))}
        </Section>
      ))}
    </section>
  );
}
