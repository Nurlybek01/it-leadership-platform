import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import type { User } from "../../../../entities/user/model/types";
import { directionLabels } from "../../../../entities/user/model/directions";
import { api } from "../../../../shared/api/client";
import { Icon } from "../../../../shared/ui/Icon";
import {
  getEarnedAchievements,
  getLevelInfo,
} from "../../achievements/model/achievements";
import { toneStyles } from "../../achievements/ui/toneStyles";

const BIO_MAX = 500;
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

  const earned = getEarnedAchievements();
  const totalXp = earned.reduce((sum, item) => sum + item.xp, 0);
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
              Уровень {level}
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
              {totalXp} XP
            </span>
          </div>
          <p className="mt-1.5 text-body-xs text-ink-500">
            До уровня {level + 1} осталось {toNext} XP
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
            Получено: {earned.length}
          </p>
          {earned.length === 0 ? (
            <p className="mt-4 text-body-sm text-ink-500">
              Пока нет достижений — всё впереди.
            </p>
          ) : (
            <ul className="mt-4 space-y-2">
              {earned.map((item) => (
                <li
                  className="flex items-center gap-3 rounded-lg bg-ink-50 px-3 py-2"
                  key={item.id}
                >
                  <span
                    className={`flex size-9 shrink-0 items-center justify-center rounded-lg ${toneStyles[item.tone].icon}`}
                  >
                    <Icon name={item.icon} className="size-5" />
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
          )}
        </section>
      </div>
    </section>
  );
}
