export type SemesterStatus = 'unset' | 'upcoming' | 'active' | 'finished'

export interface Semester {
  status: SemesterStatus
  startDate: string
  endDate?: string // последний день 15-й недели
  week: number
  totalWeeks: number
  weekStart?: string
  weekEnd?: string
  startsInDays?: number
}
