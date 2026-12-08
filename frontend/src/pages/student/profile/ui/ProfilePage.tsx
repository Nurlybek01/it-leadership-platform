import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import type { User } from "../../../../entities/user/model/types";
import { directionLabels } from "../../../../entities/user/model/directions";
import { api } from "../../../../shared/api/client";
import type { GitHubStatus } from "../../../../entities/github/model/types";
import { getLevelInfo } from "../../achievements/model/achievements";
import { useAchievements } from "../../achievements/model/useAchievements";
import { ChangePasswordForm } from "../../../../features/auth/ui/ChangePasswordForm";

const BIO_MAX = 500;
const githubResults: Record<string, { ok: boolean; text: string }> = {
  linked: { ok: true, text: "GitHub привязан." },
  taken: { ok: false, text: "Этот GitHub-аккаунт уже привязан к другому студенту." },
  denied: { ok: false, text: "Вы отменили вход через GitHub." },
  expired: { ok: false, text: "Ссылка устарела. Попробуйте ещё раз." },
  failed: { ok: false, text: "Не удалось подтвердить GitHub. Попробуйте ещё раз." },
  disabled: { ok: false, text: "Интеграция с GitHub не настроена." },
};
const inputClass =
  "mt-2 w-full rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm text-ink-900 outline-none focus:border-brand-500";
const labelClass = "block text-body-sm font-semibold text-ink-700";

function initials(name: string) {
  return (
    name
      .split(/\s+/)
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase())
      .join("") || "?"
  );
}

