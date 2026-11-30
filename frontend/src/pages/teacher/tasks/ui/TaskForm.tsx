import { useState } from "react";
import { Modal } from "../../../../shared/ui/Modal";
import type { Task } from "../../model/teacherStore";

export function TaskForm({
  onClose,
  onSave,
}: {
  onClose: () => void;
  onSave: (task: Omit<Task, "status">) => void;
}) {
  const [form, setForm] = useState({
    title: "",
    type: "Задание" as Task["type"],
    module: "Коммуникация",
    repository: "",
    dueDate: "",
  });
  return (
    <Modal title="Новое задание" onClose={onClose}>
      <form
        className="mt-6 space-y-4"
        onSubmit={(event) => {
          event.preventDefault();
          onSave({ ...form, dueDate: form.dueDate || "Без срока" });
        }}
      >
        <label className="block text-body-sm font-semibold text-ink-700">
          Название
          <input
            className="mt-2 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500"
            value={form.title}
            onChange={(event) =>
              setForm({ ...form, title: event.target.value })
            }
            placeholder="Например, Ретроспектива команды"
            required
          />
        </label>
        <div className="grid gap-4 sm:grid-cols-2">
          <label className="block text-body-sm font-semibold text-ink-700">
            Тип
            <select
              className="mt-2 w-full rounded-md border border-(--color-border) bg-white px-3 py-2.5 text-body-sm"
              value={form.type}
              onChange={(event) =>
                setForm({ ...form, type: event.target.value as Task["type"] })
              }
            >
              <option>Задание</option>
              <option>Лабораторная</option>
            </select>
          </label>
          <label className="block text-body-sm font-semibold text-ink-700">
            Модуль
            <select
              className="mt-2 w-full rounded-md border border-(--color-border) bg-white px-3 py-2.5 text-body-sm"
              value={form.module}
              onChange={(event) =>
                setForm({ ...form, module: event.target.value })
              }
            >
              <option>Осознанное лидерство</option>
              <option>Коммуникация</option>
              <option>Команды и результат</option>
            </select>
          </label>
        </div>
        <label className="block text-body-sm font-semibold text-ink-700">
          Срок сдачи
          <input
            className="mt-2 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500"
            type="date"
            value={form.dueDate}
            onChange={(event) =>
              setForm({ ...form, dueDate: event.target.value })
            }
          />
        </label>
        <label className="block text-body-sm font-semibold text-ink-700">
          Репозиторий-шаблон{" "}
          <span className="font-normal text-ink-400">(необязательно)</span>
          <input
            className="mt-2 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500"
            value={form.repository}
            onChange={(event) =>
              setForm({ ...form, repository: event.target.value })
            }
            placeholder="GitHub будет подключен позже"
          />
        </label>
        <button
          className="w-full rounded-md bg-brand-600 px-4 py-3 text-body-sm font-bold text-white hover:bg-brand-700"
          type="submit"
        >
          Добавить в курс
        </button>
      </form>
    </Modal>
  );
}
