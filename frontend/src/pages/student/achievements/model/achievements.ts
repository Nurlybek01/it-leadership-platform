import type { IconName } from '../../../../shared/ui/Icon'

// Моковые данные. Позже заменятся ответом API.
export const mockStats = {
  loginStreakDays: 12,
  perfectTasks: 7,
  onTimeTasks: 9,
}

export type Tone = 'brand' | 'bronze' | 'silver' | 'gold' | 'diamond'

export type Achievement = {
  id: string
  title: string
  description: string
  icon: IconName
  tone: Tone
  xp: number
  current: number
  target: number
}

const streakTiers: { days: number; xp: number; tone: Tone }[] = [
  { days: 1, xp: 10, tone: 'brand' },
  { days: 3, xp: 30, tone: 'brand' },
  { days: 7, xp: 70, tone: 'bronze' },
  { days: 15, xp: 150, tone: 'silver' },
  { days: 30, xp: 300, tone: 'gold' },
  { days: 50, xp: 500, tone: 'gold' },
  { days: 100, xp: 1000, tone: 'diamond' },
]

function dayWord(n: number) {
  if (n % 10 === 1 && n % 100 !== 11) return 'день'
  if ([2, 3, 4].includes(n % 10) && ![12, 13, 14].includes(n % 100)) return 'дня'
  return 'дней'
}

export const streakAchievements: Achievement[] = streakTiers.map(({ days, xp, tone }) => ({
  id: `streak-${days}`,
  title: days === 1 ? 'Первый вход' : `${days} ${dayWord(days)} подряд`,
  description: days === 1 ? 'Зайдите на платформу' : `Заходите на платформу ${days} ${dayWord(days)} подряд`,
  icon: 'flame',
  tone,
  xp,
  current: Math.min(mockStats.loginStreakDays, days),
  target: days,
}))

const perfectTiers: { count: number; xp: number; tone: Tone }[] = [
  { count: 1, xp: 50, tone: 'brand' },
  { count: 5, xp: 150, tone: 'bronze' },
  { count: 10, xp: 300, tone: 'silver' },
  { count: 25, xp: 750, tone: 'gold' },
]

export const perfectAchievements: Achievement[] = perfectTiers.map(({ count, xp, tone }) => ({
  id: `perfect-${count}`,
  title: count === 1 ? 'Без единой ошибки' : `Отличник × ${count}`,
  description: count === 1 ? 'Закройте задание на 100%' : `Закройте ${count} заданий на 100%`,
  icon: 'star',
  tone,
  xp,
  current: Math.min(mockStats.perfectTasks, count),
  target: count,
}))

// Одна ачивка с уровнями: цвет иконки растёт вместе с количеством сданных вовремя задач.
export const onTimeLevels: { name: string; target: number; xp: number; tone: Tone }[] = [
  { name: 'Бронза', target: 3, xp: 60, tone: 'bronze' },
  { name: 'Серебро', target: 10, xp: 150, tone: 'silver' },
  { name: 'Золото', target: 25, xp: 350, tone: 'gold' },
  { name: 'Алмаз', target: 50, xp: 700, tone: 'diamond' },
]

export type EarnedAchievement = { id: string; title: string; icon: IconName; tone: Tone; xp: number }

// Все полученные достижения (пока на моковой статистике).
export function getEarnedAchievements(): EarnedAchievement[] {
  const simple = [...streakAchievements, ...perfectAchievements]
    .filter((item) => item.current >= item.target)
    .map(({ id, title, icon, tone, xp }) => ({ id, title, icon, tone, xp }))
  const onTime = onTimeLevels
    .filter((level) => mockStats.onTimeTasks >= level.target)
    .map((level) => ({
      id: `on-time-${level.target}`,
      title: `Всегда в срок — ${level.name}`,
      icon: 'clock' as const,
      tone: level.tone,
      xp: level.xp,
    }))
  return [...simple, ...onTime]
}

// Уровень N начинается с 100·(N−1)² XP: 0, 100, 400, 900, 1600…
export function getLevelInfo(xp: number) {
  const level = Math.floor(Math.sqrt(xp / 100)) + 1
  const start = 100 * (level - 1) ** 2
  const next = 100 * level ** 2
  return { level, xpInLevel: xp - start, xpForLevel: next - start, toNext: next - xp }
}
