import { useState } from "react";
import { Icon } from "../../../shared/ui/Icon";
import { Modal } from "../../../shared/ui/Modal";

type LessonKind = "Лекция" | "Видео" | "Чтение";

type Lesson = {
  id: string;
  title: string;
  kind: LessonKind;
  duration: string;
};

type CourseModule = {
  id: string;
  title: string;
  description: string;
  published: boolean;
  lessons: Lesson[];
  quizQuestions: number;
  practice: string;
  completedBy: number;
};

const TOTAL_STUDENTS = 32;

const kindStyles: Record<LessonKind, string> = {
  Лекция: "bg-brand-50 text-brand-700",
  Видео: "bg-accent-50 text-accent-700",
  Чтение: "bg-ink-100 text-ink-600",
};

const initialModules: CourseModule[] = [
  {
    id: "m1",
    title: "Осознанное лидерство",
    description:
      "Что значит быть лидером в IT: стили лидерства, ценности и личная ответственность.",
    published: true,
    lessons: [
      { id: "m1l1", title: "Лидер или менеджер?", kind: "Лекция", duration: "25 мин" },
      { id: "m1l2", title: "Стили лидерства по Гоулману", kind: "Видео", duration: "18 мин" },
      { id: "m1l3", title: "Ценности и личная миссия", kind: "Чтение", duration: "12 мин" },
    ],
    quizQuestions: 8,
    practice: "Личный план развития",
    completedBy: 29,
  },
  {
    id: "m2",
    title: "Коммуникация и обратная связь",
    description:
      "Сложные разговоры, фидбек без конфликтов, ясная и честная коммуникация в команде.",
    published: true,
    lessons: [
      { id: "m2l1", title: "Принципы эффективной коммуникации", kind: "Лекция", duration: "30 мин" },
      { id: "m2l2", title: "Модель SBI для обратной связи", kind: "Видео", duration: "15 мин" },
      { id: "m2l3", title: "Разбор сложного разговора", kind: "Лекция", duration: "35 мин" },
      { id: "m2l4", title: "Активное слушание", kind: "Чтение", duration: "10 мин" },
    ],
    quizQuestions: 10,
    practice: "Разбор сложного разговора",
    completedBy: 24,
  },
  {
    id: "m3",
    title: "Команды и роли",
    description:
      "Как собирается команда, распределение ролей, Team Charter и договорённости.",
    published: true,
    lessons: [
      { id: "m3l1", title: "Стадии развития команды (Такман)", kind: "Лекция", duration: "28 мин" },
      { id: "m3l2", title: "Роли по Белбину", kind: "Видео", duration: "20 мин" },
      { id: "m3l3", title: "Как написать Team Charter", kind: "Чтение", duration: "15 мин" },
    ],
    quizQuestions: 8,
    practice: "Карта ролей команды",
    completedBy: 17,
  },
  {
    id: "m4",
    title: "Процессы: ADR и Code Review",
    description:
      "Техническое лидерство: фиксация решений, культура код-ревью, ответственность за качество.",
    published: true,
    lessons: [
      { id: "m4l1", title: "Зачем нужны Architecture Decision Records", kind: "Лекция", duration: "22 мин" },
      { id: "m4l2", title: "Культура code review", kind: "Видео", duration: "24 мин" },
      { id: "m4l3", title: "Шаблон ADR на практике", kind: "Чтение", duration: "10 мин" },
    ],
    quizQuestions: 7,
    practice: "Написать ADR и провести ревью PR",
    completedBy: 9,
  },
  {
    id: "m5",
    title: "Ретроспектива и рост команды",
    description:
      "Как проводить ретро, извлекать уроки и превращать выводы в улучшения процесса.",
    published: false,
    lessons: [
      { id: "m5l1", title: "Форматы ретроспектив", kind: "Лекция", duration: "26 мин" },
      { id: "m5l2", title: "Start / Stop / Continue", kind: "Видео", duration: "14 мин" },
    ],
    quizQuestions: 5,
    practice: "Ретроспектива командного проекта",
    completedBy: 0,
  },
];

