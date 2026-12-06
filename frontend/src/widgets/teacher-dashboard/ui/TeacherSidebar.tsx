import {
  teacherPages,
  type TeacherPage,
} from "../../../pages/teacher/model/routes";
import { DashboardSidebar } from "../../dashboard-sidebar/ui/DashboardSidebar";

export function TeacherSidebar({
  activePage,
  unreadCount,
}: {
  activePage: TeacherPage;
  unreadCount: number;
}) {
  return (
    <DashboardSidebar
      title="Меню преподавателя"
      navLabel="Навигация преподавателя"
      items={teacherPages}
      activePage={activePage}
      unreadCount={unreadCount}
    />
  );
}
