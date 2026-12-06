export const MIN_SCORE = 0
export const MAX_SCORE = 100

export type JournalColumn = { id: string; title: string; position: number }
export type JournalGrade = { columnId: string; studentId: string; score: number }
export type Journal = { columns: JournalColumn[]; grades: JournalGrade[] }

// Строка личного журнала студента; score === null, пока оценки нет.
export type MyGrade = { columnId: string; title: string; score: number | null }

// Средний балл по выставленным оценкам; null, если оценок ещё нет.
export function averageScore(scores: readonly number[]): number | null {
  if (scores.length === 0) return null
  return scores.reduce((sum, score) => sum + score, 0) / scores.length
}

export function formatAverage(value: number | null): string {
  return value === null ? '—' : value.toLocaleString('ru-RU', { maximumFractionDigits: 1 })
}
