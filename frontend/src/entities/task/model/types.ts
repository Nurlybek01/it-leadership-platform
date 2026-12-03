// Недельное задание для команды в рамках модуля (приходит с /api/tasks).
export type ModuleTask = {
  id: string
  moduleId: string
  moduleTitle: string
  title: string
  description: string
  week: number
  dueDate: string // YYYY-MM-DD или пусто
  published: boolean
  updatedAt: string
}

const todayIso = () => {
  const now = new Date()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${now.getFullYear()}-${month}-${day}`
}

export const isOverdue = (task: ModuleTask) => Boolean(task.dueDate) && task.dueDate < todayIso()

export function formatDue(dueDate: string) {
  if (!dueDate) return 'Без срока'
  return new Date(`${dueDate}T00:00:00`).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' })
}
