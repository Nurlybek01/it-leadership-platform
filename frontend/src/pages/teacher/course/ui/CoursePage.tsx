import { useState } from "react";
import { Modal } from "../../../../shared/ui/Modal";
import {
  teacherActions,
  useTeacherState,
  type Course,
} from "../../model/teacherStore";

export function CoursePage() {
  const { course } = useTeacherState();
  const [isFormOpen, setFormOpen] = useState(false);
  const [githubNotice, setGithubNotice] = useState(false);

  return (
    <>
      <CoursePanel
        course={course}
        onEdit={() => setFormOpen(true)}
        onGithub={() => setGithubNotice(true)}
      />
      {isFormOpen && (
        <CourseForm
          course={course}
          onClose={() => setFormOpen(false)}
          onSave={(next) => {
            teacherActions.saveCourse(next);
            setFormOpen(false);
          }}
        />
      )}
      {githubNotice && <GithubNotice onClose={() => setGithubNotice(false)} />}
    </>
  );
}

function CoursePanel({
  course,
  onEdit,
  onGithub,
}: {
  course: Course;
  onEdit: () => void;
  onGithub: () => void;
}) {
  return (
    <section className="mt-8 grid gap-6 lg:grid-cols-[1.4fr_0.8fr]">
      <article className="rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
        <div className="flex items-start justify-between gap-4">
          <div>
            <p className="text-label font-bold uppercase text-brand-600">
              Настройки курса
            </p>
            <h2 className="mt-2 text-heading-lg font-bold text-ink-950">
              {course.title}
            </h2>
          </div>
          <button
            className="text-body-sm font-bold text-brand-600 hover:text-brand-700"
            onClick={onEdit}
          >
            Изменить
          </button>
        </div>
        <p className="mt-4 text-body-sm leading-relaxed text-ink-500">
          {course.description}
        </p>
        <div className="mt-7 rounded-lg border border-dashed border-brand-200 bg-brand-50 p-4">
          <div className="flex items-start justify-between gap-4">
            <div>
              <p className="text-body-sm font-bold text-ink-800">
                Шаблон курса
              </p>
              <p className="mt-1 text-body-xs text-ink-500">
                {course.githubTarget || "Репозиторий-шаблон пока не выбран"}
              </p>
            </div>
            <span className="rounded-pill bg-warning-100 px-2.5 py-1 text-[10px] font-bold text-warning-600">
              GitHub скоро
            </span>
          </div>
          <button
            className="mt-4 rounded-md border border-brand-200 bg-white px-3 py-2 text-body-xs font-bold text-brand-700 hover:border-brand-400"
            onClick={onGithub}
          >
            Привязать организацию или репозиторий
          </button>
        </div>
      </article>
      <article className="rounded-xl bg-ink-950 p-6 text-white shadow-(--shadow-card) sm:p-8">
        <p className="text-label font-bold uppercase text-brand-300">
          Ближайшая активность
        </p>
        <h2 className="mt-4 text-heading-lg font-bold">
          Разбор сложного разговора
        </h2>
        <p className="mt-3 text-body-sm leading-relaxed text-ink-300">
          Проверьте ответы студентов и оставьте обратную связь по практическому
          заданию.
        </p>
        <div className="mt-8 flex items-center justify-between text-body-xs text-ink-400">
          <span>12 работ ожидают проверки</span>
          <span>Сегодня</span>
        </div>
        <button className="mt-5 w-full rounded-md bg-brand-600 px-4 py-3 text-body-sm font-bold text-white transition-colors hover:bg-brand-500">
          Открыть работы
        </button>
      </article>
    </section>
  );
}

function CourseForm({
  course,
  onClose,
  onSave,
}: {
  course: Course;
  onClose: () => void;
  onSave: (course: Course) => void;
}) {
  const [form, setForm] = useState(course);
  return (
    <Modal title="Настроить курс" onClose={onClose}>
      <form
        className="mt-6 space-y-4"
        onSubmit={(event) => {
          event.preventDefault();
          onSave(form);
        }}
      >
        <label className="block text-body-sm font-semibold text-ink-700">
          Название курса
          <input
            className="mt-2 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500"
            value={form.title}
            onChange={(event) =>
              setForm({ ...form, title: event.target.value })
            }
            required
          />
        </label>
        <label className="block text-body-sm font-semibold text-ink-700">
          Описание
          <textarea
            className="mt-2 min-h-24 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500"
            value={form.description}
            onChange={(event) =>
              setForm({ ...form, description: event.target.value })
            }
            required
          />
        </label>
        <div className="rounded-lg bg-warning-50 p-3 text-body-xs text-warning-600">
          Подключение GitHub-организации или репозитория-шаблона появится здесь
          после реализации интеграции.
        </div>
        <button
          className="w-full rounded-md bg-brand-600 px-4 py-3 text-body-sm font-bold text-white hover:bg-brand-700"
          type="submit"
        >
          Сохранить курс
        </button>
      </form>
    </Modal>
  );
}

function GithubNotice({ onClose }: { onClose: () => void }) {
  return (
    <Modal title="GitHub-интеграция" onClose={onClose}>
      <div className="mt-5 rounded-lg bg-brand-50 p-4">
        <p className="text-body-sm font-semibold text-brand-800">
          Функция готовится к подключению
        </p>
        <p className="mt-2 text-body-xs leading-relaxed text-brand-700">
          Сейчас данные курса и студентов хранятся локально. Здесь появится
          выбор организации, репозитория-шаблона и синхронизация профилей.
        </p>
      </div>
      <button
        className="mt-5 w-full rounded-md border border-(--color-border) px-4 py-3 text-body-sm font-bold text-ink-700 hover:border-brand-300"
        onClick={onClose}
      >
        Понятно
      </button>
    </Modal>
  );
}
