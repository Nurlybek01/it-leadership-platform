import type { User } from "../../../../entities/user/model/types";
import { ChatPanel } from "../../../../widgets/chat/ui/ChatPanel";
import { useTeacherState } from "../../model/teacherStore";

export function ChatPage({ user }: { user: User }) {
  const { chatTeamId } = useTeacherState();
  return <ChatPanel user={user} selectedTeamId={chatTeamId} />;
}