export function ModulesPanel() {
  const [modules, setModules] = useState(initialModules);
  const [openIds, setOpenIds] = useState<Set<string>>(
    () => new Set(initialModules.map((m) => m.id)),
  );
  const [isFormOpen, setFormOpen] = useState(false);
  const [lessonTarget, setLessonTarget] = useState<string | null>(null);

  const totalLessons = modules.reduce((sum, m) => sum + m.lessons.length, 0);
  const publishedCount = modules.filter((m) => m.published).length;

  const updateModule = (id: string, patch: (m: CourseModule) => CourseModule) =>
    setModules((current) => current.map((m) => (m.id === id ? patch(m) : m)));

  const addModule = (data: { title: string; description: string }) => {
    const id = `m${Date.now()}`;
    setModules((current) => [
      ...current,
      {
        id,
        ...data,
        published: false,
        lessons: [],
        quizQuestions: 0,
        practice: "Не добавлена",
        completedBy: 0,
      },
    ]);
    setOpenIds((current) => new Set(current).add(id));
    setFormOpen(false);
  };

  const addLesson = (moduleId: string, lesson: Omit<Lesson, "id">) => {
    updateModule(moduleId, (m) => ({
      ...m,
      lessons: [...m.lessons, { ...lesson, id: `${moduleId}l${Date.now()}` }],
    }));
    setLessonTarget(null);
  };

  const moveModule = (index: number, direction: -1 | 1) =>
    setModules((current) => {
      const target = index + direction;
      if (target < 0 || target >= current.length) return current;
      const next = [...current];
      [next[index], next[target]] = [next[target], next[index]];
      return next;
    });

  return (
    <section className="mt-8 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <p className="text-label font-bold uppercase text-brand-600">
            Программа курса
          </p>
          <h2 className="mt-2 text-heading-lg font-bold text-ink-950">
            Модули
          </h2>
          <p className="mt-1 text-body-xs text-ink-500">
            {modules.length} модулей · {totalLessons} уроков · опубликовано{" "}
            {publishedCount}
          </p>
        </div>
        <button
          className="rounded-md bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white hover:bg-brand-700"
          onClick={() => setFormOpen(true)}
        >
          Создать модуль
        </button>
      </div>

      <div className="mt-6 space-y-4">
        {modules.map((module, index) => {
          const isOpen = openIds.has(module.id);
          const completion = Math.round(
            (module.completedBy / TOTAL_STUDENTS) * 100,
          );
          return (
            <article
              className="rounded-lg border border-(--color-border)"
              key={module.id}
            >
              <div className="flex flex-col gap-4 p-4 sm:flex-row sm:items-center">
                <span className="grid size-10 shrink-0 place-items-center rounded-md bg-brand-50 text-body-sm font-bold text-brand-700">
                  {index + 1}
                </span>
                <button
                  className="min-w-0 flex-1 text-left"
                  onClick={() =>
                    setOpenIds((current) => {
                      const next = new Set(current);
                      if (!next.delete(module.id)) next.add(module.id);
                      return next;
                    })
                  }
                  aria-expanded={isOpen}
                >
                  <p className="text-body-md font-bold text-ink-900">
                    {module.title}
                  </p>
                  <p className="mt-1 text-body-xs text-ink-500">
                    {module.lessons.length} уроков · {module.quizQuestions}{" "}
                    вопросов теста · практика
                  </p>
                </button>
                <div className="flex items-center gap-3">
                  <div className="w-28">
                    <div className="h-1.5 overflow-hidden rounded-pill bg-ink-100">
                      <div
                        className="h-full rounded-pill bg-success-500"
                        style={{ width: `${completion}%` }}
                      />
                    </div>
                    <p className="mt-1 text-[10px] text-ink-500">
                      Прошли: {module.completedBy}/{TOTAL_STUDENTS}
                    </p>
                  </div>
                  <span
                    className={`rounded-pill px-2.5 py-1 text-[10px] font-bold ${module.published ? "bg-success-50 text-success-600" : "bg-warning-100 text-warning-600"}`}
                  >
                    {module.published ? "Опубликован" : "Черновик"}
                  </span>
                  <div className="flex flex-col">
                    <button
                      className="text-ink-400 hover:text-ink-800 disabled:opacity-30"
                      aria-label="Поднять модуль"
                      disabled={index === 0}
                      onClick={() => moveModule(index, -1)}
                    >
                      ▲
                    </button>
                    <button
                      className="text-ink-400 hover:text-ink-800 disabled:opacity-30"
                      aria-label="Опустить модуль"
                      disabled={index === modules.length - 1}
                      onClick={() => moveModule(index, 1)}
                    >
                      ▼
                    </button>
                  </div>
                </div>
              </div>

              {isOpen && (
                <div className="border-t border-(--color-border) bg-ink-50/50 p-4 sm:p-5">
                  <p className="text-body-sm text-ink-600">
                    {module.description}
                  </p>

                  <p className="mt-5 text-label font-bold uppercase text-ink-400">
                    Уроки
                  </p>
                  <ul className="mt-2 divide-y divide-(--color-border) rounded-lg border border-(--color-border) bg-white">
                    {module.lessons.length === 0 && (
                      <li className="p-4 text-body-xs text-ink-400">
                        В модуле пока нет уроков.
                      </li>
                    )}
                    {module.lessons.map((lesson, lessonIndex) => (
                      <li
                        className="flex items-center gap-3 p-3"
                        key={lesson.id}
                      >
                        <Icon
                          name={lesson.kind === "Видео" ? "play" : "board"}
                          className="size-4 text-ink-400"
                        />
                        <span className="flex-1 text-body-sm font-semibold text-ink-800">
                          {lessonIndex + 1}. {lesson.title}
                        </span>
                        <span
                          className={`rounded-md px-2 py-1 text-[10px] font-bold ${kindStyles[lesson.kind]}`}
                        >
                          {lesson.kind}
                        </span>
                        <span className="w-14 text-right text-body-xs text-ink-500">
                          {lesson.duration}
                        </span>
                        <button
                          className="text-body-xs font-bold text-ink-400 hover:text-danger-600"
                          aria-label={`Удалить урок ${lesson.title}`}
                          onClick={() =>
                            updateModule(module.id, (m) => ({
                              ...m,
                              lessons: m.lessons.filter(
                                (l) => l.id !== lesson.id,
                              ),
                            }))
                          }
                        >
                          ✕
                        </button>
                      </li>
                    ))}
                  </ul>

                  <div className="mt-4 grid gap-3 sm:grid-cols-2">
                    <InfoBox
                      icon="check"
                      title="Тест"
                      text={
                        module.quizQuestions
                          ? `${module.quizQuestions} вопросов, проходной балл 70%`
                          : "Не добавлен"
                      }
                    />
                    <InfoBox
                      icon="target"
                      title="Практика"
                      text={module.practice}
                    />
                  </div>

                  <div className="mt-5 flex flex-wrap gap-3">
                    <button
                      className="rounded-md border border-brand-200 bg-white px-3 py-2 text-body-xs font-bold text-brand-700 hover:border-brand-400"
                      onClick={() => setLessonTarget(module.id)}
                    >
                      + Добавить урок
                    </button>
                    <button
                      className="rounded-md bg-brand-600 px-3 py-2 text-body-xs font-bold text-white hover:bg-brand-700"
                      onClick={() =>
                        updateModule(module.id, (m) => ({
                          ...m,
                          published: !m.published,
                        }))
                      }
                    >
                      {module.published ? "Снять с публикации" : "Опубликовать"}
                    </button>
                    <button
                      className="ml-auto rounded-md px-3 py-2 text-body-xs font-bold text-ink-400 hover:text-danger-600"
                      onClick={() => {
                        setModules((current) =>
                          current.filter((m) => m.id !== module.id),
                        );
                                      }}
                    >
                      Удалить модуль
                    </button>
                  </div>
                </div>
              )}
            </article>
          );
        })}
      </div>

      {isFormOpen && (
        <ModuleForm onClose={() => setFormOpen(false)} onSave={addModule} />
      )}
      {lessonTarget && (
        <LessonForm
          onClose={() => setLessonTarget(null)}
          onSave={(lesson) => addLesson(lessonTarget, lesson)}
        />
      )}
    </section>
  );
}

