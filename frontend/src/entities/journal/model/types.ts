export const MIN_SCORE = 0
export const MAX_SCORE = 100

// Ячейка журнала: w1…w15 (недели), rk1/rk2 (рубежные контроли), exam (экзамен).
export type ScoreMap = ReadonlyMap<string, number>

export type JournalGroup = { id: string; name: string; studentCount: number }
export type JournalStudent = { id: string; name: string; email: string }
export type JournalScore = { studentId: string; slot: string; score: number }
export type GroupJournal = { group: JournalGroup; students: JournalStudent[]; scores: JournalScore[] }
export type MyScore = { slot: string; score: number }

// Веса расчёта: рейтинг = недели 60% + РК 40%; итоговая = рейтинг 1 · 30% + рейтинг 2 · 30% + экзамен · 40%.
const WEEKS_WEIGHT = 0.6
const RK_WEIGHT = 0.4
const RATING_WEIGHT = 0.3
const EXAM_WEIGHT = 0.4

const range = (from: number, to: number) => Array.from({ length: to - from + 1 }, (_, i) => from + i)
export const FIRST_RATING_WEEKS = range(1, 8)
export const SECOND_RATING_WEEKS = range(9, 15)

export type ColumnGroup = 'rating1' | 'rating2' | 'exam' | 'final'

export type JournalColumn = {
  id: string
  header: string // короткая подпись в шапке таблицы
  label: string // полная подпись (личный журнал студента)
  group: ColumnGroup
  slot?: string // у вводимых колонок
  control?: boolean // рубежный контроль: подсвечивается в таблицах
  compute?: (scores: ScoreMap) => number | null // у расчётных колонок
}

// Среднее по неделям считается по выставленным оценкам; рейтинг появляется,
// когда есть хотя бы одна недельная оценка и РК.
function rating(scores: ScoreMap, weeks: number[], rkSlot: string): number | null {
  const weekScores = weeks.flatMap((week) => {
    const score = scores.get(`w${week}`)
    return score === undefined ? [] : [score]
  })
  const rk = scores.get(rkSlot)
  if (weekScores.length === 0 || rk === undefined) return null
  const weeksAverage = weekScores.reduce((sum, score) => sum + score, 0) / weekScores.length
  return WEEKS_WEIGHT * weeksAverage + RK_WEIGHT * rk
}

export const rating1 = (scores: ScoreMap) => rating(scores, FIRST_RATING_WEEKS, 'rk1')
export const rating2 = (scores: ScoreMap) => rating(scores, SECOND_RATING_WEEKS, 'rk2')

// Итоговая оценка есть, только когда готовы оба рейтинга и выставлен экзамен.
export function finalScore(scores: ScoreMap): number | null {
  const first = rating1(scores)
  const second = rating2(scores)
  const exam = scores.get('exam')
  if (first === null || second === null || exam === undefined) return null
  return RATING_WEIGHT * first + RATING_WEIGHT * second + EXAM_WEIGHT * exam
}

const weekColumn = (week: number, group: ColumnGroup): JournalColumn => ({
  id: `w${week}`,
  header: `Н${week}`,
  label: `Неделя ${week}`,
  group,
  slot: `w${week}`,
})

// Порядок колонок журнала: 8 недель, РК1, средняя за 1 рейтинг, 7 недель, РК2,
// средняя за 2 рейтинг, экзамен, итоговая.
export const journalColumns: readonly JournalColumn[] = [
  ...FIRST_RATING_WEEKS.map((week) => weekColumn(week, 'rating1')),
  { id: 'rk1', header: 'РК1', label: 'Рубежный контроль 1', group: 'rating1', slot: 'rk1', control: true },
  { id: 'rating1', header: 'Средняя за 1 рейтинг', label: 'Средняя за 1 рейтинг', group: 'rating1', compute: rating1 },
  ...SECOND_RATING_WEEKS.map((week) => weekColumn(week, 'rating2')),
  { id: 'rk2', header: 'РК2', label: 'Рубежный контроль 2', group: 'rating2', slot: 'rk2', control: true },
  { id: 'rating2', header: 'Средняя за 2 рейтинг', label: 'Средняя за 2 рейтинг', group: 'rating2', compute: rating2 },
  { id: 'exam', header: 'Экзамен', label: 'Рейтинг экзамена', group: 'exam', slot: 'exam' },
  { id: 'final', header: 'Итоговая', label: 'Итоговая оценка', group: 'final', compute: finalScore },
]

export function toScoreMap(entries: readonly { slot: string; score: number }[]): ScoreMap {
  return new Map(entries.map((entry) => [entry.slot, entry.score]))
}

export function formatScore(value: number | null | undefined): string {
  return value === null || value === undefined
    ? '—'
    : value.toLocaleString('ru-RU', { maximumFractionDigits: 1 })
}
