import type { User } from "../../../../entities/user/model/types";
import { ChatPanel } from "../../../../widgets/chat/ui/ChatPanel";
import type { ChatUnreadCounts } from "../../../../widgets/chat/ui/useChatUnreadCounts";
import { useTeacherState } from "../../model/teacherStore";

export function ChatPage({
  user,
  unreadCounts,
  onMessagesRead,
}: {
  user: User;
  unreadCounts: ChatUnreadCounts;
  onMessagesRead: () => void;
}) {
  const { chatTeamId } = useTeacherState();
  return (
    <ChatPanel
      user={user}
      selectedTeamId={chatTeamId}
      unreadCounts={unreadCounts}
      onMessagesRead={onMessagesRead}
    />
  );
}
