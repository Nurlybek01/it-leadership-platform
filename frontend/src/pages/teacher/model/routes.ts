import type { IconName } from "../../../shared/ui/Icon";

export const teacherPages = [
  { id: "course", label: "Курс", path: "/dashboard", icon: "spark" },
  { id: "modules", label: "Модули", path: "/dashboard/modules", icon: "book" },
  { id: "tasks", label: "Проекты", path: "/dashboard/tasks", icon: "clipboard" },
  { id: "submissions", label: "Проверка", path: "/dashboard/submissions", icon: "check" },
  { id: "students", label: "Студенты", path: "/dashboard/students", icon: "user" },
  { id: "journal", label: "Журнал", path: "/dashboard/journal", icon: "journal" },
  { id: "groups", label: "Учебные группы", path: "/dashboard/groups", icon: "users" },
  { id: "teams", label: "Команды", path: "/dashboard/teams", icon: "target" },
  { id: "bonusRequests", label: "Заявки бонусов", path: "/dashboard/bonus-requests", icon: "clipboard" },
  { id: "chat", label: "Чат", path: "/dashboard/chat", icon: "chat" },
] as const satisfies readonly {
  id: string;
  label: string;
  path: string;
  icon: IconName;
}[];

export const journalPath = "/dashboard/journal";
export const teacherProfilePath = "/dashboard/profile";

export type TeacherPage = (typeof teacherPages)[number]["id"] | "profile";

export function getTeacherPage(pathname: string): TeacherPage {
  const normalized = pathname.length > 1 ? pathname.replace(/\/$/, "") : pathname;
  if (normalized === teacherProfilePath) return "profile";
  if (normalized.startsWith(journalPath + "/")) return "journal";
  return teacherPages.find((page) => page.path === normalized)?.id ?? "course";
}
