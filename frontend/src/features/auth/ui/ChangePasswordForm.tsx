import { useState } from 'react'
import type { FormEvent } from 'react'
import { api } from '../../../shared/api/client'

const inputClass =
  'mt-2 w-full rounded-lg border border-(--color-border) px-3 py-2.5 text-body-sm text-ink-900 outline-none focus:border-brand-500'

// Смена пароля для любой роли.
export function ChangePasswordForm() {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [repeat, setRepeat] = useState('')
  const [error, setError] = useState('')
  const [done, setDone] = useState(false)
  const [saving, setSaving] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setDone(false)
    if (next !== repeat) {
      setError('Новые пароли не совпадают.')
      return
    }
    setSaving(true)
    setError('')
    try {
      await api('/api/me/password', { method: 'POST', body: { currentPassword: current, newPassword: next } })
      setCurrent('')
      setNext('')
      setRepeat('')
      setDone(true)
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'Не удалось сменить пароль.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <form className="max-w-3xl rounded-xl border border-(--color-border) p-5 sm:p-6" onSubmit={submit}>
      <h2 className="text-heading-md font-bold text-ink-900">Безопасность</h2>
      <p className="mt-1 text-body-sm text-ink-500">Смена пароля от аккаунта. Забыли пароль — попросите преподавателя выдать временный.</p>
      <label className="mt-5 block text-body-sm font-semibold text-ink-700">
        Текущий пароль
        <input autoComplete="current-password" className={inputClass} onChange={(e) => setCurrent(e.target.value)} required type="password" value={current} />
      </label>
      <div className="mt-5 grid gap-5 sm:grid-cols-2">
        <label className="block text-body-sm font-semibold text-ink-700">
          Новый пароль
          <input autoComplete="new-password" className={inputClass} maxLength={72} minLength={6} onChange={(e) => setNext(e.target.value)} required type="password" value={next} />
        </label>
        <label className="block text-body-sm font-semibold text-ink-700">
          Повторите новый пароль
          <input autoComplete="new-password" className={inputClass} maxLength={72} minLength={6} onChange={(e) => setRepeat(e.target.value)} required type="password" value={repeat} />
        </label>
      </div>
      {error && <p className="mt-4 text-body-sm text-red-600" role="alert">{error}</p>}
      {done && <p className="mt-4 text-body-sm text-success-600" role="status">Пароль изменён.</p>}
      <button className="mt-5 rounded-lg border border-brand-200 px-5 py-2.5 text-body-sm font-semibold text-brand-700 hover:bg-brand-50 disabled:opacity-50" disabled={saving} type="submit">
        {saving ? 'Сохраняем…' : 'Сменить пароль'}
      </button>
    </form>
  )
}
