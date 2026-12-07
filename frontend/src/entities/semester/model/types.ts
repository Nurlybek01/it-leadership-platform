export type SemesterStatus = 'unset' | 'upcoming' | 'active' | 'finished'

export interface Semester {
  status: SemesterStatus
  startDate: string
  week: number
  totalWeeks: number
  weekStart?: string
  weekEnd?: string
  startsInDays?: number
}