export function ProfilePage({
  user,
  onSaved,
}: {
  user: User;
  onSaved: (user: User) => void;
}) {
  const [name, setName] = useState(user.name);
  const [nickname, setNickname] = useState(user.nickname);
  const [direction, setDirection] = useState(user.direction);
  const [bio, setBio] = useState(user.bio);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [ghStatus, setGhStatus] = useState<GitHubStatus | null>(null);
  const [ghBusy, setGhBusy] = useState(false);
  const [achievementsReload, setAchievementsReload] = useState(0);
  const {
    earnedBadges: earned,
    totalXp,
    loading: achievementsLoading,
    error: achievementsError,
  } = useAchievements(achievementsReload);
  const [ghResult] = useState(() => {
    const code = new URLSearchParams(window.location.search).get("github");
    return code ? (githubResults[code] ?? null) : null;
  });

  useEffect(() => {
    // убираем ?github=… из адреса, чтобы сообщение не появлялось после обновления
    if (new URLSearchParams(window.location.search).has("github")) {
      window.history.replaceState(null, "", window.location.pathname);
    }
    let isActive = true;
    api<GitHubStatus>("/api/github/status")
      .then((status) => {
        if (isActive) setGhStatus(status);
      })
      .catch(() => {});
    return () => {
      isActive = false;
    };
  }, []);

  const linkGitHub = async () => {
    setGhBusy(true);
    setError("");
    try {
      const { url } = await api<{ url: string }>("/api/github/link", {
        method: "POST",
      });
      window.location.assign(url);
    } catch (requestError) {
      setError(
        requestError instanceof Error
          ? requestError.message
          : "Не удалось начать привязку GitHub.",
      );
      setGhBusy(false);
    }
  };

  useEffect(() => {
    let isActive = true;
    api<User>("/api/me")
      .then((currentUser) => {
        if (isActive) onSaved(currentUser);
      })
      .catch((requestError: unknown) => {
        if (isActive) {
          setError(
            requestError instanceof Error
              ? `Не удалось обновить профиль: ${requestError.message}`
              : "Не удалось обновить профиль.",
          );
        }
      });
    return () => {
      isActive = false;
    };
  }, [onSaved]);

  const { level, xpInLevel, xpForLevel, toNext } = getLevelInfo(totalXp);

  const field =
    (setter: (value: string) => void) =>
    (event: { target: { value: string } }) => {
      setter(event.target.value);
      setSaved(false);
    };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setIsSaving(true);
    setError("");
    setSaved(false);
    try {
      const updated = await api<User>("/api/me/profile", {
        method: "PUT",
        body: { name, nickname, direction, bio },
      });
      onSaved(updated);
      setSaved(true);
      setAchievementsReload((version) => version + 1);
    } catch (requestError) {
      setError(
        requestError instanceof Error
          ? requestError.message
          : "Не удалось сохранить профиль.",
      );
    } finally {
      setIsSaving(false);
    }
  };

  return (
    <section
      aria-labelledby="student-profile-title"
      className="min-h-112 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
    >
      <p className="text-label font-bold uppercase text-brand-600">
        Раздел студента
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="student-profile-title"
      >
        Профиль
      </h1>

      <div className="mt-6 flex flex-col gap-5 rounded-xl bg-brand-50 p-5 sm:flex-row sm:items-center">
        <span className="flex size-20 shrink-0 items-center justify-center rounded-full bg-brand-600 text-heading-md font-bold text-white">
          {initials(user.name)}
        </span>
        <div className="min-w-0 flex-1">
          <p className="truncate text-heading-md font-bold text-ink-900">
            {user.name}
          </p>
          <p className="truncate text-body-sm text-ink-600">
            {user.nickname && `@${user.nickname} · `}
            {user.direction
              ? (directionLabels[user.direction] ?? user.direction)
              : "Направление не выбрано"}
            {` · Учебная группа: ${user.studyGroup || "не назначена"}`}
          </p>
          <div className="mt-4 flex items-center gap-3">
            <span className="shrink-0 rounded-full bg-brand-600 px-3 py-1 text-body-xs font-bold text-white">
              Уровень{" "}
              {achievementsLoading ? "…" : achievementsError ? "—" : level}
            </span>
            <div
              aria-label="Прогресс до следующего уровня"
              aria-valuemax={xpForLevel}
              aria-valuemin={0}
              aria-valuenow={xpInLevel}
              className="h-2.5 flex-1 overflow-hidden rounded-full bg-white"
              role="progressbar"
            >
              <div
                className="h-full rounded-full bg-brand-500 transition-all"
                style={{ width: `${(xpInLevel / xpForLevel) * 100}%` }}
              />
            </div>
            <span className="shrink-0 text-body-xs font-semibold tabular-nums text-ink-700">
              {achievementsLoading
                ? "…"
                : achievementsError
                  ? "—"
                  : `${totalXp} XP`}
            </span>
          </div>
          <p className="mt-1.5 text-body-xs text-ink-500">
            {achievementsLoading
              ? "Загрузка достижений…"
              : achievementsError
                ? "Не удалось загрузить прогресс."
                : `До уровня ${level + 1} осталось ${toNext} XP`}
          </p>
        </div>
      </div>

      <div className="mt-8 grid gap-8 xl:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
        <form
          className="rounded-xl border border-(--color-border) p-5 sm:p-6"
          onSubmit={submit}
        >
          <h2 className="text-heading-md font-bold text-ink-900">О себе</h2>

          <label className={`mt-5 ${labelClass}`}>
            ФИО
            <input
              className={inputClass}
              maxLength={100}
              required
              value={name}
              onChange={field(setName)}
            />
          </label>

          <div className="mt-5 grid gap-5 sm:grid-cols-2">
            <label className={labelClass}>
              Ник
              <input
                className={inputClass}
                maxLength={30}
                placeholder="например, code_ninja"
                value={nickname}
                onChange={field(setNickname)}
              />
            </label>
            <div>
              <span className={labelClass}>Учебная группа</span>
              <p
                className={`${inputClass} min-h-10 bg-ink-50 text-ink-600`}
                aria-live="polite"
              >
                {user.studyGroup || "Не назначена"}
              </p>
            </div>
          </div>

          <label className={`mt-5 ${labelClass}`}>
            Основное направление в IT
            <select
              className={inputClass}
              value={direction}
              onChange={field(setDirection)}
            >
              <option value="">Не выбрано</option>
              {Object.entries(directionLabels).map(([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </select>
          </label>

          <label className={`mt-5 ${labelClass}`}>
            Описание
            <textarea
              className={`${inputClass} min-h-28 resize-y`}
              maxLength={BIO_MAX}
              placeholder="Расскажите о себе: чем увлекаетесь, что хотите изучить"
              value={bio}
              onChange={field(setBio)}
            />
            <span className="mt-1 block text-right text-body-xs font-normal text-ink-400">
              {bio.length}/{BIO_MAX}
            </span>
          </label>

          {error && (
            <p className="mt-4 text-body-sm text-red-600" role="alert">
              {error}
            </p>
          )}
          {saved && (
            <p className="mt-4 text-body-sm text-success-600" role="status">
              Профиль сохранён.
            </p>
          )}
          <button
            className="mt-5 rounded-lg bg-brand-600 px-5 py-2.5 text-body-sm font-semibold text-white transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
            disabled={isSaving}
            type="submit"
          >
            {isSaving ? "Сохраняем…" : "Сохранить"}
          </button>
        </form>

        <section
          aria-labelledby="profile-github-title"
          className="rounded-xl border border-(--color-border) p-5 sm:p-6 xl:col-span-2"
          hidden={ghStatus !== null && !ghStatus.enabled && !ghResult}
        >
          <h2
            className="text-heading-md font-bold text-ink-900"
            id="profile-github-title"
          >
            GitHub
          </h2>
          {user.githubLogin ? (
            <p className="mt-2 text-body-sm text-ink-700">
              Привязан аккаунт{" "}
              <a
                className="font-semibold text-brand-700 underline"
                href={`https://github.com/${user.githubLogin}`}
                rel="noreferrer"
                target="_blank"
              >
                @{user.githubLogin}
              </a>
              . Доступ к репозиторию команды выдаётся приглашением — примите его
              на GitHub.
            </p>
          ) : (
            <p className="mt-2 text-body-sm text-ink-500">
              Практика проходит в репозитории команды на GitHub. Привяжите
              аккаунт, чтобы вас пригласили.
            </p>
          )}
          {ghResult && (
            <p
              className={`mt-3 text-body-sm ${ghResult.ok ? "text-success-600" : "text-red-600"}`}
              role="status"
            >
              {ghResult.text}
            </p>
          )}
          {ghStatus?.enabled && (
            <button
              className="mt-4 rounded-lg border border-brand-200 px-4 py-2 text-body-sm font-semibold text-brand-700 transition hover:bg-brand-50 disabled:opacity-50"
              disabled={ghBusy}
              onClick={() => void linkGitHub()}
              type="button"
            >
              {ghBusy
                ? "Переходим на GitHub…"
                : user.githubLogin
                  ? "Привязать другой аккаунт"
                  : "Привязать GitHub"}
            </button>
          )}
        </section>

        <section
          aria-labelledby="profile-achievements-title"
          className="rounded-xl border border-(--color-border) p-5 sm:p-6"
        >
          <h2
            className="text-heading-md font-bold text-ink-900"
            id="profile-achievements-title"
          >
            Достижения
          </h2>
          <p className="mt-1 text-body-sm text-ink-500">
            Получено:{" "}
            {achievementsLoading
              ? "…"
              : achievementsError
                ? "—"
                : earned.length}
          </p>
          {achievementsError && (
            <p className="mt-4 text-body-sm text-red-600" role="alert">
              Не удалось загрузить достижения: {achievementsError}
            </p>
          )}
          {!achievementsLoading && !achievementsError && (
            earned.length === 0 ? (
              <p className="mt-4 text-body-sm text-ink-500">
                Чтобы получить «Знакомство», заполните ФИО, ник, направление
                и описание, убедитесь, что преподаватель назначил учебную
                группу, затем нажмите «Сохранить». GitHub привязывать не нужно.
              </p>
            ) : (
              <ul className="mt-4 space-y-2">
                {earned.map((item) => (
                  <li
                    className="flex items-center gap-3 rounded-lg bg-ink-50 px-3 py-2"
                    key={item.id}
                  >
                    <span
                      className="flex size-9 shrink-0 items-center justify-center rounded-lg text-white [&>svg]:size-5"
                      style={{ backgroundColor: item.colorInner }}
                    >
                      {item.icon}
                    </span>
                    <span className="min-w-0 flex-1 truncate text-body-sm font-semibold text-ink-800">
                      {item.title}
                    </span>
                    <span className="shrink-0 text-body-xs font-bold text-brand-700">
                      +{item.xp} XP
                    </span>
                  </li>
                ))}
              </ul>
            )
          )}
        </section>
        <div className="xl:col-span-2">
          <ChangePasswordForm />
        </div>
      </div>
    </section>
  );
}
