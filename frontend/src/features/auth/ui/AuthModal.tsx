import type { FormEvent } from 'react'
import type { AuthMode } from '../../../entities/user/model/types'
import { Icon } from '../../../shared/ui/Icon'

type Props = {
  mode: AuthMode
  error: string
  isSubmitting: boolean
  onClose: () => void
  onModeChange: (mode: AuthMode) => void
  onSubmit: (email: string, password: string, name: string) => Promise<void>
  onClearError: () => void
}

export function AuthModal({ mode, error, isSubmitting, onClose, onModeChange, onSubmit, onClearError }: Props) {
  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    const email = String(data.get('email') ?? '').trim().toLowerCase()
    const password = String(data.get('password') ?? '')
    const name = String(data.get('name') ?? '').trim()
    if (!email || !email.includes('@') || password.length < 6) {
      onClearError()
      return
    }
    void onSubmit(email, password, name)
  }

  return (
    <div aria-labelledby="auth-title" aria-modal="true" className="fixed inset-0 z-50 flex items-center justify-center bg-ink-950/60 p-4 backdrop-blur-sm" role="dialog" onMouseDown={(event) => {
      if (event.target === event.currentTarget) onClose()
    }}>
      <div className="relative w-full max-w-md animate-pop rounded-xl bg-white p-6 shadow-[var(--shadow-popover)] sm:p-8">
        <button aria-label="Закрыть" className="absolute right-5 top-5 text-2xl leading-none text-ink-400 transition-colors hover:text-ink-800" onClick={onClose}>×</button>
        <div className="flex size-11 items-center justify-center rounded-md bg-brand-50 text-brand-600"><Icon name="spark" /></div>
        <h2 className="mt-5 font-display text-heading-lg font-bold tracking-tight text-ink-950" id="auth-title">{mode === 'login' ? 'С возвращением' : 'Создайте профиль'}</h2>
        <p className="mt-2 max-w-sm text-body-sm text-ink-500">{mode === 'login' ? 'Войдите, чтобы продолжить свой путь развития.' : 'Зарегистрируйтесь и начните развивать лидерские навыки.'}</p>
        {mode === 'register' && <p className="mt-4 text-body-xs text-ink-500">Адреса @teachers.tou.edu.kz получают роль преподавателя, остальные — студента.</p>}
        <form className="mt-5 space-y-4" onSubmit={handleSubmit}>
          {mode === 'register' && <label className="block text-body-sm font-semibold text-ink-700">Имя и фамилия<input autoComplete="name" className="mt-1.5 w-full rounded-md border border-[var(--color-border)] px-3.5 py-3 font-normal outline-none transition-colors placeholder:text-ink-400 focus:border-brand-500 focus:ring-2 focus:ring-brand-100" name="name" placeholder="Например, Анна Смирнова" required /></label>}
          <label className="block text-body-sm font-semibold text-ink-700">Email<input autoComplete="email" className="mt-1.5 w-full rounded-md border border-[var(--color-border)] px-3.5 py-3 font-normal outline-none transition-colors placeholder:text-ink-400 focus:border-brand-500 focus:ring-2 focus:ring-brand-100" name="email" placeholder="you@company.com" required type="email" /></label>
          <label className="block text-body-sm font-semibold text-ink-700">Пароль<input autoComplete={mode === 'login' ? 'current-password' : 'new-password'} className="mt-1.5 w-full rounded-md border border-[var(--color-border)] px-3.5 py-3 font-normal outline-none transition-colors placeholder:text-ink-400 focus:border-brand-500 focus:ring-2 focus:ring-brand-100" minLength={6} name="password" placeholder="Минимум 6 символов" required type="password" /></label>
          {error && <p className="rounded-md bg-danger-50 px-3 py-2 text-body-xs font-medium text-danger-600" role="alert">{error}</p>}
          <button className="w-full rounded-md bg-brand-600 px-4 py-3.5 text-body-sm font-bold text-white transition-colors hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-60" disabled={isSubmitting} type="submit">{isSubmitting ? 'Подождите...' : mode === 'login' ? 'Войти в Leadcraft' : 'Создать профиль'}</button>
        </form>
        <p className="mt-5 text-center text-body-xs text-ink-500">{mode === 'login' ? 'Нет аккаунта?' : 'Уже есть аккаунт?'}{' '}<button className="font-bold text-brand-600 hover:text-brand-700" onClick={() => { onModeChange(mode === 'login' ? 'register' : 'login'); onClearError() }} type="button">{mode === 'login' ? 'Зарегистрироваться' : 'Войти'}</button></p>
      </div>
    </div>
  )
}