function InfoBox({
  icon,
  title,
  text,
}: {
  icon: "check" | "target";
  title: string;
  text: string;
}) {
  return (
    <div className="flex items-start gap-3 rounded-lg border border-(--color-border) bg-white p-3">
      <span className="grid size-8 shrink-0 place-items-center rounded-md bg-brand-50 text-brand-600">
        <Icon name={icon} className="size-4" />
      </span>
      <div>
        <p className="text-body-sm font-bold text-ink-800">{title}</p>
        <p className="mt-0.5 text-body-xs text-ink-500">{text}</p>
      </div>
    </div>
  );
}

const inputClass =
  "mt-2 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500";

function ModuleForm({
  onClose,
  onSave,
}: {
  onClose: () => void;
  onSave: (data: { title: string; description: string }) => void;
}) {
  const [form, setForm] = useState({ title: "", description: "" });
  return (
    <Modal title="Новый модуль" onClose={onClose}>
      <form
        className="mt-6 space-y-4"
        onSubmit={(event) => {
          event.preventDefault();
          onSave(form);
        }}
      >
        <label className="block text-body-sm font-semibold text-ink-700">
          Название модуля
          <input
            className={inputClass}
            value={form.title}
            onChange={(event) => setForm({ ...form, title: event.target.value })}
            placeholder="Например, Управление конфликтами"
            required
          />
        </label>
        <label className="block text-body-sm font-semibold text-ink-700">
          Описание
          <textarea
            className={`${inputClass} min-h-24`}
            value={form.description}
            onChange={(event) =>
              setForm({ ...form, description: event.target.value })
            }
            required
          />
        </label>
        <p className="rounded-lg bg-ink-50 p-3 text-body-xs text-ink-500">
          Модуль создаётся как черновик — добавьте уроки и опубликуйте его.
        </p>
        <button
          className="w-full rounded-md bg-brand-600 px-4 py-3 text-body-sm font-bold text-white hover:bg-brand-700"
          type="submit"
        >
          Создать модуль
        </button>
      </form>
    </Modal>
  );
}

