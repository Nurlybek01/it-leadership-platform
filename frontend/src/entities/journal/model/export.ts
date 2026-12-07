import type { Table } from '../../../shared/lib/exportTable'
import { journalColumns, type JournalStudent, type ScoreMap } from './types'

const round1 = (value: number) => Math.round(value * 10) / 10

// Таблица отчёта по журналу группы: студент, почта и все колонки журнала.
export function journalTable(
  students: readonly JournalStudent[],
  scoresByStudent: ReadonlyMap<string, ScoreMap>,
): Table {
  const empty: ScoreMap = new Map()
  return {
    header: ['Студент', 'Email', ...journalColumns.map((column) => column.header)],
    rows: students.map((student) => {
      const scores = scoresByStudent.get(student.id) ?? empty
      return [
        student.name,
        student.email,
        ...journalColumns.map((column) => {
          const value = column.compute ? column.compute(scores) : scores.get(column.slot!)
          return value === undefined || value === null ? null : round1(value)
        }),
      ]
    }),
  }
}
