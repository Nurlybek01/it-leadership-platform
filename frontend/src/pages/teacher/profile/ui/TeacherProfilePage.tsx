import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import type { User } from "../../../../entities/user/model/types";
import type { ModuleTask } from "../../../../entities/task/model/types";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";
import { ChangePasswordForm } from "../../../../features/auth/ui/ChangePasswordForm";
import { useTeacherStudents } from "../../model/teacherStore";

const BIO_MAX = 500;
const CONTACTS_MAX = 300;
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

export function TeacherProfilePage({
  user,
  onSaved,
}: {
  user: User;
  onSaved: (user: User) => void;
}) {
  const [name, setName] = useState(user.name);
  const [nickname, setNickname] = useState(user.nickname);
  const [position, setPosition] = useState(user.position ?? "");
  const [department, setDepartment] = useState(user.department ?? "");
  const [contacts, setContacts] = useState(user.contacts ?? "");
  const [bio, setBio] = useState(user.bio);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);
  const [isSaving, setIsSaving] = useState(false);

  const { students, studentsLoading } = useTeacherStudents();
  const { data: teams } = useApiData<unknown[]>("/api/teacher/teams");
  const { data: tasks } = useApiData<ModuleTask[]>("/api/tasks");

  // Подтягиваем свежие данные профиля (как и на странице студента).
  useEffect(() => {
    let isActive = true;
    api<User>("/api/me")
      .then((currentUser) => {
        if (isActive) onSaved(currentUser);
      })
      .catch(() => {});
    return () => {
      isActive = false;
    };
  }, [onSaved]);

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
      const updated = await api<User>("/api/me/teacher-profile", {
        method: "PUT",
        body: { name, nickname, position, department, contacts, bio },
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

  const stats = [
    { label: "Студентов", value: studentsLoading ? "…" : String(students.length) },
    { label: "Команд", value: teams ? String(teams.length) : "…" },
    {
      label: "Проектов опубликовано",
      value: tasks ? String(tasks.filter((task) => task.published).length) : "…",
    },
  ];

  return (
    <section
      aria-labelledby="teacher-profile-title"
      className="min-h-112 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
    >
      <p className="text-label font-bold uppercase text-brand-600">
        Раздел преподавателя
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="teacher-profile-title"
      >
        Профиль
      </h1>

      <div className="mt-6 rounded-xl bg-brand-50 p-5">
        <div className="flex flex-col gap-5 sm:flex-row sm:items-center">
          <span className="flex size-20 shrink-0 items-center justify-center rounded-full bg-brand-600 text-heading-md font-bold text-white">
            {initials(user.name)}
          </span>
          <div className="min-w-0 flex-1">
            <p className="truncate text-heading-md font-bold text-ink-900">
              {user.name}
            </p>
            <p className="truncate text-body-sm text-ink-600">
              {user.nickname && `@${user.nickname} · `}
              Преподаватель
              {user.position ? ` · ${user.position}` : ""}
            </p>
            <p className="truncate text-body-sm text-ink-500">
              {user.department || "Кафедра / дисциплина не указаны"}
            </p>
          </div>
        </div>
        <dl className="mt-5 grid gap-3 sm:grid-cols-3">
          {stats.map((stat) => (
            <div className="rounded-lg bg-white px-4 py-3" key={stat.label}>
              <dd className="text-data-xl font-bold tabular-nums text-ink-950">
                {stat.value}
              </dd>
              <dt className="mt-0.5 text-body-xs text-ink-500">{stat.label}</dt>
            </div>
          ))}
        </dl>
      </div>

      <form
        className="mt-8 max-w-3xl rounded-xl border border-(--color-border) p-5 sm:p-6"
        onSubmit={submit}
      >
        <h2 className="text-heading-md font-bold text-ink-900">О себе</h2>

        <div className="mt-5 grid gap-5 sm:grid-cols-2">
          <label className={labelClass}>
            ФИО
            <input
              className={inputClass}
              maxLength={100}
              required
              value={name}
              onChange={field(setName)}
            />
          </label>
          <label className={labelClass}>
            Ник
            <input
              className={inputClass}
              maxLength={30}
              placeholder="как вас видят в чате"
              value={nickname}
              onChange={field(setNickname)}
            />
          </label>
        </div>

        <div className="mt-5 grid gap-5 sm:grid-cols-2">
          <label className={labelClass}>
            Должность / специализация
            <input
              className={inputClass}
              maxLength={100}
              placeholder="например, Fullstack / Архитектура"
              value={position}
              onChange={field(setPosition)}
            />
          </label>
          <label className={labelClass}>
            Кафедра / дисциплина
            <input
              className={inputClass}
              maxLength={100}
              placeholder="например, Лидерство в IT"
              value={department}
              onChange={field(setDepartment)}
            />
          </label>
        </div>

        <label className={`mt-5 ${labelClass}`}>
          Контакты для связи
          <textarea
            className={`${inputClass} min-h-20 resize-y`}
            maxLength={CONTACTS_MAX}
            placeholder="Telegram, рабочая почта, часы консультаций"
            value={contacts}
            onChange={field(setContacts)}
          />
          <span className="mt-1 block text-right text-body-xs font-normal text-ink-400">
            {contacts.length}/{CONTACTS_MAX}
          </span>
        </label>

        <label className={`mt-3 ${labelClass}`}>
          Описание
          <textarea
            className={`${inputClass} min-h-28 resize-y`}
            maxLength={BIO_MAX}
            placeholder="Опыт, на что обращаете внимание при ревью, пожелания к командам"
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

      <div className="mt-8">
        <ChangePasswordForm />
      </div>
    </section>
  );
}
