import { navigate } from "../../../shared/lib/router";
import {
  teacherPages,
  type TeacherPage,
} from "../../../pages/teacher/model/routes";
import { UnreadBadge } from "../../chat/ui/UnreadBadge";

export function TeacherTabs({
  activePage,
  unreadCount,
}: {
  activePage: TeacherPage;
  unreadCount: number;
}) {
  return (
    <nav
      className="mt-8 flex gap-1 overflow-x-auto border-b border-(--color-border)"
      aria-label="Разделы курса"
    >
      {teacherPages.map((item) => {
        const isActive = item.id === activePage;
        return (
          <a
            aria-current={isActive ? "page" : undefined}
            aria-label={
              item.id === "chat" && unreadCount > 0
                ? `${item.label}, ${unreadCount} непрочитанных сообщений`
                : item.label
            }
            className={`whitespace-nowrap border-b-2 px-4 py-3 text-body-sm font-bold transition-colors ${isActive ? "border-brand-600 text-brand-600" : "border-transparent text-ink-500 hover:text-ink-800"}`}
            href={item.path}
            key={item.id}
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
              navigate(item.path);
            }}
          >
            {item.label}
            {item.id === "chat" && (
              <span className="ml-2 inline-flex align-middle">
                <UnreadBadge count={unreadCount} />
              </span>
            )}
          </a>
        );
      })}
    </nav>
  );
}
