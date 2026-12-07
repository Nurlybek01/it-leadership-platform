import type { IconName } from "../../../shared/ui/Icon";

export const studentPages = [
  { id: "home", label: "Главная", path: "/dashboard", icon: "spark" },
  { id: "modules", label: "Модули", path: "/dashboard/modules", icon: "board" },
  {
    id: "projects",
    label: "Проекты",
    path: "/dashboard/projects",
    icon: "target",
  },
  { id: "kanban", label: "Kanban", path: "/dashboard/kanban", icon: "board" },
  { id: "journal", label: "Журнал", path: "/dashboard/journal", icon: "journal" },
  { id: "team", label: "Команда", path: "/dashboard/team", icon: "users" },
  { id: "bonuses", label: "Бонусы", path: "/dashboard/bonuses", icon: "star" },
  { id: "chat", label: "Чат", path: "/dashboard/chat", icon: "chat" },
  {
    id: "achievements",
    label: "Достижения",
    path: "/dashboard/achievements",
    icon: "check",
  },
] as const satisfies readonly {
  id: string;
  label: string;
  path: string;
  icon: IconName;
}[];

export const profilePath = "/dashboard/profile";

export type StudentPage =
  | (typeof studentPages)[number]["id"]
  | "profile";

export function getStudentPage(pathname: string): StudentPage {
  if (pathname === profilePath) return "profile";
  const exactPage = studentPages.find((page) => page.path === pathname)?.id;
  if (exactPage) return exactPage;
  return pathname.startsWith("/dashboard/modules/") ? "modules" : "home";
}
