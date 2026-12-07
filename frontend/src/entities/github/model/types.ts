export type GitHubStatus = {
  enabled: boolean;
  org?: string;
  templateRepo?: string;
};

export type MemberAccessState =
  | "not_linked"
  | "linked"
  | "not_invited"
  | "unknown"
  | "pending"
  | "accepted";

export type MemberGitHub = {
  userId: string;
  name: string;
  githubLogin: string;
  state: MemberAccessState;
  leader: boolean;
};

export type TeamGitHub = {
  teamId: string;
  enabled: boolean;
  repo: { name: string; url: string } | null;
  members: MemberGitHub[];
  canCreate: boolean;
};

export type TeamReadme = {
  hasRepo: boolean;
  exists: boolean;
  name?: string;
  content?: string;
  truncated?: boolean;
};

export const accessStateLabels: Record<
  MemberAccessState,
  { label: string; className: string }
> = {
  not_linked: { label: "GitHub не привязан", className: "bg-amber-50 text-amber-800" },
  linked: { label: "GitHub привязан", className: "bg-ink-50 text-ink-600" },
  not_invited: { label: "Не приглашён", className: "bg-amber-50 text-amber-800" },
  unknown: { label: "Статус неизвестен", className: "bg-ink-50 text-ink-500" },
  pending: { label: "Ждёт принятия приглашения", className: "bg-amber-50 text-amber-800" },
  accepted: { label: "Есть доступ", className: "bg-success-50 text-success-700" },
};
