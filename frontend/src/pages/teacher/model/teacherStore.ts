import { useSyncExternalStore } from "react";

export type Course = {
  title: string;
  description: string;
  githubTarget: string;
};

export type Task = {
  title: string;
  type: "Лабораторная" | "Задание";
  module: string;
  repository: string;
  dueDate: string;
  status: "Опубликовано" | "Черновик";
};

export type Student = {
  name: string;
  email: string;
  progress: number;
  github: string | null;
};

const initialCourse: Course = {
  title: "Лидерство в IT",
  description:
    "Практический курс о развитии лидерских навыков, управлении командами и достижении результата в IT.",
  githubTarget: "",
};

const initialTasks: Task[] = [
  {
    title: "Разбор сложного разговора",
    type: "Задание",
    module: "Коммуникация",
    repository: "leadership-course-template",
    dueDate: "Сегодня",
    status: "Опубликовано",
  },
  {
    title: "Карта ролей команды",
    type: "Лабораторная",
    module: "Команды и результат",
    repository: "",
    dueDate: "25 мая",
    status: "Опубликовано",
  },
  {
    title: "Личный план развития",
    type: "Лабораторная",
    module: "Осознанное лидерство",
    repository: "",
    dueDate: "Черновик",
    status: "Черновик",
  },
];

export const students: Student[] = [
  {
    name: "Айдана Сапарова",
    email: "aidana.saparova@student.tou.edu.kz",
    progress: 92,
    github: "aidana-s",
  },
  {
    name: "Марат Нурланов",
    email: "marat.nurlanov@student.tou.edu.kz",
    progress: 81,
    github: "marat-n",
  },
  {
    name: "Алина Ким",
    email: "alina.kim@student.tou.edu.kz",
    progress: 68,
    github: null,
  },
  {
    name: "Данияр Ахметов",
    email: "daniyar.akhmetov@student.tou.edu.kz",
    progress: 54,
    github: "daniyar-a",
  },
  {
    name: "София Ермекова",
    email: "sofia.ermekova@student.tou.edu.kz",
    progress: 41,
    github: null,
  },
];

// Моковые данные курса. Живут на уровне модуля, чтобы переживать переходы между
// страницами кабинета; позже заменятся ответами API.
type State = { course: Course; tasks: Task[]; taskFormOpen: boolean };

let state: State = {
  course: initialCourse,
  tasks: initialTasks,
  taskFormOpen: false,
};
const listeners = new Set<() => void>();

function update(patch: Partial<State>) {
  state = { ...state, ...patch };
  listeners.forEach((listener) => listener());
}

export const teacherActions = {
  saveCourse: (course: Course) => update({ course }),
  addTask: (task: Omit<Task, "status">) =>
    update({
      tasks: [{ ...task, status: "Опубликовано" }, ...state.tasks],
      taskFormOpen: false,
    }),
  openTaskForm: () => update({ taskFormOpen: true }),
  closeTaskForm: () => update({ taskFormOpen: false }),
};

export function useTeacherState() {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    () => state,
  );
}
