import { Suspense, lazy, useEffect } from "react";
import { useAuth } from "../../../features/auth/model/useAuth";
import { navigate } from "../../../shared/lib/router";
import { Icon } from "../../../shared/ui/Icon";
import { AchievementsPage } from "../../student/achievements/ui/AchievementsPage";
import { BonusShopPage } from "../../student/bonuses/ui/BonusShopPage";
import { StudentHomePage } from "../../student/home/ui/StudentHomePage";
import { KanbanPage } from "../../student/kanban/ui/KanbanPage";
import { ProfilePage } from "../../student/profile/ui/ProfilePage";
import { TeamPage } from "../../student/team/ui/TeamPage";
import { ChatPanel } from "../../../widgets/chat/ui/ChatPanel";
import { getStudentPage, profilePath } from "../../student/model/routes";
import { StudentSidebar } from "../../../widgets/student-dashboard/ui/StudentSidebar";
import { TeacherOverview } from "../../../widgets/teacher-dashboard/ui/TeacherOverview";
import { TeacherSidebar } from "../../../widgets/teacher-dashboard/ui/TeacherSidebar";
import { TeacherNotifications } from "../../../widgets/notifications/ui/TeacherNotifications";
import { useChatUnreadCounts } from "../../../widgets/chat/ui/useChatUnreadCounts";
import { CoursePage } from "../../teacher/course/ui/CoursePage";
import { ModulesPage as TeacherModulesPage } from "../../teacher/modules/ui/ModulesPage";
import { StudentsPage } from "../../teacher/students/ui/StudentsPage";
import { GroupsPage } from "../../teacher/groups/ui/GroupsPage";
import { TeamsPage } from "../../teacher/teams/ui/TeamsPage";
import { ChatPage as TeacherChatPage } from "../../teacher/chat/ui/ChatPage";
import { JournalPage as TeacherJournalPage } from "../../teacher/journal/ui/JournalPage";
import { BonusRequestsPage } from "../../teacher/bonus-requests/ui/BonusRequestsPage";
import { JournalPage as StudentJournalPage } from "../../student/journal/ui/JournalPage";
import { TasksPage } from "../../teacher/tasks/ui/TasksPage";
import { getTeacherPage } from "../../teacher/model/routes";
import { SubmissionsPage } from "../../teacher/submissions/ui/SubmissionsPage";
import { TeacherProfilePage } from "../../teacher/profile/ui/TeacherProfilePage";

const ProjectsPage = lazy(() =>
  import("../../student/projects/ui/ProjectsPage").then((module) => ({
    default: module.ProjectsPage,
  })),
);

const ModulesPage = lazy(() =>
  import("../../student/modules/ui/ModulesPage").then((module) => ({
    default: module.ModulesPage,
  })),
);

