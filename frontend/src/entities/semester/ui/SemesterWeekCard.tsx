import { useState, type FormEvent } from 'react'
import { api } from '../../../shared/api/client'
import { useApiData } from '../../../shared/lib/useApiData'
import type { Semester } from '../model/types'

const formatDate = (iso: string) =>
  new Date(`${iso}T00:00:00`).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' })

function headline(s: Semester) {
  switch (s.status) {
    case 'active': return `Неделя ${s.week} из ${s.totalWeeks}`
    case 'upcoming': return 'Семестр скоро начнётся'
    case 'finished': return 'Семестр завершён'
    default: return 'Учебная неделя не задана'
  }
}

function details(s: Semester, editable: boolean) {
  switch (s.status) {
    case 'active': return `${formatDate(s.weekStart!)} – ${formatDate(s.weekEnd!)}`
    case 'upcoming': return `Старт ${formatDate(s.startDate)} · через ${s.startsInDays} дн.`
    case 'finished': return `Все ${s.totalWeeks} недель позади`
    default: return editable ? 'Укажите дату начала семестра — неделя будет считаться автоматически.' : 'Преподаватель ещё не указал дату начала семестра.'
  }
}

// Номер текущей учебной недели (1–15). Преподаватель может изменить дату начала семестра.
export function SemesterWeekCard({ editable = false }: { editable?: boolean }) {
  const [reloadKey, setReloadKey] = useState(0)
  const { data: semester } = useApiData<Semester>('/api/semester', reloadKey)
  const [editing, setEditing] = useState(false)
  const [date, setDate] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  if (!semester) {
    return <section className="mt-6 h-28 animate-pulse rounded-xl border border-[var(--color-border)] bg-white" aria-busy="true" />
  }

  const save = async (event: FormEvent) => {
    event.preventDefault()
    setSaving(true)
    setError('')
    try {
      await api<Semester>('/api/semester', { method: 'PUT', body: { startDate: date } })
      setEditing(false)
      setReloadKey((key) => key + 1)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Не удалось сохранить дату.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="mt-6 rounded-xl border border-[var(--color-border)] bg-white p-5 shadow-[var(--shadow-card)] sm:p-6" aria-label="Учебная неделя">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <p className="text-label font-bold uppercase text-brand-600">Учебная неделя</p>
          <h2 className="mt-1 text-heading-lg font-bold text-ink-950">{headline(semester)}</h2>
          <p className="mt-1 text-body-sm text-ink-500">{details(semester, editable)}</p>
        </div>
        {editable && !editing && (
          <button
            className="rounded-md border border-[var(--color-border)] px-4 py-2.5 text-body-sm font-bold text-ink-700 transition-colors hover:bg-ink-50"
            onClick={() => { setDate(semester.startDate); setEditing(true) }}
            type="button"
          >
            {semester.startDate ? 'Изменить дату начала' : 'Задать дату начала'}
          </button>
        )}
      </div>

      <div className="mt-5 flex gap-1" role="progressbar" aria-label="Учебные недели" aria-valuemin={0} aria-valuemax={semester.totalWeeks} aria-valuenow={semester.status === 'finished' ? semester.totalWeeks : semester.week}>
        {Array.from({ length: semester.totalWeeks }, (_, index) => {
          const n = index + 1
          const done = semester.status === 'finished' || (semester.status === 'active' && n < semester.week)
          const current = semester.status === 'active' && n === semester.week
          return (
            <span
              className={`h-2 flex-1 rounded-pill ${current ? 'bg-brand-600' : done ? 'bg-brand-200' : 'bg-ink-100'}`}
              key={n}
              title={`Неделя ${n}`}
            />
          )
        })}
      </div>

      {editable && editing && (
        <form className="mt-5 flex flex-wrap items-end gap-3 border-t border-[var(--color-border)] pt-5" onSubmit={save}>
          <label className="text-body-xs font-bold text-ink-600">
            Первый день семестра (1-я неделя)
            <input
              className="mt-1.5 block rounded-md border border-[var(--color-border)] px-3 py-2.5 text-body-sm font-medium text-ink-900"
              onChange={(event) => setDate(event.target.value)}
              required
              type="date"
              value={date}
            />
          </label>
          <button className="rounded-md bg-brand-600 px-5 py-2.5 text-body-sm font-bold text-white hover:bg-brand-700 disabled:opacity-60" disabled={saving} type="submit">
            Сохранить
          </button>
          <button className="rounded-md px-4 py-2.5 text-body-sm font-bold text-ink-500 hover:bg-ink-50" onClick={() => setEditing(false)} type="button">
            Отмена
          </button>
          {error && <p className="w-full text-body-xs font-semibold text-red-600" role="alert">{error}</p>}
        </form>
      )}
    </section>
  )
}
