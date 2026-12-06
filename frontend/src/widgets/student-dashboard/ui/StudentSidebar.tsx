import {
  studentPages,
  type StudentPage,
} from "../../../pages/student/model/routes";
import { DashboardSidebar } from "../../dashboard-sidebar/ui/DashboardSidebar";

export function StudentSidebar({
  activePage,
  unreadCount,
}: {
  activePage: StudentPage;
  unreadCount: number;
}) {
  return (
    <DashboardSidebar
      title="Меню студента"
      navLabel="Навигация студента"
      items={studentPages}
      activePage={activePage}
      unreadCount={unreadCount}
    />
  );
}
