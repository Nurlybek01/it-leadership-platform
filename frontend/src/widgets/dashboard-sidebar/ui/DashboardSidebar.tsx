import { navigate } from "../../../shared/lib/router";
import { Icon, type IconName } from "../../../shared/ui/Icon";
import { UnreadBadge } from "../../chat/ui/UnreadBadge";

export type SidebarItem = {
  id: string;
  label: string;
  path: string;
  icon: IconName;
};

export function DashboardSidebar<Id extends string>({
  title,
  navLabel,
  items,
  activePage,
  unreadCount,
}: {
  title: string;
  navLabel: string;
  items: readonly (SidebarItem & { id: Id })[];
  activePage: string;
  unreadCount: number;
}) {
  return (
    <aside className="min-w-0 rounded-xl border border-(--color-border) bg-white p-3 shadow-(--shadow-card) lg:sticky lg:top-5 lg:min-h-[calc(100vh-7rem)] lg:self-stretch">
      <p className="px-3 py-2 text-label font-bold uppercase tracking-wider text-ink-400">
        {title}
      </p>
      <nav
        aria-label={navLabel}
        className="mt-1 flex gap-1 overflow-x-auto lg:flex-col lg:overflow-visible"
      >
        {items.map((item) => {
          const isActive = item.id === activePage;
          return (
            <a
              aria-current={isActive ? "page" : undefined}
              aria-label={
                item.id === "chat" && unreadCount > 0
                  ? `${item.label}, ${unreadCount} непрочитанных сообщений`
                  : item.label
              }
              className={`flex shrink-0 items-center gap-3 rounded-lg px-3 py-2.5 text-body-sm font-semibold ${isActive ? "bg-brand-50 text-brand-700" : "text-ink-600 hover:bg-ink-50 hover:text-ink-900"}`}
              href={item.path}
              key={item.id}
              title={item.label}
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
              <span className="flex size-8 shrink-0 items-center justify-center">
                <Icon
                  name={item.icon}
                  className={`size-4 ${isActive ? "text-brand-600" : "text-ink-400"}`}
                />
              </span>
              <span className="whitespace-nowrap">{item.label}</span>
              {item.id === "chat" && <UnreadBadge count={unreadCount} />}
            </a>
          );
        })}
      </nav>
    </aside>
  );
}
