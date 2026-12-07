import { badgeGroups, type BadgeDef } from "./badgeCatalog";

export type Badge = BadgeDef & { colorOuter: string; colorInner: string };

// Плоский список всех достижений с итоговыми цветами (бейдж или его группа).
export const allBadges: Badge[] = badgeGroups.flatMap((group) =>
  group.badges.map((badge) => ({
    ...badge,
    colorOuter: (badge.colors ?? group).colorOuter,
    colorInner: (badge.colors ?? group).colorInner,
  })),
);

export const getEarnedBadges = (earnedIds: ReadonlySet<string>) =>
  allBadges.filter((badge) => earnedIds.has(badge.id));

export const getTotalXp = (earnedIds: ReadonlySet<string>) =>
  getEarnedBadges(earnedIds).reduce((sum, badge) => sum + badge.xp, 0);

// Уровень N начинается с 100·(N−1)² XP: 0, 100, 400, 900, 1600…
export function getLevelInfo(xp: number) {
  const level = Math.floor(Math.sqrt(xp / 100)) + 1;
  const start = 100 * (level - 1) ** 2;
  const next = 100 * level ** 2;
  return { level, xpInLevel: xp - start, xpForLevel: next - start, toNext: next - xp };
}
