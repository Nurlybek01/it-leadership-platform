import { useCallback, useEffect, useRef, useState } from 'react'
import { api } from '../../../shared/api/client'
import { navigate } from '../../../shared/lib/router'
import type { Submission } from '../../../entities/submission/model/types'

type Poll = { now: string; pending: number; submissions: Submission[] }
type Toast = { id: string; title: string; text: string; path: string }

const POLL_MS = 10_000
const TOAST_MS = 10_000
const MAX_TOASTS = 4
// Событие для открытой страницы «Проверка»: список надо перезагрузить.
export const SUBMISSIONS_UPDATED = 'submissions:updated'

const plural = (n: number) => (n % 10 === 1 && n % 100 !== 11 ? 'работа' : n % 10 >= 2 && n % 10 <= 4 && (n % 100 < 10 || n % 100 >= 20) ? 'работы' : 'работ')

// Всплывающие уведомления преподавателя (справа внизу). Источник — опрос сервера:
// сейчас единственный триггер — студент сдал или пересдал работу.
export function TeacherNotifications() {
  const [toasts, setToasts] = useState<Toast[]>([])
  const seen = useRef(new Set<string>())

  const push = useCallback((toast: Toast) => {
    setToasts((current) => [...current.filter((item) => item.id !== toast.id), toast].slice(-MAX_TOASTS))
  }, [])
  const dismiss = useCallback((id: string) => setToasts((current) => current.filter((item) => item.id !== id)), [])

  useEffect(() => {
    let active = true
    let cursor: string | null = null

    const tick = async () => {
      // В скрытой вкладке не опрашиваем; курсор сохраняется, поэтому при возврате всё придёт разом.
      if (cursor && document.hidden) return
      try {
        const data = await api<Poll>(cursor ? `/api/teacher/notifications?after=${encodeURIComponent(cursor)}` : '/api/teacher/notifications')
        if (!active) return
        if (!cursor) {
          // Первый запрос после входа: одно итоговое уведомление о том, что накопилось.
          if (data.pending > 0) {
            push({ id: 'pending-summary', title: 'Работы ждут проверки', text: `${data.pending} ${plural(data.pending)} на проверке`, path: '/dashboard/submissions' })
          }
        } else if (data.submissions.length > 0) {
          for (const item of data.submissions) {
            const key = `${item.id}:${item.updatedAt}`
            if (seen.current.has(key)) continue
            seen.current.add(key)
            push({ id: key, title: 'Новая сдача проекта', text: `Команда «${item.teamName}» сдала «${item.taskTitle}» (неделя ${item.taskWeek})`, path: '/dashboard/submissions' })
          }
          window.dispatchEvent(new Event(SUBMISSIONS_UPDATED))
        }
        // Небольшой запас назад: запись, зафиксированная чуть позже опроса, не потеряется (дубли отсекает seen).
        cursor = new Date(new Date(data.now).getTime() - 5000).toISOString()
      } catch {
        // сеть пропала или токен истёк — тихо повторим на следующем опросе
      }
    }

    void tick()
    const timer = window.setInterval(() => void tick(), POLL_MS)
    return () => {
      active = false
      window.clearInterval(timer)
    }
  }, [push])

  return (
    <div aria-live="polite" className="pointer-events-none fixed right-4 bottom-4 z-50 flex w-[min(22rem,calc(100vw-2rem))] flex-col gap-3">
      {toasts.map((toast) => (
        <ToastItem key={toast.id} onDismiss={dismiss} toast={toast} />
      ))}
    </div>
  )
}

function ToastItem({ toast, onDismiss }: { toast: Toast; onDismiss: (id: string) => void }) {
  const [hovered, setHovered] = useState(false)

  // Пока курсор над окошком, оно не исчезает.
  useEffect(() => {
    if (hovered) return
    const timer = window.setTimeout(() => onDismiss(toast.id), TOAST_MS)
    return () => window.clearTimeout(timer)
  }, [hovered, onDismiss, toast.id])

  return (
    <div
      className="pointer-events-auto flex animate-[slide-up_0.25s_ease-out] items-start gap-3 rounded-xl border border-(--color-border) bg-white p-4 shadow-lg"
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      role="status"
    >
      <span aria-hidden="true" className="mt-1.5 size-2.5 shrink-0 rounded-full bg-brand-500" />
      <button
        className="min-w-0 flex-1 text-left"
        onClick={() => {
          onDismiss(toast.id)
          navigate(toast.path)
        }}
        type="button"
      >
        <p className="text-body-sm font-bold text-ink-900">{toast.title}</p>
        <p className="mt-0.5 text-body-xs text-ink-600">{toast.text}</p>
        <p className="mt-1.5 text-body-xs font-semibold text-brand-700">Открыть проверку →</p>
      </button>
      <button aria-label="Закрыть уведомление" className="-mt-1 -mr-1 rounded-md px-2 py-1 text-body-md text-ink-400 hover:bg-ink-50 hover:text-ink-800" onClick={() => onDismiss(toast.id)} type="button">
        ×
      </button>
    </div>
  )
}
