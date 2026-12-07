import { pluralCommits, relativeTime } from "../model/types";
import type { ContributionStat } from "../model/types";

/** Вклад участника в репозиторий команды: коммиты, доля, объём правок, последний коммит. */
export function MemberContribution({
  stat,
  active,
  onShowCommits,
}: {
  stat: ContributionStat;
  active: boolean;
  onShowCommits: () => void;
}) {
  return (
    <div className="mt-1.5 pl-11">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-body-xs text-ink-600">
        {stat.commits === 0 ? (
          <span className="text-ink-500">Коммитов нет</span>
        ) : (
          <>
            <span className="font-semibold text-ink-800">
              {pluralCommits(stat.commits)} · {Math.round(stat.percent)}%
            </span>
            <span>
              <span className="text-success-700">+{stat.additions}</span>
              {" / "}
              <span className="text-red-600">−{stat.deletions}</span>
            </span>
            {stat.lastCommitAt && (
              <span className="text-ink-500">
                последний {relativeTime(stat.lastCommitAt)}
              </span>
            )}
          </>
        )}
        {stat.commits > 0 && (
          <button
            aria-pressed={active}
            className={`ml-auto rounded-md border px-2 py-0.5 text-[11px] font-semibold transition ${
              active
                ? "border-brand-600 bg-brand-600 text-white"
                : "border-brand-200 text-brand-700 hover:bg-brand-50"
            }`}
            onClick={onShowCommits}
            type="button"
          >
            Коммиты
          </button>
        )}
      </div>
      <div
        aria-label={`Доля вклада: ${Math.round(stat.percent)}%`}
        className="mt-1 h-1.5 overflow-hidden rounded-full bg-ink-100"
        role="img"
      >
        <div
          className="h-full rounded-full bg-brand-500"
          style={{ width: `${stat.percent}%` }}
        />
      </div>
    </div>
  );
}
