import { useCallback, useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useTeacherStudents } from "../../model/teacherStore";
import { api } from "../../../../shared/api/client";

type Student = {
  id: string;
  name: string;
  email: string;
  groupId?: string;
  groupName?: string;
};

type GroupMember = Student;
type TeacherGroup = {
  id: string;
  name: string;
  createdAt: string;
  members: GroupMember[];
};

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "неизвестная ошибка";
}

function studentCount(count: number): string {
  const lastTwoDigits = count % 100;
  if (lastTwoDigits >= 11 && lastTwoDigits <= 14) return `${count} студентов`;
  switch (count % 10) {
    case 1:
      return `${count} студент`;
    case 2:
    case 3:
    case 4:
      return `${count} студента`;
    default:
      return `${count} студентов`;
  }
}

export function GroupsPage() {
  const { students, studentsError, studentsLoading, refresh } = useTeacherStudents();
  return (
    <GroupsPanel
      students={students}
      studentsError={studentsError}
      studentsLoading={studentsLoading}
      onStudentsChanged={refresh}
    />
  );
}

function GroupsPanel({
  students,
  studentsError,
  studentsLoading,
  onStudentsChanged,
}: {
  students: Student[];
  studentsError: string;
  studentsLoading: boolean;
  onStudentsChanged: () => Promise<void>;
}) {
  const [groups, setGroups] = useState<TeacherGroup[]>([]);
  const [editingGroup, setEditingGroup] = useState<TeacherGroup | null>(null);
  const [groupName, setGroupName] = useState("");
  const [selectedStudentIds, setSelectedStudentIds] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [deletingGroupId, setDeletingGroupId] = useState("");
  const availableStudents = students.filter(
    (student) =>
      !student.groupId || student.groupId === editingGroup?.id,
  );

  const loadGroups = useCallback(async () => {
    try {
      setGroups(await api<TeacherGroup[]>("/api/teacher/study-groups"));
      setError("");
    } catch (requestError) {
      setError(`Не удалось загрузить группы: ${errorMessage(requestError)}`);
    }
  }, []);

  useEffect(() => {
    let isActive = true;
    api<TeacherGroup[]>("/api/teacher/study-groups")
      .then((data) => {
        if (isActive) setGroups(data);
      })
      .catch((requestError: unknown) => {
        if (isActive) {
          setError(`Не удалось загрузить группы: ${errorMessage(requestError)}`);
        }
      })
      .finally(() => {
        if (isActive) setIsLoading(false);
      });
    return () => {
      isActive = false;
    };
  }, []);

  const toggleStudent = (studentId: string) => {
    setSelectedStudentIds((current) =>
      current.includes(studentId)
        ? current.filter((id) => id !== studentId)
        : [...current, studentId],
    );
  };

  const resetForm = () => {
    setEditingGroup(null);
    setGroupName("");
    setSelectedStudentIds([]);
  };

  const editGroup = (group: TeacherGroup) => {
    setEditingGroup(group);
    setGroupName(group.name);
    setSelectedStudentIds(group.members.map((member) => member.id));
    setError("");
  };

  const saveGroup = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setIsSaving(true);
    setError("");
    try {
      await api(
        editingGroup
          ? `/api/teacher/study-groups/${editingGroup.id}`
          : "/api/teacher/study-groups",
        {
          method: editingGroup ? "PUT" : "POST",
          body: { name: groupName.trim(), studentIds: selectedStudentIds },
        },
      );
      resetForm();
      await Promise.all([loadGroups(), onStudentsChanged()]);
    } catch (requestError) {
      setError(
        `Не удалось ${editingGroup ? "сохранить изменения" : "создать группу"}: ${errorMessage(requestError)}`,
      );
    } finally {
      setIsSaving(false);
    }
  };

  const deleteGroup = async (group: TeacherGroup) => {
    if (
      !window.confirm(
        `Удалить учебную группу «${group.name}» и освободить всех её участников?`,
      )
    ) {
      return;
    }
    setDeletingGroupId(group.id);
    setError("");
    try {
      await api(`/api/teacher/study-groups/${group.id}`, { method: "DELETE" });
      if (editingGroup?.id === group.id) resetForm();
      await Promise.all([loadGroups(), onStudentsChanged()]);
    } catch (requestError) {
      setError(`Не удалось удалить группу: ${errorMessage(requestError)}`);
    } finally {
      setDeletingGroupId("");
    }
  };

  return (
    <section
      className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8"
      aria-labelledby="teacher-groups-title"
    >
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Раздел преподавателя
      </p>
      <div className="mt-3 flex items-center justify-between gap-4">
        <h1
          className="font-display text-heading-xl font-bold tracking-tight text-ink-950"
          id="teacher-groups-title"
        >
          Учебные группы
        </h1>
        <span className="rounded-pill bg-brand-50 px-3 py-1.5 text-body-xs font-bold text-brand-700">
          {groups.length}
        </span>
      </div>
      <p className="mt-2 max-w-2xl text-body-md text-ink-600">
        Составьте учебные группы из студентов. Студент может состоять только в одной группе.
      </p>

      <div className="mt-6 grid gap-8 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
        <form
          className="rounded-xl border border-(--color-border) p-5 sm:p-6"
          onSubmit={(event) => void saveGroup(event)}
        >
          <h3 className="text-heading-md font-bold text-ink-900">
            {editingGroup
              ? "Редактировать учебную группу"
              : "Создать учебную группу"}
          </h3>
          <label
            className="mt-5 block text-body-sm font-semibold text-ink-700"
            htmlFor="teacher-group-name"
          >
            Название учебной группы
          </label>
          <input
            autoComplete="off"
            className="mt-2 w-full rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm text-ink-900 outline-none focus:border-brand-500"
            id="teacher-group-name"
            maxLength={80}
            onChange={(event) => setGroupName(event.target.value)}
            placeholder="Например, ИС-21"
            required
            value={groupName}
          />

          <div className="mt-5 flex items-center justify-between gap-3">
            <p className="text-body-sm font-semibold text-ink-700">
              Доступные студенты
            </p>
            <span className="text-body-xs text-ink-500">
              Выбрано: {selectedStudentIds.length}
            </span>
          </div>

          {studentsError ? (
            <p
              className="mt-3 rounded-lg bg-red-50 p-3 text-body-sm text-red-700"
              role="alert"
            >
              Не удалось загрузить студентов: {studentsError}
            </p>
          ) : studentsLoading ? (
            <p className="mt-3 text-body-sm text-ink-500" role="status">
              Загружаем студентов…
            </p>
          ) : availableStudents.length === 0 ? (
            <p className="mt-3 rounded-lg bg-ink-50 p-3 text-body-sm text-ink-500">
              {students.length === 0
                ? "Нет зарегистрированных студентов."
                : "Нет свободных студентов для добавления."}
            </p>
          ) : (
            <ul
              className="mt-3 max-h-80 space-y-2 overflow-y-auto rounded-lg border border-(--color-border) p-2"
              aria-label="Свободные студенты и участники текущей группы"
            >
              {availableStudents.map((student) => (
                <li key={student.id}>
                  <label className="flex cursor-pointer items-start gap-3 rounded-md px-2 py-2 hover:bg-brand-50">
                    <input
                      checked={selectedStudentIds.includes(student.id)}
                      className="mt-1 accent-brand-600"
                      onChange={() => toggleStudent(student.id)}
                      type="checkbox"
                    />
                    <span className="min-w-0">
                      <span className="block truncate text-body-sm font-semibold text-ink-800">
                        {student.name}
                      </span>
                      <span className="block truncate text-body-xs text-ink-500">
                        {student.email}
                      </span>
                    </span>
                  </label>
                </li>
              ))}
            </ul>
          )}

          {error && (
            <p
              className="mt-4 rounded-lg bg-red-50 p-3 text-body-sm text-red-700"
              role="alert"
            >
              {error}
            </p>
          )}

          <button
            className="mt-6 w-full rounded-lg bg-brand-600 px-4 py-3 text-body-sm font-bold text-white transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
            disabled={
              isSaving ||
              studentsLoading ||
              !groupName.trim() ||
              Boolean(studentsError)
            }
            type="submit"
          >
            {isSaving
              ? "Сохранение…"
              : editingGroup
                ? "Сохранить изменения"
                : "Создать учебную группу"}
          </button>
          {editingGroup && (
            <button
              className="mt-3 w-full rounded-lg border border-(--color-border) px-4 py-3 text-body-sm font-bold text-ink-700 hover:bg-ink-50"
              onClick={resetForm}
              disabled={isSaving}
              type="button"
            >
              Отменить редактирование
            </button>
          )}
        </form>

        <div>
          <h3 className="text-heading-md font-bold text-ink-900">
            Созданные учебные группы
          </h3>
          {isLoading ? (
            <p className="mt-5 text-body-sm text-ink-500" role="status">
              Загружаем группы…
            </p>
          ) : groups.length === 0 ? (
            <p className="mt-5 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
              Пока нет учебных групп. Создайте первую — она появится здесь.
            </p>
          ) : (
            <ul className="mt-4 space-y-3">
              {groups.map((group) => (
                <li
                  className="rounded-xl border border-(--color-border) p-4"
                  key={group.id}
                >
                  <div className="flex items-start justify-between gap-3">
                    <h4 className="font-semibold text-ink-900">{group.name}</h4>
                    <div className="flex shrink-0 gap-3">
                      <button
                        className="text-body-xs font-bold text-brand-600 hover:text-brand-700 disabled:opacity-50"
                        disabled={isSaving || Boolean(deletingGroupId)}
                        onClick={() => editGroup(group)}
                        type="button"
                      >
                        Изменить
                      </button>
                      <button
                        className="text-body-xs font-bold text-red-600 hover:text-red-700 disabled:opacity-50"
                        disabled={isSaving || Boolean(deletingGroupId)}
                        onClick={() => void deleteGroup(group)}
                        type="button"
                      >
                        {deletingGroupId === group.id
                          ? "Удаление…"
                          : "Удалить"}
                      </button>
                    </div>
                  </div>
                  <p className="mt-1 text-body-xs text-ink-500">
                    {studentCount(group.members.length)}
                  </p>
                  {group.members.length > 0 && (
                    <ul className="mt-3 space-y-2">
                      {group.members.map((member) => (
                        <li
                          className="flex min-w-0 items-center gap-3 text-body-sm"
                          key={member.id}
                        >
                          <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-brand-50 text-body-xs font-bold text-brand-700">
                            {member.name.trim().charAt(0).toUpperCase()}
                          </span>
                          <span className="min-w-0">
                            <span className="block truncate font-semibold text-ink-800">
                              {member.name}
                            </span>
                            <span className="block truncate text-body-xs text-ink-500">
                              {member.email}
                            </span>
                          </span>
                        </li>
                      ))}
                    </ul>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </section>
  );
}
