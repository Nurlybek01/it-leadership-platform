import {
  teacherActions,
  useTeacherState,
  type Task,
} from "../../model/teacherStore";
import { TaskForm } from "./TaskForm";

export function TasksPage() {
  const { tasks, taskFormOpen } = useTeacherState();
  return (
    <>
      <TasksPanel tasks={tasks} onAdd={teacherActions.openTaskForm} />
      {taskFormOpen && (
        <TaskForm
          onClose={teacherActions.closeTaskForm}
          onSave={teacherActions.addTask}
        />
      )}
    </>
  );
}

function TasksPanel({ tasks, onAdd }: { tasks: Task[]; onAdd: () => void }) {
  return (
    <section className="mt-8 rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <p className="text-label font-bold uppercase text-brand-600">
            Учебные материалы
          </p>
          <h2 className="mt-2 text-heading-lg font-bold text-ink-950">
            Задания и лабораторные
          </h2>
        </div>
        <button
          className="rounded-md bg-brand-600 px-4 py-2.5 text-body-sm font-bold text-white hover:bg-brand-700"
          onClick={onAdd}
        >
          Добавить задание
        </button>
      </div>
      <div className="mt-6 divide-y divide-(--color-border)">
        {tasks.map((task) => (
          <div
            className="flex flex-col gap-3 py-4 first:pt-0 sm:flex-row sm:items-center sm:justify-between"
            key={`${task.title}-${task.module}`}
          >
            <div className="flex items-start gap-3">
              <span
                className={`mt-0.5 rounded-md px-2 py-1 text-[10px] font-bold ${task.type === "Лабораторная" ? "bg-accent-50 text-accent-700" : "bg-brand-50 text-brand-700"}`}
              >
                {task.type}
              </span>
              <div>
                <p className="text-body-sm font-bold text-ink-800">
                  {task.title}
                </p>
                <p className="mt-1 text-body-xs text-ink-500">
                  {task.module} · {task.dueDate}
                </p>
              </div>
            </div>
            <div className="text-left sm:text-right">
              <p className="text-body-xs font-semibold text-ink-600">
                {task.repository ? `Шаблон: ${task.repository}` : "Без шаблона"}
              </p>
              <span
                className={`mt-1 inline-block text-[10px] font-bold ${task.status === "Черновик" ? "text-warning-600" : "text-success-600"}`}
              >
                {task.status}
              </span>
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}
