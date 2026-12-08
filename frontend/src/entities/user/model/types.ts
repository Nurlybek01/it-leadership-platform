export type Role = 'student' | 'teacher'
export type AuthMode = 'login' | 'register'
export type User = {
  id: string
  name: string
  email: string
  role: Role
  nickname: string
  bio: string
  studyGroup: string
  direction: string
  githubLogin?: string
  // Поля профиля преподавателя
  position?: string
  department?: string
  contacts?: string
}

export const roleLabels: Record<Role, string> = {
  student: 'Студент',
  teacher: 'Преподаватель',
}
