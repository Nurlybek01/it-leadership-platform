import { useApiData } from '../../../shared/lib/useApiData'
import type { Semester } from './types'

// Текущая учебная неделя; data — undefined, пока идёт загрузка.
export const useSemester = () => useApiData<Semester>('/api/semester')

export const isCurrentWeek = (semester: Semester | undefined, week: number) =>
  semester?.status === 'active' && semester.week === week
