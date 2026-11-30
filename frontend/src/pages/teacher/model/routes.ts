export const teacherPages = [
  { id: "course", label: "Курс", path: "/dashboard" },
  { id: "modules", label: "Модули", path: "/dashboard/modules" },
  { id: "kanban", label: "Kanban", path: "/dashboard/kanban" },
  { id: "tasks", label: "Задания и лабораторные", path: "/dashboard/tasks" },
  { id: "students", label: "Студенты", path: "/dashboard/students" },
  { id: "groups", label: "Учебные группы", path: "/dashboard/groups" },
  { id: "teams", label: "Команды", path: "/dashboard/teams" },
  { id: "chat", label: "Чат", path: "/dashboard/chat" },
] as const satisfies readonly { id: string; label: string; path: string }[];

export type TeacherPage = (typeof teacherPages)[number]["id"];

export function getTeacherPage(pathname: string): TeacherPage {
  const normalized = pathname.length > 1 ? pathname.replace(/\/$/, "") : pathname;
  return teacherPages.find((page) => page.path === normalized)?.id ?? "course";
}
