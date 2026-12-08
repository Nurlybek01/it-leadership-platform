import { useState } from 'react'
import type { FormEvent } from 'react'
import { api } from '../../../shared/api/client'
import type { Submission } from '../model/types'

export type TeamOption = { id: string; name: string }

const inputClass =
  'mt-1.5 w-full rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm text-ink-900 outline-none focus:border-brand-500'

// Блок сдачи проекта для студента: форма, статус проверки и комментарий преподавателя.
export function SubmissionPanel({
  taskId,
  teams,
  submission,
  onSaved,
}: {
  taskId: string
  teams: TeamOption[]
  submission?: Submission
  onSaved: () => void
}) {
  const [editing, setEditing] = useState(false)
  const [teamId, setTeamId] = useState(submission?.teamId ?? teams[0]?.id ?? '')
  const [url, setUrl] = useState(submission?.url ?? '')
  const [comment, setComment] = useState(submission?.comment ?? '')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  if (teams.length === 0) {
    return (
      <p className="mt-5 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-600">
        Чтобы сдать проект, сначала создайте команду или вступите в неё во вкладке «Команда».
      </p>
    )
  }

  const status = submission?.status
  const showForm = !submission || status === 'returned' || editing
  const locked = status === 'accepted'

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setSaving(true)
    setError('')
    try {
      await api(`/api/tasks/${taskId}/submission`, { method: 'PUT', body: { teamId, url, comment } })
      setEditing(false)
      onSaved()
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'Не удалось сдать работу.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="mt-6 rounded-xl border border-(--color-border) bg-ink-50/50 p-4 sm:p-5" aria-label="Сдача проекта">
      <h3 className="text-body-md font-bold text-ink-900">Сдача проекта</h3>

      {status === 'returned' && (
        <div className="mt-3 rounded-lg border border-warning-100 bg-warning-50 p-3 text-body-sm text-ink-800" role="status">
          <p className="font-bold text-warning-600">Преподаватель вернул работу на доработку</p>
          <p className="mt-1 whitespace-pre-wrap">{submission?.reviewComment}</p>
        </div>
      )}
      {status === 'accepted' && (
        <div className="mt-3 rounded-lg border border-success-100 bg-success-50 p-3 text-body-sm text-ink-800" role="status">
          <p className="font-bold text-success-600">Работа принята</p>
          {submission?.reviewComment && <p className="mt-1 whitespace-pre-wrap">{submission.reviewComment}</p>}
        </div>
      )}

      {submission && !showForm && (
        <div className="mt-3 space-y-1 text-body-sm text-ink-700">
          <p className="text-body-xs text-ink-500">
            Сдала команда «{submission.teamName}»{submission.submittedBy ? ` · ${submission.submittedBy}` : ''}
          </p>
          {submission.url && (
            <p>
              <a className="break-all font-semibold text-brand-700 underline" href={submission.url} rel="noreferrer" target="_blank">
                {submission.url}
              </a>
            </p>
          )}
          {submission.comment && <p className="whitespace-pre-wrap">{submission.comment}</p>}
        </div>
      )}

      {showForm && !locked && (
        <form className="mt-3" onSubmit={submit}>
          {teams.length > 1 && (
            <label className="block text-body-sm font-semibold text-ink-700">
              Команда
              <select className={inputClass} onChange={(e) => setTeamId(e.target.value)} value={teamId}>
                {teams.map((team) => (
                  <option key={team.id} value={team.id}>{team.name}</option>
                ))}
              </select>
            </label>
          )}
          <label className="mt-3 block text-body-sm font-semibold text-ink-700">
            Ссылка на работу (репозиторий, демо)
            <input className={inputClass} maxLength={500} onChange={(e) => setUrl(e.target.value)} placeholder="https://github.com/…" value={url} />
          </label>
          <label className="mt-3 block text-body-sm font-semibold text-ink-700">
            Комментарий
            <textarea className={`${inputClass} min-h-20 resize-y`} maxLength={2000} onChange={(e) => setComment(e.target.value)} placeholder="Что сделано, что стоит проверить" value={comment} />
          </label>
          {error && <p className="mt-3 text-body-sm text-red-600" role="alert">{error}</p>}
          <div className="mt-4 flex flex-wrap gap-3">
            <button className="rounded-lg bg-brand-600 px-5 py-2.5 text-body-sm font-semibold text-white hover:bg-brand-700 disabled:opacity-50" disabled={saving} type="submit">
              {saving ? 'Отправляем…' : status === 'returned' ? 'Пересдать' : status ? 'Сохранить' : 'Сдать работу'}
            </button>
            {editing && (
              <button className="rounded-lg px-4 py-2.5 text-body-sm font-semibold text-ink-500 hover:bg-ink-100" onClick={() => setEditing(false)} type="button">
                Отмена
              </button>
            )}
          </div>
        </form>
      )}

      {submission && !showForm && !locked && (
        <button className="mt-3 rounded-lg border border-brand-200 px-4 py-2 text-body-sm font-semibold text-brand-700 hover:bg-brand-50" onClick={() => setEditing(true)} type="button">
          Изменить сдачу
        </button>
      )}
    </section>
  )
}
