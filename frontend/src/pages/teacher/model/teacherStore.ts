import { useEffect, useSyncExternalStore } from "react";
import { api } from "../../../shared/api/client";

export type Course = {
  title: string;
  description: string;
  githubTarget: string;
};

export type Student = {
  id: string;
  name: string;
  email: string;
  studyGroup: string;
  direction: string;
  groupId?: string;
  groupName?: string;
};

const initialCourse: Course = {
  title: "Лидерство в IT",
  description:
    "Практический курс о развитии лидерских навыков, управлении командами и достижении результата в IT.",
  githubTarget: "",
};

// Моковые данные курса. Живут на уровне модуля, чтобы переживать переходы между
// страницами кабинета; позже заменятся ответами API.
type State = {
  course: Course;
  taskFormOpen: boolean;
  tasksVersion: number; // растёт при изменении заданий, чтобы обзор перезапрашивал счётчик
  students: Student[];
  studentsError: string;
  studentsLoading: boolean; // true, пока список не загружен в первый раз
  chatTeamId: string | null;
};

let state: State = {
  course: initialCourse,
  taskFormOpen: false,
  tasksVersion: 0,
  students: [],
  studentsError: "",
  studentsLoading: true,
  chatTeamId: null,
};
const listeners = new Set<() => void>();

function update(patch: Partial<State>) {
  state = { ...state, ...patch };
  listeners.forEach((listener) => listener());
}

export const teacherActions = {
  saveCourse: (course: Course) => update({ course }),
  tasksChanged: () =>
    update({ tasksVersion: state.tasksVersion + 1, taskFormOpen: false }),
  openTaskForm: () => update({ taskFormOpen: true }),
  closeTaskForm: () => update({ taskFormOpen: false }),
  selectChatTeam: (chatTeamId: string | null) => update({ chatTeamId }),
  loadStudents,
};

let studentsRequest: Promise<void> | null = null;

// Список студентов общий для обзора и вкладок. Повторные вызовы не плодят запросы,
// а «Загрузка…» показывается только до первой успешной загрузки.
function loadStudents(): Promise<void> {
  studentsRequest ??= api<Student[]>("/api/students")
    .then((students) => update({ students, studentsError: "", studentsLoading: false }))
    .catch((error: unknown) =>
      update({
        studentsError: error instanceof Error ? error.message : "неизвестная ошибка",
        studentsLoading: false,
      }),
    )
    .finally(() => {
      studentsRequest = null;
    });
  return studentsRequest;
}

// Подгружает студентов при монтировании и возвращает актуальное состояние.
export function useTeacherStudents() {
  useEffect(() => {
    void loadStudents();
  }, []);
  const { students, studentsError, studentsLoading } = useTeacherState();
  return { students, studentsError, studentsLoading, refresh: loadStudents };
}

export function useTeacherState() {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    () => state,
  );
}