function LessonForm({
  onClose,
  onSave,
}: {
  onClose: () => void;
  onSave: (lesson: Omit<Lesson, "id">) => void;
}) {
  const [form, setForm] = useState({
    title: "",
    kind: "Лекция" as LessonKind,
    duration: "15",
  });
  return (
    <Modal title="Новый урок" onClose={onClose}>
      <form
        className="mt-6 space-y-4"
        onSubmit={(event) => {
          event.preventDefault();
          onSave({
            title: form.title,
            kind: form.kind,
            duration: `${form.duration || 15} мин`,
          });
        }}
      >
        <label className="block text-body-sm font-semibold text-ink-700">
          Название урока
          <input
            className={inputClass}
            value={form.title}
            onChange={(event) => setForm({ ...form, title: event.target.value })}
            required
          />
        </label>
        <div className="grid gap-4 sm:grid-cols-2">
          <label className="block text-body-sm font-semibold text-ink-700">
            Формат
            <select
              className={`${inputClass} bg-white`}
              value={form.kind}
              onChange={(event) =>
                setForm({ ...form, kind: event.target.value as LessonKind })
              }
            >
              <option>Лекция</option>
              <option>Видео</option>
              <option>Чтение</option>
            </select>
          </label>
          <label className="block text-body-sm font-semibold text-ink-700">
            Длительность, мин
            <input
              className={inputClass}
              type="number"
              min={1}
              value={form.duration}
              onChange={(event) =>
                setForm({ ...form, duration: event.target.value })
              }
            />
          </label>
        </div>
        <button
          className="w-full rounded-md bg-brand-600 px-4 py-3 text-body-sm font-bold text-white hover:bg-brand-700"
          type="submit"
        >
          Добавить урок
        </button>
      </form>
    </Modal>
  );
}