export function DashboardPage({ path }: { path: string }) {
  const auth = useAuth();
  const studentPage = getStudentPage(path);
  const teacherPage = getTeacherPage(path);
  const { unreadCounts, unreadError, refreshUnreadCounts } =
    useChatUnreadCounts(auth.user?.id);
  const totalUnreadCount = Object.values(unreadCounts).reduce(
    (total, count) => total + count,
    0,
  );

  useEffect(() => {
    if (auth.isReady && !auth.user) navigate("/");
  }, [auth.isReady, auth.user]);

  if (!auth.isReady || !auth.user) return null;

  // у преподавателя и студента один адрес профиля, различается только содержимое
  const profileActive =
    auth.user.role === "teacher" ? teacherPage === "profile" : studentPage === "profile";

  return (
    <main className="min-h-screen bg-(--color-bg) text-(--color-text)">
      <header className="border-b border-(--color-border) bg-white">
        <div className="flex items-center justify-between px-3 py-4 sm:px-5 lg:px-7">
          <a className="flex items-center gap-2.5" href="/dashboard">
            <span className="flex size-9 items-center justify-center rounded-md bg-brand-600 text-white shadow-glow">
              <Icon name="spark" className="size-5" />
            </span>
            <span className="font-display text-heading-sm font-bold tracking-tight text-ink-900">
              Lead<span className="text-brand-600">craft</span>
            </span>
          </a>
          <div className="flex items-center gap-3">
            <a
              aria-current={profileActive ? "page" : undefined}
              className={`block min-w-0 max-w-40 truncate rounded-md px-3 py-1.5 text-right transition-colors hover:bg-brand-50 sm:max-w-none ${profileActive ? "bg-brand-50" : ""}`}
              href={profilePath}
              title="Открыть профиль"
              onClick={(event) => {
                if (
                  event.button !== 0 ||
                  event.metaKey ||
                  event.ctrlKey ||
                  event.shiftKey ||
                  event.altKey
                )
                  return;
                event.preventDefault();
                navigate(profilePath);
              }}
            >
              <p className="text-body-xs font-bold text-ink-800">
                {auth.user.name}
              </p>
              <p className="text-[10px] text-brand-600 underline-offset-2 hover:underline">
                {auth.user.email}
              </p>
            </a>
            <button
              className="rounded-md border border-(--color-border) bg-white px-4 py-2.5 text-body-sm font-semibold text-ink-800 transition-all hover:border-brand-300 hover:text-brand-600"
              onClick={auth.logout}
            >
              Выйти
            </button>
          </div>
        </div>
      </header>

      <div className="w-full px-3 py-6 sm:px-5 sm:py-8 lg:px-7 lg:py-10">
        {unreadError && (
          <p
            className="mb-4 rounded-lg bg-red-50 p-3 text-body-sm text-red-700"
            role="alert"
          >
            {unreadError}
          </p>
        )}
        <div className="grid items-stretch gap-5 lg:grid-cols-[15rem_minmax(0,1fr)] lg:gap-7">
          {auth.user.role === "teacher" ? (
            <>
              <TeacherSidebar
                activePage={teacherPage}
                unreadCount={totalUnreadCount}
              />
              <div className="min-w-0">
                {teacherPage === "course" && (
                  <>
                    <TeacherOverview name={auth.user.name} />
                    <CoursePage />
                  </>
                )}
                {teacherPage === "profile" && (
                  <TeacherProfilePage user={auth.user} onSaved={auth.setUser} />
                )}
                {teacherPage === "modules" && <TeacherModulesPage />}
                {teacherPage === "tasks" && <TasksPage />}
                {teacherPage === "submissions" && <SubmissionsPage />}
                {teacherPage === "students" && <StudentsPage />}
                {teacherPage === "journal" && <TeacherJournalPage path={path} />}
                {teacherPage === "groups" && <GroupsPage />}
                {teacherPage === "teams" && <TeamsPage />}
                {teacherPage === "bonusRequests" && <BonusRequestsPage />}
                {teacherPage === "chat" && (
                  <TeacherChatPage
                    user={auth.user}
                    unreadCounts={unreadCounts}
                    onMessagesRead={refreshUnreadCounts}
                  />
                )}
              </div>
            </>
          ) : (
            <>
              <StudentSidebar
                activePage={studentPage}
                unreadCount={totalUnreadCount}
              />
              <div className="min-w-0">
                {studentPage === "home" && <StudentHomePage user={auth.user} />}
                {studentPage === "modules" && (
                  <Suspense
                    fallback={
                      <p className="text-body-sm text-ink-500" role="status">
                        Загружаем модули…
                      </p>
                    }
                  >
                    <ModulesPage path={path} />
                  </Suspense>
                )}
                {studentPage === "projects" && (
                  <Suspense
                    fallback={
                      <p className="text-body-sm text-ink-500" role="status">
                        Загружаем проекты…
                      </p>
                    }
                  >
                    <ProjectsPage />
                  </Suspense>
                )}
                {studentPage === "kanban" && <KanbanPage user={auth.user} />}
                {studentPage === "journal" && <StudentJournalPage />}
                {studentPage === "bonuses" && <BonusShopPage />}
                {studentPage === "team" && <TeamPage user={auth.user} />}
                {studentPage === "chat" && (
                  <ChatPanel
                    user={auth.user}
                    unreadCounts={unreadCounts}
                    onMessagesRead={refreshUnreadCounts}
                  />
                )}
                {studentPage === "achievements" && <AchievementsPage />}
                {studentPage === "profile" && (
                  <ProfilePage user={auth.user} onSaved={auth.setUser} />
                )}
              </div>
            </>
          )}
        </div>
      </div>
      {auth.user.role === "teacher" && <TeacherNotifications key={auth.user.id} />}
    </main>
  );
}
