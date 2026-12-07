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

export type ContributionStat = {
  userId?: string;
  commits: number;
  percent: number;
  additions: number;
  deletions: number;
  lastCommitAt?: string;
};

export type TeamContribution = {
  teamId: string;
  total: number;
  members: ContributionStat[];
  unlinked: ContributionStat | null;
};

export type CommitItem = {
  sha: string;
  message: string;
  authorName: string;
  authorLogin: string;
  studentId?: string;
  branch: string;
  additions: number;
  deletions: number;
  files: { path: string; status: "added" | "modified" | "removed" }[];
  hasDetails: boolean;
  url: string;
  committedAt: string;
};

export type CommitList = { total: number; commits: CommitItem[] };

/** Фильтр списка коммитов: "" — все, "unlinked" — непривязанные, иначе id студента. */
export const UNLINKED_FILTER = "unlinked";

export function pluralCommits(n: number): string {
  const mod100 = n % 100;
  const mod10 = n % 10;
  if (mod100 >= 11 && mod100 <= 14) return `${n} коммитов`;
  if (mod10 === 1) return `${n} коммит`;
  if (mod10 >= 2 && mod10 <= 4) return `${n} коммита`;
  return `${n} коммитов`;
}

export function relativeTime(iso: string, now = Date.now()): string {
  const seconds = Math.round((new Date(iso).getTime() - now) / 1000);
  const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ["day", 86400],
    ["hour", 3600],
    ["minute", 60],
  ];
  const formatter = new Intl.RelativeTimeFormat("ru", { numeric: "auto" });
  for (const [unit, size] of units) {
    if (Math.abs(seconds) >= size) return formatter.format(Math.round(seconds / size), unit);
  }
  return "только что";
}
