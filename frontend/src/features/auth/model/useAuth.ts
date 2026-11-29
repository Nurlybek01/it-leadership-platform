import { useEffect, useState } from 'react'
import type { AuthMode, User } from '../../../entities/user/model/types'
import { ApiError, api, tokenStorage } from '../../../shared/api/client'
import { navigate } from '../../../shared/lib/router'

type AuthResponse = { token: string; user: User }

export function useAuth() {
  const [user, setUser] = useState<User | null>(null)
  const [authMode, setAuthMode] = useState<AuthMode>('login')
  const [authOpen, setAuthOpen] = useState(false)
  const [formError, setFormError] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [isReady, setIsReady] = useState(!tokenStorage.get())

  useEffect(() => {
    if (!tokenStorage.get()) return

    let active = true
    api<User>('/api/me')
      .then((me) => {
        if (!active) return
        setUser(me)
        if (!window.location.pathname.startsWith('/dashboard')) navigate('/dashboard')
      })
      .catch((error: unknown) => {
        // токен невалиден или просрочен — сбрасываем; при недоступности сервера оставляем
        if (error instanceof ApiError && error.status === 401) tokenStorage.clear()
        else if (active && error instanceof Error) setFormError(error.message)
      })
      .finally(() => { if (active) setIsReady(true) })

    return () => { active = false }
  }, [])

  const openAuth = (mode: AuthMode) => {
    setAuthMode(mode)
    setFormError('')
    setAuthOpen(true)
  }

  const submitAuth = async (email: string, password: string, name: string) => {
    setIsSubmitting(true)
    setFormError('')
    try {
      const result = authMode === 'login'
        ? await api<AuthResponse>('/api/auth/login', { method: 'POST', body: { email, password } })
        : await api<AuthResponse>('/api/auth/register', { method: 'POST', body: { name, email, password } })
      tokenStorage.set(result.token)
      setUser(result.user)
      setAuthOpen(false)
      navigate('/dashboard')
    } catch (error) {
      setFormError(error instanceof Error ? error.message : 'Не удалось выполнить запрос.')
    } finally {
      setIsSubmitting(false)
    }
  }

  const logout = () => {
    tokenStorage.clear()
    setUser(null)
    navigate('/')
  }

  return {
    user, authMode, authOpen, formError, isSubmitting, isReady,
    setUser, setAuthMode, setAuthOpen, setFormError, openAuth, submitAuth, logout,
  }
}
